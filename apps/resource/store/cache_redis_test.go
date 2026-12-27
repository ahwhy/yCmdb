package store

import (
	"testing"
	"time"
)

func TestNewRedisBackendRequiresAddr(t *testing.T) {
	if _, err := newRedisBackend(RedisOptions{}, time.Second); err == nil {
		t.Fatal("expected error when addr is empty")
	}
}

func TestNewRedisBackendPingFailure(t *testing.T) {
	// 使用不可达端口快速验证: 建连失败应返回错误而不是阻塞或 panic
	_, err := newRedisBackend(RedisOptions{
		Addr:        "127.0.0.1:1",
		DialTimeout: 100 * time.Millisecond,
		ReadTimeout: 100 * time.Millisecond,
	}, time.Second)
	if err == nil {
		t.Fatal("expected ping error for unreachable redis addr")
	}
}
