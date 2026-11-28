package robin

import (
	"context"
	"testing"
	"time"
)

func TestInvalidationDoesNotRestoreAnOlderInflightResult(t *testing.T) {
	var cache ttlCallCache[string]
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	started, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
	released := false
	defer func() {
		if !released {
			close(release)
		}
	}()
	go func() {
		_, _ = cache.GetOrDo(ctx, time.Minute, func(context.Context) (string, error) { close(started); <-release; return "old", nil })
		close(finished)
	}()
	<-started
	cache.Invalidate()
	got, err := cache.GetOrDo(ctx, time.Minute, func(context.Context) (string, error) { return "new", nil })
	if err != nil || got != "new" {
		t.Fatalf("post-invalidation caller joined stale request: %v", err)
	}
	close(release)
	released = true
	<-finished
	got, err = cache.GetOrDo(ctx, time.Minute, func(context.Context) (string, error) { return "unexpected miss", nil })
	if err != nil || got != "new" {
		t.Fatal("older request overwrote the fresh cache")
	}
}
