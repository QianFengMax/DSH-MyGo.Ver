// Package commandcatalog is the menu layout half of the official `/` command
// surface (packages/client/ui-commands/README.md):
//
//	The composer's `+` button and a typed `/` open the same menu: an Add section
//	(File, Goal, Plan, Feedback) and a Commands section (Compact, Permission,
//	Model, Export) in usage order, each row with a glyph, a localized title and
//	description, and the command name as an alias where the localized title
//	differs from it.
//
// The catalog owns only that composition. Behaviors stay with the registrations
// (commandui.Registry) and the host catalog.
package commandcatalog

// Section is one sticky heading of the trigger menu.
type Section string

const (
	// SectionAdd is the leading "添加" block.
	SectionAdd Section = "add"
	// SectionCommands is the trailing "指令" block.
	SectionCommands Section = "commands"
)

// Entry is one row of the composed menu.
type Entry struct {
	// Name is the command name without the leading slash.
	Name string
	// Section places the row in the Add or Commands block.
	Section Section
	// IconKey names the row glyph.
	IconKey string
	// Title is the localized row title.
	Title string
	// Description is the localized row detail; empty shows none.
	Description string
	// Alias is the command name shown beside the title when it differs.
	Alias string
}

// official returns the built-in composition in usage order.
func official(titles map[string]string, descriptions map[string]string) []Entry {
	entry := func(name string, section Section, icon, titleKey string) Entry {
		item := Entry{Name: name, Section: section, IconKey: icon, Title: titles[titleKey], Description: descriptions[titleKey]}
		if item.Title == "" {
			item.Title = name
		}
		// The alias appears only when the localized title differs from the name.
		if item.Title != name {
			item.Alias = name
		}
		return item
	}
	return []Entry{
		entry("file", SectionAdd, "file", "file"),
		entry("goal", SectionAdd, "target", "goal"),
		entry("plan", SectionAdd, "plan", "plan"),
		entry("feedback", SectionAdd, "feedback", "feedback"),
		entry("compact", SectionCommands, "compact", "compact"),
		entry("permission", SectionCommands, "permission", "permission"),
		entry("model", SectionCommands, "model", "model"),
		entry("export", SectionCommands, "export", "export"),
	}
}

// Compose merges the built-in composition with contributions and host rows:
// rows keep the built-in usage order first, contributions append to the
// Commands section in registration order, and host rows that a contribution
// does not own append afterwards. Menu queries never add section headings, so
// the header text is presentation data only.
func Compose(titles map[string]string, descriptions map[string]string, extras []Entry) []Entry {
	rows := official(titles, descriptions)
	seen := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		seen[row.Name] = struct{}{}
	}
	for _, extra := range extras {
		if _, exists := seen[extra.Name]; exists {
			continue
		}
		seen[extra.Name] = struct{}{}
		rows = append(rows, extra)
	}
	return rows
}

// Filter hides entries that do not match a case-insensitive substring of their
// title, alias or description; an empty query keeps every row reachable.
func Filter(rows []Entry, query string) []Entry {
	if query == "" {
		return rows
	}
	lowered := make([]rune, 0, len(query))
	for _, r := range query {
		lowered = append(lowered, lowerRune(r))
	}
	matched := make([]Entry, 0, len(rows))
	for _, row := range rows {
		if containsFold(row.Title, lowered) || containsFold(row.Alias, lowered) || containsFold(row.Description, lowered) {
			matched = append(matched, row)
		}
	}
	return matched
}

func lowerRune(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return r + ('a' - 'A')
	}
	return r
}

func containsFold(haystack string, needle []rune) bool {
	if len(needle) == 0 || haystack == "" {
		return false
	}
	runes := []rune(haystack)
	for i := 0; i+len(needle) <= len(runes); i++ {
		ok := true
		for j := range needle {
			if lowerRune(runes[i+j]) != needle[j] {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}
