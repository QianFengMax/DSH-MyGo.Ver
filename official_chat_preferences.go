package main

import (
	"encoding/json"
	"math"
	"strings"
)

type chatFontPreferences struct {
	textFamily, codeFamily string
	textSize, codeSize     float32
}

// The official text size affects conversation content only. Code blocks and
// tool output use codeFontSize; inline code is one pixel larger in ui-theme.
func (a *desktop) chatFonts() chatFontPreferences {
	values := a.settings.drafts["ui-theme"]
	if values == nil {
		if entry, ok := a.settingsNamespace("ui-theme"); ok {
			_ = json.Unmarshal(entry.Value, &values)
		}
	}
	return chatFontPreferences{
		textFamily: chatFontFamily(values["textFontFamily"], "Segoe UI, Microsoft YaHei"),
		codeFamily: chatFontFamily(values["codeFontFamily"], "Consolas"),
		textSize:   chatFontSize(values["fontSize"], 10, 22, 14),
		codeSize:   chatFontSize(values["codeFontSize"], 10, 16, 11),
	}
}

func chatFontSize(value any, minimum, maximum, fallback float32) float32 {
	var number float64
	switch v := value.(type) {
	case float64:
		number = v
	case float32:
		number = float64(v)
	case int:
		number = float64(v)
	case json.Number:
		var err error
		number, err = v.Float64()
		if err != nil {
			return fallback
		}
	default:
		return fallback
	}
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return fallback
	}
	return min(max(float32(math.Round(number)), minimum), maximum)
}

// MyGo accepts comma-separated native family names rather than CSS quotes.
func chatFontFamily(value any, fallback string) string {
	text, _ := value.(string)
	var families []string
	for _, name := range strings.Split(text, ",") {
		name = strings.Trim(strings.TrimSpace(name), "\"'")
		if name != "" {
			families = append(families, name)
		}
	}
	if len(families) == 0 {
		return fallback
	}
	return strings.Join(families, ", ")
}

func (a *desktop) chatPreference(field string) string {
	values := a.settings.drafts["ui-chat"]
	if values == nil {
		if entry, ok := a.settingsNamespace("ui-chat"); ok {
			_ = json.Unmarshal(entry.Value, &values)
		}
	}
	value, _ := values[field].(string)
	return value
}

func (a *desktop) chatTranscriptMode() string {
	switch a.chatPreference("transcriptView") {
	case "compact":
		return "compact"
	case "detailed", "normal", "expanded":
		return "detailed"
	case "verbose":
		return "verbose"
	default:
		return "standard"
	}
}

// Explicit per-row choices take precedence over the mode's moving default.
// A new user message naturally moves all prior turn IDs into history.
func (a *desktop) chatDetailOpen(key string, messages []transcriptMessage) bool {
	if open, chosen := a.expanded[key]; chosen {
		return open
	}
	switch a.chatTranscriptMode() {
	case "verbose":
		return true
	case "detailed":
		if !a.isRunning() && a.chatPreference("collapseTiming") != "next-input" {
			return false
		}
		lastUser := -1
		for i := len(a.transcript.rows) - 1; i >= 0; i-- {
			if a.transcript.rows[i].Role == "user" {
				lastUser = i
				break
			}
		}
		if lastUser < 0 {
			return false
		}
		for _, current := range a.transcript.rows[lastUser+1:] {
			if current.ID == "" {
				continue
			}
			for _, message := range messages {
				if message.ID == current.ID {
					return true
				}
			}
		}
	}
	return false
}
