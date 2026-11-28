package entrycustom

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// A fresh host persists the current version and no pin choices.
func TestDefaultSettings(t *testing.T) {
	settings := DefaultSettings()
	if !reflect.DeepEqual(settings, Settings{Version: SettingsVersion, Unpinned: []string{}}) {
		t.Fatalf("DefaultSettings() = %#v", settings)
	}
	raw, err := settings.Encode()
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	if got, want := string(raw), `{"version":1,"unpinned":[]}`; got != want {
		t.Fatalf("Encode() = %s, want %s", got, want)
	}
}

// DecodeSettings accepts a well-formed document and normalizes the pin list
// without losing ids that are not registered.
func TestDecodeSettingsValid(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want Settings
	}{
		{
			name: "known and unknown ids stay listed",
			raw:  `{"version":1,"unpinned":["schedules","unregistered"]}`,
			want: Settings{Version: 1, Unpinned: []string{"schedules", "unregistered"}},
		},
		{
			name: "missing list means no pins",
			raw:  `{"version":1}`,
			want: DefaultSettings(),
		},
		{
			name: "null list means no pins",
			raw:  `{"version":1,"unpinned":null}`,
			want: DefaultSettings(),
		},
		{
			name: "duplicates collapse to the first occurrence",
			raw:  `{"version":1,"unpinned":["notes","schedules","notes"]}`,
			want: Settings{Version: 1, Unpinned: []string{"notes", "schedules"}},
		},
		{
			name: "the fixed panel can never be unpinned",
			raw:  `{"version":1,"unpinned":["plugins","notes"]}`,
			want: Settings{Version: 1, Unpinned: []string{"notes"}},
		},
		{
			name: "unknown fields are ignored",
			raw:  `{"version":1,"unpinned":[],"entries":{"notes":{"hidden":true}}}`,
			want: DefaultSettings(),
		},
		{
			name: "absent document is the default",
			raw:  "  \n\t ",
			want: DefaultSettings(),
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			settings, err := DecodeSettings([]byte(testCase.raw))
			if err != nil {
				t.Fatalf("DecodeSettings() error = %v", err)
			}
			if !reflect.DeepEqual(settings, testCase.want) {
				t.Fatalf("settings = %#v, want %#v", settings, testCase.want)
			}
		})
	}
}

// A malformed, unsupported, or structurally wrong document is rejected with a
// field-specific error rather than half-applied.
func TestDecodeSettingsInvalid(t *testing.T) {
	cases := []struct {
		name  string
		raw   string
		field string
	}{
		{"top-level null", "null", "document"},
		{"top-level array", "[]", "document"},
		{"top-level string", `"settings"`, "document"},
		{"missing version", `{}`, "version"},
		{"future version", `{"version":2,"unpinned":[]}`, "version"},
		{"negative version", `{"version":-1}`, "version"},
		{"string version", `{"version":"1"}`, "document"},
		{"empty panel id", `{"version":1,"unpinned":[""]}`, "unpinned[0]"},
		{"non-string panel id", `{"version":1,"unpinned":[1]}`, "document"},
		{"truncated document", `{"version":1,`, "document"},
		{"trailing content", `{"version":1} {"version":1}`, "document"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			settings, err := DecodeSettings([]byte(testCase.raw))
			if err == nil {
				t.Fatalf("DecodeSettings() = %#v, want error", settings)
			}
			var validation *ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("error type = %T, want *ValidationError", err)
			}
			if validation.Field != testCase.field {
				t.Fatalf("error field = %q, want %q", validation.Field, testCase.field)
			}
			if !strings.Contains(err.Error(), "entry-customization settings:") {
				t.Fatalf("error text = %q", err.Error())
			}
		})
	}
}

// An unusable document falls back to defaults while still reporting the cause.
func TestDecodeSettingsOrFallback(t *testing.T) {
	settings, err := DecodeSettingsOrFallback([]byte(`{"version":99,"unpinned":["notes"]}`))
	if err == nil {
		t.Fatal("fallback swallowed the validation error")
	}
	if !reflect.DeepEqual(settings, DefaultSettings()) {
		t.Fatalf("fallback = %#v, want defaults", settings)
	}
	settings, err = DecodeSettingsOrFallback(nil)
	if err != nil {
		t.Fatalf("absent document error = %v", err)
	}
	if !reflect.DeepEqual(settings, DefaultSettings()) {
		t.Fatalf("absent document = %#v, want defaults", settings)
	}
	settings, err = DecodeSettingsOrFallback([]byte(`{"version":1,"unpinned":["notes"]}`))
	if err != nil {
		t.Fatalf("valid document error = %v", err)
	}
	if got := settings.Unpinned; !reflect.DeepEqual(got, []string{"notes"}) {
		t.Fatalf("valid document unpinned = %v", got)
	}
}

// Encode always writes the current version and normalizes impossible pin ids.
func TestSettingsEncodeNormalizes(t *testing.T) {
	settings := Settings{Version: 99, Unpinned: []string{"schedules", "", FixedPanelID, "schedules", "notes"}}
	raw, err := settings.Encode()
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	if got, want := string(raw), `{"version":1,"unpinned":["schedules","notes"]}`; got != want {
		t.Fatalf("Encode() = %s, want %s", got, want)
	}
}

// MergeSettings unions the pin choices in base order followed by new update ids,
// drops impossible ids, and mutates neither input.
func TestMergeSettings(t *testing.T) {
	base := Settings{Version: SettingsVersion, Unpinned: []string{"schedules", "notes"}}
	update := Settings{Version: SettingsVersion, Unpinned: []string{"notes", FixedPanelID, "files", "files"}}
	merged := MergeSettings(base, update)
	if want := []string{"schedules", "notes", "files"}; !reflect.DeepEqual(merged.Unpinned, want) {
		t.Fatalf("merged unpinned = %v, want %v", merged.Unpinned, want)
	}
	if merged.Version != SettingsVersion {
		t.Fatalf("merged version = %d, want %d", merged.Version, SettingsVersion)
	}
	if got := base.Unpinned; !reflect.DeepEqual(got, []string{"schedules", "notes"}) {
		t.Fatalf("base mutated: %v", got)
	}
	if got := update.Unpinned; len(got) != 4 {
		t.Fatalf("update mutated: %v", got)
	}
	empty := MergeSettings(DefaultSettings(), DefaultSettings())
	if empty.Unpinned == nil {
		t.Fatal("merged unpinned is nil, want an empty slice")
	}
}
