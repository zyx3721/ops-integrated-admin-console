package project

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

type Session interface {
	Operate(action string, params map[string]interface{}) (projectResult, error)
	Keepalive() error
	Close() error
}

type adSession struct {
	client *http.Client
}

func (s *adSession) Operate(action string, params map[string]interface{}) (projectResult, error) {
	return adOperate(s.client, action, params), nil
}

func (s *adSession) Keepalive() error {
	_, err := adSearchRaw(s.client, "a")
	return err
}

func (s *adSession) Close() error {
	return nil
}

type printSession struct {
	ctx *printCtx
}

func (s *printSession) Operate(action string, params map[string]interface{}) (projectResult, error) {
	return printOperate(s.ctx, action, params), nil
}

func (s *printSession) Keepalive() error {
	_, err := printSearchUserRaw(s.ctx, "fullname", "a")
	return err
}

func (s *printSession) Close() error {
	return nil
}

type printNewSession struct {
	ctx *printNewCtx
}

func (s *printNewSession) Operate(action string, params map[string]interface{}) (projectResult, error) {
	return printNewOperate(s.ctx, action, params), nil
}

func (s *printNewSession) Keepalive() error {
	_, err := printNewGetDeptList(s.ctx)
	return err
}

func (s *printNewSession) Close() error {
	return nil
}

type vpnSession struct {
	mu       sync.Mutex
	username string
	password string
	host     string
	shell    *vpnShell
}

func newVPNSession(username, password, host string) (*vpnSession, error) {
	client, err := vpnLogin(username, password, host, 22)
	if err != nil {
		return nil, err
	}
	shell, err := newVPNShell(client)
	if err != nil {
		_ = client.Close()
		return nil, err
	}
	return &vpnSession{
		username: username,
		password: password,
		host:     host,
		shell:    shell,
	}, nil
}

func (s *vpnSession) Operate(action string, params map[string]interface{}) (projectResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.ensureShellLocked(); err != nil {
		return projectResult{}, err
	}

	result := vpnOperate(s, action, params)
	if !shouldReconnectVPNResult(result) {
		return result, nil
	}

	if err := s.reconnectLocked(); err != nil {
		return result, nil
	}
	return vpnOperate(s, action, params), nil
}

func (s *vpnSession) Keepalive() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureShellLocked(); err != nil {
		return err
	}
	_, err := vpnFetchSections(s)
	return err
}

// run 供 vpnOperate 下发单条命令；连接失效时自动重建 shell 并重试一次
func (s *vpnSession) run(command string) (string, error) {
	if s.shell == nil {
		if err := s.reconnectLocked(); err != nil {
			return "", err
		}
	}
	out, err := s.shell.run(command)
	if err == nil || !isVPNConnError(err) {
		return out, err
	}
	if rerr := s.reconnectLocked(); rerr != nil {
		return out, err
	}
	return s.shell.run(command)
}

// isVPNConnError 判断错误是否属于连接失效，需要重建 shell 后重试
func isVPNConnError(err error) bool {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "eof") ||
		strings.Contains(text, "broken pipe") ||
		strings.Contains(text, "connection reset") ||
		strings.Contains(text, "closed network connection")
}

func (s *vpnSession) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.shell == nil {
		return nil
	}
	err := s.shell.Close()
	s.shell = nil
	return err
}

func (s *vpnSession) ensureShellLocked() error {
	if s.shell != nil {
		return nil
	}
	return s.reconnectLocked()
}

func (s *vpnSession) reconnectLocked() error {
	if s.shell != nil {
		_ = s.shell.Close()
		s.shell = nil
	}
	client, err := vpnLogin(s.username, s.password, s.host, 22)
	if err != nil {
		return err
	}
	shell, err := newVPNShell(client)
	if err != nil {
		_ = client.Close()
		return err
	}
	s.shell = shell
	return nil
}

func shouldReconnectVPNResult(res projectResult) bool {
	if res.OK {
		return false
	}
	text := strings.ToLower(strings.TrimSpace(res.Error))
	if text == "" {
		text = strings.ToLower(strings.TrimSpace(res.Message))
	}
	if text == "" {
		return false
	}
	for _, one := range []string{
		"connection reset",
		"broken pipe",
		"closed network connection",
		"use of closed network connection",
		"failed to open session",
		"unable to open channel",
		"eof",
	} {
		if strings.Contains(text, one) {
			return true
		}
	}
	return false
}

func OpenSession(projectType, username, password string) (Session, string, error) {
	switch projectType {
	case "ad":
		client, err := adLogin(username, password)
		if err != nil {
			return nil, "AD 登录失败", err
		}
		return &adSession{client: client}, "AD 登录成功", nil
	case "print":
		ctx, err := printLogin(username, password)
		if err != nil {
			return nil, "打印管理登录失败", err
		}
		return &printSession{ctx: ctx}, "打印管理登录成功", nil
	case "print_new":
		ctx, err := printNewLogin(username, password)
		if err != nil {
			return nil, "新打印管理登录失败", err
		}
		return &printNewSession{ctx: ctx}, "新打印管理登录成功", nil
	case "vpn":
		session, err := newVPNSession(username, password, runtimeCfg.VPNSshAddr)
		if err != nil {
			return nil, "VPN 登录失败", err
		}
		return session, "VPN 登录成功", nil
	default:
		return nil, "", fmt.Errorf("unknown project type: %s", projectType)
	}
}
