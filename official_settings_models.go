package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

type modelDraftRow struct {
	ID, Name, ContextWindow, MaxTokens string
	// Keep adapter capabilities and compatibility options the compact form does
	// not edit, including while an existing model's ID is renamed.
	Metadata map[string]any
}

// settingsModelsLocale is the official package that owns the Models page copy:
// its dictionary resolves 保存 to Apply, unlike the forms' Save
// (ui-settings-models/locales.ts:209 apply, :208 cancel).
const settingsModelsLocale = "dsh-client-ui-settings-models"

// modelsText localizes Models page copy through its owning package.
func modelsText(c *ui.Context, zh string) string {
	return officialTextFrom(c, settingsModelsLocale, zh)
}

type nativeModelProvider struct {
	Provider       string          `json:"provider"`
	DisplayName    string          `json:"displayName"`
	SettingsNS     string          `json:"settingsNs"`
	Path           []string        `json:"settingsPath"`
	DefaultBaseURL string          `json:"defaultBaseURL"`
	Declared       bool            `json:"declared"`
	NativeAuth     json.RawMessage `json:"nativeAuth"`
	Error          json.RawMessage `json:"error"`
	Active         bool            `json:"-"`
}
type nativeModelCredential struct {
	Configured bool   `json:"configured"`
	Writable   bool   `json:"writable"`
	Source     string `json:"source"`
}
type modelEditorState struct {
	providers                                     []nativeModelProvider
	loaded, loading                               bool
	err                                           string
	selectedProvider                              string
	editorOpen, addOpen                           bool
	deleteProvider                                string
	route, displayName, baseURL, protocol, apiKey string
	modelRows                                     []modelDraftRow
	busy                                          bool
	discovery                                     []nativeDiscoveredModel
	notice                                        string
	editing                                       nativeModelProvider
	opened                                        settingsNamespaceView
	original                                      map[string]any
	keyRef                                        string
	keyKnown                                      bool
	credential                                    nativeModelCredential
	keyError                                      string
	// credentials holds every displayed provider's credential state keyed by
	// route id, described in one page-wide call: the status dots and the
	// first-run posture read it (ModelsSection.tsx:365-368,485-503;
	// store.ts:341-347 providerUsable).
	credentials        map[string]nativeModelCredential
	credentialsLoading bool
	credentialsLoaded  bool
	// setupProvider is the route whose first-run setup card currently owns the
	// editor state (ModelsSection.tsx:436-457).
	setupProvider                                string
	removeKey                                    bool
	customOpen                                   bool
	generation                                   uint64
	defaultsLoaded                               bool
	defaultProvider, defaultModel, defaultEffort string
	defaultRevision                              int64
	defaultNotice                                string
	defaultBusy                                  bool
	// The same official call contract can be connected to a real SDK client by
	// native UI integration tests without starting a second administration host.
	call func(string, string, []any, func(json.RawMessage, error))
}
type nativeDiscoveredModel struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	ContextWindow   int      `json:"contextWindow"`
	MaxTokens       int      `json:"maxTokens"`
	InputModalities []string `json:"inputModalities"`
	Selected        bool     `json:"-"`
}

func (a *desktop) modelCall(service, method string, args []any, done func(json.RawMessage, error)) {
	if a.modelEditor.call != nil {
		a.modelEditor.call(service, method, args, done)
		return
	}
	a.adminCall(service, method, args, done)
}
func (a *desktop) loadNativeModelProviders() {
	s := &a.modelEditor
	if s.loaded || s.loading {
		return
	}
	s.loading, s.err = true, ""
	fail := func(err error) { s.loading, s.loaded, s.err = false, true, err.Error() }
	a.modelCall("llm", "listConfigurableProviders", nil, func(raw json.RawMessage, err error) {
		if err != nil {
			fail(err)
			return
		}
		var directory []nativeModelProvider
		if err = json.Unmarshal(raw, &directory); err != nil {
			fail(err)
			return
		}
		a.modelCall("llm", "listProviders", nil, func(raw json.RawMessage, err error) {
			if err != nil {
				fail(err)
				return
			}
			var active []struct{ ID, Name string }
			if err = json.Unmarshal(raw, &active); err != nil {
				fail(err)
				return
			}
			byID := map[string]int{}
			for i, p := range directory {
				byID[p.Provider] = i
			}
			for _, p := range active {
				if i, ok := byID[p.ID]; ok {
					directory[i].Active = true
				} else {
					directory = append(directory, nativeModelProvider{Provider: p.ID, DisplayName: p.Name, Active: true})
				}
			}
			rank := func(id string) int {
				if id == "deepseek-account" {
					return 0
				}
				if id == "deepseek-official" {
					return 1
				}
				return 2
			}
			sort.SliceStable(directory, func(i, j int) bool { return rank(directory[i].Provider) < rank(directory[j].Provider) })
			s.providers, s.loading, s.loaded = directory, false, true
		})
	})
}
func nativeModelPath(value json.RawMessage, path []string) map[string]any {
	var root map[string]any
	if json.Unmarshal(value, &root) != nil {
		return nil
	}
	result, _ := settingsValueAt(root, path).(map[string]any)
	return result
}
func (a *desktop) nativeModelNamespace(ns string) *settingsNamespaceView {
	for i := range a.settings.namespaces {
		if a.settings.namespaces[i].NS == ns {
			return &a.settings.namespaces[i]
		}
	}
	return nil
}
func (p nativeModelProvider) title() string {
	// Official provider titles: DeepSeek 账号 / DeepSeek API (ui-settings-models).
	switch p.Provider {
	case "deepseek-account":
		return "DeepSeek 账号"
	case "deepseek", "deepseek-official":
		return "DeepSeek API"
	}
	if p.DisplayName != "" {
		return p.DisplayName
	}
	return p.Provider
}

// modelProviderTitle localizes the account row's name, the one provider title the
// page owns rather than the directory (ui-settings-models locales.ts
// deepSeekAccount: DeepSeek 账号 / DeepSeek Account).
func modelProviderTitle(c *ui.Context, p nativeModelProvider) string {
	if p.Provider == "deepseek-account" {
		return officialText(c, "DeepSeek 账号")
	}
	return p.title()
}

var modelKeyCharacters = regexp.MustCompile(`[^A-Z0-9]+`)
var modelRouteCharacters = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func modelCredentialRef(id string) string {
	return modelKeyCharacters.ReplaceAllString(strings.ToUpper(id), "_") + "_API_KEY"
}
func modelProfileCredentialRef(id string, profile map[string]any) string {
	if named, ok := profile["apiKeyEnv"].(string); ok && named != "" {
		return named
	}
	return modelCredentialRef(id)
}
func modelProviderProfile(entry nativeModelProvider, ns settingsNamespaceView) map[string]any {
	profile := nativeModelPath(ns.Value, entry.Path)
	if profile == nil {
		return map[string]any{}
	}
	return profile
}
func modelCloneObject(value map[string]any) map[string]any {
	result := make(map[string]any, len(value))
	for key, item := range value {
		result[key] = item
	}
	return result
}
func (a *desktop) modelProviderEntry(id string) (nativeModelProvider, *settingsNamespaceView) {
	for _, p := range a.modelEditor.providers {
		if p.Provider == id {
			return p, a.nativeModelNamespace(p.SettingsNS)
		}
	}
	return nativeModelProvider{}, nil
}

// modelProviderNamedCredential is the credential reference the provider's own
// profile names, and empty when it names none: the account row never names one,
// and a route relying on native authentication has no API key at all
// (store.ts:341-347 providerUsable).
func (a *desktop) modelProviderNamedCredential(p nativeModelProvider) string {
	if p.Provider == "deepseek-account" {
		return ""
	}
	ns := a.nativeModelNamespace(p.SettingsNS)
	if ns == nil {
		return ""
	}
	named, _ := modelProviderProfile(p, *ns)["apiKeyEnv"].(string)
	return named
}

// modelProviderUsable reports whether a provider can already serve requests:
// the account row when the catalog lists one of its models, a named reference
// only once the credentials domain confirms it, and a route naming no reference
// as soon as the adapter serves it.
// 官方：store.ts:341-347 providerUsable —— the page's one usability fact.
func (a *desktop) modelProviderUsable(p nativeModelProvider) bool {
	if !p.Active {
		return false
	}
	if p.Provider == "deepseek-account" {
		for _, group := range a.settings.models.Groups {
			if group.ID == "deepseek-account" && len(group.Models) > 0 {
				return true
			}
		}
		return false
	}
	if a.modelProviderNamedCredential(p) == "" {
		return true
	}
	credential, known := a.modelEditor.credentials[p.Provider]
	return known && credential.Configured
}

// modelProviderNeedsSetup is the page's first-run posture: a whole-section
// provider whose named reference is not configured opens its setup card in place
// of the row, but only while no provider on the page can serve requests yet.
// 官方：ModelsSection.tsx:172-185 needsSetup —— anyUsable, whole-section only,
// never the account route.
func (a *desktop) modelProviderNeedsSetup(p nativeModelProvider) bool {
	if p.Provider == "deepseek-account" || len(p.Path) > 0 {
		return false
	}
	if a.modelProviderNamedCredential(p) == "" {
		return false
	}
	credential, known := a.modelEditor.credentials[p.Provider]
	return !known || !credential.Configured
}

// loadModelProviderCredentials describes every displayed provider's named
// reference in one credentials call, the page-wide join the status dots and the
// first-run posture read.
// 官方：ModelsSection.tsx:365-368（anyUsable 来源）; store.ts load/joinRows ——
// 每行的 credential 由一次 credentials.describe 联合得出。
func (a *desktop) loadModelProviderCredentials() {
	s := &a.modelEditor
	if s.credentialsLoaded || s.credentialsLoading || !s.loaded || !a.settings.loaded {
		return
	}
	var providers []string
	var refs []string
	for _, p := range s.providers {
		ref := a.modelProviderNamedCredential(p)
		if ref == "" {
			continue
		}
		providers = append(providers, p.Provider)
		refs = append(refs, ref)
	}
	if len(refs) == 0 {
		s.credentialsLoaded = true
		return
	}
	s.credentialsLoading = true
	a.modelCall("credentials", "describe", []any{refs}, func(raw json.RawMessage, err error) {
		s.credentialsLoading = false
		s.credentialsLoaded = true
		if err != nil {
			// A failed read leaves the credential unknown, as the official join
			// does: the row then carries no dot instead of a guessed state.
			return
		}
		var result map[string]nativeModelCredential
		if json.Unmarshal(raw, &result) != nil {
			return
		}
		if s.credentials == nil {
			s.credentials = map[string]nativeModelCredential{}
		}
		for i, ref := range refs {
			s.credentials[providers[i]] = result[ref]
		}
	})
}

// dismissModelSetup closes a first-run setup card: the provider keeps its place
// as an ordinary row and reopens through 编辑.
// 官方：ModelsSection.tsx:298-308 closeSetup —— 关闭即记入 dismissedSetup。
func (a *desktop) dismissModelSetup(provider string) {
	if a.settings.modelSetupDismissed == nil {
		a.settings.modelSetupDismissed = map[string]bool{}
	}
	a.settings.modelSetupDismissed[provider] = true
	if a.modelEditor.setupProvider == provider {
		a.modelEditor.setupProvider = ""
	}
}

// Follow the schema references, rather than baking protocol choices into the UI.
func nativeModelSchemaAt(ns settingsNamespaceView, path []string) map[string]any {
	var schema map[string]any
	if json.Unmarshal(ns.Schema, &schema) != nil {
		return nil
	}
	refs := settingsSchemaRefs(schema)
	var walk func(map[string]any, []string, int) map[string]any
	walk = func(node map[string]any, rest []string, depth int) map[string]any {
		if node == nil || depth > 32 {
			return nil
		}
		if len(rest) == 0 {
			return node
		}
		switch node["type"] {
		case "object":
			return walk(settingsSchemaNode(refs, settingsMap(node["dict"])[rest[0]]), rest[1:], depth+1)
		case "array", "dict":
			return walk(settingsSchemaNode(refs, node["inner"]), rest[1:], depth+1)
		case "union", "intersect":
			list, _ := node["list"].([]any)
			for _, ref := range list {
				if match := walk(settingsSchemaNode(refs, ref), rest, depth+1); match != nil {
					return match
				}
			}
		}
		return nil
	}
	return walk(settingsSchemaRoot(schema), path, 0)
}
func modelProtocolChoices(ns settingsNamespaceView, path []string) []string {
	node := nativeModelSchemaAt(ns, append(append([]string{}, path...), "api"))
	if node == nil {
		return nil
	}
	var schema map[string]any
	_ = json.Unmarshal(ns.Schema, &schema)
	return settingsUnionOptions(settingsSchemaRefs(schema), node)
}
func modelHasField(ns settingsNamespaceView, p nativeModelProvider, key string) bool {
	return nativeModelSchemaAt(ns, append(append([]string{}, p.Path...), key)) != nil
}
func decodeModelRows(text string) []modelDraftRow {
	var entries []map[string]any
	if json.Unmarshal([]byte(text), &entries) != nil {
		return nil
	}
	result := make([]modelDraftRow, 0, len(entries))
	for _, entry := range entries {
		row := modelDraftRow{Metadata: modelCloneObject(entry)}
		row.ID, _ = entry["id"].(string)
		row.Name, _ = entry["name"].(string)
		if value, ok := entry["contextWindow"].(float64); ok && value > 0 {
			row.ContextWindow = strconv.FormatFloat(value, 'f', -1, 64)
		}
		if value, ok := entry["maxTokens"].(float64); ok && value > 0 {
			row.MaxTokens = strconv.FormatFloat(value, 'f', -1, 64)
		}
		result = append(result, row)
	}
	return result
}
func modelRowsPayload(rows []modelDraftRow) ([]map[string]any, error) {
	result := make([]map[string]any, 0, len(rows))
	seen := map[string]bool{}
	for i, row := range rows {
		id := strings.TrimSpace(row.ID)
		if id == "" {
			if strings.TrimSpace(row.Name+row.ContextWindow+row.MaxTokens) == "" && len(row.Metadata) == 0 {
				continue
			}
			return nil, fmt.Errorf("模型 %d 缺少 ID", i+1)
		}
		if seen[id] {
			return nil, fmt.Errorf("模型 ID 重复：%s", id)
		}
		seen[id] = true
		item := modelCloneObject(row.Metadata)
		item["id"] = id
		if name := strings.TrimSpace(row.Name); name != "" {
			item["name"] = name
		} else {
			delete(item, "name")
		}
		for key, text := range map[string]string{"contextWindow": row.ContextWindow, "maxTokens": row.MaxTokens} {
			if strings.TrimSpace(text) == "" {
				delete(item, key)
				continue
			}
			value, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
			if err != nil || value <= 0 || value > 9007199254740991 {
				return nil, fmt.Errorf("模型 %d 的 %s 必须是正整数", i+1, key)
			}
			item[key] = value
		}
		result = append(result, item)
	}
	return result, nil
}
func modelProviderRemovable(p nativeModelProvider, ns settingsNamespaceView) bool {
	return len(p.Path) > 0 && nativeModelPath(ns.User, p.Path) != nil
}
func modelManagedCredential(p nativeModelProvider, profile map[string]any, info nativeModelCredential) string {
	ref, _ := profile["apiKeyEnv"].(string)
	if ref == modelCredentialRef(p.Provider) && info.Configured && info.Writable {
		return ref
	}
	return ""
}
func modelProviderPatch(p nativeModelProvider, before, after map[string]any) []settingsPathOp {
	ops := []settingsPathOp{}
	for _, key := range []string{"displayName", "baseURL", "api", "models", "apiKeyEnv"} {
		previous, had := before[key]
		value, has := after[key]
		// JSON comparison treats parsed float64 and validated integer values equally.
		oldRaw, _ := json.Marshal(previous)
		newRaw, _ := json.Marshal(value)
		if had == has && string(oldRaw) == string(newRaw) {
			continue
		}
		path := append(append([]string{}, p.Path...), key)
		if has {
			ops = append(ops, settingsPathOp{Op: "set", Path: path, Value: value})
		} else if had {
			ops = append(ops, settingsPathOp{Op: "unset", Path: path})
		}
	}
	return ops
}
func (a *desktop) openModelProvider(id string) {
	s := &a.modelEditor
	if s.busy {
		return
	}
	p, ns := a.modelProviderEntry(id)
	if ns == nil {
		s.notice = "该提供商没有可编辑的设置。"
		return
	}
	s.generation++
	s.editing, s.opened = p, *ns
	s.setupProvider = ""
	s.original = modelProviderProfile(p, *ns)
	s.selectedProvider, s.editorOpen, s.addOpen = id, true, false
	s.route, s.displayName, s.baseURL, s.protocol, s.apiKey = p.Provider, "", "", "", ""
	s.displayName, _ = s.original["displayName"].(string)
	s.baseURL, _ = s.original["baseURL"].(string)
	s.protocol, _ = s.original["api"].(string)
	raw, _ := json.Marshal(s.original["models"])
	s.modelRows = decodeModelRows(string(raw))
	s.discovery = nil
	s.notice = ""
	s.removeKey = false
	s.customOpen = false
	s.keyRef = modelProfileCredentialRef(id, s.original)
	s.keyKnown = false
	s.credential = nativeModelCredential{}
	s.keyError = ""
	a.loadModelCredential()
}
func (a *desktop) loadModelCredential() {
	s := &a.modelEditor
	generation, ref := s.generation, s.keyRef
	a.modelCall("credentials", "describe", []any{[]string{ref}}, func(raw json.RawMessage, err error) {
		if generation != s.generation {
			return
		}
		if err != nil {
			s.keyError = err.Error()
			return
		}
		var result map[string]nativeModelCredential
		if err = json.Unmarshal(raw, &result); err != nil {
			s.keyError = err.Error()
			return
		}
		s.credential, s.keyKnown = result[ref], true
	})
}
func (a *desktop) openNewModelProvider() {
	s := &a.modelEditor
	if s.busy {
		return
	}
	ns := a.nativeModelNamespace("llm-pi-ai")
	if ns == nil {
		s.notice = "当前部署不支持自定义提供商。"
		return
	}
	s.generation++
	s.addOpen, s.editorOpen, s.selectedProvider = true, false, ""
	s.opened = *ns
	s.original = map[string]any{}
	s.editing = nativeModelProvider{SettingsNS: "llm-pi-ai", Path: []string{"providers", "new-route"}, Declared: true}
	s.route, s.displayName, s.baseURL, s.protocol, s.apiKey, s.notice = "", "", "", "", "", ""
	if choices := modelProtocolChoices(*ns, s.editing.Path); len(choices) > 0 {
		s.protocol = choices[0]
	}
	s.modelRows = []modelDraftRow{{}}
	s.discovery = nil
	s.keyRef = ""
	s.keyKnown = false
	s.keyError = ""
	s.credential = nativeModelCredential{}
	s.removeKey = false
	s.customOpen = false
}
func (a *desktop) modelProviderDraft(adding bool) (nativeModelProvider, map[string]any, error) {
	s := &a.modelEditor
	p := s.editing
	route := strings.TrimSpace(s.route)
	if adding {
		if !modelRouteCharacters.MatchString(route) {
			return p, nil, fmt.Errorf("Provider ID 需以小写字母开头，只能包含小写字母、数字和短横线。")
		}
		for _, entry := range s.providers {
			if entry.Provider == route {
				return p, nil, fmt.Errorf("Provider ID 已存在：%s", route)
			}
		}
		p.Provider, p.Path = route, []string{"providers", route}
		if nativeModelPath(s.opened.Value, p.Path) != nil {
			return p, nil, fmt.Errorf("Provider ID 已存在：%s", route)
		}
	}
	draft := modelCloneObject(s.original)
	for key, value := range map[string]string{"displayName": s.displayName, "baseURL": s.baseURL, "api": s.protocol} {
		if !adding && !modelHasField(s.opened, p, key) {
			continue
		}
		value = strings.TrimSpace(value)
		if value != "" {
			draft[key] = value
		} else {
			delete(draft, key)
		}
	}
	if endpoint, _ := draft["baseURL"].(string); endpoint != "" {
		parsed, err := url.Parse(endpoint)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
			return p, nil, fmt.Errorf("API 地址必须是有效的 HTTP(S) 地址，且不能包含凭据、查询参数或片段。")
		}
	} else if adding {
		return p, nil, fmt.Errorf("请输入 API 地址。")
	}
	if adding && strings.TrimSpace(s.protocol) == "" {
		return p, nil, fmt.Errorf("请选择 API 协议。")
	}
	if choices := modelProtocolChoices(s.opened, p.Path); len(choices) > 0 && s.protocol != "" {
		allowed := false
		for _, choice := range choices {
			if choice == s.protocol {
				allowed = true
				break
			}
		}
		if !allowed {
			return p, nil, fmt.Errorf("API 协议不在该提供商支持的列表中。")
		}
	}
	if adding || modelHasField(s.opened, p, "models") || s.original["models"] != nil {
		models, err := modelRowsPayload(s.modelRows)
		if err != nil {
			return p, nil, err
		}
		if adding && len(models) == 0 {
			return p, nil, fmt.Errorf("请至少添加一个模型。")
		}
		if len(models) > 0 || s.original["models"] != nil || adding {
			draft["models"] = models
		}
	}
	if strings.TrimSpace(s.apiKey) != "" {
		draft["apiKeyEnv"] = modelProfileCredentialRef(p.Provider, s.original)
	}
	return p, draft, nil
}
func (a *desktop) acceptModelNamespace(raw json.RawMessage) {
	var updated settingsNamespaceView
	if json.Unmarshal(raw, &updated) != nil || updated.NS == "" {
		return
	}
	for i := range a.settings.namespaces {
		if a.settings.namespaces[i].NS == updated.NS {
			a.settings.namespaces[i] = updated
			break
		}
	}
	s := &a.modelEditor
	if s.opened.NS == updated.NS {
		s.opened = updated
		s.original = modelProviderProfile(s.editing, updated)
	}
}
func (a *desktop) refreshModelSettings() {
	a.modelEditor.loaded = false
	a.modelEditor.credentialsLoaded, a.modelEditor.credentialsLoading = false, false
	a.modelEditor.credentials, a.modelEditor.setupProvider = nil, ""
	// Use the same SDK seam for native integration tests and production refreshes.
	a.modelCall("settings", "describe", nil, func(raw json.RawMessage, err error) {
		if err != nil {
			a.modelEditor.notice = "刷新模型设置失败：" + err.Error()
			return
		}
		var result settingsDescribeView
		if json.Unmarshal(raw, &result) != nil {
			return
		}
		a.settings.namespaces, a.settings.writable, a.settings.hasDocument, a.settings.loaded = result.Namespaces, result.Writable, result.HasDocument, true
	})
	a.loadNativeModelProviders()
	a.settings.modelsLoaded = false
}
func (a *desktop) saveModelProvider(adding bool) {
	s := &a.modelEditor
	if s.busy {
		return
	}
	if !a.settings.writable {
		s.notice = "当前设置为只读。"
		return
	}
	if live := a.nativeModelNamespace(s.opened.NS); live == nil || live.Revision != s.opened.Revision {
		s.notice = "配置已在其他窗口更改，请重新打开后保存。"
		return
	}
	p, draft, err := a.modelProviderDraft(adding)
	if err != nil {
		s.notice = err.Error()
		return
	}
	key := strings.TrimSpace(s.apiKey)
	ref := modelProfileCredentialRef(p.Provider, draft)
	if key != "" && s.keyKnown && !s.credential.Writable {
		s.notice = "当前凭据来源不可写。"
		return
	}
	ops := modelProviderPatch(p, s.original, draft)
	s.busy, s.notice = true, "保存中…"
	// A saved first-run card closes as dismissed too, so the provider keeps its
	// ordinary row after the refresh (ModelsSection.tsx:305-308).
	setup := s.setupProvider == p.Provider
	finish := func() {
		s.busy = false
		s.apiKey = ""
		s.editorOpen, s.addOpen = false, false
		s.notice = "已保存。"
		s.generation++
		if setup {
			a.dismissModelSetup(p.Provider)
		}
		a.refreshModelSettings()
	}
	saveKey := func() {
		if key == "" {
			finish()
			return
		}
		a.modelCall("credentials", "set", []any{ref, key}, func(_ json.RawMessage, err error) {
			if err != nil {
				s.busy = false
				s.notice = "配置已保存，API Key 写入失败：" + err.Error()
				return
			}
			finish()
		})
	}
	if len(ops) == 0 {
		saveKey()
		return
	}
	// Only explicit fields are patched: a redacted profile is never written back
	// wholesale, and the revision belongs to the snapshot the form opened from.
	a.modelCall("settings", "mutate", []any{p.SettingsNS, ops, s.opened.Revision}, func(raw json.RawMessage, err error) {
		if err != nil {
			s.busy = false
			s.notice = "保存失败：" + err.Error()
			return
		}
		s.editing = p
		a.acceptModelNamespace(raw)
		if adding {
			s.addOpen, s.editorOpen, s.selectedProvider = false, true, p.Provider
			p.DisplayName, _ = draft["displayName"].(string)
			found := false
			for _, entry := range s.providers {
				if entry.Provider == p.Provider {
					found = true
					break
				}
			}
			if !found {
				s.providers = append(s.providers, p)
			}
		}
		saveKey()
	})
}
func (a *desktop) removeModelCredential() {
	s := &a.modelEditor
	if s.busy || !s.keyKnown || !s.credential.Configured || !s.credential.Writable {
		return
	}
	s.busy = true
	ref := s.keyRef
	a.modelCall("credentials", "unset", []any{ref}, func(_ json.RawMessage, err error) {
		s.busy = false
		if err != nil {
			s.notice = "API Key 移除失败：" + err.Error()
			return
		}
		s.credential.Configured = false
		if s.credentials != nil && s.selectedProvider != "" {
			credential := s.credentials[s.selectedProvider]
			credential.Configured = false
			s.credentials[s.selectedProvider] = credential
		}
		s.removeKey = false
		s.apiKey = ""
		s.notice = "API Key 已移除。"
	})
}
func (a *desktop) deleteModelProvider() {
	s := &a.modelEditor
	if s.busy || s.deleteProvider == "" {
		return
	}
	p := s.editing
	if s.deleteProvider != p.Provider || !modelProviderRemovable(p, s.opened) {
		s.notice = "只能移除用户层的提供商配置。"
		return
	}
	if live := a.nativeModelNamespace(p.SettingsNS); live == nil || live.Revision != s.opened.Revision {
		s.notice = "配置已在其他窗口更改，请重新打开后删除。"
		return
	}
	s.busy, s.notice = true, "删除中…"
	removeSettings := func() {
		a.modelCall("settings", "mutate", []any{p.SettingsNS, []settingsPathOp{{Op: "unset", Path: append([]string{}, p.Path...)}}, s.opened.Revision}, func(raw json.RawMessage, err error) {
			s.busy = false
			if err != nil {
				s.notice = "删除失败：" + err.Error()
				return
			}
			a.acceptModelNamespace(raw)
			s.generation++
			s.deleteProvider = ""
			s.editorOpen = false
			s.apiKey = ""
			s.notice = "用户配置已移除。"
			a.refreshModelSettings()
		})
	}
	// A named reference can be shared or supplied by the environment. Only the
	// page-derived, configured, writable reference is owned by this remove action.
	if ref := modelManagedCredential(p, s.original, s.credential); ref != "" {
		a.modelCall("credentials", "unset", []any{ref}, func(_ json.RawMessage, err error) {
			if err != nil {
				s.busy = false
				s.notice = "凭据删除失败：" + err.Error()
				return
			}
			removeSettings()
		})
	} else {
		removeSettings()
	}
}
func (a *desktop) discoverModelProvider() {
	s := &a.modelEditor
	if s.busy {
		return
	}
	req := map[string]any{}
	if !s.addOpen {
		req["provider"] = s.editing.Provider
	}
	for key, value := range map[string]string{"baseURL": s.baseURL, "api": s.protocol, "apiKey": s.apiKey} {
		if value = strings.TrimSpace(value); value != "" {
			req[key] = value
		}
	}
	s.busy, s.notice = true, "正在获取可用模型…"
	generation := s.generation
	a.modelCall("llm", "discoverModels", []any{s.opened.NS, req}, func(raw json.RawMessage, err error) {
		if generation != s.generation {
			return
		}
		s.busy = false
		if err != nil {
			s.notice = "获取模型失败：" + err.Error()
			return
		}
		if err = json.Unmarshal(raw, &s.discovery); err != nil {
			s.notice = "模型列表格式无效：" + err.Error()
			return
		}
		if len(s.discovery) == 0 {
			s.notice = "未获取到模型，可以手动添加。"
		} else {
			s.notice = "已获取模型列表，请勾选加入。"
		}
	})
}
func (a *desktop) adoptDiscoveredModel(model nativeDiscoveredModel) {
	s := &a.modelEditor
	for _, row := range s.modelRows {
		if strings.TrimSpace(row.ID) == model.ID {
			return
		}
	}
	if model.ID == "" {
		return
	}
	row := modelDraftRow{ID: model.ID, Name: model.Name, Metadata: map[string]any{}}
	if model.ContextWindow > 0 {
		row.ContextWindow = strconv.Itoa(model.ContextWindow)
	}
	if model.MaxTokens > 0 {
		row.MaxTokens = strconv.Itoa(model.MaxTokens)
	}
	if len(model.InputModalities) > 0 {
		key := "input"
		if nativeModelSchemaAt(s.opened, append(append([]string{}, s.editing.Path...), "models", "0", "inputModalities")) != nil {
			key = "inputModalities"
		}
		row.Metadata[key] = append([]string{}, model.InputModalities...)
	}
	s.modelRows = append(s.modelRows, row)
}
func (a *desktop) adoptSelectedDiscoveredModels() {
	for i := range a.modelEditor.discovery {
		if a.modelEditor.discovery[i].Selected {
			a.adoptDiscoveredModel(a.modelEditor.discovery[i])
			a.modelEditor.discovery[i].Selected = false
		}
	}
}
func modelField(c *ui.Context, label string, value *string, placeholder string) {
	ui.Field(c, label, func() {
		ui.TextInput(c, value).Label(label).Placeholder(placeholder).FillWidth().Height(34)
	}).FillWidth()
}
func (a *desktop) modelProviderEditor(c *ui.Context, p nativeModelProvider, adding bool) {
	if !adding {
		a.modelProviderSetupCard(c, p)
		return
	}
	s := &a.modelEditor
	ui.Column(c).FillWidth().Gap(12).Padding(12, 14).Radius(10).Background(c.Theme().SurfaceHover).Children(func() {
		title := "编辑提供商"
		if adding {
			title = "新增提供商"
		}
		appText(c, title).FontSize(14).FontWeight(500)
		if adding {
			modelField(c, "Provider ID", &s.route, "acme-gateway")
		} else {
			small(c, p.Provider).Selectable()
		}
		ui.Column(c).FillWidth().Gap(10).Disabled(s.busy).Children(func() {
			if adding || modelHasField(s.opened, p, "displayName") {
				modelField(c, "显示名称", &s.displayName, "可选")
			}
			if adding || modelHasField(s.opened, p, "baseURL") {
				modelField(c, "API 地址", &s.baseURL, p.DefaultBaseURL)
			}
			if adding || modelHasField(s.opened, p, "api") {
				ui.Field(c, "API 协议", func() {
					choices := modelProtocolChoices(s.opened, p.Path)
					if len(choices) > 0 {
						ui.Select(c, &s.protocol, choices).Label(officialText(c, "API 协议")).FillWidth().Height(34)
					} else {
						ui.TextInput(c, &s.protocol).Label(officialText(c, "API 协议")).FillWidth().Height(34)
					}
				}).FillWidth()
			}
			if adding || modelHasField(s.opened, p, "apiKeyEnv") {
				ui.Column(c).FillWidth().Gap(4).Children(func() {
					keyLabel := small(c, "API Key").FontSize(12)
					ui.TextInput(c, &s.apiKey).Password().Label("API Key").LabelledBy(keyLabel).Placeholder(officialText(c, "留空则保持已存储的密钥")).FillWidth().Height(34).Disabled(s.keyKnown && !s.credential.Writable)
					status := "尚未配置 API Key"
					if s.credential.Configured {
						status = "API Key 已设置 · ••••••••"
					}
					if !adding && !s.keyKnown {
						status = "正在读取密钥状态…"
					}
					if s.keyError != "" {
						status = "无法读取密钥状态：" + s.keyError
					}
					small(c, status).FontSize(12)
					if s.keyKnown && s.credential.Configured && s.credential.Writable {
						if ui.Button(c, officialText(c, "移除 API Key")).Height(30).Clicked() {
							s.removeKey = true
						}
						if s.removeKey {
							ui.Row(c).FillWidth().Gap(8).Children(func() {
								if ui.Button(c, officialText(c, "确认移除 API Key")).Height(30).Clicked() {
									a.removeModelCredential()
								}
								if ui.Button(c, officialText(c, "保留 API Key")).Height(30).Clicked() {
									s.removeKey = false
								}
							})
						}
					}
				})
			}
			if adding || modelHasField(s.opened, p, "models") || s.original["models"] != nil {
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					appText(c, officialText(c, "模型")).FontSize(13).FontWeight(500)
					remove := -1
					for i := range s.modelRows {
						row := &s.modelRows[i]
						index := i
						label := fmt.Sprintf("模型 %d", i+1)
						ui.Column(c.Key(label)).FillWidth().Gap(6).Padding(8).Radius(8).Border(.5, c.Theme().Border).Children(func() {
							ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
								small(c, label).Grow(1)
								if ui.Button(c, officialText(c, "移除")).Label("移除 " + label).Height(30).Clicked() {
									remove = index
								}
							})
							ui.Row(c).FillWidth().Gap(8).Children(func() {
								ui.Column(c).Grow(1).MinWidth(0).Children(func() { modelField(c, label+" ID", &row.ID, "model-id") })
								ui.Column(c).Grow(1).MinWidth(0).Children(func() { modelField(c, label+" 名称", &row.Name, "可选") })
							})
							ui.Row(c).FillWidth().Gap(8).Children(func() {
								ui.Column(c).Grow(1).MinWidth(0).Children(func() { modelField(c, label+" 上下文窗口", &row.ContextWindow, "可选，正整数") })
								ui.Column(c).Grow(1).MinWidth(0).Children(func() { modelField(c, label+" 最大输出 Token", &row.MaxTokens, "可选，正整数") })
							})
						})
					}
					if remove >= 0 {
						s.modelRows = append(s.modelRows[:remove], s.modelRows[remove+1:]...)
					}
					if ui.Button(c, officialText(c, "添加模型")).Height(32).Clicked() {
						s.modelRows = append(s.modelRows, modelDraftRow{})
					}
				})
			}
		})
		if len(s.discovery) > 0 {
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				appText(c, officialText(c, "发现的模型")).FontSize(13).FontWeight(500)
				for i := range s.discovery {
					model := &s.discovery[i]
					ui.Checkbox(c, &model.Selected, model.ID).Label("选择发现模型 " + model.ID)
				}
				if ui.Button(c, officialText(c, "添加所选模型")).Height(32).Disabled(s.busy).Clicked() {
					a.adoptSelectedDiscoveredModels()
				}
			})
		}
		ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
			if ui.Button(c, officialText(c, "获取可用模型")).Height(34).Disabled(s.busy).Clicked() {
				a.discoverModelProvider()
			}
			if ui.PrimaryButton(c, "保存提供商").Height(34).Disabled(s.busy || !a.settings.writable).Clicked() {
				a.saveModelProvider(adding)
			}
			if ui.Button(c, officialText(c, "取消")).Height(34).Disabled(s.busy).Clicked() {
				s.generation++
				s.editorOpen, s.addOpen = false, false
				s.apiKey = ""
				s.notice = ""
				s.deleteProvider = ""
			}
			if !adding && modelProviderRemovable(p, s.opened) {
				if ui.Button(c, officialText(c, "删除提供商")).Height(34).Disabled(s.busy || !a.settings.writable).Clicked() {
					s.deleteProvider = p.Provider
				}
			}
		})
		if s.deleteProvider == p.Provider && s.deleteProvider != "" {
			small(c, officialText(c, "确认移除该提供商的用户配置？内置配置将恢复为默认值。")).FillWidth()
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				if ui.Button(c, officialText(c, "确认删除提供商")).Height(32).Disabled(s.busy).Clicked() {
					a.deleteModelProvider()
				}
				if ui.Button(c, officialText(c, "保留提供商")).Height(32).Disabled(s.busy).Clicked() {
					s.deleteProvider = ""
				}
			})
		}
	})
}

// modelProviderSetupCard mirrors the installed Models section's card for an
// existing provider: the API-key field sits above a 自定义设置 disclosure, and
// the footer holds only 取消 / 保存. It is both the row editor and the first-run
// setup card, which wraps the same editor in the section's setup surface.
// 官方：ModelsSection.tsx:124-140,436-457; ModelsSection.module.css:398-406.
func (a *desktop) modelProviderSetupCard(c *ui.Context, p nativeModelProvider) {
	s := &a.modelEditor
	ref := s.keyRef
	if ref == "" {
		ref, _ = modelProviderProfile(p, s.opened)["apiKeyEnv"].(string)
	}
	// .setupCard (ModelsSection.module.css:398-406): lg radius on the module
	// platform fill, 14/16 padding, 14px gap.
	ui.Column(c).FillWidth().Gap(14).Padding(14, 16).Radius(16).
		Background(surfaceSelector(c.Theme().Dark)).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			appText(c, modelProviderTitle(c, p)).FontSize(14).FontWeight(500)
			small(c, p.Provider).FontSize(12)
		})
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
				keyLabel := small(c, officialText(c, "API 密钥")).FontSize(12)
				help := glyph(c, "question-outline-regular", 13).TextColor(c.Theme().TextMuted).Tooltip(officialText(c, "密钥保存在本机凭据存储中，也可以由环境变量提供。"))
				_ = help
				_ = keyLabel
			})
			placeholder := officialText(c, "留空则保持已存储的密钥")
			if ref != "" && !s.credential.Configured {
				placeholder = strings.ReplaceAll(officialText(c, "留空使用环境认证（{hint}）"), "{hint}", ref)
			}
			ui.TextInput(c, &s.apiKey).Password().Label(officialText(c, "API 密钥")).Placeholder(placeholder).FillWidth().Height(36).Disabled(s.busy || (s.keyKnown && !s.credential.Writable))
			status := officialText(c, "尚未配置 API 密钥")
			switch {
			case s.keyError != "":
				status = officialText(c, "无法读取密钥状态：") + s.keyError
			case !s.keyKnown:
				status = officialText(c, "正在读取密钥状态…")
			case s.credential.Configured:
				status = officialText(c, "API Key 已设置 · ••••••••")
			case ref != "":
				status = strings.ReplaceAll(officialText(c, "未检测到环境变量。请填写 API 密钥，或设置环境变量 {hint}。"), "{hint}", ref)
			}
			line := small(c, status).FontSize(12).FillWidth()
			if ref != "" && !s.credential.Configured && s.keyKnown && s.keyError == "" {
				line.TextColor(c.Theme().Warning)
			}
		})
		custom := ui.ButtonBase(c.Key("model-provider-custom")).Row().FillWidth().Height(32).Gap(6).AlignItems(ui.Center).Justify(ui.Start).Padding(0).BorderWidth(0).Background(ui.Transparent).Label(officialText(c, "自定义设置")).Cursor(ui.CursorPointer)
		custom.Children(func() {
			icon := "chevron-right"
			if s.customOpen {
				icon = "chevron-down"
			}
			glyph(c, icon, 12)
			appText(c, officialText(c, "自定义设置")).FontSize(13)
		})
		if custom.Clicked() {
			s.customOpen = !s.customOpen
		}
		if s.customOpen {
			ui.Column(c).FillWidth().Gap(10).Disabled(s.busy).Children(func() {
				modelField(c, "显示名称", &s.displayName, "可选")
				if modelHasField(s.opened, p, "baseURL") {
					modelField(c, "API 地址", &s.baseURL, p.DefaultBaseURL)
				}
				if modelHasField(s.opened, p, "api") {
					ui.Field(c, "API 协议", func() {
						choices := modelProtocolChoices(s.opened, p.Path)
						if len(choices) > 0 {
							ui.Select(c, &s.protocol, choices).Label(officialText(c, "API 协议")).FillWidth().Height(34)
						} else {
							ui.TextInput(c, &s.protocol).Label(officialText(c, "API 协议")).FillWidth().Height(34)
						}
					}).FillWidth()
				}
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					appText(c, officialText(c, "模型")).FontSize(13).FontWeight(500)
					remove := -1
					for i := range s.modelRows {
						row := &s.modelRows[i]
						index := i
						label := fmt.Sprintf("模型 %d", i+1)
						ui.Column(c.Key(label)).FillWidth().Gap(6).Padding(8).Radius(8).Border(.5, c.Theme().Border).Children(func() {
							ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
								small(c, label).Grow(1)
								if ui.Button(c, officialText(c, "移除")).Label("移除 " + label).Height(30).Clicked() {
									remove = index
								}
							})
							ui.Row(c).FillWidth().Gap(8).Children(func() {
								ui.Column(c).Grow(1).MinWidth(0).Children(func() { modelField(c, label+" ID", &row.ID, "model-id") })
								ui.Column(c).Grow(1).MinWidth(0).Children(func() { modelField(c, label+" 名称", &row.Name, "可选") })
							})
							ui.Row(c).FillWidth().Gap(8).Children(func() {
								ui.Column(c).Grow(1).MinWidth(0).Children(func() { modelField(c, label+" 上下文窗口", &row.ContextWindow, "可选，正整数") })
								ui.Column(c).Grow(1).MinWidth(0).Children(func() { modelField(c, label+" 最大输出 Token", &row.MaxTokens, "可选，正整数") })
							})
						})
					}
					if remove >= 0 {
						s.modelRows = append(s.modelRows[:remove], s.modelRows[remove+1:]...)
					}
					if ui.Button(c, officialText(c, "添加模型")).Height(32).Clicked() {
						s.modelRows = append(s.modelRows, modelDraftRow{})
					}
				})
				if len(s.discovery) > 0 {
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						appText(c, officialText(c, "发现的模型")).FontSize(13).FontWeight(500)
						for i := range s.discovery {
							model := &s.discovery[i]
							ui.Checkbox(c, &model.Selected, model.ID).Label("选择发现模型 " + model.ID)
						}
						if ui.Button(c, officialText(c, "添加所选模型")).Height(32).Disabled(s.busy).Clicked() {
							a.adoptSelectedDiscoveredModels()
						}
					})
				}
				ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
					if ui.Button(c, officialText(c, "获取可用模型")).Height(32).Disabled(s.busy).Clicked() {
						a.discoverModelProvider()
					}
					if s.keyKnown && s.credential.Configured && s.credential.Writable {
						if ui.Button(c, officialText(c, "移除 API Key")).Height(32).Clicked() {
							s.removeKey = true
						}
					}
					if modelProviderRemovable(p, s.opened) {
						if ui.Button(c, officialText(c, "删除提供商")).Height(32).Disabled(s.busy || !a.settings.writable).Clicked() {
							s.deleteProvider = p.Provider
						}
					}
				})
				if s.removeKey {
					small(c, officialText(c, "确认从本机凭据存储移除该密钥？")).FillWidth()
					ui.Row(c).FillWidth().Gap(8).Children(func() {
						if ui.Button(c, officialText(c, "确认移除 API Key")).Height(30).Clicked() {
							a.removeModelCredential()
						}
						if ui.Button(c, officialText(c, "保留 API Key")).Height(30).Clicked() {
							s.removeKey = false
						}
					})
				}
			})
		}
		ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
			if ui.Button(c, modelsText(c, "取消")).Height(34).Disabled(s.busy).Clicked() {
				if s.setupProvider == p.Provider {
					a.dismissModelSetup(p.Provider)
				}
				s.generation++
				s.editorOpen, s.addOpen = false, false
				s.apiKey = ""
				s.notice = ""
				s.deleteProvider = ""
			}
			if ui.PrimaryButton(c, modelsText(c, "保存")).Height(34).Disabled(s.busy || !a.settings.writable).Clicked() {
				a.saveModelProvider(false)
			}
		})
		if s.deleteProvider == p.Provider && s.deleteProvider != "" {
			small(c, officialText(c, "确认移除该提供商的用户配置？内置配置将恢复为默认值。")).FillWidth()
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				if ui.Button(c, officialText(c, "确认删除提供商")).Height(32).Disabled(s.busy).Clicked() {
					a.deleteModelProvider()
				}
				if ui.Button(c, officialText(c, "保留提供商")).Height(32).Disabled(s.busy).Clicked() {
					s.deleteProvider = ""
				}
			})
		}
	})
}

func modelProfileConfigured(profile map[string]any) bool {
	if profile == nil {
		return false
	}
	for _, key := range []string{"displayName", "baseURL", "api", "apiKeyEnv"} {
		if value, ok := profile[key].(string); ok && strings.TrimSpace(value) != "" {
			return true
		}
	}
	if models, ok := profile["models"].([]any); ok && len(models) > 0 {
		return true
	}
	return false
}

func (a *desktop) modelDefaultChoices(provider string) ([]string, map[string][]string) {
	models := []string{}
	efforts := map[string][]string{}
	seen := map[string]bool{}
	for _, group := range a.settings.models.Groups {
		if group.ID == provider {
			for _, model := range group.Models {
				if !seen[model.ID] {
					models = append(models, model.ID)
					seen[model.ID] = true
				}
				for _, effort := range model.Reasoning.Efforts {
					efforts[model.ID] = append(efforts[model.ID], effort.ID)
				}
			}
		}
	}
	if p, ns := a.modelProviderEntry(provider); ns != nil {
		raw, _ := json.Marshal(modelProviderProfile(p, *ns)["models"])
		for _, row := range decodeModelRows(string(raw)) {
			if !seen[row.ID] {
				models = append(models, row.ID)
				seen[row.ID] = true
			}
			if options, ok := row.Metadata["reasoningEfforts"].(map[string]any); ok && len(efforts[row.ID]) == 0 {
				for level := range options {
					efforts[row.ID] = append(efforts[row.ID], level)
				}
				sort.Strings(efforts[row.ID])
			}
		}
	}
	return models, efforts
}
func (a *desktop) saveGlobalDefaultModel() {
	s := &a.modelEditor
	if s.defaultBusy {
		return
	}
	if !a.settings.writable {
		s.defaultNotice = "当前设置为只读。"
		return
	}
	if s.defaultProvider == "" || strings.TrimSpace(s.defaultModel) == "" {
		s.defaultNotice = "请选择默认提供商和模型。"
		return
	}
	ops := []settingsPathOp{{Op: "set", Path: []string{"provider"}, Value: s.defaultProvider}, {Op: "set", Path: []string{"model"}, Value: strings.TrimSpace(s.defaultModel)}}
	if s.defaultEffort == "" {
		ops = append(ops, settingsPathOp{Op: "unset", Path: []string{"reasoningEffort"}})
	} else {
		ops = append(ops, settingsPathOp{Op: "set", Path: []string{"reasoningEffort"}, Value: s.defaultEffort})
	}
	s.defaultBusy = true
	s.defaultNotice = "保存中…"
	a.modelCall("settings", "mutate", []any{"agent-default-model", ops, s.defaultRevision}, func(raw json.RawMessage, err error) {
		s.defaultBusy = false
		if err != nil {
			s.defaultNotice = "默认模型保存失败：" + err.Error()
			return
		}
		a.acceptModelNamespace(raw)
		if ns := a.nativeModelNamespace("agent-default-model"); ns != nil {
			s.defaultRevision = ns.Revision
		}
		s.defaultNotice = "全局默认模型已保存。"
		a.settings.modelsLoaded = false
	})
}
func (a *desktop) globalDefaultModelEditor(c *ui.Context) {
	s := &a.modelEditor
	ns := a.nativeModelNamespace("agent-default-model")
	if ns == nil {
		return
	}
	if !s.defaultsLoaded {
		value := nativeModelPath(ns.Value, nil)
		s.defaultProvider, _ = value["provider"].(string)
		s.defaultModel, _ = value["model"].(string)
		s.defaultEffort, _ = value["reasoningEffort"].(string)
		s.defaultRevision = ns.Revision
		s.defaultsLoaded = true
	}
	// .addCard/.setupCard (ModelsSection.module.css:397-406): lg radius on the
	// module-platform fill, 14/16 padding, 14px gap.
	ui.Column(c).FillWidth().Gap(14).Padding(14, 16).Radius(16).Background(c.Theme().Surface).Children(func() {
		appText(c, officialText(c, "全局默认模型")).FontSize(14).FontWeight(500)
		providers := []string{}
		for _, p := range s.providers {
			providers = append(providers, p.Provider)
		}
		if s.defaultProvider != "" {
			found := false
			for _, id := range providers {
				if id == s.defaultProvider {
					found = true
				}
			}
			if !found {
				providers = append(providers, s.defaultProvider)
			}
		}
		ui.Field(c, "默认提供商", func() {
			if ui.Select(c, &s.defaultProvider, providers).Label(officialText(c, "默认提供商")).FillWidth().Height(34).Changed() {
				s.defaultModel, s.defaultEffort = "", ""
			}
		}).FillWidth()
		models, efforts := a.modelDefaultChoices(s.defaultProvider)
		if s.defaultModel != "" {
			found := false
			for _, id := range models {
				if id == s.defaultModel {
					found = true
				}
			}
			if !found {
				models = append(models, s.defaultModel)
			}
		}
		ui.Field(c, "默认模型", func() {
			if len(models) > 0 {
				if ui.Select(c, &s.defaultModel, models).Label(officialText(c, "默认模型")).FillWidth().Height(34).Changed() {
					s.defaultEffort = ""
				}
			} else {
				ui.TextInput(c, &s.defaultModel).Label(officialText(c, "默认模型")).Placeholder(officialText(c, "模型 ID")).FillWidth().Height(34)
			}
		}).FillWidth()
		options := efforts[s.defaultModel]
		ui.Field(c, "默认推理强度", func() {
			if len(options) > 0 {
				choices := append([]string{"跟随模型默认值"}, options...)
				selected := s.defaultEffort
				if selected == "" {
					selected = choices[0]
				}
				if ui.Select(c, &selected, choices).Label(officialText(c, "默认推理强度")).FillWidth().Height(34).Changed() {
					if selected == choices[0] {
						s.defaultEffort = ""
					} else {
						s.defaultEffort = selected
					}
				}
			} else {
				ui.TextInput(c, &s.defaultEffort).Label(officialText(c, "默认推理强度")).Placeholder(officialText(c, "留空跟随模型默认值")).FillWidth().Height(34)
			}
		}).FillWidth()
		if ui.Button(c, officialText(c, "保存全局默认模型")).Height(36).Padding(0, 14).Disabled(s.defaultBusy || !a.settings.writable).Clicked() {
			a.saveGlobalDefaultModel()
		}
		if s.defaultNotice != "" {
			small(c, s.defaultNotice).FillWidth()
		}
	})
}
func (a *desktop) settingsModels(c *ui.Context) {
	a.ensureSettingsLoaded(false)
	a.loadNativeModelProviders()
	if a.client != nil {
		a.loadModelCatalog()
	}
	s := &a.modelEditor
	a.loadModelProviderCredentials()
	// One fact decides the page's first-run posture and the account row's
	// availability: whether some provider can already serve requests
	// (ModelsSection.tsx:365-368, store.ts:341-347 providerUsable). The posture
	// waits for the credential join, so a configured deployment never flashes an
	// empty setup card on the first frame.
	postureReady := s.credentialsLoaded
	anyUsable := false
	for _, provider := range s.providers {
		if a.modelProviderUsable(provider) {
			anyUsable = true
			break
		}
	}
	ui.Column(c).FillWidth().MaxWidth(720).Gap(24).Children(func() {
		small(c, officialText(c, "填入各提供商的 API 密钥即可使用其模型。")).FontSize(14).FixedLineHeight(22).TextColor(c.Theme().TextMuted).FillWidth()
		if s.loading || a.settings.loading {
			small(c, officialText(c, "正在读取模型提供商…"))
		}
		if s.err != "" {
			appText(c, officialText(c, "无法读取模型提供商：")+s.err).FontSize(13).TextColor(c.Theme().Danger).FillWidth().Selectable()
			if ui.Button(c, officialText(c, "重试")).Height(32).Clicked() {
				s.loaded = false
				a.ensureSettingsLoaded(true)
				a.loadNativeModelProviders()
			}
		}
		// The installed Models page has no global-default card; that namespace
		// stays reachable through Settings → 全部设置 like any other SDK form.
		if s.addOpen {
			a.modelProviderEditor(c, s.editing, true)
		}
		for _, row := range s.providers {
			p := row
			ns := a.nativeModelNamespace(p.SettingsNS)
			var profile map[string]any
			if ns != nil {
				profile = modelProviderProfile(p, *ns)
			}
			// The official page lists added providers only: a registered provider,
			// the built-in DeepSeek card, or one whose profile carries user config.
			if !p.Active && p.Provider != "deepseek-official" && !modelProfileConfigured(profile) {
				continue
			}
			// First-run posture (ModelsSection.tsx:436-457): while no provider can
			// serve requests, an unconfigured whole-section provider IS its open
			// setup card, until the user closes it. The card owns the editor state
			// only while it is the one editing; opening another row's editor ends
			// the posture and the provider falls back to its row.
			// 官方：ModelsSection.tsx:436-457 —— 首次运行姿态下，未配置的整分节提供商
			// 以展开的 setup 卡代替普通行，直到用户关闭它。
			if ns != nil && postureReady && !anyUsable && !s.addOpen && a.modelProviderNeedsSetup(p) &&
				!a.settings.modelSetupDismissed[p.Provider] {
				if s.setupProvider == p.Provider && s.editorOpen && s.selectedProvider == p.Provider {
					a.modelProviderSetupCard(c, p)
					continue
				}
				if !s.editorOpen {
					a.openModelProvider(p.Provider)
					if s.editorOpen && s.selectedProvider == p.Provider {
						s.setupProvider = p.Provider
						a.modelProviderSetupCard(c, p)
						continue
					}
				}
			}
			// One card at a time: an open editor replaces that provider's row with
			// the setup card instead of nesting inside it.
			if s.editorOpen && s.selectedProvider == p.Provider {
				a.modelProviderSetupCard(c, p)
				continue
			}
			// ModelsSection.module.css:53-61 rowCard: 0.5px settings-card stroke on
			// the card fill, xl radius, 12/14 padding.
			ui.Column(c.Key(p.Provider)).FillWidth().Padding(12, 14).Radius(20).Border(.5, c.Theme().Border).
				Background(c.Theme().Surface).Children(func() {
				title := modelProviderTitle(c, p)
				if name, ok := profile["displayName"].(string); ok && name != "" {
					title = name
				}
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
					appText(c, title).FontSize(14).FontWeight(500).FixedLineHeight(22).Grow(1).MinWidth(0)
					// Official status is a state dot: the signed-in account shows a
					// green dot plus 已登录, an API provider a green dot once its
					// reference is confirmed and a red one once it is confirmed
					// missing; an unread credential shows no dot
					// (ModelsSection.tsx:476-503, ModelsSection.module.css:97-112).
					if p.Provider == "deepseek-account" {
						if a.modelProviderUsable(p) {
							ui.Box(c).Size(8, 8).Radius(4).Shrink(0).Background(ui.Hex("#22c55e"))
							appText(c, officialText(c, "已登录")).FontSize(13).FixedLineHeight(20).TextColor(ui.Hex("#22c55e"))
						}
					} else if credential, known := s.credentials[p.Provider]; known {
						dot := ui.Hex("#f25a5a")
						if credential.Configured {
							dot = ui.Hex("#22c55e")
						}
						ui.Box(c).Size(8, 8).Radius(4).Shrink(0).Background(dot)
					}
					if p.Provider != "deepseek-account" {
						if ui.Button(c, officialText(c, "编辑")).Label("编辑提供商 "+p.Provider).Height(36).Padding(0, 14).Disabled(ns == nil || s.busy).Clicked() {
							a.openModelProvider(p.Provider)
						}
					}
				})
			})
		}
		if s.notice != "" {
			small(c, s.notice).FillWidth()
		}
		// The official Models page ends with a dashed full-width add row below the
		// provider cards, not a primary button above them; opening the add card
		// replaces that row while an open provider editor leaves it in place
		// (ModelsSection.tsx:570-620).
		if !s.addOpen {
			// .addButton (ModelsSection.module.css:362-373): the last slot of the
			// provider list — full width, 44px, dashed l3 edge, lg radius.
			addLabel := officialText(c, "添加模型提供商")
			add := ui.ButtonBase(c).Row().FillWidth().Height(44).Gap(6).Radius(16).
				Border(1, c.Theme().Border).BorderStyle(ui.BorderDashed).AlignItems(ui.Center).Justify(ui.Center).
				Label(addLabel).Cursor(ui.CursorPointer).Disabled(!a.settings.writable || a.nativeModelNamespace("llm-pi-ai") == nil)
			if add.Hovered() {
				add.Background(c.Theme().SurfaceHover)
			}
			add.Children(func() {
				glyph(c, "plus-outline-regular", 14)
				appText(c, addLabel).FontSize(14)
			})
			if add.Clicked() {
				a.openNewModelProvider()
			}
		}
		if s.loaded && s.err == "" && len(s.providers) == 0 {
			small(c, officialText(c, "当前部署没有提供模型提供商。"))
		}
		// The installed section renders `settings.models.footer` here; native
		// contributions (for example the default-model card) mount through that
		// slot instead of editing this page.
		a.settingsModelsFooter(c)
	})
}
