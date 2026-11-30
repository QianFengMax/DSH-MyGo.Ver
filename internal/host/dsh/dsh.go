// Package dsh adapts the installed native DSH runtime to MyGo.
// It uses DSH's Cordis session service through a Node child process; it starts
// neither the ACP adapter nor a browser or web server.
package dsh

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
)

//go:embed administration.mjs bridge.mjs native_account_notices.mjs native_actions.mjs native_actions_creation.mjs native_actions_creation_guides.mjs native_actions_generated.mjs native_connectors.mjs native_connectors_cli.mjs native_connectors_cli_executor.mjs native_connectors_cli_runtime.mjs native_connectors_mcp.mjs native_connectors_mcp_locales.mjs native_mcp.mjs native_mcp_client.mjs native_mcp_manager.mjs native_mcp_runtime.mjs native_platform.mjs native_profile.mjs native_remotion.mjs native_remotion_vendor.json native_services.mjs native_status.mjs presentation.mjs session_markdown.mjs session_operations.mjs terminal_stream.mjs
var bridgeSources embed.FS

// bridgeSourceNames is every adapter module staged into the project adapter
// directory; bridge.mjs imports the rest by relative path.
var bridgeSourceNames = []string{
	"administration.mjs",
	"bridge.mjs",
	"native_account_notices.mjs",
	"native_actions.mjs",
	"native_actions_creation.mjs",
	"native_actions_creation_guides.mjs",
	"native_actions_generated.mjs",
	"native_connectors.mjs",
	"native_connectors_cli.mjs",
	"native_connectors_cli_executor.mjs",
	"native_connectors_cli_runtime.mjs",
	"native_connectors_mcp.mjs",
	"native_connectors_mcp_locales.mjs",
	"native_mcp.mjs",
	"native_mcp_client.mjs",
	"native_mcp_manager.mjs",
	"native_mcp_runtime.mjs",
	"native_platform.mjs",
	"native_profile.mjs",
	"native_remotion.mjs",
	"native_remotion_vendor.json",
	"native_services.mjs",
	"native_status.mjs",
	"presentation.mjs",
	"session_markdown.mjs",
	"session_operations.mjs",
	"terminal_stream.mjs",
}

var statePrepareMu sync.Mutex

// Config selects the installed DSH runtime and application-owned state.
type Config struct {
	// NodePath is the Node.js executable. Defaults to "node" on PATH.
	NodePath string
	// RuntimeRoot is the installed DSH project containing node_modules.
	RuntimeRoot string
	// BridgePath optionally overrides the adapter's Node bridge source.
	BridgePath string
	// StateDir is the isolated DSH_HOME. Defaults to the OS user config dir.
	StateDir string
	// ManagementStateDir holds the application-owned shared profile and credentials.
	// Other project state (including session logs and scheduled tasks) stays in StateDir.
	ManagementStateDir string
	// Administration selects the configuration, plugins, and account runtime.
	// StateDir and ManagementStateDir identify the same managed home in this mode.
	Administration bool
	// AgentsDir is the isolated DSH_AGENTS_HOME. Defaults below StateDir.
	AgentsDir string
	// WorkingDirectory is the default project cwd for new sessions.
	WorkingDirectory string
	// PermissionMode selects read-only, workspace-write, or danger-full-access.
	PermissionMode string
	// InheritProviderCredentials allows a deliberate opt-in to known provider
	// credential environment variables. The default strips them from Node.
	InheritProviderCredentials bool
	// HeapMB is Node's max old-space size in MiB: 0 (automatic) or 1024..32768.
	// It takes effect when New starts this process, not on an existing client.
	HeapMB int
	// ProxyURL explicitly selects one HTTP(S) proxy for both HTTP and HTTPS.
	// Empty means direct; system proxy variables are never inherited. The
	// official profile boot installs this policy once, before mounting plugins.
	// Changing it requires a new client; no dispatcher is layered over boot's.
	ProxyURL string
	// EventBuffer sets the consumer-facing event channel capacity; defaults to 256.
	EventBuffer int
	// MaxMessageBytes bounds a JSON-line protocol message; defaults to 16 MiB.
	MaxMessageBytes int
}

// Session is a DSH conversation scoped to a project directory.
type Session struct {
	ID          string `json:"id"`
	CWD         string `json:"cwd"`
	Title       string `json:"title,omitempty"`
	State       string `json:"state"`
	Blank       bool   `json:"blank,omitempty"`
	AgentPreset string `json:"agentPreset,omitempty"`
	UpdatedAt   int64  `json:"updatedAt,omitempty"`
	// Origin marks a Session the runtime created as another Session's child:
	// "subagent" is the only value, and the sidebar hides those rows the way
	// the official tree does (tree.ts sessionVisible).
	Origin string `json:"origin,omitempty"`
	// SubagentCount and RunningSubagentCount are this Session's direct child
	// Sessions and how many of those children had a running Agent when the list
	// was taken. The sidebar badge shows the running count, matching the
	// official Rows.tsx runningSubagentCount.
	SubagentCount        int       `json:"subagentCount,omitempty"`
	RunningSubagentCount int       `json:"runningSubagentCount,omitempty"`
	Messages             []Message `json:"messages,omitempty"`
}

// Message is a restored user-facing history item.
type Message struct {
	ID        string          `json:"id"`
	Role      string          `json:"role"`
	Text      string          `json:"text"`
	CreatedAt int64           `json:"createdAt,omitempty"`
	Status    string          `json:"status,omitempty"`
	Type      string          `json:"type,omitempty"`
	Raw       json.RawMessage `json:"raw,omitempty"`
}

// CommandInput is a slash command's optional unstructured input descriptor
// (packages/interaction/commands/src/types.ts:19-31).
type CommandInput struct {
	// Hint is the placeholder shown after the claimed token.
	Hint string `json:"hint"`
	// Attachments reports whether the command accepts composer attachments.
	Attachments bool `json:"attachments,omitempty"`
}

// CommandDescriptor is one effective Host slash command as `commands/list`
// returns it (packages/interaction/commands/src/types.ts:56-66).
type CommandDescriptor struct {
	// DefinitionID is the stable plugin-owned identity of a first-party command.
	DefinitionID string `json:"definitionId,omitempty"`
	// Name is the lowercase command name without the leading slash.
	Name string `json:"name"`
	// Description is the Host catalog summary shown when the client owns no face.
	Description string `json:"description"`
	// Input is present when the command claims arguments after its token.
	Input *CommandInput `json:"input,omitempty"`
}

// CommandResult is one settled command handler outcome
// (packages/interaction/commands/src/types.ts:33-41).
type CommandResult struct {
	Kind           string `json:"kind"`
	Text           string `json:"text,omitempty"`
	SourceEventSeq *int64 `json:"sourceEventSeq,omitempty"`
}

// CommandExecution is the settled execution `commands/execute` returns
// (packages/interaction/commands/src/types.ts:43-54); it is nil when the line
// does not parse or its name does not resolve.
type CommandExecution struct {
	CommandID string        `json:"commandId"`
	Result    CommandResult `json:"result"`
}

// Job is one row of the Host's background-job roster: the shape
// `job/list` streams as a whole-set `rows` frame
// (packages/api/job-controller/src/types.ts JobView).
type Job struct {
	// ID is the registry-issued id (`<kind>-<short-uuid>`), the key of
	// the row's stop request and output follow.
	ID string `json:"id"`
	// Kind is the producer kind the job was registered with (shell, fetch, …).
	Kind string `json:"kind"`
	// Label is the producer-supplied one-line command label.
	Label string `json:"label"`
	// Status is one of running, stopping, completed, killed, failed.
	Status string `json:"status"`
	// Progress is the live progress line while running; Detail is the
	// terminal reason (`exit code: 3`) once settled.
	Progress string `json:"progress,omitempty"`
	Detail   string `json:"detail,omitempty"`
	// StartedAt and FinishedAt are epoch milliseconds; FinishedAt is 0
	// while the job is live.
	StartedAt  int64 `json:"startedAt"`
	FinishedAt int64 `json:"finishedAt,omitempty"`
	// OutputTotal is the output ring's absolute byte coordinate, zero when
	// the producer wrote nothing.
	OutputTotal int64 `json:"outputTotal,omitempty"`
}

// jobWire decodes the `job` object of a roster or follow frame, whose output
// ring is nested.
type jobWire struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Label      string `json:"label"`
	Status     string `json:"status"`
	Progress   string `json:"progress,omitempty"`
	Detail     string `json:"detail,omitempty"`
	StartedAt  int64  `json:"startedAt"`
	FinishedAt int64  `json:"finishedAt,omitempty"`
	Output     struct {
		Total    int64 `json:"total"`
		Earliest int64 `json:"earliest"`
	} `json:"output"`
}

func (wire jobWire) job() Job {
	return Job{
		ID: wire.ID, Kind: wire.Kind, Label: wire.Label, Status: wire.Status,
		Progress: wire.Progress, Detail: wire.Detail,
		StartedAt: wire.StartedAt, FinishedAt: wire.FinishedAt,
		OutputTotal: wire.Output.Total,
	}
}

// JobOutput is the bounded snapshot of one job's `job/follow` stream that the
// adapter opens for the section's expanded output panel: the retained output
// text the Host still holds, its retention gap, and any observation failure.
type JobOutput struct {
	// Text is the concatenated output chunks in stream order.
	Text string
	// Gap reports that earlier output was dropped (a `lossy` frame or a
	// chunk's `gapBefore`), so the panel shows the official notice.
	Gap bool
	// Truncated reports that the adapter stopped at its snapshot bound
	// before the job settled; the panel keeps the notice distinct from a
	// Host-side retention gap.
	Truncated bool
	// Error is the observation failure the Host reported for the stream.
	Error string
}

// ChangesAnnouncement is one `workspace/changes` event of a Session: the turn
// it summarized and the durable event sequence that addresses the Host's
// summary and comparison.
type ChangesAnnouncement struct {
	// Seq is the event's durable sequence.
	Seq int64 `json:"seq"`
	// Turn is the summarized top-level Turn.
	Turn int `json:"turn"`
}

// ChangesSummary is one `workspace/changes` announcement's summary as
// `ctx.workspaceChanges.summary` serves it (packages/deliverables/
// workspace-changes/src/types.ts WorkspaceChangesSummary).
type ChangesSummary struct {
	// Turn is the summarized top-level Turn.
	Turn int `json:"turn"`
	// CWD is the directory the Turn started in; file paths are relative to it.
	CWD string `json:"cwd"`
	// Files are the listed changes, complete up to the Host's maxFiles.
	Files []ChangesFile `json:"files"`
	// Total counts every changed file, including ones past maxFiles.
	Total   int `json:"total"`
	Added   int `json:"added"`
	Deleted int `json:"deleted"`
}

// ChangesFile is one listed file of a Turn's change summary.
type ChangesFile struct {
	// Path is the durable path (relative inside the working directory).
	Path string `json:"path"`
	// Display is the label path (relative, ../, ~ or absolute).
	Display string `json:"display"`
	Added   int    `json:"added"`
	Deleted int    `json:"deleted"`
	// Binary and Oversized mark files whose comparison is not text.
	Binary    bool `json:"binary,omitempty"`
	Oversized bool `json:"oversized,omitempty"`
}

// ChangesDiff is one listed file's turn-start/turn-end comparison as
// `ctx.workspaceChanges.diff` serves it.
type ChangesDiff struct {
	// Kind is text, binary, or oversized.
	Kind    string `json:"kind"`
	Path    string `json:"path"`
	Display string `json:"display"`
	// Before and After report whether each side exists.
	Before bool `json:"before"`
	After  bool `json:"after"`
	// Coarse marks a comparison that degraded to whole-file replacement.
	Coarse bool          `json:"coarse"`
	Hunks  []ChangesHunk `json:"hunks"`
}

// ChangesHunk is one comparison hunk with three lines of context.
type ChangesHunk struct {
	OldStart int `json:"oldStart"`
	OldLines int `json:"oldLines"`
	NewStart int `json:"newStart"`
	NewLines int `json:"newLines"`
	// Lines carry their first character: a space for both sides, - for a
	// deleted line, + for an added one.
	Lines []string `json:"lines"`
}

// Event is a session-scoped live update. Raw retains the official DSH event
// envelope for consumers that need fields beyond this adapter's first slice.
type Event struct {
	SessionID string          `json:"sessionId,omitempty"`
	Type      string          `json:"type"`
	Seq       *int64          `json:"seq,omitempty"`
	Time      int64           `json:"time,omitempty"`
	Role      string          `json:"role,omitempty"`
	Text      string          `json:"text,omitempty"`
	ToolName  string          `json:"toolName,omitempty"`
	Status    string          `json:"status,omitempty"`
	CallID    string          `json:"callId,omitempty"`
	Questions json.RawMessage `json:"questions,omitempty"`
	Reason    string          `json:"reason,omitempty"`
	// Timed marks an ask_user_question wait that has a Host countdown;
	// RemainingMs is the Host-computed remaining duration for question-wait.
	Timed       bool            `json:"timed,omitempty"`
	RemainingMs int64           `json:"remainingMs,omitempty"`
	Error       *RuntimeError   `json:"error,omitempty"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

// RuntimeError is a stable machine-readable bridge failure.
type RuntimeError struct {
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Details json.RawMessage `json:"details,omitempty"`
}

// RuntimeCapabilities is what the booted native profile mounted for the
// runtime-data surfaces: the official job controller Remote, the message
// feedback service, the workspace-changes projection, and the `present` tool.
// The bridge probes the live Cordis tree; a false entry is a real gap the UI
// states, never an assumed default.
type RuntimeCapabilities struct {
	JobController       bool   `json:"jobController"`
	MessageFeedback     bool   `json:"messageFeedback"`
	WorkspaceChanges    bool   `json:"workspaceChanges"`
	PresentTool         bool   `json:"presentTool"`
	ProductAnalytics    bool   `json:"productAnalytics"`
	ProductTelemetry    bool   `json:"productTelemetry"`
	Otel                bool   `json:"otel"`
	AnalyticsMountError string `json:"analyticsMountError"`
}

// RequestError is returned when the DSH bridge rejects a command.
type RequestError struct {
	Code    string
	Message string
	Details json.RawMessage
}

func (e *RequestError) Error() string {
	if e == nil {
		return "dsh request failed"
	}
	if e.Code == "" {
		return e.Message
	}
	return e.Code + ": " + e.Message
}

// RemoteFailure exposes the bridge error fields to the native Remote result.
func (e *RequestError) RemoteFailure() (string, string, any) {
	if e == nil {
		return "gateway/internal", "dsh request failed", nil
	}
	var details any
	if len(e.Details) > 0 {
		_ = json.Unmarshal(e.Details, &details)
	}
	return e.Code, e.Message, details
}

type command struct {
	CorrelationID      string          `json:"requestId"`
	Op                 string          `json:"op"`
	CWD                string          `json:"cwd,omitempty"`
	AgentPreset        string          `json:"agentPreset,omitempty"`
	SessionID          string          `json:"sessionId,omitempty"`
	ParentSessionID    string          `json:"parentSessionId,omitempty"`
	Prompt             string          `json:"prompt,omitempty"`
	PromptID           string          `json:"promptId,omitempty"`
	Mode               string          `json:"mode,omitempty"`
	CallID             string          `json:"callId,omitempty"`
	JobID              string          `json:"jobId,omitempty"`
	Seq                int64           `json:"seq,omitempty"`
	Index              int             `json:"index,omitempty"`
	StreamID           string          `json:"streamId,omitempty"`
	TerminalID         string          `json:"terminalId,omitempty"`
	Input              string          `json:"input,omitempty"`
	Data               string          `json:"data,omitempty"`
	Cols               int             `json:"cols,omitempty"`
	Rows               int             `json:"rows,omitempty"`
	Answer             json.RawMessage `json:"answer,omitempty"`
	Outcome            string          `json:"outcome,omitempty"`
	Service            string          `json:"service,omitempty"`
	Method             string          `json:"method,omitempty"`
	Args               []any           `json:"args,omitempty"`
	Attachments        []AttachmentRef `json:"attachments,omitempty"`
	ItemID             string          `json:"itemId,omitempty"`
	Action             json.RawMessage `json:"action,omitempty"`
	BeforeSeq          int64           `json:"beforeSeq,omitempty"`
	MaxMessages        int             `json:"maxMessages,omitempty"`
	Name               string          `json:"name,omitempty"`
	Query              string          `json:"query,omitempty"`
	Limit              int             `json:"limit,omitempty"`
	AtSeq              int64           `json:"atSeq,omitempty"`
	IncreaseTitle      bool            `json:"increaseTitle,omitempty"`
	AllowMigration     *bool           `json:"allowMigration,omitempty"`
	ExportFormat       string          `json:"exportFormat,omitempty"`
	OutputPath         string          `json:"outputPath,omitempty"`
	IncludeDescendants bool            `json:"includeDescendants,omitempty"`
}

// AttachmentRef is one staged file receipt a prompt carries, as the official
// Session prompt content does (`{type:"file", receiptId}`,
// ui-conversation/src/client/service.ts:276-283).
type AttachmentRef struct {
	Type      string `json:"type"`
	ReceiptID string `json:"receiptId"`
}

type response struct {
	Kind  string          `json:"kind"`
	ID    string          `json:"id"`
	OK    bool            `json:"ok"`
	Value json.RawMessage `json:"value,omitempty"`
	Error *RuntimeError   `json:"error,omitempty"`
	Event json.RawMessage `json:"event,omitempty"`
	Frame json.RawMessage `json:"frame,omitempty"`
	Done  bool            `json:"done,omitempty"`

	ModuleRelease *ModuleRelease `json:"moduleRelease,omitempty"`
	// APIOrigin is the loopback origin the profile's HTTP transport bound, when
	// it mounted one; a plugin whose UI is a React bundle registers its routes
	// there and the native shell reaches them through this address.
	APIOrigin string `json:"apiOrigin,omitempty"`
}

// Client owns one DSH Cordis process, its exact session operations, and events.
type Client struct {
	moduleRelease      *ModuleRelease
	apiOrigin          string
	apiOriginMu        sync.RWMutex
	proxyRedactions    *strings.Replacer
	cmd                *exec.Cmd
	stdin              io.WriteCloser
	stdout             io.ReadCloser
	stderr             io.ReadCloser
	events             chan Event
	eventMu            sync.Mutex
	eventQ             []Event
	eventWake          chan struct{}
	done               chan struct{}
	closed             atomic.Bool
	seq                atomic.Uint64
	writeMu            sync.Mutex
	pendingMu          sync.Mutex
	pending            map[string]chan response
	streamsMu          sync.Mutex
	streams            map[string]*TerminalStream
	sessionsMu         sync.Mutex
	sessionConnections map[string]*SessionConnection
	closeOnce          sync.Once
	closeErr           error
	maxLine            int
	// stderrTail keeps the bridge's last diagnostics so a failed handshake names
	// the cause instead of only "EOF".
	stderrMu   sync.Mutex
	stderrTail []string
}

// New starts the real DSH runtime in an isolated DSH_HOME. It returns only
// after Cordis and the native session-controller service boot successfully.
func New(ctx context.Context, cfg Config) (*Client, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	cfg, err := normalizeConfig(cfg)
	if err != nil {
		return nil, err
	}
	arguments := []string{cfg.BridgePath}
	if cfg.HeapMB != 0 {
		arguments = append([]string{"--max-old-space-size=" + strconv.Itoa(cfg.HeapMB)}, arguments...)
	}
	cmd := exec.Command(cfg.NodePath, arguments...)
	cmd.Dir = cfg.WorkingDirectory
	// The SDK runtime is a console program. A packaged Windows build has no
	// console of its own, so starting it plainly flashes a black console window;
	// create it without a console instead.
	cmd.SysProcAttr = hiddenChildProcess()
	if err := prepareBridge(cfg); err != nil {
		return nil, err
	}
	cmd.Env = childEnvironment(cfg)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("dsh: open bridge stdin: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, fmt.Errorf("dsh: open bridge stdout: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		_ = stdin.Close()
		_ = stdout.Close()
		return nil, fmt.Errorf("dsh: open bridge stderr: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("dsh: start Node bridge: %w", err)
	}

	c := &Client{
		proxyRedactions: newProxyRedactions(cfg.ProxyURL),
		cmd:             cmd, stdin: stdin, stdout: stdout, stderr: stderr,
		events: make(chan Event, cfg.EventBuffer), eventWake: make(chan struct{}, 1),
		done: make(chan struct{}), pending: make(map[string]chan response),
		streams: make(map[string]*TerminalStream), maxLine: cfg.MaxMessageBytes,
	}
	go c.dispatchEvents()
	ready := make(chan error, 1)
	go c.readStdout(ready)
	go c.readStderr()
	go c.waitProcess()
	select {
	case err := <-ready:
		if err != nil {
			_ = c.terminate()
			return nil, err
		}
	case <-ctx.Done():
		_ = c.terminate()
		return nil, ctx.Err()
	case <-c.done:
		return nil, c.startupFailure()
	}
	return c, nil
}

func prepareBridge(cfg Config) error {
	statePrepareMu.Lock()
	defer statePrepareMu.Unlock()
	if cfg.Administration && cfg.ManagementStateDir == cfg.StateDir {
		if err := ensureManagedAdminState(cfg.ManagementStateDir, cfg.AgentsDir); err != nil {
			return err
		}
	} else if err := ensureIsolatedState(cfg.StateDir, cfg.AgentsDir); err != nil {
		return err
	}
	if cfg.ManagementStateDir != "" && cfg.ManagementStateDir != cfg.StateDir {
		if err := ensureManagedAdminState(cfg.ManagementStateDir, filepath.Join(cfg.ManagementStateDir, "agents")); err != nil {
			return err
		}
	}
	if cfg.BridgePath != filepath.Join(cfg.StateDir, "adapter", "bridge.mjs") {
		return nil
	}
	dir := filepath.Dir(cfg.BridgePath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("dsh: create bridge directory: %w", err)
	}
	for _, name := range bridgeSourceNames {
		data, err := bridgeSources.ReadFile(name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			return fmt.Errorf("dsh: materialize %s: %w", name, err)
		}
	}
	if cfg.Administration {
		if _, err := stageRemotionRuntime(dir); err != nil {
			return fmt.Errorf("dsh: stage embedded Remotion runtime: %w", err)
		}
	}
	return nil
}

func ensureIsolatedState(stateDir, agentsDir string) error {
	return ensureState(stateDir, agentsDir, false)
}

func ensureManagedAdminState(stateDir, agentsDir string) error {
	return ensureState(stateDir, agentsDir, true)
}

func ensureState(stateDir, agentsDir string, allowHostSettings bool) error {
	const markerName = ".dsh-mygo-owned"
	if info, err := os.Lstat(stateDir); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("dsh: refusing symlink state directory at %s", stateDir)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("dsh: inspect state directory: %w", err)
	}
	marker := filepath.Join(stateDir, markerName)
	if info, err := os.Lstat(marker); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("dsh: refusing non-regular state marker at %s", marker)
		}
		data, err := os.ReadFile(marker)
		if err != nil {
			return fmt.Errorf("dsh: inspect isolated state marker: %w", err)
		}
		if string(data) != "dsh-mygo-isolated-state-v1\n" {
			return fmt.Errorf("dsh: refusing unrecognized state marker at %s", marker)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("dsh: inspect isolated state marker: %w", err)
	} else {
		entries, readErr := os.ReadDir(stateDir)
		if readErr == nil && len(entries) > 0 && !(allowHostSettings && onlyHostPreferenceFiles(stateDir)) {
			return fmt.Errorf("dsh: StateDir %s is non-empty and is not marked as adapter-owned", stateDir)
		} else if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
			return fmt.Errorf("dsh: inspect StateDir: %w", readErr)
		}
		if err := os.MkdirAll(stateDir, 0o700); err != nil {
			return fmt.Errorf("dsh: create isolated StateDir: %w", err)
		}
		if err := os.WriteFile(marker, []byte("dsh-mygo-isolated-state-v1\n"), 0o600); err != nil {
			return fmt.Errorf("dsh: mark isolated StateDir: %w", err)
		}
	}
	if allowHostSettings {
		if err := validateHostPreferenceFiles(stateDir); err != nil {
			return err
		}
	}
	for _, child := range []string{"appdata", "localappdata", "config", "data", "cache"} {
		if err := os.MkdirAll(filepath.Join(stateDir, child), 0o700); err != nil {
			return fmt.Errorf("dsh: create isolated %s directory: %w", child, err)
		}
	}
	if err := os.MkdirAll(agentsDir, 0o700); err != nil {
		return fmt.Errorf("dsh: create isolated AgentsDir: %w", err)
	}
	return nil
}

func validateHostPreferenceFiles(stateDir string) error {
	for _, name := range []string{"host-config.json", "host-display.json"} {
		path := filepath.Join(stateDir, name)
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("dsh: inspect host preference file: %w", err)
		}
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("dsh: refusing non-regular host preference file at %s", path)
		}
	}
	return nil
}

// onlyHostPreferenceFiles permits the two native preference files before the
// management home has its ownership marker. Every other entry, including a
// symlink or subdirectory, leaves the directory subject to the normal refusal.
func onlyHostPreferenceFiles(stateDir string) bool {
	rootInfo, err := os.Lstat(stateDir)
	if errors.Is(err, os.ErrNotExist) {
		return false
	}
	if err != nil || !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
		return false
	}
	entries, err := os.ReadDir(stateDir)
	if err != nil || len(entries) == 0 {
		return false
	}
	for _, entry := range entries {
		if entry.Name() != "host-config.json" && entry.Name() != "host-display.json" {
			return false
		}
		info, err := os.Lstat(filepath.Join(stateDir, entry.Name()))
		if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return false
		}
	}
	return true
}

func childEnvironment(cfg Config) []string {
	allowedBase := map[string]bool{
		"PATH": true, "PATHEXT": true, "SYSTEMROOT": true, "WINDIR": true,
		"TEMP": true, "TMP": true, "COMSPEC": true,
		"DSH_MYGO_ACCOUNT_TRACE_DIR": true,
	}
	// The profile uses the DeepSeek key route. Take its endpoint and key
	// together; overriding only the key could send it to the wrong server.
	providerKeys := map[string]bool{"DEEPSEEK_API_KEY": true, "DEEPSEEK_BASE_URL": true}
	values := make(map[string]string)
	for _, item := range os.Environ() {
		name, value, ok := strings.Cut(item, "=")
		if !ok {
			continue
		}
		key := strings.ToUpper(name)
		if allowedBase[key] || (cfg.InheritProviderCredentials && providerKeys[key]) {
			values[key] = value
		}
	}
	values["HOME"] = cfg.StateDir
	values["USERPROFILE"] = cfg.StateDir
	values["APPDATA"] = filepath.Join(cfg.StateDir, "appdata")
	values["LOCALAPPDATA"] = filepath.Join(cfg.StateDir, "localappdata")
	values["XDG_CONFIG_HOME"] = filepath.Join(cfg.StateDir, "config")
	values["XDG_DATA_HOME"] = filepath.Join(cfg.StateDir, "data")
	values["XDG_CACHE_HOME"] = filepath.Join(cfg.StateDir, "cache")
	values["DSH_HOME"] = cfg.StateDir
	values["DSH_AGENTS_HOME"] = cfg.AgentsDir
	values["DSH_PERMISSION_MODE"] = cfg.PermissionMode
	values["DSH_RUNTIME_ROOT"] = cfg.RuntimeRoot
	values["DSH_RUNTIME_HOME"] = cfg.StateDir
	values["DSH_RUNTIME_AGENTS_HOME"] = cfg.AgentsDir
	values["DSH_RUNTIME_CWD"] = cfg.WorkingDirectory
	if cfg.ManagementStateDir != "" {
		values["DSH_RUNTIME_MANAGEMENT_HOME"] = cfg.ManagementStateDir
	}
	if cfg.Administration {
		values["DSH_RUNTIME_ADMINISTRATION"] = "1"
	}
	values["DSH_RUNTIME_INHERIT_CREDENTIALS"] = "0"
	if cfg.InheritProviderCredentials {
		values["DSH_RUNTIME_INHERIT_CREDENTIALS"] = "1"
	}
	if cfg.ProxyURL != "" {
		// Do not enable Node's own environment proxy on this process as well:
		// runProfile owns the single official undici dispatcher installation.
		values["HTTP_PROXY"] = cfg.ProxyURL
		values["HTTPS_PROXY"] = cfg.ProxyURL
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	env := make([]string, 0, len(keys))
	for _, key := range keys {
		env = append(env, key+"="+values[key])
	}
	return env
}

func normalizeHostRuntimeOptions(cfg Config) (Config, error) {
	if cfg.HeapMB < 0 || (cfg.HeapMB > 0 && (cfg.HeapMB < 1024 || cfg.HeapMB > 32768)) {
		return cfg, errors.New("dsh: HeapMB must be 0 or between 1024 and 32768 MiB")
	}
	proxy, err := normalizeProxyURL(cfg.ProxyURL)
	if err != nil {
		return cfg, err
	}
	cfg.ProxyURL = proxy
	return cfg, nil
}

func normalizeProxyURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if strings.IndexFunc(value, unicode.IsSpace) >= 0 {
		return "", errors.New("dsh: ProxyURL must be a valid HTTP(S) proxy URL")
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.Hostname() == "" || parsed.Opaque != "" {
		return "", errors.New("dsh: ProxyURL must be a valid HTTP(S) proxy URL")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		if strings.HasPrefix(scheme, "socks") {
			return "", errors.New("dsh: ProxyURL SOCKS proxies are not supported; use HTTP or HTTPS")
		}
		return "", errors.New("dsh: ProxyURL must use HTTP or HTTPS")
	}
	if strings.HasPrefix(parsed.Host, "[") {
		address, err := netip.ParseAddr(parsed.Hostname())
		if err != nil || !address.Is6() || address.Zone() != "" {
			return "", errors.New("dsh: ProxyURL has an invalid IPv6 host")
		}
	} else if strings.Contains(parsed.Hostname(), ":") {
		return "", errors.New("dsh: ProxyURL IPv6 hosts must be enclosed in brackets")
	}
	if (parsed.Path != "" && parsed.Path != "/") || parsed.ForceQuery || parsed.RawQuery != "" || strings.Contains(value, "#") {
		return "", errors.New("dsh: ProxyURL must not include a path, query, or fragment")
	}
	if port := parsed.Port(); port != "" {
		value, err := strconv.Atoi(port)
		if err != nil || value < 1 || value > 65535 {
			return "", errors.New("dsh: ProxyURL port must be between 1 and 65535")
		}
	}
	return value, nil
}

func newProxyRedactions(proxy string) *strings.Replacer {
	if proxy == "" {
		return strings.NewReplacer()
	}
	pairs := make([]string, 0, 20)
	add := func(secret string) {
		if secret != "" {
			pairs = append(pairs, secret, "[proxy credentials redacted]")
		}
	}
	add(proxy)
	parsed, err := url.Parse(proxy)
	if err == nil && parsed.User != nil {
		add(parsed.String())
		add(strings.TrimSuffix(parsed.String(), "/"))
		username := parsed.User.Username()
		password, hasPassword := parsed.User.Password()
		add(parsed.User.String())
		add(url.QueryEscape(parsed.User.String()))
		add(url.PathEscape(parsed.User.String()))
		add(username)
		add(url.QueryEscape(username))
		add(url.PathEscape(username))
		if hasPassword {
			add(password)
			add(url.QueryEscape(password))
			add(url.PathEscape(password))
			auth := username + ":" + password
			encoded := base64.StdEncoding.EncodeToString([]byte(auth))
			add(auth)
			add(url.QueryEscape(auth))
			add(url.PathEscape(auth))
			add(encoded)
			add("Basic " + encoded)
		}
	}
	return strings.NewReplacer(pairs...)
}

func (c *Client) redactProxyText(value string) string {
	if c == nil {
		return redactURLCredentials(value)
	}
	if c.proxyRedactions != nil {
		value = c.proxyRedactions.Replace(value)
	}
	return redactURLCredentials(value)
}

func (c *Client) redactEventDiagnostics(event Event) Event {
	if event.Type != "error" && event.Status != "error" && event.Error == nil {
		return event
	}
	event.Text = c.redactProxyText(event.Text)
	event.Reason = c.redactProxyText(event.Reason)
	if event.Error != nil {
		event.Error.Message = c.redactProxyText(event.Error.Message)
		event.Error.Details = c.redactProxyJSON(event.Error.Details)
	}
	if len(event.Raw) > 0 {
		event.Raw = c.redactProxyJSON(event.Raw)
	}
	return event
}

func (c *Client) redactProxyJSON(value json.RawMessage) json.RawMessage {
	if len(value) == 0 {
		return value
	}
	decoder := json.NewDecoder(bytes.NewReader(value))
	decoder.UseNumber()
	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		return json.RawMessage(c.redactProxyText(string(value)))
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return json.RawMessage(c.redactProxyText(string(value)))
	}
	var redact func(any) any
	redact = func(item any) any {
		switch item := item.(type) {
		case string:
			return c.redactProxyText(item)
		case []any:
			for i := range item {
				item[i] = redact(item[i])
			}
		case map[string]any:
			for key, val := range item {
				item[key] = redact(val)
			}
		}
		return item
	}
	decoded = redact(decoded)
	clean, err := json.Marshal(decoded)
	if err != nil {
		return json.RawMessage(c.redactProxyText(string(value)))
	}
	return clean
}

func indexASCIIInsensitive(value string, start int, needle string) int {
	if start < 0 {
		start = 0
	}
	for i := start; i+len(needle) <= len(value); i++ {
		matched := true
		for j := range len(needle) {
			a, b := value[i+j], needle[j]
			if a >= 'A' && a <= 'Z' {
				a += 'a' - 'A'
			}
			if b >= 'A' && b <= 'Z' {
				b += 'a' - 'A'
			}
			if a != b {
				matched = false
				break
			}
		}
		if matched {
			return i
		}
	}
	return -1
}

func redactURLCredentials(value string) string {
	search := 0
	for search < len(value) {
		httpAt := indexASCIIInsensitive(value, search, "http://")
		httpsAt := indexASCIIInsensitive(value, search, "https://")
		if httpAt < 0 && httpsAt < 0 {
			return value
		}
		start := httpAt
		if httpAt < 0 || (httpsAt >= 0 && httpsAt < httpAt) {
			start = httpsAt
		}
		authorityStart := start + len("http://")
		if indexASCIIInsensitive(value, start, "https://") == start {
			authorityStart = start + len("https://")
		}
		authorityEnd := len(value)
		if end := strings.IndexAny(value[authorityStart:], " /\t\r\n\"'<>)]}"); end >= 0 {
			authorityEnd = authorityStart + end
		}
		at := strings.LastIndexByte(value[authorityStart:authorityEnd], '@')
		if at < 0 {
			search = authorityEnd
			continue
		}
		value = value[:authorityStart] + "[credentials redacted]@" + value[authorityStart+at+1:]
		search = authorityStart + len("[credentials redacted]@")
	}
	return value
}

func normalizeConfig(cfg Config) (Config, error) {
	cfg, err := normalizeHostRuntimeOptions(cfg)
	if err != nil {
		return cfg, err
	}
	if strings.TrimSpace(cfg.RuntimeRoot) == "" {
		return cfg, errors.New("dsh: RuntimeRoot must name the installed DSH project")
	}
	root, err := filepath.Abs(cfg.RuntimeRoot)
	if err != nil {
		return cfg, fmt.Errorf("dsh: resolve RuntimeRoot: %w", err)
	}
	cfg.RuntimeRoot = filepath.Clean(root)
	if cfg.NodePath == "" {
		cfg.NodePath = "node"
	}
	if _, err := os.Stat(filepath.Join(cfg.RuntimeRoot, "node_modules", "@deepseek-ai", "dsh", "lib", "profile-boot.js")); err != nil {
		return cfg, fmt.Errorf("dsh: installed runtime not found under %s: %w", cfg.RuntimeRoot, err)
	}
	if cfg.StateDir == "" {
		base, baseErr := os.UserConfigDir()
		if baseErr != nil {
			return cfg, fmt.Errorf("dsh: resolve isolated state directory: %w", baseErr)
		}
		cfg.StateDir = filepath.Join(base, "dsh-mygo", "dsh-state")
	}
	cfg.StateDir, err = filepath.Abs(cfg.StateDir)
	if err != nil {
		return cfg, fmt.Errorf("dsh: resolve StateDir: %w", err)
	}
	if cfg.Administration && cfg.ManagementStateDir == "" {
		cfg.ManagementStateDir = cfg.StateDir
	}
	if cfg.ManagementStateDir != "" {
		cfg.ManagementStateDir, err = filepath.Abs(cfg.ManagementStateDir)
		if err != nil {
			return cfg, fmt.Errorf("dsh: resolve ManagementStateDir: %w", err)
		}
		if cfg.Administration && cfg.ManagementStateDir != cfg.StateDir {
			return cfg, errors.New("dsh: administrative StateDir must be the shared ManagementStateDir")
		}
	}
	if cfg.BridgePath == "" {
		cfg.BridgePath = filepath.Join(cfg.StateDir, "adapter", "bridge.mjs")
	} else {
		cfg.BridgePath, err = filepath.Abs(cfg.BridgePath)
		if err != nil {
			return cfg, fmt.Errorf("dsh: resolve BridgePath: %w", err)
		}
	}
	if cfg.AgentsDir == "" {
		cfg.AgentsDir = filepath.Join(cfg.StateDir, "agents")
	}
	cfg.AgentsDir, err = filepath.Abs(cfg.AgentsDir)
	if err != nil {
		return cfg, fmt.Errorf("dsh: resolve AgentsDir: %w", err)
	}
	rel, err := filepath.Rel(cfg.StateDir, cfg.AgentsDir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return cfg, errors.New("dsh: AgentsDir must remain inside isolated StateDir")
	}
	if cfg.WorkingDirectory == "" {
		cfg.WorkingDirectory, err = os.Getwd()
		if err != nil {
			return cfg, fmt.Errorf("dsh: get working directory: %w", err)
		}
	}
	cfg.WorkingDirectory, err = filepath.Abs(cfg.WorkingDirectory)
	if err != nil {
		return cfg, fmt.Errorf("dsh: resolve WorkingDirectory: %w", err)
	}
	workingInfo, err := os.Stat(cfg.WorkingDirectory)
	if err != nil || !workingInfo.IsDir() {
		if err == nil {
			err = errors.New("not a directory")
		}
		return cfg, fmt.Errorf("dsh: WorkingDirectory %s is not accessible: %w", cfg.WorkingDirectory, err)
	}
	if cfg.PermissionMode == "" {
		cfg.PermissionMode = "workspace-write"
	}
	if cfg.PermissionMode != "read-only" && cfg.PermissionMode != "workspace-write" && cfg.PermissionMode != "danger-full-access" {
		return cfg, fmt.Errorf("dsh: unsupported PermissionMode %q", cfg.PermissionMode)
	}
	if cfg.EventBuffer <= 0 {
		cfg.EventBuffer = 256
	}
	if cfg.MaxMessageBytes <= 0 {
		cfg.MaxMessageBytes = 16 << 20
	}
	return cfg, nil
}

// Events yields live DSH durable events, assistant deltas, status and pending
// question/approval prompts. It closes after the bridge process exits.
func (c *Client) Events() <-chan Event {
	if c == nil {
		return nil
	}
	return c.events
}

// ProbeCapabilities reports which runtime-data services the booted native
// profile actually mounted. It is the explicit probe behind the jobs,
// message-feedback, and deliverables gap states.
func (c *Client) ProbeCapabilities(ctx context.Context) (RuntimeCapabilities, error) {
	var capabilities RuntimeCapabilities
	if err := c.call(ctx, command{Op: "probe"}, &capabilities); err != nil {
		return RuntimeCapabilities{}, err
	}
	return capabilities, nil
}

// List returns visible sessions, optionally scoped to cwd. Empty cwd lists all.
func (c *Client) List(ctx context.Context, cwd string) ([]Session, error) {
	var sessions []Session
	err := c.call(ctx, command{Op: "list", CWD: cwd}, &sessions)
	return sessions, err
}

// SearchSessions searches this runtime's visible Session message content
// through the Host's `session/search` (packages/api/session-controller/src/
// index.ts:268-272; installed lib/index.js:3075-3084). It never resumes an
// Agent and returns at most the Host's fixed 20-hit bound.
func (c *Client) SearchSessions(ctx context.Context, query string) (SessionSearchResult, error) {
	return c.SearchSessionsLimit(ctx, query, 0)
}

// SearchSessionsLimit narrows one `session/search` page to limit hits. A zero
// limit keeps the Host's bound; 1..20 is accepted. HasMore also reports a local
// truncation, because the Host cannot know the caller's smaller page.
func (c *Client) SearchSessionsLimit(ctx context.Context, query string, limit int) (SessionSearchResult, error) {
	if strings.TrimSpace(query) == "" {
		return SessionSearchResult{}, &RequestError{Code: "native/bad-request", Message: "search query is required"}
	}
	if limit < 0 || limit > 20 {
		return SessionSearchResult{}, &RequestError{Code: "native/bad-request", Message: "search limit must be 0 (Host default) or between 1 and 20"}
	}
	var result SessionSearchResult
	if err := c.call(ctx, command{Op: "session-search", Query: query, Limit: limit}, &result); err != nil {
		return SessionSearchResult{}, err
	}
	return result, nil
}

// ListCommands lists the effective Host slash-command catalog for one session
// (`commands/list`, packages/interaction/commands/lib/typert.remote-client.js:
// 137-174). The Host resolves the Agent from the session id, so the catalog is
// that session's scoped composition rather than a global list.
func (c *Client) ListCommands(ctx context.Context, sessionID string) ([]CommandDescriptor, error) {
	if sessionID == "" {
		return nil, &RequestError{Code: "native/bad-request", Message: "session id is required"}
	}
	var commands []CommandDescriptor
	err := c.call(ctx, command{Op: "call", Service: "commands", Method: "list", Args: []any{sessionID}}, &commands)
	return commands, err
}

// ExecuteCommand parses and runs one complete slash-command line against the
// session's Agent without sending it to the model (`commands/execute`). A nil
// execution means the line did not parse or named no command; a handler error
// is a normal execution whose Result.Kind is "error".
func (c *Client) ExecuteCommand(ctx context.Context, sessionID, line string) (*CommandExecution, error) {
	if sessionID == "" || line == "" {
		return nil, &RequestError{Code: "native/bad-request", Message: "session id and line are required"}
	}
	var execution *CommandExecution
	err := c.call(ctx, command{Op: "call", Service: "commands", Method: "execute", Args: []any{sessionID, line, []any{}}}, &execution)
	return execution, err
}

// ListJobs reads this Session's background-job roster from the Host's
// `job/list` stream (`packages/api/job-controller/lib/typert.remote-client.js`
// `job/list`). The native adapter takes the stream's first whole-set frame,
// because the roster is a projection the client mirrors, not an incremental
// log; a runtime without the job controller refuses with a gateway error that
// callers report as the section's gap.
func (c *Client) ListJobs(ctx context.Context, sessionID string) ([]Job, error) {
	if sessionID == "" {
		return nil, &RequestError{Code: "native/bad-request", Message: "session id is required"}
	}
	raw, err := c.Call(ctx, "job", "list", map[string]any{"sessionId": sessionID})
	if err != nil {
		return nil, err
	}
	var frame struct {
		Type string    `json:"type"`
		Jobs []jobWire `json:"jobs"`
	}
	if err := json.Unmarshal(raw, &frame); err != nil {
		return nil, fmt.Errorf("dsh: decode job roster: %w", err)
	}
	jobs := make([]Job, 0, len(frame.Jobs))
	for _, wire := range frame.Jobs {
		jobs = append(jobs, wire.job())
	}
	return jobs, nil
}

// KillJob asks the Host to kill one background job on the human's behalf
// (`job/kill`) and returns the registry's admission: `requested` or
// `already-finished`. The row's own status converges through the next roster
// read, not through this reply.
func (c *Client) KillJob(ctx context.Context, sessionID, jobID string) (string, error) {
	if sessionID == "" || jobID == "" {
		return "", &RequestError{Code: "native/bad-request", Message: "session id and job id are required"}
	}
	raw, err := c.Call(ctx, "job", "kill", map[string]any{"sessionId": sessionID, "jobId": jobID})
	if err != nil {
		return "", err
	}
	var value struct {
		Outcome string `json:"outcome"`
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", fmt.Errorf("dsh: decode job kill: %w", err)
	}
	return value.Outcome, nil
}

// JobOutput reads a bounded snapshot of one job's `job/follow` stream for the
// output panel: the retained chunks, whether retention or the snapshot bound
// dropped the head, and the observation failure when the Host ended the stream
// with one. A live job's stream has no natural end, so the adapter closes it
// after a short idle window; that is a snapshot, not the official live panel.
func (c *Client) JobOutput(ctx context.Context, sessionID, jobID string) (JobOutput, error) {
	if sessionID == "" || jobID == "" {
		return JobOutput{}, &RequestError{Code: "native/bad-request", Message: "session id and job id are required"}
	}
	raw, err := c.Call(ctx, "job", "follow", map[string]any{"sessionId": sessionID, "jobId": jobID})
	if err != nil {
		return JobOutput{}, err
	}
	var page struct {
		Frames []struct {
			Type   string `json:"type"`
			Lossy  bool   `json:"lossy,omitempty"`
			Chunks []struct {
				Text      string `json:"text"`
				GapBefore bool   `json:"gapBefore,omitempty"`
			} `json:"chunks"`
			Error *RuntimeError `json:"error"`
		} `json:"frames"`
		Truncated bool `json:"truncated,omitempty"`
	}
	if err := json.Unmarshal(raw, &page); err != nil {
		return JobOutput{}, fmt.Errorf("dsh: decode job output: %w", err)
	}
	var output JobOutput
	output.Truncated = page.Truncated
	var builder strings.Builder
	for _, frame := range page.Frames {
		if frame.Error != nil && frame.Error.Message != "" {
			output.Error = frame.Error.Message
		}
		if frame.Lossy {
			output.Gap = true
		}
		for _, chunk := range frame.Chunks {
			if chunk.GapBefore {
				output.Gap = true
			}
			builder.WriteString(chunk.Text)
		}
	}
	output.Text = builder.String()
	return output, nil
}

// ChangesEvents lists the Session's `workspace/changes` announcements in log
// order. The event itself carries only the turn number, so the review surfaces
// need these coordinates to address the Host's summary and comparison.
func (c *Client) ChangesEvents(ctx context.Context, sessionID string) ([]ChangesAnnouncement, error) {
	if sessionID == "" {
		return nil, &RequestError{Code: "native/bad-request", Message: "session id is required"}
	}
	var changes []ChangesAnnouncement
	if err := c.call(ctx, command{Op: "changes-events", SessionID: sessionID}, &changes); err != nil {
		return nil, err
	}
	return changes, nil
}

// ChangesSummary reads the summary one `workspace/changes` event announced
// (`ctx.workspaceChanges.summary`, the in-process projection behind the Web
// client's `/api/changes.summary` route). A nil summary means the Host never
// recorded that sequence or already released the Session, exactly the official
// "the contents are no longer available" answer.
func (c *Client) ChangesSummary(ctx context.Context, sessionID string, seq int64) (*ChangesSummary, error) {
	if sessionID == "" || seq <= 0 {
		return nil, &RequestError{Code: "native/bad-request", Message: "session id and event sequence are required"}
	}
	raw, err := c.Call(ctx, "workspaceChanges", "summary", sessionID, seq)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var summary ChangesSummary
	if err := json.Unmarshal(raw, &summary); err != nil {
		return nil, fmt.Errorf("dsh: decode changes summary: %w", err)
	}
	return &summary, nil
}

// ChangesDiff reads one listed file's comparison for the review tab
// (`ctx.workspaceChanges.diff`). A nil diff means the Host no longer serves the
// coordinates; binary and oversized files carry that kind instead of hunks.
func (c *Client) ChangesDiff(ctx context.Context, sessionID string, seq int64, index int) (*ChangesDiff, error) {
	if sessionID == "" || seq <= 0 || index < 0 {
		return nil, &RequestError{Code: "native/bad-request", Message: "session id, event sequence and file index are required"}
	}
	raw, err := c.Call(ctx, "workspaceChanges", "diff", sessionID, seq, index)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var diff ChangesDiff
	if err := json.Unmarshal(raw, &diff); err != nil {
		return nil, fmt.Errorf("dsh: decode changes diff: %w", err)
	}
	return &diff, nil
}

// Open restores one exact session history and attaches its live stream.
func (c *Client) Open(ctx context.Context, cwd, id string) (Session, error) {
	var session Session
	err := c.call(ctx, command{Op: "open", CWD: cwd, SessionID: id}, &session)
	return session, err
}

// OpenSubagent reads a continuable child's history without activating it and
// follows it under the official direct-parent address. Subsequent sends and
// interrupts on childID use that same validated address for this client.
func (c *Client) OpenSubagent(ctx context.Context, parentID, childID, cwd string) (Session, error) {
	var session Session
	err := c.call(ctx, command{Op: "open-subagent", CWD: cwd, SessionID: childID, ParentSessionID: parentID}, &session)
	return session, err
}

// ForkSession forks sessionID at its latest completed turn and returns the new
// child Session id. A positive atSeq cuts at that exact inclusive source event
// sequence instead; the child then receives synthetic fork closers when the cut
// lands inside an open turn (packages/api/session-controller/src/index.ts:415-
// 433, src/commands.ts:230-314).
func (c *Client) ForkSession(ctx context.Context, sessionID string, atSeq ...int64) (string, error) {
	options := ForkOptions{}
	if len(atSeq) > 0 {
		if atSeq[0] <= 0 {
			return "", &RequestError{Code: "native/bad-request", Message: "atSeq must be a positive event sequence"}
		}
		options.AtSeq = atSeq[0]
	}
	result, err := c.ForkSessionWith(ctx, sessionID, options)
	return result.ChildID, err
}

// ForkSessionWith forks sessionID with an explicit cut, child-title increment,
// and migration preflight. A fork that succeeded but whose optional rename
// failed returns a RequestError whose Details carry {"childId": ...}, because
// the child exists even though the title did not commit.
func (c *Client) ForkSessionWith(ctx context.Context, sessionID string, options ForkOptions) (ForkResult, error) {
	if sessionID == "" {
		return ForkResult{}, &RequestError{Code: "native/bad-request", Message: "session id is required"}
	}
	if options.AtSeq < 0 {
		return ForkResult{}, &RequestError{Code: "native/bad-request", Message: "atSeq must be a positive event sequence"}
	}
	var result ForkResult
	request := command{
		Op: "session-fork", SessionID: sessionID, AtSeq: options.AtSeq,
		IncreaseTitle: options.IncreaseTitle, AllowMigration: options.AllowMigration,
	}
	if err := c.call(ctx, request, &result); err != nil {
		return ForkResult{}, err
	}
	if result.ChildID == "" {
		return ForkResult{}, errors.New("dsh: fork returned no child session id")
	}
	return result, nil
}

// Create creates a blank session under cwd and attaches its live stream.
func (c *Client) Create(ctx context.Context, cwd string) (Session, error) {
	return c.CreateWithPreset(ctx, cwd, "")
}

// CreateWithPreset creates a blank session under cwd with an optional Agent preset.
func (c *Client) CreateWithPreset(ctx context.Context, cwd, preset string) (Session, error) {
	return c.CreateNamedWithPreset(ctx, cwd, "", preset)
}

// CreateNamedWithPreset tries to reuse the named blank Session before creating one.
func (c *Client) CreateNamedWithPreset(ctx context.Context, cwd, sessionID, preset string) (Session, error) {
	var session Session
	err := c.call(ctx, command{Op: "create", CWD: cwd, SessionID: sessionID, AgentPreset: preset}, &session)
	return session, err
}

// Send queues a prompt to the exact session. This can start a model request;
// callers should invoke it only after the application explicitly opts in.
func (c *Client) Send(ctx context.Context, id, prompt string) error {
	return c.SendWithMode(ctx, id, prompt, "queue")
}

// SendWithMode submits a prompt using the official queue or steer delivery.
// Queue waits for the next turn when busy; steer targets the active turn.
// Both modes can start a model request and use the validated parent address
// when id belongs to a child previously opened with OpenSubagent.
func (c *Client) SendWithMode(ctx context.Context, id, prompt, mode string) error {
	return c.SendWithAttachments(ctx, id, prompt, mode, nil)
}

// SendWithAttachments submits a prompt with staged file receipts, matching the
// official Session prompt content that carries `{type:"file", receiptId}`
// parts beside the text (ui-conversation/src/client/service.ts:276-312).
func (c *Client) SendWithAttachments(ctx context.Context, id, prompt, mode string, receipts []string) error {
	if mode != "queue" && mode != "steer" {
		return &RequestError{Code: "native/bad-request", Message: fmt.Sprintf("invalid prompt mode %q; use queue or steer", mode)}
	}
	attachments := make([]AttachmentRef, 0, len(receipts))
	for _, receipt := range receipts {
		if receipt == "" {
			continue
		}
		attachments = append(attachments, AttachmentRef{Type: "file", ReceiptID: receipt})
	}
	return c.call(ctx, command{Op: "send", SessionID: id, Prompt: prompt, PromptID: randomID(), Mode: mode, Attachments: attachments}, nil)
}

// UpdateQueue mutates one pending inbox item with the official QueueAction:
// edit (text content only), remove, or steer. The Host rejects an item that is
// no longer queued with session/queue-item-not-found.
func (c *Client) UpdateQueue(ctx context.Context, sessionID, itemID string, action any) error {
	if sessionID == "" || itemID == "" {
		return &RequestError{Code: "native/bad-request", Message: "session and queue item are required"}
	}
	payload, err := json.Marshal(action)
	if err != nil || len(payload) == 0 || string(payload) == "null" {
		return &RequestError{Code: "native/bad-request", Message: "queue action is required"}
	}
	return c.call(ctx, command{Op: "queue-update", SessionID: sessionID, ItemID: itemID, Action: payload}, nil)
}

// SessionSearchHit is one Session's strongest matching message for a content
// query. `session/search` answers {items: [{sessionId, snippet}], hasMore}
// and never resumes an Agent (packages/api/session-controller/src/list.ts:168-
// 262; installed dsh-api-session-controller/lib/types/types.d.ts:174-182,
// 274-282).
type SessionSearchHit struct {
	SessionID string `json:"sessionId"`
	Snippet   string `json:"snippet"`
}

// SessionSearchResult is one bounded `session/search` page. HasMore means the
// query needs narrowing: the Host reached its fixed 20-hit bound, or the
// caller's smaller limit cut the page.
type SessionSearchResult struct {
	Items   []SessionSearchHit `json:"items"`
	HasMore bool               `json:"hasMore"`
}

// ForkOptions selects one fork cut and the post-fork naming behaviour.
type ForkOptions struct {
	// AtSeq is the exact inclusive source event sequence to cut at; zero asks
	// the Host for the latest completed-turn prefix.
	AtSeq int64
	// IncreaseTitle copies the source's durable title to the child with a
	// trailing "(n)" or "（n）" incremented, matching the official client's
	// increaseTitle (packages/api/session-controller/lib/types/client/sessions/
	// service.js:339-358, increasedForkTitle at 61-71).
	IncreaseTitle bool
	// AllowMigration false refuses to start a required source migration and
	// surfaces session/migration-required instead. Nil preserves the Host
	// default (true).
	AllowMigration *bool
}

// ForkResult identifies the forked child and, when IncreaseTitle renamed it,
// the accepted durable title.
type ForkResult struct {
	ChildID string `json:"childId"`
	Title   string `json:"title,omitempty"`
}

// HistoryPage is one backwards page of durable Session events. The events are
// the same envelopes the follow stream delivers, so a view can fold them with
// the transcript and metadata appliers.
type HistoryPage struct {
	Events  []json.RawMessage
	HasMore bool
}

// PageHistory reads one message-aligned page before beforeSeq. A zero beforeSeq
// reads the page before the loaded window's oldest record. The Host must have a
// follow cursor for the Session (open it first).
func (c *Client) PageHistory(ctx context.Context, sessionID string, beforeSeq int64, maxMessages int) (HistoryPage, error) {
	var value struct {
		Records []struct {
			Event json.RawMessage `json:"event"`
		} `json:"records"`
		HasMore bool `json:"hasMore"`
	}
	request := command{Op: "page", SessionID: sessionID, BeforeSeq: beforeSeq, MaxMessages: maxMessages}
	if err := c.call(ctx, request, &value); err != nil {
		return HistoryPage{}, err
	}
	page := HistoryPage{HasMore: value.HasMore}
	for _, record := range value.Records {
		if len(record.Event) > 0 {
			page.Events = append(page.Events, record.Event)
		}
	}
	return page, nil
}

// ToolSchema reads one registered tool's model-facing definition. It answers
// found=false when this Host scope serves no such tool; the inspector then says
// the schema is unavailable instead of inventing one.
func (c *Client) ToolSchema(ctx context.Context, sessionID, name string) (json.RawMessage, bool, error) {
	if name == "" {
		return nil, false, &RequestError{Code: "native/bad-request", Message: "tool name is required"}
	}
	var value struct {
		Found      bool            `json:"found"`
		Definition json.RawMessage `json:"definition"`
	}
	if err := c.call(ctx, command{Op: "tool-schema", SessionID: sessionID, Name: name}, &value); err != nil {
		return nil, false, err
	}
	return value.Definition, value.Found, nil
}

// ProductAnalyticsEnabled reports whether the Host currently accepts Desktop
// product events (the official product-analytics policy stream's first value).
func (c *Client) ProductAnalyticsEnabled(ctx context.Context) (bool, error) {
	var value struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.call(ctx, command{Op: "analytics-enabled"}, &value); err != nil {
		return false, err
	}
	return value.Enabled, nil
}

// TrackProductEvent submits one typed product event to the Host's analytics
// intake. Missing policy or provider makes the Host refuse it; that is not a
// UI error.
func (c *Client) TrackProductEvent(ctx context.Context, eventName string, attributes map[string]any) error {
	if eventName == "" {
		return &RequestError{Code: "native/bad-request", Message: "product event name is required"}
	}
	event := map[string]any{
		"eventName":  eventName,
		"attributes": attributes,
		"timestamp":  time.Now().UnixMilli(),
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return c.call(ctx, command{Op: "analytics-report", Action: payload}, nil)
}

// Cancel requests cancellation of the active turn for one exact session.
func (c *Client) Cancel(ctx context.Context, id string) error {
	return c.call(ctx, command{Op: "cancel", SessionID: id}, nil)
}

// QuiesceAccountTasks cancels only this runtime's currently running account
// tasks and confirms that the captured Agents reached idle. It does not remove
// credentials or stop other providers. This is a private native coordination
// operation, not an official account service method. Cancelling ctx stops waiting
// without undoing cancellation already requested in the runtime.
func (c *Client) QuiesceAccountTasks(ctx context.Context) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return c.call(ctx, command{Op: "quiesce-account-tasks"}, nil)
}

// AnswerQuestion submits a structured answer batch to a live or continued question.
func (c *Client) AnswerQuestion(ctx context.Context, sessionID, callID string, answer any) error {
	payload, err := json.Marshal(answer)
	if err != nil {
		return fmt.Errorf("dsh: encode question answer: %w", err)
	}
	return c.call(ctx, command{Op: "answer-question", SessionID: sessionID, CallID: callID, Answer: payload}, nil)
}

// TimeoutQuestion ends one timed question's foreground wait at the Client's
// countdown: the call stays answerable through the continued path.
func (c *Client) TimeoutQuestion(ctx context.Context, sessionID, callID string) error {
	return c.call(ctx, command{Op: "timeout-question", SessionID: sessionID, CallID: callID}, nil)
}

// AnswerApproval resolves an exact session's pending permission request.
func (c *Client) AnswerApproval(ctx context.Context, sessionID, callID, outcome string) error {
	if outcome != "allowed-once" && outcome != "rejected" && outcome != "cancelled" {
		return fmt.Errorf("dsh: invalid approval outcome %q", outcome)
	}
	return c.call(ctx, command{Op: "answer-approval", SessionID: sessionID, CallID: callID, Outcome: outcome}, nil)
}

// Call invokes an explicitly supported SDK management operation over the local
// bridge. Positional arguments follow the official client methods; the result
// has the service's value shape, not a transport envelope. Cancelling ctx aborts
// cancellable Host reads; it does not roll back an already committed change.
// APIOrigin is the loopback origin the runtime's HTTP transport bound, or the
// empty string when the composition mounted none.
func (c *Client) APIOrigin() string {
	c.apiOriginMu.RLock()
	defer c.apiOriginMu.RUnlock()
	return c.apiOrigin
}

func (c *Client) Call(ctx context.Context, service, method string, args ...any) (json.RawMessage, error) {
	if service == "" || method == "" {
		return nil, &RequestError{Code: "native/bad-request", Message: "service and method are required"}
	}
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var value json.RawMessage
	if err := c.call(ctx, command{Op: "call", Service: service, Method: method, Args: args}, &value); err != nil {
		return nil, err
	}
	return value, nil
}

func (c *Client) call(ctx context.Context, request command, out any) error {
	if c == nil || c.closed.Load() {
		return errors.New("dsh: client is closed")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	request.CorrelationID = fmt.Sprintf("%d", c.seq.Add(1))
	payload, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("dsh: encode request: %w", err)
	}
	reply := make(chan response, 1)
	c.pendingMu.Lock()
	c.pending[request.CorrelationID] = reply
	c.pendingMu.Unlock()
	c.writeMu.Lock()
	if c.closed.Load() {
		c.writeMu.Unlock()
		c.forget(request.CorrelationID)
		return errors.New("dsh: client is closed")
	}
	_, writeErr := c.stdin.Write(append(payload, '\n'))
	c.writeMu.Unlock()
	if writeErr != nil {
		c.forget(request.CorrelationID)
		return fmt.Errorf("dsh: write request: %w", writeErr)
	}
	select {
	case result := <-reply:
		if !result.OK {
			if result.Error == nil {
				return errors.New("dsh: runtime rejected request")
			}
			return &RequestError{
				Code:    result.Error.Code,
				Message: c.redactProxyText(result.Error.Message),
				Details: c.redactProxyJSON(result.Error.Details),
			}
		}
		if out != nil && len(result.Value) > 0 {
			if err := json.Unmarshal(result.Value, out); err != nil {
				return fmt.Errorf("dsh: decode response: %w", err)
			}
		}
		return nil
	case <-ctx.Done():
		c.forget(request.CorrelationID)
		// Terminal attachments already own an ordered detach protocol. Only
		// requests that pass a per-request signal into Host need this frame.
		switch request.Op {
		case "call", "session-search", "send", "session-call", "session-attach", "session-connect", "session-page":
			c.cancelRequest(request.CorrelationID, ctx)
		}
		return ctx.Err()
	case <-c.done:
		c.forget(request.CorrelationID)
		return c.startupFailure()
	}
}

// cancelRequest sends cancellation on the same ordered line channel. It does
// not register another waiter or merely drop the original response locally.
func (c *Client) cancelRequest(id string, ctx context.Context) {
	command := map[string]any{"op": "request-cancel", "targetRequestId": id}
	if reason, ok := requestCancelReason(ctx); ok {
		command["reason"] = reason
	}
	payload, err := json.Marshal(command)
	if err != nil {
		// Cancellation must still reach the runtime if an untrusted context cause
		// cannot be represented on the existing JSON control channel.
		payload, _ = json.Marshal(map[string]string{"op": "request-cancel", "targetRequestId": id})
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if !c.closed.Load() {
		_, _ = c.stdin.Write(append(payload, '\n'))
	}
}

func requestCancelReason(ctx context.Context) (any, bool) {
	if ctx == nil {
		return nil, false
	}
	cause := context.Cause(ctx)
	if cause == nil {
		return nil, false
	}
	reason, ok := cause.(interface{ RemoteCancelReason() (any, bool) })
	if !ok {
		return nil, false
	}
	return reason.RemoteCancelReason()
}

func (c *Client) forget(id string) {
	c.pendingMu.Lock()
	delete(c.pending, id)
	c.pendingMu.Unlock()
}

func (c *Client) readStdout(ready chan<- error) {
	reader := bufio.NewReaderSize(c.stdout, 64<<10)
	announced := false
	for {
		line, err := readLineBounded(reader, c.maxLine)
		if len(line) > 0 {
			var message response
			if decodeErr := json.Unmarshal(bytes.TrimSpace(line), &message); decodeErr != nil {
				if !announced {
					announced = true
					ready <- fmt.Errorf("dsh: invalid bridge output: %w", decodeErr)
				}
				return
			}
			switch message.Kind {
			case "ready":
				if !announced {
					c.moduleRelease = message.ModuleRelease
					c.apiOriginMu.Lock()
					c.apiOrigin = message.APIOrigin
					c.apiOriginMu.Unlock()
					announced = true
					ready <- nil
				}
			case "event":
				var event Event
				if len(message.Event) == 0 {
					continue
				}
				if decodeErr := json.Unmarshal(message.Event, &event); decodeErr != nil {
					c.publish(Event{Type: "error", Status: "error", Error: &RuntimeError{Code: "bridge/protocol", Message: decodeErr.Error()}})
					continue
				}
				c.publish(c.redactEventDiagnostics(event))
			case "session-event":
				c.routeSessionEvent(message)
			case "stream":
				c.streamsMu.Lock()
				stream := c.streams[message.ID]
				c.streamsMu.Unlock()
				if stream == nil {
					continue
				}
				if message.Done {
					if message.Error != nil {
						stream.finish(c.redactProxyText(message.Error.Message))
					} else {
						stream.finish("")
					}
					continue
				}
				var frame TerminalFrame
				if decodeErr := json.Unmarshal(message.Frame, &frame); decodeErr != nil {
					stream.finish("终端数据格式错误")
					continue
				}
				stream.push(frame)
			case "response":
				c.pendingMu.Lock()
				reply := c.pending[message.ID]
				delete(c.pending, message.ID)
				c.pendingMu.Unlock()
				if reply != nil {
					reply <- message
				}
			}
		}
		if err != nil {
			if !announced {
				announced = true
				failure := fmt.Errorf("dsh: runtime exited before ready: %w", err)
				if tail := c.stderrSummary(); tail != "" {
					failure = fmt.Errorf("%w (bridge: %s)", failure, tail)
				}
				ready <- failure
			}
			return
		}
	}
}

func readLineBounded(reader *bufio.Reader, limit int) ([]byte, error) {
	var line []byte
	for {
		part, prefix, err := reader.ReadLine()
		if len(line)+len(part) > limit {
			return nil, fmt.Errorf("dsh: bridge line exceeds %d bytes", limit)
		}
		line = append(line, part...)
		if err != nil {
			if errors.Is(err, io.EOF) && len(line) > 0 {
				return line, nil
			}
			return line, err
		}
		if !prefix {
			return line, nil
		}
	}
}

func (c *Client) readStderr() {
	reader := bufio.NewReaderSize(c.stderr, 16<<10)
	for {
		line, err := readLineBounded(reader, 64<<10)
		if len(line) > 0 {
			message := c.redactProxyText(strings.TrimSpace(string(line)))
			if message != "" {
				c.recordStderr(message)
				c.publish(Event{Type: "runtime-log", Status: "warning", Text: message})
			}
		}
		if err != nil {
			return
		}
	}
}

// recordStderr keeps a bounded tail of the bridge's own diagnostics.
func (c *Client) recordStderr(message string) {
	c.stderrMu.Lock()
	defer c.stderrMu.Unlock()
	c.stderrTail = append(c.stderrTail, message)
	if len(c.stderrTail) > 8 {
		c.stderrTail = c.stderrTail[len(c.stderrTail)-8:]
	}
}

// stderrSummary joins the retained diagnostics for a handshake failure.
func (c *Client) stderrSummary() string {
	c.stderrMu.Lock()
	defer c.stderrMu.Unlock()
	return strings.Join(c.stderrTail, " | ")
}

func (c *Client) publish(event Event) {
	c.eventMu.Lock()
	c.eventQ = append(c.eventQ, event)
	c.eventMu.Unlock()
	select {
	case c.eventWake <- struct{}{}:
	default:
	}
}

func (c *Client) dispatchEvents() {
	defer close(c.events)
	for {
		c.eventMu.Lock()
		if len(c.eventQ) > 0 {
			event := c.eventQ[0]
			c.eventQ[0] = Event{}
			c.eventQ = c.eventQ[1:]
			c.eventMu.Unlock()
			select {
			case c.events <- event:
			case <-c.done:
				return
			}
			continue
		}
		c.eventMu.Unlock()
		select {
		case <-c.eventWake:
		case <-c.done:
			return
		}
	}
}

func (c *Client) waitProcess() {
	_ = c.cmd.Wait()
	c.closed.Store(true)
	close(c.done)
	c.failStreams("终端连接已结束")
	c.pendingMu.Lock()
	for id, reply := range c.pending {
		delete(c.pending, id)
		close(reply)
	}
	c.pendingMu.Unlock()
}

// errRuntimeExited is returned when the runtime process is gone; Close treats
// it as a completed shutdown, not a failure.
var errRuntimeExited = errors.New("dsh: runtime process exited")

func (c *Client) startupFailure() error {
	if c.cmd == nil || c.cmd.ProcessState == nil {
		return errRuntimeExited
	}
	return fmt.Errorf("%w: %s", errRuntimeExited, c.cmd.ProcessState.String())
}

func (c *Client) terminate() error {
	if c.cmd == nil || c.cmd.Process == nil || c.closed.Load() {
		return nil
	}
	return c.cmd.Process.Kill()
}

// Close shuts down the Cordis tree and its live session followers. It is safe
// to call repeatedly. The reply budget stays under the installed SDK's own 5s
// process-shutdown grace (profile-boot PROCESS_SHUTDOWN_TIMEOUT_MS), so an SDK
// that uses that whole grace and exits is not reported as a failure.
const (
	closeReplyBudget = 4 * time.Second
	closeExitBudget  = 15 * time.Second
)

func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	c.closeOnce.Do(func() {
		if c.closed.Load() {
			return
		}
		replyCtx, cancelReply := context.WithTimeout(context.Background(), closeReplyBudget)
		c.closeErr = c.call(replyCtx, command{Op: "close"}, nil)
		cancelReply()
		_ = c.stdin.Close()
		exitCtx, cancelExit := context.WithTimeout(context.Background(), closeExitBudget)
		defer cancelExit()
		select {
		case <-c.done:
			// The SDK bounds its own teardown and exits when the grace runs out,
			// which can drop the close reply. The runtime being gone is the
			// outcome Close waits for, so a lost reply is not an error.
			if errors.Is(c.closeErr, context.DeadlineExceeded) || errors.Is(c.closeErr, errRuntimeExited) {
				c.closeErr = nil
			}
		case <-exitCtx.Done():
			c.closeErr = errors.Join(c.closeErr, exitCtx.Err(), c.terminate())
		}
	})
	return c.closeErr
}

func randomID() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return fmt.Sprintf("dsh-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(raw[:])
}
