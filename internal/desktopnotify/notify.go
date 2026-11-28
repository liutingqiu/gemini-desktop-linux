// Package desktopnotify keeps operating-system notifications in the UI language.
package desktopnotify

import (
	"context"
	"html"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"
)

type Kind uint8

const (
	ScheduledTask Kind = iota
	RemoteFailed
	RemoteFinished
	ScheduleFailed
	ScheduleFinished
	LanguageTest
)

var preferredLanguage atomic.Uint32

func languageCode(tag string) uint32 {
	switch {
	case strings.HasPrefix(strings.ToLower(tag), "zh"):
		return 3
	case strings.HasPrefix(strings.ToLower(tag), "ko"):
		return 2
	default:
		return 1
	}
}

// SetLanguage is called at startup and after successfully saving UI preferences.
// It does not change the account, remote execution settings, or protocol locale.
func SetLanguage(preference string) {
	if preference == "" || preference == "system" {
		preference = "en"
		for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
			value := strings.TrimSpace(os.Getenv(name))
			if value != "" {
				preference = value
				break
			}
		}
	}
	preferredLanguage.Store(languageCode(preference))
}

func activeLanguage(fallback string) uint32 {
	if code := preferredLanguage.Load(); code != 0 {
		return code
	}
	return languageCode(fallback)
}

func message(code uint32, kind Kind, detail string) (string, string) {
	pick := func(en, ko, zh string) string {
		switch code {
		case 3:
			return zh
		case 2:
			return ko
		default:
			return en
		}
	}
	switch kind {
	case ScheduledTask:
		return pick("Gemini scheduled task", "Gemini 예약 작업", "Gemini 定时任务"), detail
	case RemoteFailed:
		return pick("Gemini remote task failed", "Gemini 원격 작업 오류", "Gemini 远程任务失败"), pick("An error occurred while running remote tools.", "원격 도구 실행 중 오류가 발생했습니다.", "远程工具执行时发生错误。")
	case RemoteFinished:
		return pick("Gemini remote task complete", "Gemini 원격 작업 완료", "Gemini 远程任务完成"), pick("Remote tool execution has finished.", "원격 도구 실행이 완료되었습니다.", "远程工具执行已完成。")
	case ScheduleFailed:
		return pick("Gemini scheduled task failed", "Gemini 예약 오류", "Gemini 定时任务失败"), detail
	case ScheduleFinished:
		return pick("Gemini scheduled task complete", "Gemini 예약 완료", "Gemini 定时任务完成"), detail
	default:
		return pick("Gemini notification test", "Gemini 알림 테스트", "Gemini 通知测试"), pick("Desktop notifications are now in English.", "데스크톱 알림이 한국어로 표시됩니다.", "系统通知已切换为简体中文。")
	}
}

// Send never blocks the daemon. The buffered result permits a diagnostic to
// await delivery while normal callers can ignore it without leaking a goroutine.
func Send(fallback string, kind Kind, detail string) <-chan error {
	done := make(chan error, 1)
	if os.Getenv("GEMINI_DISABLE_NOTIFICATIONS") == "1" {
		close(done)
		return done
	}
	title, body := message(activeLanguage(fallback), kind, detail)
	go func() {
		defer close(done)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		// -- prevents a task title from being interpreted as a notify-send option;
		// untrusted task names are text, not Pango markup.
		done <- exec.CommandContext(ctx, "notify-send", "--app-name=Gemini", "--hint=string:desktop-entry:gemini-ui", "--", title, html.EscapeString(body)).Run()
	}()
	return done
}
