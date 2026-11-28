package hostbridge

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// DefaultLaunchArgs is how an official profile host is started by the shells
// observed on this machine: a profile, an OS-assigned port, and no browser
// handoff. The desktop launcher uses --profile desktop instead; both print the
// same "dsh web: <url>?token=..." line, so either profile works here.
var DefaultLaunchArgs = []string{"--profile", "web", "--port", "0", "--no-open"}

// DefaultLaunchTimeout bounds a launch from spawn to the printed launch URL.
// A cold profile boot on this machine took 20-30 seconds, so the deadline leaves
// room for plugin installation without waiting forever.
const DefaultLaunchTimeout = 120 * time.Second

// LaunchConfig describes one Host launch.
type LaunchConfig struct {
	// Command is the executable to start: the dsh launcher, or a Node/Electron
	// binary running the installed core's lib/bin.js. It is required.
	Command string
	// Args are the Host arguments. Nil uses DefaultLaunchArgs.
	Args []string
	// Dir is the child's working directory; the Host resolves relative profile
	// paths against it. Empty inherits the caller's directory.
	Dir string
	// Env lists extra KEY=VALUE entries appended to the inherited environment.
	Env []string
	// Timeout bounds readiness: from spawn to the printed launch URL. Zero uses
	// DefaultLaunchTimeout.
	Timeout time.Duration
	// LookupEnv reads the DSH_MYGO_HOST_* overrides. Nil uses os.LookupEnv.
	LookupEnv func(string) (string, bool)
	// Client performs the launch-token exchange. Nil uses the package default.
	Client *http.Client
	// ExchangeTimeout bounds that exchange. Zero uses DefaultExchangeTimeout.
	ExchangeTimeout time.Duration
}

// Launch starts a Host, waits for it to announce its launch URL, exchanges that
// URL for the admitted Cookie, and returns the Endpoint.
//
// The environment overrides win over spawning: when DSH_MYGO_HOST_URL is set,
// Launch returns that Endpoint and starts nothing.
//
// The context owns the started Host: the process keeps running after Launch
// returns, and cancelling ctx terminates it. Launch keeps draining the Host's
// output for as long as it runs, so a chatty Host never blocks on a full pipe.
//
// Failures are sentinels: ErrLaunch when the command cannot start, exits before
// announcing a URL, or announces one that cannot be exchanged; ErrLaunchTimeout
// when the deadline passes, which also wraps context.DeadlineExceeded. A Host is
// terminated before any failure is returned.
func Launch(ctx context.Context, cfg LaunchConfig) (Endpoint, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return Endpoint{}, err
	}
	lookup := cfg.LookupEnv
	if lookup == nil {
		lookup = os.LookupEnv
	}
	if endpoint, found, err := endpointFromEnv(lookup, false); err != nil {
		return Endpoint{}, err
	} else if found {
		return endpoint, nil
	}
	command := strings.TrimSpace(cfg.Command)
	if command == "" {
		return Endpoint{}, fmt.Errorf("%w: no command to start", ErrLaunch)
	}
	args := cfg.Args
	if args == nil {
		args = DefaultLaunchArgs
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultLaunchTimeout
	}

	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Dir = cfg.Dir
	cmd.Env = append(os.Environ(), cfg.Env...)
	cmd.SysProcAttr = hiddenProcAttr()
	stdout, stdoutWriter, err := os.Pipe()
	if err != nil {
		return Endpoint{}, fmt.Errorf("%w: %w", ErrLaunch, err)
	}
	stderr, stderrWriter, err := os.Pipe()
	if err != nil {
		stdout.Close()
		stdoutWriter.Close()
		return Endpoint{}, fmt.Errorf("%w: %w", ErrLaunch, err)
	}
	cmd.Stdout = stdoutWriter
	cmd.Stderr = stderrWriter
	if err := cmd.Start(); err != nil {
		stdout.Close()
		stdoutWriter.Close()
		stderr.Close()
		stderrWriter.Close()
		return Endpoint{}, fmt.Errorf("%w: %w", ErrLaunch, err)
	}
	// The child holds its own handles; the parent's write ends must close or the
	// readers never see EOF.
	stdoutWriter.Close()
	stderrWriter.Close()

	lines := make(chan string, 64)
	stop := make(chan struct{})
	defer close(stop)
	// The readers own the parent's read ends and close them at EOF, so a Host
	// that outlives Launch keeps being drained instead of blocking on a full
	// pipe.
	go forwardLines(stdout, lines, stop)
	go forwardLines(stderr, lines, stop)
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()

	var tail launchTail
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	var exchangeErr error
	for {
		select {
		case line := <-lines:
			tail.add(line)
			launchURL, ok := launchURLInLine(line)
			if !ok {
				continue
			}
			endpoint, err := admit(ctx, launchURL, cfg.Client, cfg.ExchangeTimeout)
			if err != nil {
				// The Host announced a URL that did not mint a Cookie; keep
				// reading until the deadline so a transient refusal can pass.
				exchangeErr = err
				continue
			}
			return endpoint, nil
		case err := <-exited:
			kill(cmd)
			return Endpoint{}, fmt.Errorf("%w: Host exited before it announced a launch URL (%v)%s", ErrLaunch, err, tail.suffix())
		case <-deadline.C:
			kill(cmd)
			if exchangeErr != nil {
				return Endpoint{}, fmt.Errorf("%w: %w: launch URL exchange failed: %w%s",
					ErrLaunchTimeout, context.DeadlineExceeded, exchangeErr, tail.suffix())
			}
			return Endpoint{}, fmt.Errorf("%w: %w: no launch URL within %s%s",
				ErrLaunchTimeout, context.DeadlineExceeded, timeout, tail.suffix())
		case <-ctx.Done():
			kill(cmd)
			return Endpoint{}, fmt.Errorf("%w: %w%s", ErrLaunch, ctx.Err(), tail.suffix())
		}
	}
}

// forwardLines reads one child pipe line by line and hands each line to lines.
// After stop closes it keeps reading and drops the output, because a Host that
// outlives Launch must never block writing to a pipe nobody drains.
func forwardLines(pipe *os.File, lines chan<- string, stop <-chan struct{}) {
	defer pipe.Close()
	reader := bufio.NewReaderSize(pipe, 64<<10)
	for {
		line, err := reader.ReadString('\n')
		if line != "" {
			select {
			case lines <- strings.TrimRight(line, "\r\n"):
			case <-stop:
			}
		}
		if err != nil {
			return
		}
	}
}

// kill terminates a launched Host, tolerating an already-exited process.
func kill(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = cmd.Process.Kill()
}

// launchTail keeps the last few output lines for a failure report. It is written
// only by the launch loop, so it needs no lock.
type launchTail struct {
	lines []string
}

// launchTailLines bounds the retained diagnostic lines.
const launchTailLines = 20

// launchTailLineBytes bounds one retained line; captured Host output can carry
// arbitrary plugin text.
const launchTailLineBytes = 400

// add appends one output line, keeping the most recent launchTailLines.
func (t *launchTail) add(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	if len(line) > launchTailLineBytes {
		line = line[:launchTailLineBytes] + "..."
	}
	t.lines = append(t.lines, line)
	if over := len(t.lines) - launchTailLines; over > 0 {
		t.lines = append(t.lines[:0], t.lines[over:]...)
	}
}

// suffix renders the retained output for an error message.
func (t *launchTail) suffix() string {
	if len(t.lines) == 0 {
		return ""
	}
	return ": " + strings.Join(t.lines, " | ")
}
