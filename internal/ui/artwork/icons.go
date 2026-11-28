package artwork

import (
	bundledassets "dsh-mygo/assets"
	"fmt"
	"io/fs"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Official artwork from the DeepSeek Harness 0.2.1-rc.5 release:
// @deepseek-ai/dsh-web-frontend/dist/assets/index-BXV-oxvX.js (ui-primitives),
// @deepseek-ai/dsh-client-ui-conversation/lib/client.js (composer arrow/stop),
// and @deepseek-ai/dsh-client-ui-sidebar-terminal/lib/client.js (terminal tab).
// assets/official/LICENSE.txt is the release's unmodified MIT license.
var officialArtwork = bundledassets.Files()

var officialIcons map[string]*ui.SVG = loadOfficialIcons()

func loadOfficialIcons() map[string]*ui.SVG {
	const dir = "official"
	entries, err := fs.ReadDir(officialArtwork, dir)
	if err != nil {
		panic(err)
	}
	icons := make(map[string]*ui.SVG, len(entries))
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ".svg")
		if !ok {
			continue
		}
		data, err := officialArtwork.ReadFile(dir + "/" + entry.Name())
		if err != nil {
			panic(err)
		}
		icon, err := ui.ParseSVG(data)
		if err != nil {
			panic(fmt.Errorf("parse official %s: %w", entry.Name(), err))
		}
		icons[name] = icon
	}
	icons["sidebar"] = icons["panel-left"]
	return icons
}

// Icon returns one bundled official glyph without exposing the registry.
func Icon(name string) *ui.SVG { return officialIcons[name] }
