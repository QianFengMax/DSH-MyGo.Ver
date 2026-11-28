// Package assets owns the bundled upstream artwork and its license files.
package assets

import "embed"

//go:embed official/*.svg official/LICENSE.txt official/tray.ico official/ICON_NAMES.txt official/filetypes/*.svg official/codefiletypes/*.svg onboarding/*.webp onboarding/*.svg onboarding/*.ttf onboarding/*.txt schedule/*.svg
var files embed.FS

// Files returns a read-only filesystem rooted at the assets directory.
func Files() embed.FS { return files }
