package impl

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/ahwhy/yCmdb/conf"
)

const (
	// rejectReasonGlobal 全局并发槽位已满
	rejectReasonGlobal = "global"
	// rejectReasonSecret 单凭证并发槽位已满
	rejectReasonSecret = "secret"
	// rejectReasonCanceled 等待槽位期间请求被取消
	rejectReasonCanceled = "canceled"
)

// ErrTaskQueueTimeout 等待并发槽位超时。
var ErrTaskQueueTimeout = errors.New("wait for sync task concurrency slot timeout")

// taskLimiter 同步任务并发控制器:
//   - 全局并发上限, 防止同步任务过多拖垮数据库或出口带宽;
//   - 单凭证并发上限, 防止同一账号的同步任务把云厂商 API 打满(云厂商一般按账号限频);
//   - 超额时可在 queueTimeout 内排队等待, 超时仍未获得槽位则拒绝(上层返回 429)。
//
// 排队采用短间隔重试实现, 逻辑简单且避免"先占全局槽位再等单凭证槽位"导致的死锁/饥饿问题。
type taskLimiter struct {
	maxGlobal    int
	maxPerSecret int
	queueTimeout time.Duration

	global chan struct{}

	mu      sync.Mutex
	secrets map[string]chan struct{}
}

func newTaskLimiter(maxGlobal, maxPerSecret int, queueTimeout time.Duration) *taskLimiter {
	if maxGlobal <= 0 {
		maxGlobal = 1
	}
	if maxPerSecret <= 0 {
		maxPerSecret = 1
	}
	if queueTimeout < 0 {
		queueTimeout = 0
	}
	return &taskLimiter{
		maxGlobal:    maxGlobal,
		maxPerSecret: maxPerSecret,
		queueTimeout: queueTimeout,
		global:       make(chan struct{}, maxGlobal),
		secrets:      make(map[string]chan struct{}),
	}
}

func (l *taskLimiter) secretSem(secretID string) chan struct{} {
	l.mu.Lock()
	defer l.mu.Unlock()
	sem, ok := l.secrets[secretID]
	if !ok {
		sem = make(chan struct{}, l.maxPerSecret)
		l.secrets[secretID] = sem
	}
	return sem
}

// tryAcquire 尝试非阻塞获取槽位, 失败时返回原因。
func (l *taskLimiter) tryAcquire(secretID string) (release func(), reason string) {
	select {
	case l.global <- struct{}{}:
	default:
		return nil, rejectReasonGlobal
	}

	sem := l.secretSem(secretID)
	select {
	case sem <- struct{}{}:
		var once sync.Once
		return func() {
			once.Do(func() {
				<-sem
				<-l.global
			})
		}, ""
	default:
		<-l.global
		return nil, rejectReasonSecret
	}
}

// Acquire 获取同步任务并发槽位。
// 成功时返回 release(必须且只需调用一次)与排队等待时长;
// 失败时 reason 为 global/secret(排队超时)或 canceled(请求取消)。
func (l *taskLimiter) Acquire(ctx context.Context, secretID string) (release func(), wait time.Duration, reason string, err error) {
	start := time.Now()
	if rel, r := l.tryAcquire(secretID); rel != nil {
		return rel, 0, "", nil
	} else {
		reason = r
	}

	if l.queueTimeout <= 0 {
		return nil, 0, reason, ErrTaskQueueTimeout
	}

	timer := time.NewTimer(l.queueTimeout)
	defer timer.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, time.Since(start), rejectReasonCanceled, ctx.Err()
		case <-timer.C:
			return nil, time.Since(start), reason, ErrTaskQueueTimeout
		case <-ticker.C:
			if rel, r := l.tryAcquire(secretID); rel != nil {
				return rel, time.Since(start), "", nil
			} else {
				reason = r
			}
		}
	}
}

// defaultTaskLimiter 按配置文件构建限流器(供 Config 与懒加载使用)。
func defaultTaskLimiter() *taskLimiter {
	tc := conf.C().Task
	return newTaskLimiter(
		tc.MaxConcurrent,
		tc.MaxConcurrentPerSecret,
		time.Duration(tc.QueueTimeoutSecond)*time.Second,
	)
}
