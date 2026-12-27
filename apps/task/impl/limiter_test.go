package impl

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestLimiterGlobalLimit(t *testing.T) {
	l := newTaskLimiter(1, 5, 0)

	rel, wait, _, err := l.Acquire(context.Background(), "s1")
	if err != nil {
		t.Fatalf("first acquire error: %s", err)
	}
	if wait != 0 {
		t.Fatalf("first acquire should not wait, wait=%v", wait)
	}

	rel2, _, reason, err := l.Acquire(context.Background(), "s2")
	if err == nil || !errors.Is(err, ErrTaskQueueTimeout) {
		t.Fatalf("expect queue timeout error, got %v", err)
	}
	if rel2 != nil {
		t.Fatalf("release should be nil when acquire failed")
	}
	if reason != rejectReasonGlobal {
		t.Fatalf("reason = %q, want %q", reason, rejectReasonGlobal)
	}

	rel()
	rel() // 重复释放应安全

	rel3, _, _, err := l.Acquire(context.Background(), "s2")
	if err != nil {
		t.Fatalf("acquire after release error: %s", err)
	}
	rel3()
}

func TestLimiterPerSecretLimit(t *testing.T) {
	l := newTaskLimiter(5, 1, 0)

	rel, _, _, err := l.Acquire(context.Background(), "s1")
	if err != nil {
		t.Fatalf("acquire s1 error: %s", err)
	}
	defer rel()

	// 同一凭证第二个任务被拒绝
	if _, _, reason, err := l.Acquire(context.Background(), "s1"); err == nil || reason != rejectReasonSecret {
		t.Fatalf("expect secret limit reject, err=%v reason=%q", err, reason)
	}

	// 其他凭证不受影响
	rel2, _, _, err := l.Acquire(context.Background(), "s2")
	if err != nil {
		t.Fatalf("acquire s2 error: %s", err)
	}
	rel2()
}

func TestLimiterQueueWaitSuccess(t *testing.T) {
	l := newTaskLimiter(1, 1, time.Second)

	rel, _, _, err := l.Acquire(context.Background(), "s1")
	if err != nil {
		t.Fatalf("acquire error: %s", err)
	}

	go func() {
		time.Sleep(50 * time.Millisecond)
		rel()
	}()

	rel2, wait, _, err := l.Acquire(context.Background(), "s2")
	if err != nil {
		t.Fatalf("queued acquire error: %s", err)
	}
	defer rel2()
	if wait <= 0 {
		t.Fatalf("queued acquire should record wait time, got %v", wait)
	}
}

func TestLimiterQueueTimeout(t *testing.T) {
	l := newTaskLimiter(1, 1, 40*time.Millisecond)

	rel, _, _, err := l.Acquire(context.Background(), "s1")
	if err != nil {
		t.Fatalf("acquire error: %s", err)
	}
	defer rel()

	start := time.Now()
	_, wait, reason, err := l.Acquire(context.Background(), "s2")
	if !errors.Is(err, ErrTaskQueueTimeout) {
		t.Fatalf("expect timeout error, got %v", err)
	}
	if reason != rejectReasonGlobal {
		t.Fatalf("reason = %q, want global", reason)
	}
	if wait <= 0 || time.Since(start) < 30*time.Millisecond {
		t.Fatalf("unexpected wait duration: wait=%v elapsed=%v", wait, time.Since(start))
	}
}

func TestLimiterContextCanceled(t *testing.T) {
	l := newTaskLimiter(1, 1, time.Second)

	rel, _, _, err := l.Acquire(context.Background(), "s1")
	if err != nil {
		t.Fatalf("acquire error: %s", err)
	}
	defer rel()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, _, reason, err := l.Acquire(ctx, "s2")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expect context deadline exceeded, got %v", err)
	}
	if reason != rejectReasonCanceled {
		t.Fatalf("reason = %q, want canceled", reason)
	}
}
