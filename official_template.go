package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// officialTemplate renders a localized pattern and fills its `{name}`
// placeholders, mirroring the client locale dictionaries (for example
// ui-chat's 'stats.counts': '{turns} 轮 {steps} 步'). Copy lives in the
// dictionary, never in formatting code; args alternate name and value.
func officialTemplate(c *ui.Context, pattern string, args ...string) string {
	text := officialText(c, pattern)
	for i := 0; i+1 < len(args); i += 2 {
		text = strings.ReplaceAll(text, "{"+args[i]+"}", args[i+1])
	}
	return text
}
