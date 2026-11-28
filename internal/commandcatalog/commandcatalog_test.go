package commandcatalog

import "testing"

func zhTitles() map[string]string {
	return map[string]string{
		"file": "文件", "goal": "目标", "plan": "计划", "feedback": "反馈",
		"compact": "压缩", "permission": "权限", "model": "模型", "export": "下载日志",
	}
}

func zhDescriptions() map[string]string {
	return map[string]string{
		"goal": "设置或查看长期任务目标", "permission": "切换权限预设（沙箱模式与审批策略）",
		"model": "选择本会话使用的模型",
	}
}

// The official composition is Add (File, Goal, Plan, Feedback) then Commands
// (Compact, Permission, Model, Export) in usage order.
func TestCompositionMatchesOfficialSections(t *testing.T) {
	rows := Compose(zhTitles(), zhDescriptions(), nil)
	want := []struct {
		name    string
		section Section
	}{
		{"file", SectionAdd}, {"goal", SectionAdd}, {"plan", SectionAdd}, {"feedback", SectionAdd},
		{"compact", SectionCommands}, {"permission", SectionCommands}, {"model", SectionCommands}, {"export", SectionCommands},
	}
	if len(rows) != len(want) {
		t.Fatalf("rows = %d, want %d", len(rows), len(want))
	}
	for i, expected := range want {
		if rows[i].Name != expected.name || rows[i].Section != expected.section {
			t.Fatalf("row %d = %s/%s, want %s/%s", i, rows[i].Name, rows[i].Section, expected.name, expected.section)
		}
	}
}

// A row shows the command name as an alias only when the localized title
// differs from it, which is why the menu reads 「文件 file」.
func TestAliasOnlyWhenTitleDiffers(t *testing.T) {
	titles := map[string]string{"file": "文件", "goal": "goal"}
	rows := Compose(titles, nil, nil)
	if rows[0].Alias != "file" {
		t.Fatalf("file alias = %q", rows[0].Alias)
	}
	if rows[1].Alias != "" {
		t.Fatalf("goal alias = %q, want empty", rows[1].Alias)
	}
}

// Unknown contributions append after the built-in composition, keep their
// section, and never duplicate an existing name.
func TestContributionsAppendWithoutDuplicates(t *testing.T) {
	extras := []Entry{
		{Name: "file", Section: SectionAdd, Title: "文件"},
		{Name: "search", Section: SectionCommands, Title: "搜索"},
	}
	rows := Compose(zhTitles(), nil, extras)
	last := rows[len(rows)-1]
	if last.Name != "search" || last.Title != "搜索" {
		t.Fatalf("last row = %+v", last)
	}
	count := 0
	for _, row := range rows {
		if row.Name == "file" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("file appears %d times", count)
	}
}

// Filter matches title, alias and description case-insensitively and keeps
// order; an empty query keeps everything.
func TestFilterMatchesTitleAliasAndDescription(t *testing.T) {
	rows := Compose(zhTitles(), zhDescriptions(), nil)
	if got := Filter(rows, ""); len(got) != len(rows) {
		t.Fatalf("empty query dropped rows: %d", len(got))
	}
	if got := Filter(rows, "模型"); len(got) != 1 || got[0].Name != "model" {
		t.Fatalf("title filter = %+v", got)
	}
	if got := Filter(rows, "FILE"); len(got) != 1 || got[0].Name != "file" {
		t.Fatalf("alias filter = %+v", got)
	}
	if got := Filter(rows, "审批策略"); len(got) != 1 || got[0].Name != "permission" {
		t.Fatalf("description filter = %+v", got)
	}
	if got := Filter(rows, "zzz"); len(got) != 0 {
		t.Fatalf("no-match filter = %+v", got)
	}
}
