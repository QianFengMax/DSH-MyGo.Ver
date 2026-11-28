package main

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func saveToolcardEvidence(t *testing.T, view *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MYGO_TOOLCARDS_EVIDENCE")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, view.Image()); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestReadSyntaxPaintsOfficialTokenColors(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "light"
		keyword, stringColor, comment := ui.Hex("#d6336c"), ui.Hex("#2f9e44"), ui.Hex("#868e96")
		if dark {
			name = "dark"
			keyword, stringColor, comment = ui.Hex("#faa2c1"), ui.Hex("#69db7c"), ui.Hex("#adb5bd")
		}
		t.Run(name, func(t *testing.T) {
			model := readCardModel{Path: "syntax.ts", Lang: "ts", Offset: 1, TotalLines: 2, Lines: []readCardLine{{1, `const greeting = "hello world"; // a comment`}, {2, `return greeting;`}}}
			a := &desktop{}
			theme := *workbenchTheme
			theme.Dark = dark
			view := ui.NewTester(func(c *ui.Context) { c.SetTheme(&theme); a.readCardBody(c, model) }, 780, 300)
			view.SetDark(dark)
			view.Frame()
			pixels := view.Image()
			for token, want := range map[string]ui.Color{"keyword": keyword, "string": stringColor, "comment": comment} {
				count := 0
				for y := 0; y < pixels.Bounds().Dy(); y++ {
					for x := 0; x < pixels.Bounds().Dx(); x++ {
						if toolCardPixelsMatch(pixels.RGBAAt(x, y), want) {
							count++
						}
					}
				}
				if count < 3 {
					t.Errorf("%s read syntax paints %d %s pixels; expected visible official token color %+v", name, count, token, want)
				}
			}
			if !view.HasText(model.Lines[0].Text) {
				t.Fatalf("syntax rendering changed source: %v", view.Texts())
			}
			if err := view.Click("复制"); err != nil {
				t.Fatal(err)
			}
			if got := view.Clipboard(); got != model.Lines[0].Text+"\n"+model.Lines[1].Text {
				t.Fatalf("copy after highlighting = %q", got)
			}
			saveToolcardEvidence(t, view, "read-syntax-"+name)
		})
	}
}

func TestReadSyntaxRetainsMultilineGrammarAndPlainFallback(t *testing.T) {
	var state readHighlightState
	model := readCardModel{Lang: "ts", Lines: []readCardLine{{1, "/* opening comment"}, {2, "still in comment"}, {3, `*/ const text = "你好";`}}}
	spans := state.lines(model, false)
	if len(spans[1]) != 1 || spans[1][0].Color != ui.Hex("#868e96") {
		t.Fatalf("block comment lost state: %+v", spans[1])
	}
	for i, line := range model.Lines {
		var text strings.Builder
		for _, span := range spans[i] {
			text.WriteString(span.Text)
		}
		if text.String() != line.Text {
			t.Fatalf("line %d text = %q; want %q", i, text.String(), line.Text)
		}
	}
	model.Lang = "unknown-language"
	for _, line := range state.lines(model, false) {
		for _, span := range line {
			if span.Color != (ui.Color{}) {
				t.Fatalf("unknown language acquired syntax color: %+v", span)
			}
		}
	}
	model.Lang = "ts"
	model.Lines = []readCardLine{{1, "const changed = 42"}}
	if len(state.lines(model, true)) != 1 {
		t.Fatal("changed read window reused stale spans")
	}
}

func TestNestedReadEventsKeepParentAndGenericCard(t *testing.T) {
	fixture := readCardFixture(t)
	var tr transcript
	for i, typ := range []string{"tool/ptc-dispatch-start", "tool/ptc-dispatch"} {
		data := map[string]any{"rootCallId": "root", "parentCallId": "nested-parent", "subCallId": "nested-read", "name": "read", "arguments": fixture.Args}
		if i == 1 {
			data["content"], data["meta"], data["isError"] = fixture.Result, fixture.Meta, false
		}
		if !tr.applyDurable(toolCardJSON(t, map[string]any{"type": typ, "seq": i + 1, "data": data})) {
			t.Fatalf("event %s not consumed", typ)
		}
	}
	if len(tr.rows) != 1 {
		t.Fatalf("nested read produced %d rows", len(tr.rows))
	}
	tool := tr.rows[0].Tool
	if tool == nil || tool.Name != "read" || tool.ParentCallID != "nested-parent" || tool.Status != "done" || string(tool.Result) != string(fixture.Result) {
		t.Fatalf("nested result lost recorded data: %+v", tool)
	}
	view := cardView(t, &desktop{}, tool, nil)
	if !view.HasText("参数") || !view.HasText("输出") || view.HasText("显示 10 / 180 行") {
		t.Fatalf("nested read did not use generic view: %v", view.Texts())
	}
	saveToolcardEvidence(t, view, "nested-read-generic")
	var direct transcript
	direct.applyDurable(toolCardJSON(t, map[string]any{"type": "tool/call", "seq": 1, "data": map[string]any{"callId": "direct", "parentCallId": "root", "name": "read", "arguments": string(fixture.Args)}}))
	direct.applyDurable(toolCardJSON(t, map[string]any{"type": "tool/result", "seq": 2, "data": map[string]any{"message": map[string]any{"toolCallId": "direct", "content": fixture.Result}, "meta": fixture.Meta}}))
	if direct.rows[0].Tool.ParentCallID != "root" {
		t.Fatalf("regular result dropped parent: %+v", direct.rows[0].Tool)
	}
}

func TestNestedImageDispatchPreservesAttachmentSidecar(t *testing.T) {
	var tr transcript
	imagePath := filepath.Join(t.TempDir(), "local-shot.png")
	content := []map[string]any{{"type": "image", "attachment": map[string]any{"attachmentId": "image-id", "name": "shot.png", "mediaType": "image/png", "width": 640, "height": 480, "bytes": 2048}}}
	tr.applyDurable(toolCardJSON(t, map[string]any{"type": "tool/ptc-dispatch", "seq": 1, "nativeAttachmentPaths": map[string]string{"image-id/shot.png": imagePath}, "data": map[string]any{"rootCallId": "root", "parentCallId": "root", "subCallId": "nested-image", "name": "read_image", "arguments": map[string]string{"file_path": "shot.png"}, "content": content, "meta": map[string]string{"path": "shot.png"}}}))
	if len(tr.rows) != 1 || len(tr.rows[0].Attachments) != 1 {
		t.Fatalf("nested attachment missing: %+v", tr.rows)
	}
	attachment := tr.rows[0].Attachments[0]
	if attachment.ID != "image-id" || attachment.Path != imagePath {
		t.Fatalf("nested sidecar detached from image: %+v", attachment)
	}
	if _, specialized := readImageCardOf(tr.rows[0].Tool, tr.rows[0].Attachments); specialized {
		t.Fatal("nested image must keep generic card")
	}
}

func TestReadImageGalleryOpensAlreadyLoadedAttachment(t *testing.T) {
	bitmap := image.NewRGBA(image.Rect(0, 0, 640, 480))
	for y := 0; y < 480; y++ {
		for x := 0; x < 640; x++ {
			bitmap.SetRGBA(x, y, color.RGBA{uint8(x % 255), uint8(y % 255), 190, 255})
		}
	}
	picture := ui.NewBitmap(bitmap)
	a := &desktop{images: map[string]ui.ImageSource{"local-shot.png": picture}}
	tool := &toolRecord{CallID: "read-image", Name: "read_image", Status: "done", Args: json.RawMessage(`{"file_path":"shot.png"}`), Meta: json.RawMessage(`{"path":"shot.png"}`), Result: toolCardJSON(t, []map[string]any{{"type": "text", "text": "<path>shot.png</path>\n<type>image</type>\n<content>\nimage/png image, 640x480 px, 2048 bytes\n</content>"}, {"type": "image", "attachment": map[string]any{"attachmentId": "a1", "mediaType": "image/png", "width": 640, "height": 480, "bytes": 2048}}})}
	attachments := []attachmentRecord{{ID: "a1", Name: "shot.png", MediaType: "image/png", Path: "local-shot.png", Width: 640, Height: 480, Bytes: 2048}}
	view := cardView(t, a, tool, attachments)
	if view.HasText("参数") {
		t.Fatalf("valid read_image did not use dedicated card: %v", view.Texts())
	}
	if err := view.Click("查看图片 · shot.png"); err != nil {
		t.Fatal(err)
	}
	if !view.HasText("原始尺寸") || !view.HasText("640x480px") {
		t.Fatalf("gallery did not show actual image: %v", view.Texts())
	}
	saveToolcardEvidence(t, view, "read-image-gallery")
	if err := view.Click("原始尺寸"); err != nil {
		t.Fatal(err)
	}
	if !view.HasText("适应窗口") {
		t.Fatalf("actual-size toggle did not update: %v", view.Texts())
	}
	if err := view.Click("关闭图片预览"); err != nil {
		t.Fatal(err)
	}
	if view.HasText("原始尺寸") || view.HasText("适应窗口") {
		t.Fatal("gallery stayed open after close")
	}
	w, h := attachmentGallerySize(picture, 320, 100, false)
	if w > 320 || h > 100 || math.Abs(float64(w/h)-640.0/480) > .00001 {
		t.Fatalf("fit distorted image: %vx%v", w, h)
	}
}

func TestSkillInspectUsesInjectedRecordedCall(t *testing.T) {
	installSkillToolRow()
	a := &desktop{expanded: map[string]bool{}}
	tool := &toolRecord{CallID: "skill-recorded", Name: "skill", Status: "done", Detail: "Actual recorded instructions.", Args: json.RawMessage(`{"name":"ui-design"}`), Result: toolCardTextContent(t, "Skill Name: ui-design\n\n### Instructions\nActual recorded instructions.")}
	message := transcriptMessage{ID: "tool:skill-recorded", Role: "tool", Kind: "tool", Tool: tool}
	a.transcript.rows = []transcriptMessage{message}
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		a.renderChatNode(c, chatNode{Kind: ChatNodeToolCall, Message: message})
		a.previewView(c)
	}, 900, 700)
	view.Frame()
	if err := view.Click("ui-design"); err != nil {
		t.Fatal(err)
	}
	if err := view.Click("查看"); err != nil {
		t.Fatal(err)
	}
	if !a.previewOpen || a.previewTitle != "skill · skill-recorded" || !view.HasText("内容预览") {
		t.Fatalf("inspect callback not injected into real row: open=%v title=%q texts=%v", a.previewOpen, a.previewTitle, view.Texts())
	}
	var doc map[string]any
	if json.Unmarshal([]byte(a.previewText), &doc) != nil || doc["callId"] != "skill-recorded" || doc["tool"] != "skill" || doc["arguments"] == nil || doc["content"] == nil {
		t.Fatalf("inspect did not display persisted call: %s", a.previewText)
	}
	saveToolcardEvidence(t, view, "skill-inspect")
	if err := view.Click("关闭预览"); err != nil {
		t.Fatal(err)
	}
	if a.previewOpen || !view.HasText("说明") {
		t.Fatalf("closing inspect lost skill disclosure: %v", view.Texts())
	}
}
