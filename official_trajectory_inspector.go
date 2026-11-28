package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const trajectoryTreePageSize = 20

type trajectoryTreeState struct {
	expanded map[string]bool
	pages    map[string]int
	wrap     bool
}

func trajectoryDecodeJSON(raw json.RawMessage) (any, bool) {
	var value any
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	if decoder.Decode(&value) != nil {
		return nil, false
	}
	return value, true
}

func trajectoryJSONBytes(value any) json.RawMessage {
	raw, _ := json.Marshal(value)
	return raw
}

func (a *desktop) trajectoryJSONTree(c *ui.Context, state *trajectoryViewState, key string, raw json.RawMessage, empty string) {
	value, valid := trajectoryDecodeJSON(raw)
	if !valid {
		a.trajectoryCodeBlock(c, string(raw), empty)
		return
	}
	if state.trees == nil {
		state.trees = map[string]*trajectoryTreeState{}
	}
	tree := state.trees[key]
	if tree == nil {
		tree = &trajectoryTreeState{expanded: map[string]bool{"": true}, pages: map[string]int{}, wrap: true}
		state.trees[key] = tree
	}
	ui.Row(c).FillWidth().Gap(8).Children(func() {
		label := officialStreamText(c, "折叠检查树", "Collapse tree")
		if !tree.expanded[""] {
			label = officialStreamText(c, "展开检查树", "Expand tree")
		}
		b := ui.ButtonBase(c).Height(24).Padding(0, 6).Label(label).Cursor(ui.CursorPointer)
		b.Children(func() { small(c, label).FontSize(11) })
		if b.Clicked() {
			tree.expanded[""] = !tree.expanded[""]
			c.Invalidate()
		}
		wrap := officialStreamText(c, "字符串换行", "Wrap strings")
		if !tree.wrap {
			wrap = officialStreamText(c, "字符串单行", "Single-line strings")
		}
		w := ui.ButtonBase(c).Height(24).Padding(0, 6).Label(wrap).Cursor(ui.CursorPointer)
		w.Children(func() { small(c, wrap).FontSize(11) })
		if w.Clicked() {
			tree.wrap = !tree.wrap
			c.Invalidate()
		}
	})
	ui.Column(c.Key(key)).FillWidth().Padding(6).Radius(6).Background(surfaceMenu(c.Theme().Dark)).Children(func() {
		a.trajectoryJSONNode(c, tree, value, "$", "", 0)
	})
}

func trajectoryTreeChildren(value any) ([]string, []any) {
	switch v := value.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		values := make([]any, len(keys))
		for i, key := range keys {
			values[i] = v[key]
		}
		return keys, values
	case []any:
		keys := make([]string, len(v))
		for i := range v {
			keys[i] = strconv.Itoa(i)
		}
		return keys, v
	}
	return nil, nil
}

func (a *desktop) trajectoryJSONNode(c *ui.Context, tree *trajectoryTreeState, value any, name, path string, depth int) {
	keys, values := trajectoryTreeChildren(value)
	_, object := value.(map[string]any)
	_, array := value.([]any)
	if object || array {
		suffix := fmt.Sprintf("{%d}", len(keys))
		if array {
			suffix = fmt.Sprintf("[%d]", len(keys))
		}
		open := tree.expanded[path]
		label := name + " " + suffix
		node := ui.ButtonBase(c.Key(path+":node")).Row().FillWidth().MinHeight(24).Padding(0, 0, 0, float32(min(depth, 10)*10)).Gap(4).
			Label(label).Cursor(ui.CursorPointer)
		node.Children(func() {
			icon := "chevron-right-outline-regular"
			if open {
				icon = "chevron-down-outline-regular"
			}
			glyph(c, icon, 10).TextColor(c.Theme().TextMuted)
			appText(c, label).Font(a.chatFonts().codeFamily).FontSize(11).FixedLineHeight(18).Grow(1).MinWidth(0).MaxLines(1)
		})
		if node.Clicked() {
			tree.expanded[path] = !open
			c.Invalidate()
		}
		if !open {
			return
		}
		page := tree.pages[path]
		pages := max(1, (len(keys)+trajectoryTreePageSize-1)/trajectoryTreePageSize)
		if page >= pages {
			page = pages - 1
			tree.pages[path] = page
		}
		begin, end := page*trajectoryTreePageSize, min(len(keys), (page+1)*trajectoryTreePageSize)
		for i := begin; i < end; i++ {
			childPath := path + "/" + strings.ReplaceAll(strings.ReplaceAll(keys[i], "~", "~0"), "/", "~1")
			a.trajectoryJSONNode(c, tree, values[i], keys[i], childPath, depth+1)
		}
		if pages > 1 {
			ui.Row(c).FillWidth().Gap(6).Padding(0, 0, 0, float32(min(depth+1, 10)*10)).Children(func() {
				small(c, fmt.Sprintf("%d–%d / %d", begin+1, end, len(keys))).FontSize(10)
				for _, delta := range []int{-1, 1} {
					target := page + delta
					if target < 0 || target >= pages {
						continue
					}
					label := officialStreamText(c, "下一页", "Next page")
					if delta < 0 {
						label = officialStreamText(c, "上一页", "Previous page")
					}
					b := ui.ButtonBase(c.Key(path+label)).Height(24).Padding(0, 4).Label(label + " " + name).Cursor(ui.CursorPointer)
					b.Children(func() { small(c, label).FontSize(11) })
					if b.Clicked() {
						tree.pages[path] = target
						c.Invalidate()
					}
				}
			})
		}
		return
	}
	raw := string(trajectoryJSONBytes(value))
	long := len([]rune(raw)) > 240
	expanded := tree.expanded[path]
	if long && !expanded {
		raw = string([]rune(raw)[:240]) + "…"
	}
	ui.Column(c).FillWidth().Padding(0, 0, 0, float32(min(depth, 10)*10)).Children(func() {
		text := appText(c, name+": "+raw).FillWidth().Font(a.chatFonts().codeFamily).FontSize(11).FixedLineHeight(18).Selectable()
		if !tree.wrap {
			text.SingleLine()
		}
		if long {
			label := officialStreamText(c, "展开字符串", "Expand string")
			if expanded {
				label = officialStreamText(c, "收起字符串", "Collapse string")
			}
			b := ui.ButtonBase(c.Key(path + ":string")).Height(24).Label(label + " " + name).Cursor(ui.CursorPointer)
			b.Children(func() { small(c, label).FontSize(11) })
			if b.Clicked() {
				tree.expanded[path] = !expanded
				c.Invalidate()
			}
		}
	})
}

type trajectoryJSONChange struct {
	Path   string `json:"path"`
	Change string `json:"change"`
	Before any    `json:"before,omitempty"`
	After  any    `json:"after,omitempty"`
}

func trajectoryJSONDiff(before, after json.RawMessage) json.RawMessage {
	left, lok := trajectoryDecodeJSON(before)
	right, rok := trajectoryDecodeJSON(after)
	if !lok || !rok {
		return nil
	}
	changes := []trajectoryJSONChange{}
	var visit func(any, any, string)
	visit = func(a, b any, path string) {
		if reflect.DeepEqual(a, b) {
			return
		}
		am, aok := a.(map[string]any)
		bm, bok := b.(map[string]any)
		if aok && bok {
			keys := map[string]bool{}
			for k := range am {
				keys[k] = true
			}
			for k := range bm {
				keys[k] = true
			}
			ordered := []string{}
			for k := range keys {
				ordered = append(ordered, k)
			}
			sort.Strings(ordered)
			for _, k := range ordered {
				av, hasA := am[k]
				bv, hasB := bm[k]
				child := path + "/" + strings.ReplaceAll(strings.ReplaceAll(k, "~", "~0"), "/", "~1")
				if !hasA {
					changes = append(changes, trajectoryJSONChange{Path: child, Change: "added", After: bv})
				} else if !hasB {
					changes = append(changes, trajectoryJSONChange{Path: child, Change: "removed", Before: av})
				} else {
					visit(av, bv, child)
				}
			}
			return
		}
		aa, aok := a.([]any)
		ba, bok := b.([]any)
		if aok && bok {
			for i := 0; i < max(len(aa), len(ba)); i++ {
				child := path + "/" + strconv.Itoa(i)
				if i >= len(aa) {
					changes = append(changes, trajectoryJSONChange{Path: child, Change: "added", After: ba[i]})
				} else if i >= len(ba) {
					changes = append(changes, trajectoryJSONChange{Path: child, Change: "removed", Before: aa[i]})
				} else {
					visit(aa[i], ba[i], child)
				}
			}
			return
		}
		changes = append(changes, trajectoryJSONChange{Path: path, Change: "changed", Before: a, After: b})
	}
	visit(left, right, "")
	return trajectoryJSONBytes(changes)
}

func (a *desktop) trajectoryTimestampField(c *ui.Context, state *trajectoryViewState, label string, at int64, known bool) {
	if !known {
		trajectoryDetailField(c, label, "—")
		return
	}
	value := time.UnixMilli(at).Format("2006-01-02 15:04:05.000")
	tip := officialStreamText(c, "显示 Unix 时间戳", "Show Unix timestamp")
	if state.timeUnix {
		value = fmt.Sprintf("%.3f", float64(at)/1000)
		tip = officialStreamText(c, "显示本地时间", "Show local time")
	}
	ui.Row(c).FillWidth().Gap(8).Children(func() {
		small(c, label).Width(84).FontSize(11).Shrink(0)
		b := ui.ButtonBase(c).Grow(1).MinWidth(0).MinHeight(24).Label(tip).Tooltip(tip).Cursor(ui.CursorPointer)
		b.Children(func() { appText(c, value).FontSize(11).FixedLineHeight(18).FillWidth() })
		if b.Clicked() {
			state.timeUnix = !state.timeUnix
			c.Invalidate()
		}
	})
}

func (a *desktop) trajectoryInspectionTabs(c *ui.Context, state *trajectoryViewState, row trajectoryDisplayRow) {
	tabs := []struct{ id, label string }{{"raw", officialStreamText(c, "原始事件", "Raw event")}}
	if row.event.message.Tool != nil {
		tabs = append(tabs, struct{ id, label string }{"schema", "Schema"})
	}
	tabs = append(tabs, struct{ id, label string }{"diff", officialStreamText(c, "差异", "Diff")})
	active := state.inspectorTab
	available := false
	for _, tab := range tabs {
		if tab.id == active {
			available = true
			break
		}
	}
	if !available {
		active = "raw"
		state.inspectorTab = active
	}
	ui.Row(c).FillWidth().Gap(6).Children(func() {
		for _, tab := range tabs {
			b := ui.ButtonBase(c).Height(26).Padding(0, 6).Radius(5).Label(tab.label).Cursor(ui.CursorPointer)
			if tab.id == active {
				b.Background(c.Theme().Accent.Alpha(.12))
			}
			b.Children(func() { appText(c, tab.label).FontSize(11).FixedLineHeight(24) })
			if b.Clicked() {
				state.inspectorTab = tab.id
				c.Invalidate()
			}
		}
	})
	key := row.key + ":" + active
	switch active {
	case "schema":
		tool := row.event.message.Tool
		if tool == nil {
			return
		}
		if schema := trajectoryRecordedSchema(row.event.request, tool.Name); len(schema) > 0 {
			a.trajectoryJSONTree(c, state, key, schema, "—")
			return
		}
		a.ensureToolSchema(tool.Name)
		switch {
		case len(a.toolSchemas[tool.Name]) > 0:
			a.trajectoryJSONTree(c, state, key, a.toolSchemas[tool.Name], "—")
		case a.toolSchemaLoading[tool.Name]:
			small(c, officialStreamText(c, "正在读取工具 Schema…", "Loading tool schema…")).FontSize(11)
		case a.toolSchemaError[tool.Name] != "":
			small(c, a.toolSchemaError[tool.Name]).FontSize(11).TextColor(c.Theme().Danger)
		default:
			small(c, officialStreamText(c, "当前运行时没有提供此工具的 Schema", "The current runtime provides no schema for this tool")).FontSize(11)
		}
	case "diff":
		if tool := row.event.message.Tool; tool != nil {
			if len(tool.Diffs) > 0 {
				a.trajectoryJSONTree(c, state, key, trajectoryJSONBytes(tool.Diffs), "—")
			} else {
				a.trajectoryCodeBlock(c, trajectoryDiffText(c, tool), officialStreamText(c, "此调用没有记录差异", "This call recorded no diff"))
			}
		} else if request := row.event.request; request != nil && len(request.previous) > 0 {
			a.trajectoryJSONTree(c, state, key, trajectoryJSONDiff(request.previous, request.prompt), "—")
		} else {
			small(c, officialStreamText(c, "没有可比较的前一请求", "No preceding request to compare")).FontSize(11)
		}
	default:
		if len(row.event.raw) == 0 {
			small(c, officialStreamText(c, "展示投影（未捕获原始事件）", "Display projection (raw event not captured)")).FontSize(10)
		}
		a.trajectoryJSONTree(c, state, key, json.RawMessage(trajectoryEventRaw(row.event)), "—")
	}
}

func trajectoryRecordedSchema(request *trajectoryRequestRecord, name string) json.RawMessage {
	if request == nil {
		return nil
	}
	var prompt struct {
		Tools []struct {
			Name        string          `json:"name"`
			Description string          `json:"description"`
			Parameters  json.RawMessage `json:"parameters"`
		} `json:"tools"`
	}
	if json.Unmarshal(request.prompt, &prompt) != nil {
		return nil
	}
	for _, tool := range prompt.Tools {
		if tool.Name == name {
			return trajectoryJSONBytes(tool)
		}
	}
	return nil
}
