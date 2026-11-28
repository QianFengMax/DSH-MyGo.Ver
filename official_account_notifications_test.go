package main

import (
	"encoding/json"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func noticeFixture() *desktop {
	a := accountTestDesktop()
	a.account.view = &accountView{Status: "credential-stored"}
	a.account.notifications.capabilities = &accountNoticeCapabilities{InstalledVersion: "source-test", Notifications: true, Watch: true, WatchExpiry: true}
	return a
}
func notificationJSON(t *testing.T, value any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
func saveAccountNoticeFrame(t *testing.T, view *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("DSH_MYGO_ACCOUNT_UI_EVIDENCE")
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

func TestAccountNotificationNativeCardReportsOnlyVisibleAndDismisses(t *testing.T) {
	a := noticeFixture()
	a.account.notifications.locale = "zh-CN"
	a.account.notifications.notices = []accountNotification{{ID: "news-first", Title: "产品更新", Body: "工作区现在支持更多工具。"}, {ID: "news-second", Title: "第二条通知", Body: "后续通知"}}
	events := []string{}
	a.account.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
		if service != "account" || method != "reportNotificationEvent" {
			t.Fatalf("notification card used %s/%s", service, method)
		}
		events = append(events, args[0].(string)+"/"+args[1].(string))
		done(json.RawMessage("false"), nil)
	}
	view := ui.NewTester(a.view, 1024, 768)
	view.Advance(20 * time.Millisecond)
	if !view.HasText("产品更新") || view.HasText("第二条通知") {
		t.Fatalf("wrong first visible notification: %q", view.Texts())
	}
	for i := 0; i < 3; i++ {
		view.Advance(20 * time.Millisecond)
	}
	if strings.Join(events, ",") != "news-first/displayed" {
		t.Fatalf("displayed event must be once per visible lifecycle: %v", events)
	}
	saveAccountNoticeFrame(t, view, "notification-visible")
	if err := view.Click("关闭账户通知"); err != nil {
		t.Fatal(err)
	}
	view.Advance(20 * time.Millisecond)
	if view.HasText("产品更新") || !view.HasText("第二条通知") {
		t.Fatalf("dismiss did not advance first card: %q", view.Texts())
	}
	if strings.Join(events, ",") != "news-first/displayed,news-first/dismissed,news-second/displayed" {
		t.Fatalf("wrong notification lifecycle: %v", events)
	}
	saveAccountNoticeFrame(t, view, "notification-dismissed")
}

func TestAccountNotificationPollingRetainsShownCardAndServerMayReturnDismissed(t *testing.T) {
	a := noticeFixture()
	a.account.notifications.locale = "zh-CN"
	a.account.notifications.notices = []accountNotification{{ID: "shown", Title: "Still visible"}}
	a.account.notifications.reported = map[string]bool{"shown": true}
	a.account.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
		done(nil, errors.New("offline"))
	}
	a.refreshAccountNotifications()
	if len(a.account.notifications.notices) != 1 {
		t.Fatal("failed poll cleared an already shown notice")
	}
	a.applyAccountNotificationBatch(accountNotificationBatch{Notifications: []accountNotification{{ID: "new", Title: "New item"}}}, false)
	if len(a.account.notifications.notices) != 2 || a.account.notifications.notices[0].ID != "shown" {
		t.Fatal("poll replaced an already displayed card")
	}
	past := "2000-01-01T00:00:00Z"
	a.applyAccountNotificationBatch(accountNotificationBatch{Notifications: []accountNotification{{ID: "shown", DisplayUntil: &past}, {ID: "new"}}}, false)
	if len(a.account.notifications.notices) != 1 || a.account.notifications.notices[0].ID != "new" {
		t.Fatal("server deadline update retained an expired foreground card")
	}
	a.account.notifications.notices = append([]accountNotification{{ID: "shown"}}, a.account.notifications.notices...)
	a.dismissAccountNotification("shown")
	a.applyAccountNotificationBatch(accountNotificationBatch{Notifications: []accountNotification{{ID: "shown", Title: "Server returned it"}, {ID: "new"}}}, false)
	if len(a.account.notifications.notices) != 2 || a.account.notifications.notices[0].ID != "shown" {
		t.Fatal("client silently suppressed server-controlled notification")
	}
}

func TestAccountNotificationLocaleRefreshDoesNotLoseDisplayDeadlineAndData(t *testing.T) {
	a := noticeFixture()
	deadline := "2030-01-01T00:00:00Z"
	a.account.notifications.notices = []accountNotification{{ID: "news", Title: "Old copy", DisplayUntil: &deadline, Data: json.RawMessage("{\"kind\":\"product\"}")}}
	var callback func(json.RawMessage, error)
	a.account.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
		if method != "getNotificationContent" || args[0] != "news" || args[1].(map[string]any)["locale"] != "en-US" {
			t.Fatalf("wrong localized notification read %s %v", method, args)
		}
		callback = done
	}
	a.refreshAccountNotificationContent("en-US")
	callback(notificationJSON(t, accountNotification{ID: "news", Title: "Current copy", Body: "English content"}), nil)
	got := a.account.notifications.notices[0]
	if got.Title != "Current copy" || got.DisplayUntil == nil || *got.DisplayUntil != deadline || string(got.Data) != "{\"kind\":\"product\"}" {
		t.Fatalf("locale refresh lost notice fields: %+v", got)
	}
	a.resetAccountNotifications()
	callback(notificationJSON(t, accountNotification{ID: "news", Title: "Stale content"}), nil)
	if len(a.account.notifications.notices) != 0 {
		t.Fatal("old locale response revived signed-out notification")
	}
}

func TestAccountNotificationStateReplacementDropsStaleAccountReads(t *testing.T) {
	a := noticeFixture()
	a.account.profile = &accountProfile{Status: "ready"}
	a.account.profile.Value.Name = "Previous account"
	callbacks := []func(json.RawMessage, error){}
	a.account.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
		if method == "getNotifications" {
			callbacks = append(callbacks, done)
		}
	}
	a.refreshAccountNotifications()
	a.acceptAccount(json.RawMessage(`{"type":"credentials-changed","state":{"status":"credential-stored"}}`))
	if a.account.profile != nil || len(callbacks) != 2 {
		t.Fatal("same-status credentials replacement retained old account details or skipped new notification read")
	}
	callbacks[0](notificationJSON(t, accountNotificationBatch{NextPollAfterSeconds: 30, Notifications: []accountNotification{{ID: "previous-user"}}}), nil)
	if len(a.account.notifications.notices) != 0 {
		t.Fatal("old account notification response was accepted")
	}
	callbacks[1](notificationJSON(t, accountNotificationBatch{NextPollAfterSeconds: 37.5, Notifications: []accountNotification{{ID: "current-user"}}}), nil)
	if len(a.account.notifications.notices) != 1 || a.account.notifications.notices[0].ID != "current-user" || a.account.notifications.pollDelay != 37500*time.Millisecond {
		t.Fatal("current account notification not accepted with server polling delay")
	}
}

func TestAccountNotificationDecodesCurrentOfficialSDKWire(t *testing.T) {
	path := os.Getenv("DSH_MYGO_ACCOUNT_SOURCE_EVIDENCE")
	if path == "" {
		t.Skip("set DSH_MYGO_ACCOUNT_SOURCE_EVIDENCE after running the current-source Node test")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SourceVersion  string
		Batch, Content json.RawMessage
	}
	if err := json.Unmarshal(raw, &evidence); err != nil {
		t.Fatal(err)
	}
	if evidence.SourceVersion != "0.2.3-alpha.2" || len(evidence.Batch) == 0 || len(evidence.Content) == 0 {
		t.Fatal("not current official account SDK evidence")
	}
	a := noticeFixture()
	a.account.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
		switch method {
		case "getNotifications":
			done(evidence.Batch, nil)
		case "getNotificationContent":
			done(evidence.Content, nil)
		default:
			t.Fatalf("unexpected %s", method)
		}
	}
	a.refreshAccountNotifications()
	if len(a.account.notifications.notices) != 1 {
		t.Fatal("could not read current official SDK notification JSON")
	}
	notice := a.account.notifications.notices[0]
	if notice.ID != "product notice/opaque?一" || notice.Title != "Product update" || notice.DisplayUntil != nil || len(notice.Actions) != 1 || notice.Actions[0].Target.Name != "account" || a.account.notifications.pollDelay != 37500*time.Millisecond {
		t.Fatalf("lost current official SDK notification fields: %+v", notice)
	}
	a.refreshAccountNotificationContent("zh-CN")
	got := a.account.notifications.notices[0]
	var data map[string]string
	if err := json.Unmarshal(got.Data, &data); err != nil {
		t.Fatal(err)
	}
	if got.Title != "产品更新" || data["kind"] != "product" {
		t.Fatalf("could not apply actual SDK localized content: %+v", got)
	}
}

func TestAccountNotificationCapabilitiesResetStopsUnsupportedReads(t *testing.T) {
	a := noticeFixture()
	a.account.notifications.notices = []accountNotification{{ID: "old-runtime", Title: "Old account data"}}
	calls := 0
	var callback func(json.RawMessage, error)
	a.account.call = func(service, method string, args []any, done func(json.RawMessage, error)) { calls++; callback = done }
	a.refreshAccountNotifications()
	a.acceptAccountNoticeCapabilities(notificationJSON(t, accountNoticeCapabilities{InstalledVersion: "0.2.1-rc.5", NotificationContractSourceVersion: "0.2.3-alpha.2", Notifications: false, Watch: true, WatchExpiry: true}))
	callback(notificationJSON(t, accountNotificationBatch{NextPollAfterSeconds: 30, Notifications: []accountNotification{{ID: "stale-runtime-response"}}}), nil)
	a.refreshAccountNotifications()
	if calls != 1 || len(a.account.notifications.notices) != 0 {
		t.Fatalf("unsupported SDK queried notices or accepted old-runtime data: calls=%d notices=%+v", calls, a.account.notifications.notices)
	}
}

func TestAccountNotificationExpiryAndInstalledVersionLimitAreVisible(t *testing.T) {
	a := noticeFixture()
	a.account.notifications.notices = []accountNotification{{ID: "old", Title: "Old account notice"}}
	a.account.call = func(service, method string, args []any, done func(json.RawMessage, error)) {
		if method != "getState" {
			t.Fatalf("expiry refresh used %s", method)
		}
		done(json.RawMessage(`{"status":"signed-out"}`), nil)
	}
	a.accountSessionExpired()
	if !a.account.notifications.sessionExpired || len(a.account.notifications.notices) != 0 {
		t.Fatal("expiry retained account notification or lost expired state")
	}
	a.account.notifications.capabilities = &accountNoticeCapabilities{InstalledVersion: "0.2.1-rc.5", NotificationContractSourceVersion: "0.2.3-alpha.2", Notifications: false}
	view := ui.NewTester(func(c *ui.Context) { a.accountSettings(c) }, 640, 500)
	if !view.HasText("登录信息已失效，请重新登录") || !view.HasText("当前 SDK 0.2.1-rc.5 不支持账户通知；需要包含 0.2.3-alpha.2 通知 API 的完整运行时。") {
		t.Fatalf("expiry/version limit not visible: %q", view.Texts())
	}
	saveAccountNoticeFrame(t, view, "expiry-version-limit")
}
