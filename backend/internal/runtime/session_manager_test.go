package runtime

import (
	"errors"
	"sync"
	"testing"
	"time"

	"ops-admin-backend/internal/project"
)

type fakeSession struct {
	mu            sync.Mutex
	keepaliveErr  error
	keepaliveHits int
	closed        bool
}

func (f *fakeSession) Operate(action string, params map[string]interface{}) (projectResult, error) {
	return projectResult{}, nil
}

func (f *fakeSession) Keepalive() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.keepaliveHits++
	return f.keepaliveErr
}

func (f *fakeSession) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

func newTestUser() authedUser {
	return authedUser{ID: 1, Username: "admin", Token: "token-1"}
}

func TestKeepaliveOnlyTouchesCachedSessions(t *testing.T) {
	m := newProjectSessionManager()
	if got := m.keepalive("token-1"); len(got) != 0 {
		t.Fatalf("无缓存会话时应返回空结果，实际: %v", got)
	}

	session := &fakeSession{}
	m.setLocked(&managedProjectSession{
		token:       "token-1",
		projectType: "vpn",
		session:     session,
		lastUsedAt:  time.Now().Add(-time.Minute),
	})

	got := m.keepalive("token-1")
	if len(got) != 1 || got[0]["project_type"] != "vpn" || got[0]["ok"] != true {
		t.Fatalf("保活结果不符合预期: %v", got)
	}
	if session.keepaliveHits != 1 {
		t.Fatalf("期望保活调用 1 次，实际 %d 次", session.keepaliveHits)
	}
	if m.get("token-1", "vpn") == nil {
		t.Fatal("保活成功后会话应保留在缓存中")
	}
}

func TestKeepaliveDropsFailedSessions(t *testing.T) {
	m := newProjectSessionManager()
	session := &fakeSession{keepaliveErr: errors.New("connection reset")}
	m.setLocked(&managedProjectSession{
		token:       "token-1",
		projectType: "ad",
		session:     session,
		lastUsedAt:  time.Now(),
	})

	got := m.keepalive("token-1")
	if len(got) != 1 || got[0]["ok"] != false {
		t.Fatalf("保活结果不符合预期: %v", got)
	}
	if m.get("token-1", "ad") != nil {
		t.Fatal("保活失败的会话应从缓存移除")
	}
	if !session.closed {
		t.Fatal("保活失败的会话应被关闭")
	}
}

func TestEnsureReusesFreshSession(t *testing.T) {
	m := newProjectSessionManager()
	u := newTestUser()
	session := &fakeSession{}
	entry := &managedProjectSession{
		token:       u.Token,
		projectType: "vpn",
		username:    "u",
		password:    "p",
		session:     session,
		lastUsedAt:  time.Now(),
	}
	m.setLocked(entry)

	got, didLogin, _, err := m.ensure(u, "vpn", "u", "p", 10*time.Minute)
	if err != nil {
		t.Fatalf("未过期会话应直接复用，实际报错: %v", err)
	}
	if didLogin {
		t.Fatal("未过期会话不应重新登录")
	}
	if got != entry {
		t.Fatal("应返回缓存中的同一会话")
	}
	if session.closed {
		t.Fatal("复用会话不应被关闭")
	}
}

func TestEnsureDropsIdleExpiredSession(t *testing.T) {
	m := newProjectSessionManager()
	u := newTestUser()
	session := &fakeSession{}
	m.setLocked(&managedProjectSession{
		token:       u.Token,
		projectType: "unknown",
		username:    "u",
		password:    "p",
		session:     session,
		lastUsedAt:  time.Now().Add(-11 * time.Minute),
	})

	if _, _, _, err := m.ensure(u, "unknown", "u", "p", 10*time.Minute); err == nil {
		t.Fatal("空闲超时的会话应触发重建（unknown 项目类型将返回错误）")
	}
	if m.get(u.Token, "unknown") != nil {
		t.Fatal("空闲超时的会话应先从缓存移除")
	}
	if !session.closed {
		t.Fatal("空闲超时的旧会话应被同步关闭")
	}
}

func TestCloseAllClosesEverySession(t *testing.T) {
	m := newProjectSessionManager()
	first := &fakeSession{}
	second := &fakeSession{}
	m.setLocked(&managedProjectSession{
		token:       "token-1",
		projectType: "vpn",
		session:     first,
		lastUsedAt:  time.Now(),
	})
	m.setLocked(&managedProjectSession{
		token:       "token-2",
		projectType: "ad",
		session:     second,
		lastUsedAt:  time.Now(),
	})

	if got := m.closeAll(); got != 2 {
		t.Fatalf("期望关闭 2 个会话，实际 %d 个", got)
	}
	if !first.closed || !second.closed {
		t.Fatal("全部会话都应被关闭")
	}
	if m.get("token-1", "vpn") != nil || m.get("token-2", "ad") != nil {
		t.Fatal("关闭后缓存应被清空")
	}
	if got := m.closeAll(); got != 0 {
		t.Fatalf("重复关闭应返回 0，实际 %d", got)
	}
}

func TestIsExpiredChecksIdleAndCredentials(t *testing.T) {
	m := newProjectSessionManager()
	ttl := 10 * time.Minute
	now := time.Now()

	item := &managedProjectSession{
		username:   "u",
		password:   "p",
		session:    &fakeSession{},
		lastUsedAt: now.Add(-9 * time.Minute),
	}
	if m.isExpiredLocked(item, "u", "p", ttl, now) {
		t.Fatal("空闲时长未超 TTL 不应判定过期")
	}

	item.lastUsedAt = now.Add(-11 * time.Minute)
	if !m.isExpiredLocked(item, "u", "p", ttl, now) {
		t.Fatal("空闲时长超过 TTL 应判定过期")
	}

	if !m.isExpiredLocked(item, "u2", "p", ttl, now) {
		t.Fatal("凭据变更应判定过期")
	}

	if !m.isExpiredLocked(nil, "u", "p", ttl, now) {
		t.Fatal("空会话应判定过期")
	}
}

var _ project.Session = (*fakeSession)(nil)
