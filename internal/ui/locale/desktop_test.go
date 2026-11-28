package locale

import "testing"

func TestDesktopTextKeepsLocaleAndEnglishFallbackWithProductBranding(t *testing.T) {
	if got, want := DesktopText("ja-JP", "quitTitle", "MyGo"), "MyGo を終了しますか？"; got != want {
		t.Fatalf("Japanese desktop title = %q, want %q", got, want)
	}
	if got, want := DesktopText("ko-KR", "quitTitle", "MyGo"), "Quit MyGo?"; got != want {
		t.Fatalf("unsupported locale desktop title = %q, want English fallback %q", got, want)
	}
}

func TestDesktopMessagesReturnsDetachedDictionary(t *testing.T) {
	messages := DesktopMessages("ja-JP")
	messages["quitTitle"] = "mutated"
	messages["injected"] = "caller-owned"

	if got, want := DesktopText("ja-JP", "quitTitle", "MyGo"), "MyGo を終了しますか？"; got != want {
		t.Fatalf("mutating an enumerated dictionary changed lookup: %q", got)
	}
	fresh := DesktopMessages("ja-JP")
	if fresh["quitTitle"] != "DeepSeek Harness を終了しますか？" {
		t.Fatalf("mutating an enumerated dictionary changed a later read: %q", fresh["quitTitle"])
	}
	if _, exists := fresh["injected"]; exists {
		t.Fatal("caller-added key leaked into the owned dictionary")
	}
}
