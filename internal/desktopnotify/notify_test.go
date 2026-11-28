package desktopnotify

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

func TestAllNotificationKindsAreTranslated(t *testing.T) {
	for kind := ScheduledTask; kind <= LanguageTest; kind++ {
		title, body := message(languageCode("zh-CN"), kind, "任务 A")
		if !strings.Contains(title, "Gemini") || strings.ContainsFunc(title+body, func(r rune) bool { return unicode.Is(unicode.Hangul, r) }) {
			t.Fatalf("notification %d was not translated", kind)
		}
	}
	title, body := message(languageCode("en-US"), RemoteFinished, "")
	if title != "Gemini remote task complete" || body != "Remote tool execution has finished." {
		t.Fatal("English translation missing")
	}
	_, body = message(languageCode("zh-CN"), ScheduledTask, "Original user-provided title")
	if body != "Original user-provided title" {
		t.Fatal("user content must remain unchanged")
	}
}

func TestNotificationsFollowSavedUILanguageAndTreatNamesAsText(t *testing.T) {
	previous := preferredLanguage.Load()
	defer preferredLanguage.Store(previous)
	SetLanguage("zh-CN")
	dir := t.TempDir()
	path := filepath.Join(dir, "arguments")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$GEMINI_TEST_NOTIFY_ARGUMENTS\"\n"
	if err := os.WriteFile(filepath.Join(dir, "notify-send"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("GEMINI_TEST_NOTIFY_ARGUMENTS", path)
	t.Setenv("GEMINI_DISABLE_NOTIFICATIONS", "0")
	if err := <-Send("ko-KR", ScheduledTask, "--icon=<private>"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(args) != 5 || args[2] != "--" || args[3] != "Gemini 定时任务" || args[4] != "--icon=&lt;private&gt;" {
		t.Fatal("notification locale or argument escaping is wrong")
	}
	SetLanguage("en")
	if activeLanguage("zh-CN") != languageCode("en") {
		t.Fatal("language changes must take effect without a restart")
	}
}

func TestRealDesktopNotification(t *testing.T) {
	if os.Getenv("GEMINI_SHOW_TEST_NOTIFICATION") != "1" {
		t.Skip("interactive desktop check only")
	}
	previous := preferredLanguage.Load()
	defer preferredLanguage.Store(previous)
	SetLanguage("zh-CN")
	if err := <-Send("zh-CN", LanguageTest, ""); err != nil {
		t.Fatal(err)
	}
}

func TestSystemLanguageUsesLocalePrecedence(t *testing.T) {
	previous := preferredLanguage.Load()
	defer preferredLanguage.Store(previous)
	t.Setenv("LC_ALL", "C")
	t.Setenv("LC_MESSAGES", "ko_KR.UTF-8")
	t.Setenv("LANG", "zh_CN.UTF-8")
	SetLanguage("system")
	if activeLanguage("") != languageCode("en") {
		t.Fatal("LC_ALL=C must override lower-priority language variables")
	}
	t.Setenv("LC_ALL", "")
	SetLanguage("system")
	if activeLanguage("") != languageCode("ko") {
		t.Fatal("LC_MESSAGES must override LANG")
	}
	t.Setenv("LC_MESSAGES", "")
	SetLanguage("system")
	if activeLanguage("") != languageCode("zh") {
		t.Fatal("LANG must be used when the overrides are empty")
	}
}
