package workflowui

// Skill is one `skills/list` catalog entry: the invocation-neutral summary the
// host skill registry publishes (`SkillSummary`,
// packages/skill/skill/src/index.ts:59-77), as ui-skill consumes it
// (ui-skill/src/client/index.ts:171-184).
type Skill struct {
	// Name is the skill name without its leading slash; it is the identity the
	// `/` menu matches and the `/name` reference resolves.
	Name string
	// Description is the row's secondary text.
	Description string
	// Path is the provider-supplied file a reference preview opens; empty means
	// the skill has no file preview (it stays invocable).
	Path string
	// Source is the discovery bucket that produced the winning skill
	// (`project-dsh`, `user-agents`, `bundled`, …). The catalog carries it; no
	// ui-skill surface renders it (see WIRING.md).
	Source string
	// Provider is the provider that owns the skill body.
	Provider string
	// ModelInvocable is whether model-facing catalogs include the skill. A false
	// value is what the `/` menu marks 「仅用户」.
	ModelInvocable bool
	// UserInvocable is whether human-facing command catalogs include the skill.
	UserInvocable bool
}

// Catalog is one session's settled `skills/list` result.
//
// The official source caches one fetch per Session, single-flights concurrent
// readers, and invalidates on preset change, plugin-manager change, connection
// reset and disposal (ui-skill/src/client/index.ts:96-161). That fetch is host
// transport, so this type models what the settled list answers; the caller owns
// the cache lifetime and re-creates a Catalog when the host list changes.
type Catalog struct {
	skills []Skill
}

// NewCatalog returns a catalog over the host-ordered skill list. The list is
// copied; later mutation of the argument does not affect the catalog.
func NewCatalog(skills []Skill) *Catalog {
	return &Catalog{skills: append([]Skill(nil), skills...)}
}

// Skills returns the catalog in host order, which candidate ties keep
// (ui-skill/src/client/index.ts:177).
func (c *Catalog) Skills() []Skill {
	if c == nil {
		return nil
	}
	return append([]Skill(nil), c.skills...)
}

// Candidate is one row this source offers to the `/` menu
// (ui-skill/src/client/index.ts:176-183).
type Candidate struct {
	// Name is the skill name without its leading slash.
	Name string
	// Description is the menu's only secondary text: the skill description,
	// prefixed with the user-only marker when the model cannot invoke it.
	Description string
}

// Candidates returns the `/` menu rows for one query
// (ui-skill/src/client/index.ts:171-184).
//
// A subagent-addressed session resolves no candidates: the existing skill RPC
// requires an attached session, and viewing persisted child history must not
// activate it. The query filters and ranks through the shared text-search rule
// over names only, so descriptions never match
// (ui-skill/README.md:32).
func (c *Catalog) Candidates(query string, subagentAddressed bool, copy Copy) []Candidate {
	if subagentAddressed || c == nil {
		return nil
	}
	ranked := rankSkills(c.skills, query)
	candidates := make([]Candidate, 0, len(ranked))
	for _, skill := range ranked {
		description := skill.Description
		if !skill.ModelInvocable {
			description = copy.SkillUserOnly + " · " + skill.Description
		}
		candidates = append(candidates, Candidate{Name: skill.Name, Description: description})
	}
	return candidates
}

// Lexicon returns the catalog names for draft highlighting
// (ui-skill/src/client/index.ts:191-193). A caller reads it only after the
// catalog settled; an unsettled catalog reports no names.
func (c *Catalog) Lexicon() []string {
	if c == nil || len(c.skills) == 0 {
		return nil
	}
	names := make([]string, 0, len(c.skills))
	for _, skill := range c.skills {
		names = append(names, skill.Name)
	}
	return names
}

// Find returns the catalog entry with this name.
func (c *Catalog) Find(name string) (Skill, bool) {
	if c == nil {
		return Skill{}, false
	}
	for _, skill := range c.skills {
		if skill.Name == name {
			return skill, true
		}
	}
	return Skill{}, false
}

// PreviewPath resolves a `/name` reference to the provider-supplied file the
// right Sidebar should open (ui-skill/src/client/index.ts:204-212).
//
// ok is false for an unknown name and for a skill without a path: the chip then
// stays a plain label (README.md:40, "Skills without a file path remain
// invocable but have no file preview").
func (c *Catalog) PreviewPath(ref string) (string, bool) {
	if c == nil {
		return "", false
	}
	for _, skill := range c.skills {
		if "/"+skill.Name != ref {
			continue
		}
		if skill.Path == "" {
			return "", false
		}
		return skill.Path, true
	}
	return "", false
}

// PickText is the literal text a menu pick lands
// (ui-skill/src/client/index.ts:223-232): the prompt ships the same literal, so
// determinism lives host-side.
func PickText(name string) string {
	return "/" + name + " "
}
