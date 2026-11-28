package localapi

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sam/gemini-remote-linux/internal/desktopnotify"
)

func TestChineseLanguagePreferencePersists(t *testing.T) {
	st := &WorkspaceStore{dir: t.TempDir()}
	st.load()
	prefs, err := st.PatchPreferences(map[string]any{"language": "zh-CN"})
	if err != nil {
		t.Fatal(err)
	}
	if prefs.Language != "zh-CN" {
		t.Fatalf("Chinese language preference was rejected: %q", prefs.Language)
	}
	reloaded := &WorkspaceStore{dir: st.dir}
	reloaded.load()
	if got := reloaded.GetPreferences().Language; got != "zh-CN" {
		t.Fatalf("Chinese preference did not survive reload: %q", got)
	}
	if _, err := reloaded.PatchPreferences(map[string]any{"language": "unsupported"}); err != nil {
		t.Fatal(err)
	}
	if got := reloaded.GetPreferences().Language; got != "zh-CN" {
		t.Fatalf("Invalid preference replaced the selected language: %q", got)
	}
}

func TestNotificationsFollowPersistedAndPatchedPreferences(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("GEMINI_DISABLE_NOTIFICATIONS", "0")
	defer desktopnotify.SetLanguage("system")
	dir := t.TempDir()
	argsPath := filepath.Join(dir, "arguments")
	if err := os.WriteFile(filepath.Join(dir, "notify-send"), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$GEMINI_TEST_NOTIFY_ARGUMENTS\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("GEMINI_TEST_NOTIFY_ARGUMENTS", argsPath)
	store := newWorkspaceStore()
	if _, err := store.PatchPreferences(map[string]any{"language": "zh-CN"}); err != nil {
		t.Fatal(err)
	}
	srv := NewServer(nil, nil, filepath.Join(dir, "test.sock"))
	checkNotification := func(want string) {
		t.Helper()
		if err := <-desktopnotify.Send("ko-KR", desktopnotify.RemoteFinished, ""); err != nil {
			t.Fatal(err)
		}
		args, err := os.ReadFile(argsPath)
		if err != nil || !strings.Contains(string(args), want) {
			t.Fatal("notification did not follow UI preferences")
		}
	}
	checkNotification("Gemini 远程任务完成")
	recorder := httptest.NewRecorder()
	srv.handlePatchPreferences(recorder, httptest.NewRequest("PATCH", "/v1/preferences", strings.NewReader(`{"language":"en"}`)))
	if recorder.Code != 200 {
		t.Fatal("could not update language")
	}
	checkNotification("Gemini remote task complete")
}
