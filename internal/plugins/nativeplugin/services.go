package nativeplugin

import (
	"fmt"
	"sort"
	"strings"
)

// services.go is the runtime's side of the Cordis service seam: the official
// `export const inject = ['slots', 'sessions', ...]` declaration, the services
// this host actually serves, and the failure a plugin sees when it reaches for
// one that is not served.
//
// The official client declares 56 service names across 74 packages (ops/
// plugin-api.md §1.5); before this file the plugin ctx had none of them and a
// plugin reaching for `ctx.sessions` simply got undefined. Now:
//
//   - a declared service the host cannot serve is reported with its name, the
//     document line and the list of services that are served (never ignored);
//   - ctx.inject(name) / ctx.get(name) throw a structured error naming the
//     service instead of answering undefined;
//   - the services this runtime does serve (slots, locale, commandUi,
//     contextMenus, host, remote, plus anything the host adds through
//     Options.Services) are returned as their face objects.
//
// A host that grows a real implementation for another name only has to put it in
// Options.Services: the seat, the availability check and the diagnostics are
// name-based.

// officialInjectServices is the service-name universe the official client
// packages declare (ops/plugin-api.md §1.5). The runtime uses it for diagnostics
// only: an unknown name is still a service, and it is still reported when the
// host cannot serve it.
var officialInjectServices = map[string]bool{
	"slots": true, "locale": true, "remote": true, "sessions": true,
	"configForms": true, "uiConversation": true, "remoteAccess": true,
	"sidebarRight": true, "shortcuts": true, "sidebarRightTabs": true,
	"uiWorkspace": true, "remote.session": true, "uiSession": true, "layout": true,
	"resources": true, "modules": true, "theme": true, "remote.workspaceFiles": true,
	"actionCards": true, "remote.settings": true, "remote.commands": true,
	"remote.account": true, "contextMenus": true, "inputTriggers": true,
	"uiSession.sessionStatus": true, "fileDrag": true,
	"remote.pluginRegistryProbe": true, "connection": true, "commandUi": true,
	"remote.messageFeedback": true, "remote.userQuestions": true,
	"remote.sessionFeedback": true, "remote.pluginRecommendations": true,
	"remote.pluginMarket": true, "remote.productAnalytics": true,
	"remote.skills": true, "remote.credentials": true, "remote.web": true,
	"remote.toolResults": true, "remote.goals": true, "remote.actionCards": true,
	"remote.pluginInventory": true, "remote.pluginManager": true,
	"remote.connectorAccounts": true, "webTerminals": true, "clientModules": true,
	"workspaceChanges": true, "sandboxPolicy": true, "accountUi": true,
	"sessionQuery": true, "jobs": true, "scriptRealms": true,
	"sessionController": true, "fs": true, "workspaceFiles": true, "loader": true,
}

// runtimeServiceNames are the service names this runtime serves out of the box.
// `commands` is the official ctx.commands name for the same registry commandUi
// exposes (ctx.commands.registerFileReceiptResolver is the host side).
var runtimeServiceNames = []string{
	"slots", "locale", "commandUi", "commands", "contextMenus", "shortcuts", "sessions", "host", "remote", "typert",
}

// runtimeService reports whether this runtime serves one service name by itself.
func runtimeService(name string) bool {
	for _, service := range runtimeServiceNames {
		if service == name {
			return true
		}
	}
	return false
}

// ServiceNames lists the services this runtime serves: the built-in ones, then
// any service the host supplied through Options.Services, sorted.
func (r *Runtime) ServiceNames() []string {
	r.mu.Lock()
	host := make([]string, 0, len(r.providedServices))
	for name := range r.providedServices {
		host = append(host, name)
	}
	r.mu.Unlock()
	names := make([]string, 0, len(runtimeServiceNames)+len(host))
	for _, name := range runtimeServiceNames {
		if r.serviceProvided(name) {
			names = append(names, name)
		}
	}
	names = append(names, host...)
	sort.Strings(names)
	return names
}

// serviceProvided reports whether one service has its required backing provider.
func (r *Runtime) serviceProvided(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	if name == "shortcuts" {
		// The native face always exists for legacy lookups, while the full
		// service (including fixed registrations) belongs to the shell provider.
		service, _ := r.hostService("nativeShortcuts")
		_, ok := service.(ShortcutService)
		return ok
	}
	if runtimeService(name) {
		return true
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.providedServices[name]
	return ok
}

// hostService returns a host-supplied service face.
func (r *Runtime) hostService(name string) (any, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	service, ok := r.providedServices[name]
	return service, ok
}

// ProvidedServices returns the host-supplied service names.
func (r *Runtime) ProvidedServices() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	names := make([]string, 0, len(r.providedServices))
	for name := range r.providedServices {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// missingServices is the set of declared services the host cannot serve, kept
// for the plugin panel and MissingServices.
func (r *Runtime) missingServices() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.missingServiceList...)
}

// MissingServices lists the declared Cordis services this host cannot serve.
// A non-empty list means the plugin declared a service it will not find, which
// is reported in Problems() as service_missing.
func (r *Runtime) MissingServices() []string {
	return r.missingServices()
}

// checkDeclaredServices records every declared service the host cannot serve.
// The declaration is the document's `plugin.inject` list (the compiled form of
// the official `export const inject`), plus any service the module declares
// through ctx.declareServices during apply.
//
// Severity: the missing set is always listed by MissingServices() and
// ServiceNotes(), and any access to such a service (ctx.inject/ctx.get) throws a
// structured service_missing error that names it. Only Options.StrictServices
// turns the same fact into a load-time Problem.
//
// Why not always a Problem: upstream Cordis keeps a fiber with an unsatisfied
// inject pending, so the plugin never activates. 74 of 74 official client
// packages declare services (ops/plugin-api.md §1.5), and this host serves 7 of
// the 56 names, so failing every such plugin would blank the whole plugin
// surface instead of showing the parts that already work. A host that wants the
// strict Cordis behavior sets Options.StrictServices, and the moment a service
// is provided (Options.Services) its diagnostic disappears.
func (r *Runtime) checkDeclaredServices(ir *IR, options Options) {
	missing := make([]string, 0)
	notes := make([]Problem, 0)
	seen := make(map[string]bool)
	names := append([]string(nil), options.Document.Inject...)
	r.mu.Lock()
	names = append(names, r.declaredServices...)
	line := options.Document.InjectLine
	r.missingServiceList = nil
	r.serviceNotes = nil
	r.mu.Unlock()
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		if r.serviceProvided(name) {
			continue
		}
		missing = append(missing, name)
		where := documentLocation(IRFileName, line, "plugin.inject")
		detail := fmt.Sprintf("service %q is declared by %s but no host provider is installed; served services: %s",
			name, r.ir.Plugin.Name, strings.Join(r.ServiceNames(), ", "))
		if officialInjectServices[name] {
			detail += "; this name is part of the official client service surface"
		}
		problem := Problem{Code: CodeServiceMissing, Where: where, Message: detail}
		if options.StrictServices {
			r.report(&Error{Code: CodeServiceMissing, Path: where, Detail: detail})
			continue
		}
		notes = append(notes, problem)
	}
	r.mu.Lock()
	if len(missing) > 0 {
		r.missingServiceList = missing
	}
	r.serviceNotes = notes
	r.mu.Unlock()
}

// ServiceNotes lists the declared services the host cannot serve, as
// diagnostics. They are not Problems() unless Options.StrictServices is set; an
// access to any of them still fails loudly (see ctx.inject).
func (r *Runtime) ServiceNotes() []Problem {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Problem(nil), r.serviceNotes...)
}

// serviceMissing is the error ctx.inject(name) raises for an unavailable
// service: it names the service and what is served, so a plugin author can tell
// a typo from a gap.
func (r *Runtime) serviceMissing(name string) error {
	detail := fmt.Sprintf("service %q is not available in this host; served services: %s", name, strings.Join(r.ServiceNames(), ", "))
	if officialInjectServices[name] {
		detail += "; it is declared by official client packages and has no native provider yet"
	}
	return &Error{Code: CodeServiceMissing, Path: "ctx.inject(" + name + ")", Detail: detail}
}

// declareServiceRequirement records one service the plugin declares from its
// apply replay (ctx.declareServices([...])), before the availability check runs.
func (r *Runtime) declareServiceRequirement(names []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		declared := false
		for _, existing := range r.declaredServices {
			if existing == name {
				declared = true
				break
			}
		}
		if !declared {
			r.declaredServices = append(r.declaredServices, name)
		}
	}
}
