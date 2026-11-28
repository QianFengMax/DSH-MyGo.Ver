package main

import (
	"encoding/json"
	neturl "net/url"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// 官方：packages/client/ui-primitives/src/WebBlock.tsx:144-196 与
// WebBlock.module.css:1-153；渲染位 ui-tool/src/client/tool/components/
// ToolRow.tsx:408-409。数据是 web_search / web_fetch 的 presentationMeta
// （web/tool-web/src/search.ts:184-190, :214-221；fetch.ts:382-408），客户端窄化在
// web-card-model.ts:11-82。
const (
	webCardRadius          = float32(16)
	webCardPadV            = float32(12)
	webCardPadH            = float32(14)
	webCardAnswerGap       = float32(8)
	webCardSourceGap       = float32(10)
	webCardSourceMarker    = float32(30)
	webCardSourceMarkerGap = float32(5)
	webCardSourcesMaxH     = float32(320)
	webCardNoteGap         = float32(8)
	webCardMetaGap         = float32(12)
	webCardLinkSize        = float32(14)
	webCardLinkLine        = float32(20)
	webCardSnippetSize     = float32(13)
	webCardSnippetLine     = float32(19)
	webCardNoteSize        = float32(13)
	webCardNoteLine        = float32(20)
	webCardFetchSize       = float32(13)
	webCardFetchLine       = float32(19)
	webCardMetaSize        = float32(13)
	webCardMetaLine        = float32(20)
	webCardIconScale       = float32(1.1) // .linkIcon's 1.1em (WebBlock.module.css:63-70)
	webCardIconGap         = float32(5)
)

// webCardSource is WebSourceView (WebBlock.tsx:11-20).
type webCardSource struct {
	URL         *string `json:"url"`
	Title       *string `json:"title"`
	Snippet     *string `json:"snippet"`
	PublishedAt *string `json:"publishedAt"`
}

// webCardModel is WebBlockProps' two shapes after validation
// (web-card-model.ts:53-82).
type webCardModel struct {
	Kind       string // "search" (web_search) or "fetch" (web_fetch)
	Answer     string
	Sources    []webCardSource
	Truncated  bool
	URL        string
	StatusCode int
}

// webCardModelOf derives a settled root web-search or web-fetch card from the
// persisted metadata (web-card-model.ts:58-82).
func webCardModelOf(tool *toolRecord) (webCardModel, bool) {
	name := shortToolName(tool.Name)
	if (name != "web_search" && name != "web_fetch") || tool.Status != "done" || len(tool.Meta) == 0 {
		return webCardModel{}, false
	}
	var args struct {
		Queries *[]string `json:"queries"`
		URL     *string   `json:"url"`
	}
	if json.Unmarshal(tool.Args, &args) != nil {
		return webCardModel{}, false
	}
	if name == "web_search" {
		if args.Queries == nil || len(*args.Queries) == 0 {
			return webCardModel{}, false
		}
		for _, query := range *args.Queries {
			if strings.TrimSpace(query) == "" {
				return webCardModel{}, false
			}
		}
	} else if args.URL == nil || strings.TrimSpace(*args.URL) == "" {
		return webCardModel{}, false
	}
	var meta struct {
		Truncated  *bool            `json:"truncated"`
		Sources    *[]webCardSource `json:"sources"`
		Answer     *string          `json:"answer"`
		URL        *string          `json:"url"`
		StatusCode *float64         `json:"statusCode"`
	}
	if json.Unmarshal(tool.Meta, &meta) != nil || meta.Truncated == nil {
		return webCardModel{}, false
	}
	model := webCardModel{Truncated: *meta.Truncated}
	if name == "web_search" {
		if meta.Sources == nil {
			return webCardModel{}, false
		}
		for _, source := range *meta.Sources {
			if source.URL == nil {
				return webCardModel{}, false
			}
		}
		model.Kind = "search"
		model.Sources = append([]webCardSource(nil), (*meta.Sources)...)
		if meta.Answer != nil {
			model.Answer = *meta.Answer
		}
		return model, true
	}
	if meta.URL == nil || meta.StatusCode == nil || !readCardInteger(*meta.StatusCode) {
		return webCardModel{}, false
	}
	model.Kind = "fetch"
	model.URL = *meta.URL
	model.StatusCode = int(*meta.StatusCode)
	return model, true
}

// webToolDetails draws the web card, or declines so the caller keeps the
// generic body.
func (a *desktop) webToolDetails(c *ui.Context, tool *toolRecord) bool {
	model, ok := webCardModelOf(tool)
	if !ok {
		return false
	}
	a.webCardBody(c, model)
	return true
}

// webCardBody is WebBlock: one card surface for either body
// (WebBlock.tsx:194-196, WebBlock.module.css:1-9).
func (a *desktop) webCardBody(c *ui.Context, model webCardModel) {
	dark := c.Theme().Dark
	fonts := a.chatFonts()
	card := ui.Column(c).FillWidth().Margin(4, 0, 4, 4).Radius(webCardRadius).Clip().
		Padding(webCardPadV, webCardPadH).Background(officialCodeBlockSurface(dark)).
		TextColor(c.Theme().Text)
	card.Children(func() {
		if model.Kind == "fetch" {
			a.webFetchBody(c, model, fonts, dark)
			return
		}
		a.webSearchBody(c, model, fonts, dark)
	})
}

// webSearchBody is WebSearchBlock: the provider answer over the citation list,
// then the truncation note (WebBlock.tsx:150-170).
func (a *desktop) webSearchBody(c *ui.Context, model webCardModel, fonts chatFontPreferences, dark bool) {
	if model.Answer != "" {
		// .answer: the provider answer as body markdown above the citations.
		ui.Column(c).FillWidth().Margin(0, 0, webCardAnswerGap, 0).Children(func() {
			markdown.View(c, model.Answer, a.markdownStyle())
		})
	}
	if model.Answer == "" && len(model.Sources) == 0 {
		// .empty mirrors the backend's `No results found.` render text
		// (WebBlock.tsx:151-162, WebBlock.module.css:104-107). The truncation
		// note below still renders beside it, as it does in the official card.
		appText(c, officialText(c, "未找到结果")).Font(fonts.textFamily).
			FontSize(webCardNoteSize).FixedLineHeight(webCardNoteLine).
			TextColor(toolCardSecondary(dark))
	} else if len(model.Sources) > 0 {
		// .sources: an ordered citation list that scrolls in place once it
		// passes 320px (WebBlock.module.css:40-48).
		scroll := ui.Scroll(c).FillWidth().MaxHeight(webCardSourcesMaxH)
		scroll.Children(func() {
			list := ui.Column(c).FillWidth().Gap(webCardSourceGap)
			list.Children(func() {
				for index, source := range model.Sources {
					a.webSourceRow(c, index+1, source, fonts, dark)
				}
			})
		})
	}
	if model.Truncated {
		appText(c, officialText(c, "来源列表已截断")).Font(fonts.textFamily).
			FontSize(webCardNoteSize).FixedLineHeight(webCardNoteLine).
			TextColor(toolCardTertiary(dark)).Margin(webCardNoteGap, 0, 0, 0)
	}
}

// webSourceRow is SourceItem: the numbered source link over its snippet and
// published time (WebBlock.tsx:130-142).
func (a *desktop) webSourceRow(c *ui.Context, ordinal int, source webCardSource, fonts chatFontPreferences, dark bool) {
	ui.Row(c).FillWidth().AlignItems(ui.Start).Children(func() {
		// The `<li value>` marker, right-aligned into the list's 2.5em padding.
		appText(c, toolCardNumberText(ordinal)+".").Font(fonts.textFamily).
			FontSize(webCardLinkSize).FixedLineHeight(webCardLinkLine).Width(webCardSourceMarker).
			TextAlign(ui.End).Shrink(0).Margin(0, webCardSourceMarkerGap, 0, 0).
			TextColor(c.Theme().Text)
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			a.webSourceLink(c, source, fonts, dark)
			if source.Snippet != nil && *source.Snippet != "" {
				appText(c, *source.Snippet).Font(fonts.textFamily).FontSize(webCardSnippetSize).
					FixedLineHeight(webCardSnippetLine).TextColor(toolCardSecondary(dark)).
					Wrap().Margin(2, 0, 0, 0)
			}
			if source.PublishedAt != nil && *source.PublishedAt != "" {
				appText(c, *source.PublishedAt).Font(fonts.textFamily).FontSize(webCardNoteSize).
					FixedLineHeight(webCardNoteLine).TextColor(toolCardTertiary(dark)).
					Margin(2, 0, 0, 0)
			}
		})
	})
}

// webSourceLink is SafeLink for a search source (WebBlock.tsx:110-119): only
// an http(s) URL becomes a link, and the label falls back from the title to the
// URL's hostname (WebBlock.tsx:83-100).
func (a *desktop) webSourceLink(c *ui.Context, source webCardSource, fonts chatFontPreferences, dark bool) {
	row := ui.Row(c).FillWidth().AlignItems(ui.Center)
	row.Children(func() {
		glyph(c, "globe-outline-regular", webCardLinkSize*webCardIconScale).
			TextColor(toolCardLink(dark)).Shrink(0).Margin(0, webCardIconGap, 0, 0)
		label := webCardSourceLabel(source)
		href, linkable := webCardSafeHref(source.URL)
		if linkable {
			externalLinkButton(c, label, href, func(e ui.Element) ui.Element {
				return e.Font(fonts.textFamily).FontSize(webCardLinkSize).FontWeight(500).
					FixedLineHeight(webCardLinkLine).TextColor(toolCardLink(dark)).Wrap().Grow(1).MinWidth(0)
			}, func(err error) { a.notice = "无法打开网页来源：" + err.Error() })
			return
		}
		appText(c, label).Font(fonts.textFamily).FontSize(webCardLinkSize).FontWeight(500).
			FixedLineHeight(webCardLinkLine).TextColor(toolCardLink(dark)).Wrap().Grow(1).MinWidth(0)
	})
}

// webFetchBody is WebFetchBlock: the linked final URL over its HTTP status and
// truncation note (WebBlock.tsx:177-187).
func (a *desktop) webFetchBody(c *ui.Context, model webCardModel, fonts chatFontPreferences, dark bool) {
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		row := ui.Row(c).FillWidth().AlignItems(ui.Center)
		row.Children(func() {
			glyph(c, "globe-outline-regular", webCardFetchSize*webCardIconScale).
				TextColor(toolCardLink(dark)).Shrink(0).Margin(0, webCardIconGap, 0, 0)
			if href, linkable := webCardSafeHref(&model.URL); linkable {
				externalLinkButton(c, model.URL, href, func(e ui.Element) ui.Element {
					return e.Font(fonts.codeFamily).FontSize(webCardFetchSize).FontWeight(500).
						FixedLineHeight(webCardFetchLine).TextColor(toolCardLink(dark)).Wrap().Grow(1).MinWidth(0)
				}, func(err error) { a.notice = "无法打开网页：" + err.Error() })
			} else {
				appText(c, model.URL).Font(fonts.codeFamily).FontSize(webCardFetchSize).
					FontWeight(500).FixedLineHeight(webCardFetchLine).
					TextColor(toolCardLink(dark)).Wrap().Grow(1).MinWidth(0)
			}
		})
		ui.Row(c).FillWidth().Gap(webCardMetaGap).AlignItems(ui.Baseline).Children(func() {
			appText(c, officialText(c, "HTTP")+" "+strconv.Itoa(model.StatusCode)).Font(fonts.textFamily).
				FontSize(webCardMetaSize).FixedLineHeight(webCardMetaLine).
				TextColor(toolCardSecondary(dark)).Shrink(0)
			if model.Truncated {
				appText(c, officialText(c, "内容已截断")).Font(fonts.textFamily).
					FontSize(webCardMetaSize).FixedLineHeight(webCardMetaLine).
					TextColor(toolCardTertiary(dark)).Shrink(0)
			}
		})
	})
}

// webCardSafeHref is safeHref: only the http(s) subset of the link allowlist
// becomes a navigable href (WebBlock.tsx:74-81).
func webCardSafeHref(url *string) (string, bool) {
	if url == nil {
		return "", false
	}
	parsed, err := neturl.Parse(*url)
	if err != nil || parsed.Hostname() == "" {
		return "", false
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https":
		return *url, true
	}
	return "", false
}

// webCardSourceLabel is linkLabel: the title when the provider gave one,
// otherwise the URL's hostname, falling back to the raw URL
// (WebBlock.tsx:92-100).
func webCardSourceLabel(source webCardSource) string {
	if source.Title != nil && *source.Title != "" {
		return *source.Title
	}
	if source.URL == nil {
		return ""
	}
	parsed, err := neturl.Parse(*source.URL)
	if err == nil && parsed.Hostname() != "" {
		return parsed.Hostname()
	}
	return *source.URL
}
