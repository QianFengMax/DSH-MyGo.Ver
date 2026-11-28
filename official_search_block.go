package main

import (
	"encoding/json"
	"strings"

	"github.com/egoist/mygo/ui"
)

// 官方：packages/client/ui-primitives/src/SearchBlock.tsx:177-281 与
// SearchBlock.module.css:1-114；渲染位 ui-tool/src/client/tool/components/
// ToolRow.tsx:392-407（maxLines=CHAT_SEARCH_MAX_LINES，search-card-model.ts:12
// 取 8）。grep 的 matches 形状与 glob 的 paths 形状来自
// fs/tool-fs-search/src/presentation.ts:54-162，客户端窄化在
// search-card-model.ts:22-99。
const (
	searchCardRadius     = float32(16)
	searchCardHeaderPadV = float32(9)
	searchCardHeaderPadH = float32(14)
	searchCardHeaderGap  = float32(12)
	searchCardHeaderSize = float32(13)
	searchCardHeaderLine = float32(20)
	searchCardBodyPadTop = float32(8)
	searchCardBodyPadBot = float32(12)
	searchCardBodyPadEnd = float32(14)
	searchCardRowPadLeft = float32(14)
	searchCardFileGap    = float32(8)
	searchCardLineHeight = float32(22)
	searchCardEmptyPadV  = float32(12)
	searchCardEmptyPadH  = float32(14)
	searchCardMaxLines   = 8
)

// searchCardMatch is SearchBlockLineMatch (SearchBlock.tsx:15-20).
type searchCardMatch struct {
	LineNumber int    `json:"lineNumber"`
	Line       string `json:"line"`
}

// searchCardFile is SearchFileGroup (SearchBlock.tsx:23-28).
type searchCardFile struct {
	Path    string            `json:"path"`
	Matches []searchCardMatch `json:"matches"`
}

// searchCardModel is SearchBlockProps' two shapes after validation
// (SearchBlock.tsx:63-77).
type searchCardModel struct {
	Kind      string // "matches" (grep) or "paths" (glob)
	Files     []searchCardFile
	Paths     []string
	Truncated bool
	Total     int
	Recovery  string
}

// searchCardCallKind reports the tool's search shape, validating the arguments
// like search-card-model.ts:22-47.
func searchCardCallKind(tool *toolRecord) string {
	name := shortToolName(tool.Name)
	if (name != "grep" && name != "glob") || tool.Status != "done" {
		return ""
	}
	var args struct {
		Pattern *string `json:"pattern"`
		Path    *string `json:"path"`
		Include *string `json:"include"`
	}
	if json.Unmarshal(tool.Args, &args) != nil || args.Pattern == nil {
		return ""
	}
	if name == "grep" && *args.Pattern == "" {
		return ""
	}
	if name == "glob" && strings.TrimSpace(*args.Pattern) == "" {
		return ""
	}
	if args.Path != nil && strings.TrimSpace(*args.Path) == "" {
		return ""
	}
	if name == "grep" && args.Include != nil && *args.Include != "" && !searchCardValidInclude(*args.Include) {
		return ""
	}
	return name
}

// searchCardValidInclude is validInclude: a single glob, not a negated one and
// not a comma list (search-card-model.ts:38-47).
func searchCardValidInclude(include string) bool {
	if strings.TrimSpace(include) == "" || strings.HasPrefix(include, "!") {
		return false
	}
	depth := 0
	for _, character := range include {
		switch character {
		case '{':
			depth++
		case '}':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				return false
			}
		}
	}
	return true
}

// searchCardModelOf derives a settled root grep/glob card from the persisted
// metadata, declining to the generic card on any malformed field
// (search-card-model.ts:82-99).
func searchCardModelOf(tool *toolRecord) (searchCardModel, bool) {
	kind := searchCardCallKind(tool)
	if kind == "" || len(tool.Meta) == 0 {
		return searchCardModel{}, false
	}
	var meta struct {
		Truncated *bool             `json:"truncated"`
		Total     *float64          `json:"total"`
		Shape     *string           `json:"shape"`
		Files     *[]searchCardFile `json:"files"`
		Paths     *[]string         `json:"paths"`
	}
	if json.Unmarshal(tool.Meta, &meta) != nil || meta.Truncated == nil || meta.Total == nil ||
		!readCardInteger(*meta.Total) || *meta.Total < 0 || meta.Shape == nil {
		return searchCardModel{}, false
	}
	model := searchCardModel{Truncated: *meta.Truncated, Total: int(*meta.Total)}
	switch kind {
	case "grep":
		if *meta.Shape != "matches" || meta.Files == nil {
			return searchCardModel{}, false
		}
		model.Kind = "matches"
		model.Files = make([]searchCardFile, 0, len(*meta.Files))
		for _, file := range *meta.Files {
			for _, match := range file.Matches {
				if match.LineNumber < 1 {
					return searchCardModel{}, false
				}
			}
			model.Files = append(model.Files, searchCardFile{Path: file.Path, Matches: file.Matches})
		}
	default:
		if *meta.Shape != "paths" || meta.Paths == nil {
			return searchCardModel{}, false
		}
		model.Kind = "paths"
		model.Paths = append([]string(nil), (*meta.Paths)...)
	}
	// A capped result's recovery locator lives only in the result text
	// (search-card-model.ts:91).
	if model.Truncated {
		if blocks, ok := toolResultContent(tool.Result); ok {
			model.Recovery = toolResultText(blocks)
		}
	}
	return model, true
}

// searchToolDetails draws the search card and its recovery footer, or declines
// so the caller keeps the generic body.
func (a *desktop) searchToolDetails(c *ui.Context, tool *toolRecord) bool {
	model, ok := searchCardModelOf(tool)
	if !ok {
		return false
	}
	a.searchCardBody(c, model)
	if model.Recovery != "" {
		// .searchRecovery: the capped result's locator below the card
		// (ToolRow.module.css:337-343, ToolRow.tsx:401-405).
		ui.Row(c).FillWidth().Margin(4, 0, 4, 4).Children(func() {
			appText(c, model.Recovery).FontSize(13).FixedLineHeight(20).
				TextColor(toolCardTertiary(c.Theme().Dark)).Wrap()
		})
	}
	return true
}

// searchRow is one flattened render row (SearchBlock.tsx:86-89): a file header
// costs one capped row exactly as a match line or a path does.
type searchRow struct {
	kind       string // "file", "match" or "path"
	path       string
	count      int
	index      int
	collapsed  bool
	lineNumber int
	line       string
	fileIndex  int
}

// searchCardRows flattens the card's shape, dropping a collapsed file group's
// match rows (SearchBlock.tsx:143-155).
func searchCardRows(model searchCardModel, collapsed map[int]bool) []searchRow {
	if model.Kind == "paths" {
		rows := make([]searchRow, 0, len(model.Paths))
		for _, path := range model.Paths {
			rows = append(rows, searchRow{kind: "path", path: path})
		}
		return rows
	}
	var rows []searchRow
	for index, file := range model.Files {
		isCollapsed := collapsed[index]
		rows = append(rows, searchRow{
			kind: "file", path: file.Path, count: len(file.Matches), index: index, collapsed: isCollapsed,
		})
		if isCollapsed {
			continue
		}
		for _, match := range file.Matches {
			rows = append(rows, searchRow{
				kind: "match", lineNumber: match.LineNumber, line: match.Line, fileIndex: index,
			})
		}
	}
	return rows
}

// searchCardShown is shownCount: the retained result count the summary reports
// against the pre-cap total (SearchBlock.tsx:112-116).
func searchCardShown(model searchCardModel) int {
	if model.Kind == "paths" {
		return len(model.Paths)
	}
	shown := 0
	for _, file := range model.Files {
		shown += len(file.Matches)
	}
	return shown
}

// searchCardSummary is summaryText with the official copy
// (primitive-labels.ts:76-93, ui-conversation/src/client/locales.ts:371-378,
// :778-785).
func searchCardSummary(c *ui.Context, model searchCardModel) string {
	shown := searchCardShown(model)
	if model.Kind == "paths" {
		if model.Truncated {
			return toolCardFormat(officialText(c, "显示 {shown} / 共 {total} 个路径"),
				map[string]any{"shown": shown, "total": model.Total})
		}
		return toolCardFormat(officialText(c, "{shown} 个路径"), map[string]any{"shown": shown})
	}
	files := len(model.Files)
	if model.Truncated {
		return toolCardFormat(officialText(c, "显示 {shown} / 共 {total} 处匹配 · {files} 个文件"),
			map[string]any{"shown": shown, "total": model.Total, "files": files})
	}
	return toolCardFormat(officialText(c, "{shown} 处匹配 · {files} 个文件"),
		map[string]any{"shown": shown, "files": files})
}

// searchCardCopyText is the clipboard form: the whole structured result,
// regardless of the cap or collapsed groups (SearchBlock.tsx:98-103).
func searchCardCopyText(model searchCardModel) string {
	if model.Kind == "paths" {
		return strings.Join(model.Paths, "\n")
	}
	files := make([]string, 0, len(model.Files))
	for _, file := range model.Files {
		lines := make([]string, 0, len(file.Matches)+1)
		lines = append(lines, file.Path)
		for _, match := range file.Matches {
			lines = append(lines, toolCardNumberText(match.LineNumber)+": "+match.Line)
		}
		files = append(files, strings.Join(lines, "\n"))
	}
	return strings.Join(files, "\n\n")
}

// searchCardBody is SearchBlock: the banner summary and copy control over the
// grouped matches or flat path list (SearchBlock.tsx:243-281).
func (a *desktop) searchCardBody(c *ui.Context, model searchCardModel) {
	dark := c.Theme().Dark
	fonts := a.chatFonts()
	codeLine := toolCardCodeLine(fonts.codeSize)
	rowHeight := max(searchCardLineHeight, codeLine)
	root := ui.Column(c).FillWidth().Margin(4, 0, 4, 4).Clip().Radius(searchCardRadius).
		Background(officialCodeBlockSurface(dark)).TextColor(c.Theme().Text)
	expanded := ui.Local(root, "search-expanded", func() bool { return false })
	collapsed := ui.Local(root, "search-collapsed", func() map[int]bool { return map[int]bool{} })
	rows := searchCardRows(model, *collapsed)
	empty := len(rows) == 0
	root.Children(func() {
		ui.Row(c).FillWidth().Padding(searchCardHeaderPadV, searchCardHeaderPadH).Gap(searchCardHeaderGap).
			AlignItems(ui.Center).Background(officialCodeBlockBanner(dark)).Children(func() {
			appText(c, searchCardSummary(c, model)).Font(fonts.textFamily).
				FontSize(searchCardHeaderSize).FixedLineHeight(searchCardHeaderLine).
				TextColor(toolCardSecondary(dark)).SingleLine().Grow(1).MinWidth(0)
			if !empty {
				a.toolCardCopyTextButton(c, searchCardCopyText(model))
			}
		})
		if empty {
			// .empty: the placeholder in the code font's tertiary tone, no copy
			// control (SearchBlock.tsx:253-254, SearchBlock.module.css:110-114).
			ui.Row(c).FillWidth().Padding(searchCardEmptyPadV, searchCardEmptyPadH).Children(func() {
				appText(c, officialText(c, "无结果")).Font(fonts.codeFamily).FontSize(fonts.codeSize).
					FixedLineHeight(codeLine).TextColor(toolCardTertiary(dark))
			})
			return
		}
		body := ui.ScrollHorizontal(c).FillWidth()
		body.Children(func() {
			column := ui.Column(c).Shrink(0).
				Padding(searchCardBodyPadTop, searchCardBodyPadEnd, searchCardBodyPadBot, 0)
			column.Children(func() {
				hidden := len(rows) - searchCardMaxLines
				capped := hidden > 0 && !*expanded
				head := len(rows)
				tailStart := 0
				if capped {
					head = (searchCardMaxLines + 1) / 2
					tailStart = len(rows) - (searchCardMaxLines - head)
				}
				for i := 0; i < head; i++ {
					a.searchCardRow(c, rows[i], fonts, codeLine, rowHeight, dark, *collapsed)
				}
				if hidden > 0 {
					a.searchCardFold(c, hidden, expanded, fonts, codeLine, dark)
				}
				if !capped {
					return
				}
				// When the tail slice begins inside a file's matches, its header
				// sits above the cut; restore it as one of the tail's rows so the
				// visible rows hold at maxLines and `hidden` stays exact
				// (SearchBlock.tsx:201-218).
				tail := rows[tailStart:]
				if tailLead := tail[0]; tailLead.kind == "match" && !searchCardHeadHasFile(rows[:head], tailLead.fileIndex) {
					for _, row := range rows {
						if row.kind == "file" && row.index == tailLead.fileIndex {
							a.searchCardRow(c, row, fonts, codeLine, rowHeight, dark, *collapsed)
							break
						}
					}
					tail = tail[1:]
				}
				for _, row := range tail {
					a.searchCardRow(c, row, fonts, codeLine, rowHeight, dark, *collapsed)
				}
			})
		})
	})
}

// searchCardHeadHasFile reports whether the head slice already carries the
// group's file header (SearchBlock.tsx:208-212).
func searchCardHeadHasFile(head []searchRow, fileIndex int) bool {
	for _, row := range head {
		if row.kind == "file" && row.index == fileIndex {
			return true
		}
	}
	return false
}

// searchCardRow draws one flattened row: a path line, a file header, or a
// line-numbered match (SearchBlock.tsx:220-241).
func (a *desktop) searchCardRow(c *ui.Context, row searchRow, fonts chatFontPreferences, codeLine, rowHeight float32, dark bool, collapsed map[int]bool) {
	switch row.kind {
	case "path":
		ui.Row(c).Shrink(0).Height(rowHeight).Padding(0, 0, 0, searchCardRowPadLeft).Children(func() {
			appText(c, row.path).Font(fonts.codeFamily).FontSize(fonts.codeSize).
				FixedLineHeight(codeLine).TextColor(c.Theme().Text).NoWrap().PreserveSpaces().Selectable()
		})
	case "match":
		ui.Row(c).Shrink(0).Height(rowHeight).Padding(0, 0, 0, searchCardRowPadLeft).Children(func() {
			ui.RichText(c,
				ui.Span{Text: toolCardNumberText(row.lineNumber) + ": ", Color: toolCardTertiary(dark)},
				ui.Span{Text: row.line, Color: c.Theme().Text},
			).Font(fonts.codeFamily).FontSize(fonts.codeSize).FixedLineHeight(codeLine).
				NoWrap().PreserveSpaces().Selectable()
		})
	default:
		// .fileHeader: the bold path and its match count are the whole row and
		// the collapse control (SearchBlock.tsx:230-241,
		// SearchBlock.module.css:64-90).
		button := ui.ButtonBase(c).Row().FillWidth().Height(rowHeight).Padding(0, searchCardRowPadLeft).
			Gap(searchCardFileGap).AlignItems(ui.Baseline).Label(row.path).Cursor(ui.CursorPointer)
		button.Children(func() {
			appText(c, row.path).Font(fonts.codeFamily).FontSize(fonts.codeSize).FontWeight(600).
				FixedLineHeight(codeLine).TextColor(c.Theme().Text).NoWrap().PreserveSpaces()
			appText(c, toolCardNumberText(row.count)).Font(fonts.codeFamily).FontSize(fonts.codeSize).
				FixedLineHeight(codeLine).TextColor(toolCardTertiary(dark)).Shrink(0)
		})
		if button.Clicked() {
			index := row.index
			collapsed[index] = !collapsed[index]
			if !collapsed[index] {
				delete(collapsed, index)
			}
		}
	}
}

// searchCardFold is the head-tail FoldToggle (SearchBlock.tsx:260-270,
// SearchBlock.module.css:92-108).
func (a *desktop) searchCardFold(c *ui.Context, hidden int, expanded *bool, fonts chatFontPreferences, codeLine float32, dark bool) {
	label := toolCardFormat(officialText(c, "… 其余 {count} 行"), map[string]any{"count": hidden})
	aria := toolCardFormat(officialText(c, "展开其余 {count} 行结果"), map[string]any{"count": hidden})
	if *expanded {
		label = toolCardCollapse(c)
		aria = officialText(c, "收起结果")
	}
	button := ui.ButtonBase(c).FillWidth().Padding(0, searchCardRowPadLeft).Label(aria).
		Cursor(ui.CursorPointer)
	color := toolCardTertiary(dark)
	if button.Hovered() {
		color = toolCardSecondary(dark)
	}
	button.Children(func() {
		appText(c, label).Font(fonts.codeFamily).FontSize(fonts.codeSize).
			FixedLineHeight(codeLine).TextColor(color)
	})
	if button.Clicked() {
		*expanded = !*expanded
	}
}
