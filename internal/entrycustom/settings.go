package entrycustom

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// SettingsVersion is the persisted document version DecodeSettings accepts and
// Encode writes.
const SettingsVersion = 1

// Settings is the host-level persistence document for entry customization: the
// unpinned panel ids plus a schema version, serialized as
//
//	{"version":1,"unpinned":["schedules"]}
//
// The official plugin keeps this same set in memory only and never touches
// localStorage (README.md:14,68-69), so this document is the Go host's explicit
// persistence vehicle rather than a mirror of an official record. Its field set
// is exactly the official in-memory fact: no order, grouping, or visibility
// override exists in the official package, so none is persisted here either.
// Nothing in this package reads or writes the document implicitly.
type Settings struct {
	// Version is the document version; Encode always writes SettingsVersion.
	Version int `json:"version"`
	// Unpinned lists the panel ids hidden from their region and listed in More.
	Unpinned []string `json:"unpinned"`
}

// DefaultSettings returns the empty settings a fresh host starts with: the
// current version and no unpinned ids.
func DefaultSettings() Settings {
	return Settings{Version: SettingsVersion, Unpinned: []string{}}
}

// ValidationError reports one rejected persisted field.
type ValidationError struct {
	// Field names the rejected position, such as "version" or "unpinned[2]".
	Field string
	// Reason states why the value is unusable.
	Reason string
}

// Error implements error.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("entry-customization settings: %s: %s", e.Field, e.Reason)
}

// DecodeSettings parses and validates one persisted document.
//
// An empty input means "no document yet" and yields DefaultSettings with a nil
// error. Otherwise the document must be a JSON object with a supported version.
// Its unpinned list must hold non-empty panel ids: JSON null is an empty list,
// duplicates collapse to the first occurrence, and the fixed panel id is dropped
// because that launcher can never be unpinned (panel-pins.ts:31). Ids that are
// not currently registered stay listed, so a plugin that returns keeps its pin
// choice (panel-pins.ts:11). Unknown object fields are ignored so a newer
// document stays readable.
func DecodeSettings(raw []byte) (Settings, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return DefaultSettings(), nil
	}
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return Settings{}, &ValidationError{Field: "document", Reason: "null is not a settings object"}
	}
	var document Settings
	if err := json.Unmarshal(raw, &document); err != nil {
		return Settings{}, &ValidationError{Field: "document", Reason: err.Error()}
	}
	if document.Version != SettingsVersion {
		return Settings{}, &ValidationError{Field: "version", Reason: fmt.Sprintf("unsupported version %d", document.Version)}
	}
	unpinned, err := validateUnpinned(document.Unpinned)
	if err != nil {
		return Settings{}, err
	}
	return Settings{Version: document.Version, Unpinned: unpinned}, nil
}

// DecodeSettingsOrFallback parses a persisted document and falls back to
// DefaultSettings when it is unreadable, unsupported, or malformed. The returned
// error carries the cause for reporting; the returned settings are always
// usable, so a host never half-applies a broken document.
func DecodeSettingsOrFallback(raw []byte) (Settings, error) {
	settings, err := DecodeSettings(raw)
	if err != nil {
		return DefaultSettings(), err
	}
	return settings, nil
}

// Encode returns the normalized document as JSON. The output always carries the
// current version, drops the fixed panel id, collapses duplicates, and keeps the
// remaining unpinned ids in their current order.
func (s Settings) Encode() ([]byte, error) {
	document := Settings{Version: SettingsVersion, Unpinned: sanitizeUnpinned(s.Unpinned)}
	return json.Marshal(document)
}

// MergeSettings combines two settings documents without mutating either. The
// result carries the current version and the union of unpinned ids in base order
// followed by ids only update carries; the fixed panel id and duplicates are
// dropped. Versions are not validated here: callers pass documents DecodeSettings
// accepted, or the comparable in-memory state, and merge the two as sets.
func MergeSettings(base, update Settings) Settings {
	merged := make([]string, 0, len(base.Unpinned)+len(update.Unpinned))
	merged = append(merged, base.Unpinned...)
	merged = append(merged, update.Unpinned...)
	return Settings{Version: SettingsVersion, Unpinned: sanitizeUnpinned(merged)}
}

// validateUnpinned rejects empty ids and then normalizes the list.
func validateUnpinned(ids []string) ([]string, error) {
	for index, id := range ids {
		if id == "" {
			return nil, &ValidationError{Field: fmt.Sprintf("unpinned[%d]", index), Reason: "empty panel id"}
		}
	}
	return sanitizeUnpinned(ids), nil
}

// sanitizeUnpinned drops ids that can never be a pin choice, collapses
// duplicates, and returns a fresh, non-nil slice.
func sanitizeUnpinned(ids []string) []string {
	normalized := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if id == "" || id == FixedPanelID {
			continue
		}
		if _, duplicate := seen[id]; duplicate {
			continue
		}
		seen[id] = struct{}{}
		normalized = append(normalized, id)
	}
	return normalized
}
