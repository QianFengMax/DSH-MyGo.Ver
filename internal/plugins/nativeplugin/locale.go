package nativeplugin

import (
	"fmt"
	"github.com/dop251/goja"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// locale.go is the runtime's i18n seat: the official `locale:` registration
// option and the framework-synthesized `t` prop.
//
// Upstream (packages/client/locale/src/client/index.ts:379-460) a package
// registers dictionaries per namespace and per language (`ctx.locale.register(
// ns, localeOrDicts, dict?)`), a registration naming a namespace twice throws,
// and `t(key, params)` interpolates `{name}` placeholders with a `common`
// namespace fallback. A slot entry declaring `locale:` receives that bound `t`
// seat; rendering it without an installed dictionary fails loudly rather than
// showing raw keys.
//
// This file owns the tables and the lookup; state.go wires the props seat and
// engine.go wires the ctx.locale face.

// fallbackLanguages is the lookup chain when the active language has no entry
// for a key: English, then Chinese, then any registered language in sorted
// order. The official runtime falls back through the `common` namespace first;
// this chain applies inside one namespace and is then repeated for `common`.
var fallbackLanguages = []string{"en", "zh"}

// localeTables holds one plugin's dictionaries.
type localeTables struct {
	mu        sync.Mutex
	lang      string
	tables    map[string]map[string]map[string]string
	owners    map[string]map[string]uint64
	nextOwner uint64
}

// newLocaleTables returns empty tables for one language. An empty language
// falls back to "en".
func newLocaleTables(language string) *localeTables {
	language = strings.TrimSpace(language)
	if language == "" {
		language = "en"
	}
	return &localeTables{lang: language, tables: make(map[string]map[string]map[string]string)}
}

// Language reports the active language.
func (l *localeTables) Language() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.lang
}

// SetLanguage switches the active language. A language without dictionaries
// keeps rendering through the fallback chain.
func (l *localeTables) SetLanguage(language string) {
	if strings.TrimSpace(language) == "" {
		return
	}
	l.mu.Lock()
	l.lang = strings.TrimSpace(language)
	l.mu.Unlock()
}

// register installs one namespace's dictionary for one language. Registering a
// (namespace, language) pair twice is an error, as the official contract
// requires; the first registration stays in place.
func (l *localeTables) register(namespace, language string, dictionary map[string]string) error {
	if strings.TrimSpace(language) == "" {
		language = l.Language()
	}
	_, err := l.registerOwned(namespace, map[string]map[string]string{language: dictionary})
	return err
}

// registerDicts atomically installs all dictionaries belonging to one registration.
func (l *localeTables) registerDicts(namespace string, dictionaries map[string]map[string]string) error {
	_, err := l.registerOwned(namespace, dictionaries)
	return err
}

var localeIDPattern = regexp.MustCompile(`^[A-Za-z]{2,8}(?:-[A-Za-z0-9]{1,8})*$`)

func (l *localeTables) registerOwned(namespace string, dictionaries map[string]map[string]string) (func(), error) {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		return nil, &Error{Code: CodeSlotLocaleMissing, Path: "locale.register", Detail: "a dictionary needs a namespace"}
	}
	copied := map[string]map[string]string{}
	for language, dictionary := range dictionaries {
		if !localeIDPattern.MatchString(language) {
			return nil, &Error{Code: CodeSlotLocaleMissing, Path: "locale." + namespace, Detail: fmt.Sprintf("locale id %q is not a BCP 47-style tag", language)}
		}
		language = strings.ToLower(language)
		if _, exists := copied[language]; exists {
			return nil, fmt.Errorf("locale: duplicate language %s", language)
		}
		entries := map[string]string{}
		for key, value := range dictionary {
			entries[key] = value
		}
		copied[language] = entries
	}
	l.mu.Lock()
	languages := l.tables[namespace]
	for language := range copied {
		if _, exists := languages[language]; exists {
			l.mu.Unlock()
			return nil, &Error{Code: CodeSlotLocaleMissing, Path: "locale." + namespace, Detail: fmt.Sprintf("namespace %q already has a %q dictionary; register one dictionary per namespace and language", namespace, language)}
		}
	}
	if l.owners == nil {
		l.owners = map[string]map[string]uint64{}
	}
	if languages == nil {
		languages = map[string]map[string]string{}
		l.tables[namespace] = languages
	}
	owners := l.owners[namespace]
	if owners == nil {
		owners = map[string]uint64{}
		l.owners[namespace] = owners
	}
	l.nextOwner++
	version := l.nextOwner
	for language, dictionary := range copied {
		languages[language] = dictionary
		owners[language] = version
	}
	l.mu.Unlock()
	return func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		for language := range copied {
			if l.owners[namespace][language] == version {
				delete(l.tables[namespace], language)
				delete(l.owners[namespace], language)
			}
		}
		if len(l.tables[namespace]) == 0 {
			delete(l.tables, namespace)
			delete(l.owners, namespace)
		}
	}, nil
}

// hasNamespace reports whether one namespace has any dictionary installed.
func (l *localeTables) hasNamespace(namespace string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	languages := l.tables[strings.TrimSpace(namespace)]
	return len(languages) > 0
}

// namespaces lists the installed namespaces.
func (l *localeTables) namespaces() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	names := make([]string, 0, len(l.tables))
	for name := range l.tables {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Translate resolves one key of one namespace. The second result is false when
// neither the namespace nor `common` carries the key in any language, which is
// a reported failure at the call site rather than a silent raw key.
func (l *localeTables) Translate(namespace, key string, params map[string]any) (string, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if text, ok := l.lookupLocked(namespace, key); ok {
		return interpolate(text, params), true
	}
	if text, ok := l.lookupLocked("common", key); ok {
		return interpolate(text, params), true
	}
	return "", false
}

// lookupLocked resolves one (namespace, key) through the language chain.
func (l *localeTables) lookupLocked(namespace, key string) (string, bool) {
	languages := l.tables[namespace]
	if len(languages) == 0 {
		return "", false
	}
	if text, ok := languages[strings.ToLower(l.lang)][key]; ok {
		return text, true
	}
	for _, language := range fallbackLanguages {
		if text, ok := languages[language][key]; ok {
			return text, true
		}
	}
	remaining := make([]string, 0, len(languages))
	for language := range languages {
		remaining = append(remaining, language)
	}
	sort.Strings(remaining)
	for _, language := range remaining {
		if text, ok := languages[language][key]; ok {
			return text, true
		}
	}
	return "", false
}

// interpolate fills `{name}` placeholders from params, the official
// `t(key, {name})` form. An unknown placeholder is left as written so a missing
// parameter shows up in the copy instead of collapsing to an empty string.
func interpolate(text string, params map[string]any) string {
	if len(params) == 0 || !strings.Contains(text, "{") {
		return text
	}
	for name, value := range params {
		text = strings.ReplaceAll(text, "{"+name+"}", fmt.Sprint(value))
	}
	return text
}

// loadDocumentLocales installs the dictionaries an IR document carries
// (DocumentExtensions.Locales). The shorthand entry with no language goes to the
// active language, so a single-language document works without naming it. A
// dictionary that cannot be installed is reported: it would otherwise show raw
// keys.
func (r *Runtime) loadDocumentLocales(locales map[string]map[string]map[string]string) {
	if len(locales) == 0 {
		return
	}
	r.mu.Lock()
	tables := r.locale
	r.mu.Unlock()
	if tables == nil {
		return
	}
	languages := make([]string, 0, len(locales))
	for namespace := range locales {
		languages = append(languages, namespace)
	}
	sort.Strings(languages)
	for _, namespace := range languages {
		dictionaries := locales[namespace]
		active := tables.Language()
		if dictionary, ok := dictionaries[""]; ok {
			if err := tables.register(namespace, active, dictionary); err != nil {
				r.noteLocale(asLocaleNote(err, "locale."+namespace))
			}
			delete(dictionaries, "")
		}
		if len(dictionaries) == 0 {
			continue
		}
		if err := tables.registerDicts(namespace, dictionaries); err != nil {
			r.noteLocale(asLocaleNote(err, "locale."+namespace))
		}
	}
}

// asLocaleNote converts one locale error into a note at the given location.
func asLocaleNote(err error, where string) *Error {
	if pluginErr, ok := err.(*Error); ok {
		return pluginErr
	}
	if err == nil {
		return nil
	}
	return &Error{Code: CodeSlotLocaleMissing, Path: where, Detail: err.Error()}
}

// TranslateComponent is ctx.t for one component: when the registration that
// rendered it declared a `locale:` namespace, the text resolves through that
// namespace's dictionary (with `{name}` parameters), otherwise through the
// host's table. It is how a compiled plugin's `ctx.t('list.aria')` reaches the
// dictionaries the document carries.
func (r *Runtime) TranslateComponent(component, text string, params map[string]any) string {
	r.mu.Lock()
	namespace := r.componentLocale[component]
	tables := r.locale
	r.mu.Unlock()
	if namespace == "" || tables == nil {
		return r.Translate(text)
	}
	if translated, ok := tables.Translate(namespace, text, params); ok {
		return translated
	}
	r.noteLocale(&Error{
		Code:   CodeSlotLocaleMissing,
		Path:   "locale." + namespace,
		Detail: fmt.Sprintf("dictionary key %q is missing from namespace %q (and from common); rendered the key instead", text, namespace),
	})
	return text
}

// componentTranslator is the optional LogicAPI capability behind ctx.t with
// locale awareness. A LogicAPI that does not implement it keeps the host-level
// Translate.
type componentTranslator interface {
	TranslateComponent(component, text string, params map[string]any) string
}

// noteComponentLocale records the dictionary namespace of the registration that
// rendered one component, for ctx.t.
func (r *Runtime) noteComponentLocale(component, namespace string) {
	if component == "" || namespace == "" {
		return
	}
	r.mu.Lock()
	if r.componentLocale == nil {
		r.componentLocale = make(map[string]string)
	}
	r.componentLocale[component] = namespace
	r.mu.Unlock()
}

// localeText is the runtime's t seat for one namespace: it reports a missing
// key once per (namespace, key) and returns the key itself so the frame still
// builds, which is what the official runtime does for an unknown key.
//
// Severity: a missing dictionary is a LocaleNote, not a Problem. Compiled
// documents carry only the namespace (`locale:`), never the dictionaries — a
// plugin's `ctx.locale.register` calls are part of the apply body the compiler
// drops — so a host that has not installed the dictionaries would otherwise mark
// every official plugin broken. The note lists what is missing, and the copy
// falls back to the key, which is visible in the UI rather than silent.
func (r *Runtime) localeText(namespace string) func(key string, params map[string]any) string {
	return func(key string, params map[string]any) string {
		r.mu.Lock()
		tables := r.locale
		r.mu.Unlock()
		if tables == nil {
			return key
		}
		if text, ok := tables.Translate(namespace, key, params); ok {
			return text
		}
		r.noteLocale(&Error{
			Code:   CodeSlotLocaleMissing,
			Path:   "locale." + namespace,
			Detail: fmt.Sprintf("dictionary key %q is missing from namespace %q (and from common); rendered the key instead", key, namespace),
		})
		return key
	}
}

// noteLocale records one locale diagnostic for LocaleNotes.
func (r *Runtime) noteLocale(err *Error) {
	if err == nil {
		return
	}
	problem := Problem{Code: err.Code, Where: err.Path, Message: err.Detail}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.localeNotes {
		if existing == problem {
			return
		}
	}
	if len(r.localeNotes) >= 32 {
		r.localeNotes = r.localeNotes[len(r.localeNotes)-31:]
	}
	r.localeNotes = append(r.localeNotes, problem)
}

// LocaleNotes lists the locale diagnostics recorded while rendering: missing
// namespaces and missing dictionary keys. They are not Problems(); the copy they
// affect falls back to the key.
func (r *Runtime) LocaleNotes() []Problem {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Problem(nil), r.localeNotes...)
}

// localeUIVM keeps bound translators stable for one plugin execution generation.
type localeUIVM struct {
	face      *goja.Object
	bound     map[string]goja.Value
	disposers []func()
}

func (l *localeUIVM) dispose() {
	for i := len(l.disposers) - 1; i >= 0; i-- {
		l.disposers[i]()
	}
	l.disposers = nil
	l.bound = nil
	l.face = nil
}
