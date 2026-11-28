package entrycustom

// ClassName is one CSS Modules class EntryMenu.module.css declares
// (src/client/EntryMenu.module.css:1-32).
type ClassName string

// The seven classes the menu rows use.
const (
	ClassEntryName    ClassName = "entryName"
	ClassEntryTitle   ClassName = "entryTitle"
	ClassActiveMark   ClassName = "activeMark"
	ClassEntryIcon    ClassName = "entryIcon"
	ClassSidebarEntry ClassName = "sidebarEntry"
	ClassPinAnchor    ClassName = "pinAnchor"
	ClassPinButton    ClassName = "pinButton"
)

// Pixel metrics the official rows use.
const (
	// PanelIconSize is the edge the sidebar panel-icon factory receives
	// (EntryMenuContent.tsx:44).
	PanelIconSize = 16
	// PinIconSize is the pin glyph edge (EntryMenuContent.tsx:57).
	PinIconSize = 14
	// PinButtonSize is the pin button's square edge (EntryMenu.module.css:16).
	PinButtonSize = 22
	// EntryNameRightPadding keeps the sidebar title clear of the pin control
	// (EntryMenu.module.css:6).
	EntryNameRightPadding = 28
	// EntryIconBox is the entry icon's square edge (EntryMenu.module.css:4).
	EntryIconBox = 16
	// EntryNameGap is the gap between an entry icon and its title
	// (EntryMenu.module.css:1).
	EntryNameGap = 8
	// ActiveMarkRightOffset is the check's distance from the row's right edge
	// (EntryMenu.module.css:9).
	ActiveMarkRightOffset = 9
	// PinAnchorRightOffset is the pin control's distance from the row's right
	// edge (EntryMenu.module.css:15).
	PinAnchorRightOffset = 6
)

// Semantic color tokens the official module consumes (docs/web-styling.md).
const (
	// TokenLabelTertiary is the resting pin-control color.
	TokenLabelTertiary = "var(--dsw-alias-label-tertiary)"
	// TokenLabelPrimary is the hovered pin-control color.
	TokenLabelPrimary = "var(--dsw-alias-label-primary)"
	// TokenInteractiveBgHover is the hovered row background.
	TokenInteractiveBgHover = "var(--dsw-alias-interactive-bg-hover)"
)

// MediaHover is the pointer-capability query wrapping the module's hover block
// (EntryMenu.module.css:20).
const MediaHover = "hover: hover"

// Declaration is one CSS declaration.
type Declaration struct {
	// Property is the CSS property name.
	Property string
	// Value is the declared value, tokens included.
	Value string
}

// Rule is one declaration block of the module. A rule with a non-empty Media
// lives inside that media query.
type Rule struct {
	// Selector is the rule's selector text, verbatim, including any :global()
	// wrapper.
	Selector string
	// Media is the wrapping media query, empty for the base sheet.
	Media string
	// Declarations is the block's declarations in source order.
	Declarations []Declaration
}

// moduleStyles is EntryMenu.module.css:1-32 verbatim as declaration blocks.
var moduleStyles = []Rule{
	{Selector: ".entryName", Declarations: []Declaration{
		{Property: "display", Value: "flex"},
		{Property: "align-items", Value: "center"},
		{Property: "gap", Value: "8px"},
	}},
	{Selector: ".entryTitle", Declarations: []Declaration{
		{Property: "min-width", Value: "0"},
		{Property: "overflow-wrap", Value: "anywhere"},
		{Property: "white-space", Value: "normal"},
	}},
	{Selector: ".activeMark", Declarations: []Declaration{
		{Property: "flex", Value: "none"},
		{Property: "margin-left", Value: "auto"},
	}},
	{Selector: ".entryIcon", Declarations: []Declaration{
		{Property: "display", Value: "inline-flex"},
		{Property: "align-items", Value: "center"},
		{Property: "justify-content", Value: "center"},
		{Property: "width", Value: "16px"},
		{Property: "height", Value: "16px"},
		{Property: "flex", Value: "none"},
	}},
	{Selector: ".sidebarEntry", Declarations: []Declaration{
		{Property: "position", Value: "relative"},
	}},
	{Selector: ".sidebarEntry .entryName", Declarations: []Declaration{
		{Property: "padding-right", Value: "28px"},
	}},
	{Selector: ".sidebarEntry .activeMark", Declarations: []Declaration{
		{Property: "position", Value: "absolute"},
		{Property: "right", Value: "9px"},
		{Property: "top", Value: "50%"},
		{Property: "transform", Value: "translateY(-50%)"},
		{Property: "opacity", Value: "0"},
		{Property: "pointer-events", Value: "none"},
	}},
	{Selector: ".pinAnchor", Declarations: []Declaration{
		{Property: "position", Value: "absolute"},
		{Property: "right", Value: "6px"},
		{Property: "top", Value: "0"},
		{Property: "bottom", Value: "0"},
		{Property: "display", Value: "flex"},
		{Property: "align-items", Value: "center"},
	}},
	{Selector: ".pinButton", Declarations: []Declaration{
		{Property: "width", Value: "22px"},
		{Property: "height", Value: "22px"},
		{Property: "padding", Value: "0"},
		{Property: "color", Value: TokenLabelTertiary},
	}},
	{Selector: ".sidebarEntry .pinButton:active:not(:disabled)", Declarations: []Declaration{
		{Property: "background", Value: "transparent"},
	}},
	{Selector: ".sidebarEntry:hover > div:first-child > button", Media: MediaHover, Declarations: []Declaration{
		{Property: "background", Value: TokenInteractiveBgHover},
	}},
	{Selector: ".sidebarEntry .pinButton:hover:not(:disabled)", Media: MediaHover, Declarations: []Declaration{
		{Property: "color", Value: TokenLabelPrimary},
		{Property: "background", Value: "transparent"},
	}},
	{Selector: ".pinAnchor", Media: MediaHover, Declarations: []Declaration{
		{Property: "opacity", Value: "0"},
	}},
	{Selector: ".sidebarEntry .activeMark", Media: MediaHover, Declarations: []Declaration{
		{Property: "opacity", Value: "1"},
	}},
	{Selector: ".sidebarEntry:hover .pinAnchor, :global(html[data-input-modality='keyboard']) .sidebarEntry:focus-within .pinAnchor", Media: MediaHover, Declarations: []Declaration{
		{Property: "opacity", Value: "1"},
	}},
	{Selector: ".sidebarEntry:hover .activeMark, :global(html[data-input-modality='keyboard']) .sidebarEntry:focus-within .activeMark", Media: MediaHover, Declarations: []Declaration{
		{Property: "opacity", Value: "0"},
	}},
}

// Styles returns the module's rules in source order. The result is a fresh copy,
// so a caller may keep or modify it.
func Styles() []Rule {
	styles := make([]Rule, len(moduleStyles))
	for index, rule := range moduleStyles {
		styles[index] = Rule{
			Selector:     rule.Selector,
			Media:        rule.Media,
			Declarations: append([]Declaration(nil), rule.Declarations...),
		}
	}
	return styles
}
