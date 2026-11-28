package main

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func creationHostTurn(t *testing.T) (*desktop, actionCard) {
	t.Helper()
	actionCardDrafts = map[string]*actionCardDraft{}
	t.Cleanup(func() { actionCardDrafts = map[string]*actionCardDraft{} })
	a := actionCardTurn(t, "~~~action-card\n{\"action\":\"create_personalized_page\",\"title\":\"新增个性化页面\",\"brief\":\"把任务看板加到右侧栏\",\"details\":{\"slot\":\"sidebar-right\",\"initialContent\":\"# 看板\"}}\n~~~")
	a.sessionID = "creation-session"
	a.transcript.rows[1].MessageID = "964db8a4-75d3-4f5b-a48c-710a2825540c"
	card, ok := a.actionCardOf(a.transcript.rows[1], 1)
	if !ok {
		t.Fatal("missing creation card")
	}
	return a, card
}

func creationHostView(a *desktop) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) { c.SetTheme(workbenchTheme); a.timelineView(c) }, 1000, 1100)
}

func TestCreationCardUsesRecordedLifecycleForEachVerb(t *testing.T) {
	for _, tc := range []struct{ phase, button, verb, next, status string }{
		{"", "创建", "create", "creating", "正在后台创建"},
		{"", "暂不需要", "dismiss", "dismissed", "已忽略"},
		{"creating", "取消创建", "cancel", "cancelled", "已取消"},
		{"installed", "撤销", "undo", "removed", "已移除"},
		{"kept", "撤销", "undo", "removed", "已移除"},
		{"removed", "恢复", "restore", "installed", "已安装"},
	} {
		t.Run(tc.verb+"/"+tc.phase, func(t *testing.T) {
			a, card := creationHostTurn(t)
			if card.ID == a.transcript.rows[1].ID {
				t.Fatal("card uses row sequence instead of AssistantMessage.id")
			}
			var decision *actionCardDecision
			if tc.phase != "" {
				decision = &actionCardDecision{CardID: card.ID, Action: card.Action, Phase: tc.phase, Data: json.RawMessage(`{"slot":"page","bundleName":"@dsh-local/view-964db8a4-75d3-4f5b-a48c-710a2825540c"}`)}
			}
			var verbs []string
			a.plugins.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
				switch service + "/" + method {
				case "actionCards/view":
					done(actionCardHostResponse(t, a, decision), nil)
				case "actionCards/act":
					if len(args) != 4 || args[0] != a.sessionID || args[1] != card.ID || args[2] != tc.verb {
						t.Fatalf("act args = %#v", args)
					}
					verbs = append(verbs, args[2].(string))
					if tc.verb == "create" || tc.verb == "dismiss" {
						payload, ok := args[3].(map[string]any)
						if !ok || len(payload) != 1 || payload["slot"] != "sidebar-right" {
							t.Fatalf("placement payload = %#v", args[3])
						}
					} else if args[3] != nil && len(args[3].(map[string]any)) != 0 {
						t.Fatalf("unexpected payload = %#v", args[3])
					}
					decision = &actionCardDecision{CardID: card.ID, Action: card.Action, Phase: tc.next, Data: json.RawMessage(`{"slot":"page"}`)}
					status := "settled"
					if tc.verb == "create" || tc.verb == "cancel" {
						status = "accepted"
					}
					raw, _ := json.Marshal(map[string]any{"status": status, "decision": decision})
					done(raw, nil)
				default:
					t.Fatalf("unexpected Host call %s/%s", service, method)
				}
			}
			view := creationHostView(a)
			view.Frame()
			if err := view.Click(tc.button); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			if !slices.Equal(verbs, []string{tc.verb}) || !view.HasText(tc.status) {
				t.Fatalf("verb/status = %v / %v", verbs, view.Texts())
			}
		})
	}
}

func TestCreationCardSavedPlacementSurvivesDismissAndCreate(t *testing.T) {
	for _, verb := range []string{"create", "dismiss"} {
		t.Run(verb, func(t *testing.T) {
			a, card := creationHostTurn(t)
			decision := &actionCardDecision{CardID: card.ID, Action: card.Action, Phase: "cancelled", Data: json.RawMessage(`{"slot":"page","customLocation":"在对话标题旁打开"}`)}
			acted := false
			a.plugins.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
				if service == "actionCards" && method == "view" {
					done(actionCardHostResponse(t, a, decision), nil)
					return
				}
				if service != "actionCards" || method != "act" {
					t.Fatalf("unexpected call %s/%s", service, method)
				}
				payload := args[3].(map[string]any)
				if args[2] != verb || len(payload) != 2 || payload["slot"] != "page" || payload["customLocation"] != "在对话标题旁打开" {
					t.Fatalf("saved placement = %#v", args)
				}
				acted = true
				done(json.RawMessage(`{"status":"refused","reason":"access-denied"}`), nil)
			}
			view := creationHostView(a)
			view.Frame()
			button := "暂不需要"
			if verb == "create" {
				button = "重新创建"
			}
			if err := view.Click(button); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			if !acted || !view.HasText("当前连接没有修改插件的权限") || view.HasText("已安装") {
				t.Fatalf("refusal or saved placement lost: %v", view.Texts())
			}
		})
	}
}

func TestCreationCardAcceptedOrLostReplyDoesNotClaimInstallation(t *testing.T) {
	for _, lost := range []bool{false, true} {
		t.Run(map[bool]string{false: "accepted", true: "transport"}[lost], func(t *testing.T) {
			a, _ := creationHostTurn(t)
			var finish func(json.RawMessage, error)
			acts := 0
			a.plugins.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
				if method == "view" {
					done(actionCardHostResponse(t, a, nil), nil)
					return
				}
				if service != "actionCards" || method != "act" {
					t.Fatalf("unexpected call %s/%s", service, method)
				}
				acts++
				finish = done
			}
			view := creationHostView(a)
			view.Frame()
			if err := view.Click("创建"); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			if err := view.Click("开始创建…"); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			if acts != 1 {
				t.Fatalf("pending action submitted %d times", acts)
			}
			if lost {
				finish(nil, errors.New("reply lost"))
			} else {
				finish(json.RawMessage(`{"status":"accepted"}`), nil)
			}
			view.Frame()
			if slices.Contains(view.Texts(), "已安装") || slices.Contains(view.Texts(), "正在后台创建") {
				t.Fatalf("accepted/lost result invented phase: %v", view.Texts())
			}
			if lost && !view.HasText("暂时无法确认结果") {
				t.Fatalf("transport problem not visible: %v", view.Texts())
			}
		})
	}
}

func TestCreationCardUnknownOrChangedHostProposalDisablesActions(t *testing.T) {
	for _, mutation := range []string{"unknown", "title", "details", "wrong-decision"} {
		t.Run(mutation, func(t *testing.T) {
			a, card := creationHostTurn(t)
			raw := actionCardHostResponse(t, a, nil)
			var value map[string]any
			if err := json.Unmarshal(raw, &value); err != nil {
				t.Fatal(err)
			}
			proposal := value["proposals"].(map[string]any)[card.ID].(map[string]any)
			switch mutation {
			case "unknown":
				value["proposals"] = map[string]any{}
			case "title":
				proposal["title"] = "different title"
			case "details":
				proposal["details"] = map[string]any{"slot": "sidebar-left"}
			case "wrong-decision":
				value["decisions"] = map[string]any{card.ID: map[string]any{"cardId": "other-card", "action": card.Action, "phase": "installed"}}
			}
			raw, _ = json.Marshal(value)
			acts := 0
			a.plugins.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
				if service != "actionCards" || method != "view" {
					acts++
					t.Fatal("unverified proposal acted")
				}
				done(raw, nil)
			}
			view := creationHostView(a)
			view.Frame()
			if err := view.Click("创建"); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			if acts != 0 || !view.HasText("重试") || slices.Contains(view.Texts(), "已安装") {
				t.Fatalf("unknown Host proposal offered action: %v", view.Texts())
			}
		})
	}
}

func TestPluginCardEnableRendersOnlyRecordedOutcome(t *testing.T) {
	for _, tc := range []struct{ phase, data, status, want string }{
		{"enabled", `{"application":"restart-required"}`, "settled", "已保存，重启 DSH 后生效"},
		{"already-enabled", `{}`, "settled", "已在插件页开启，可查看详情了解运行状态"},
		{"failed", `{"errorCode":"incompatible-version"}`, "settled", "插件与当前 DSH 版本不兼容"},
		{"unconfirmed", `{}`, "unconfirmed", "无法确认插件是否已启用"},
	} {
		t.Run(tc.phase, func(t *testing.T) {
			a := pluginRecommendationTurn(t)
			card, ok := a.actionCardOf(a.transcript.rows[1], 1)
			if !ok {
				t.Fatal("missing plugin card")
			}
			var decision *actionCardDecision
			acts := 0
			a.plugins.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
				switch service + "/" + method {
				case "actionCards/view":
					done(actionCardHostResponse(t, a, decision), nil)
				case "pluginRecommendations/describe":
					done(json.RawMessage(`{"status":"available","title":"Host plugin title","description":"Host plugin description","enabled":false}`), nil)
				case "actionCards/act":
					if args[0] != a.sessionID || args[1] != card.ID || args[2] != "enable" {
						t.Fatalf("enable args = %#v", args)
					}
					acts++
					decision = &actionCardDecision{CardID: card.ID, Action: card.Action, Phase: tc.phase, Data: json.RawMessage(tc.data)}
					raw, _ := json.Marshal(map[string]any{"status": tc.status, "reason": "closing", "decision": decision})
					done(raw, nil)
				default:
					t.Fatalf("unexpected call %s/%s", service, method)
				}
			}
			view := pluginRecommendationView(a)
			view.Frame()
			if err := view.Click("启用"); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			if acts != 1 || !view.HasText(tc.want) {
				t.Fatalf("recorded outcome missing: %v", view.Texts())
			}
			settled := tc.phase == "enabled" || tc.phase == "already-enabled"
			if settled && slices.Contains(view.Texts(), "暂不需要") {
				t.Fatalf("settled plugin still offers a choice: %v", view.Texts())
			}
			if !settled && !slices.Contains(view.Texts(), "重试启用") {
				t.Fatalf("open plugin phase lost retry: %v", view.Texts())
			}
		})
	}
}
