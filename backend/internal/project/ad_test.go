package project

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newADDeleteTestServer(deleted *[]string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/GetLeaveUser/":
			_ = r.ParseForm()
			name := r.FormValue("searchvalue")
			if name == "u1" || name == "u2" || name == "u3" {
				_, _ = w.Write([]byte(`{"message":[{"sAMAccountName":"` + name + `","distinguishedName":"CN=` + name + `,DC=test"}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"message":[]}`))
		case "/delObject/":
			_ = r.ParseForm()
			dn := r.FormValue("dn")
			*deleted = append(*deleted, dn)
			if strings.Contains(dn, "CN=u2,") {
				_, _ = w.Write([]byte(`{"isSuccess":false}`))
				return
			}
			_, _ = w.Write([]byte(`{"isSuccess":true}`))
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestADDeleteUserBatch(t *testing.T) {
	deleted := make([]string, 0)
	srv := newADDeleteTestServer(&deleted)
	defer srv.Close()

	oldCfg := runtimeCfg
	SetConfig(Config{ADAPIURL: srv.URL})
	defer SetConfig(oldCfg)

	events := make([]ProgressEvent, 0, 4)
	res := adDeleteUser(srv.Client(), map[string]interface{}{
		"name":          "u1，u2/u3/missing@test",
		"__progress_cb": ProgressCallback(func(ev ProgressEvent) { events = append(events, ev) }),
	})
	if !res.OK || res.Message != "删除完成 2/4" {
		t.Fatalf("unexpected batch result: %+v", res)
	}
	items, ok := res.Data["items"].([]map[string]interface{})
	if !ok || len(items) != 4 {
		t.Fatalf("unexpected items: %#v", res.Data["items"])
	}
	if items[0]["username"] != "u1" || items[0]["ok"] != true {
		t.Fatalf("unexpected u1 item: %#v", items[0])
	}
	if items[1]["username"] != "u2" || items[1]["ok"] != false || items[1]["error"] != "执行失败" {
		t.Fatalf("unexpected u2 item: %#v", items[1])
	}
	if items[2]["username"] != "u3" || items[2]["ok"] != true {
		t.Fatalf("unexpected u3 item: %#v", items[2])
	}
	if items[3]["username"] != "missing" || items[3]["ok"] != false || items[3]["error"] != "用户不存在" {
		t.Fatalf("unexpected missing item: %#v", items[3])
	}
	if len(deleted) != 3 || deleted[0] != "CN=u1,DC=test" || deleted[1] != "CN=u2,DC=test" || deleted[2] != "CN=u3,DC=test" {
		t.Fatalf("unexpected deleted dns: %#v", deleted)
	}
	logText := strings.TrimSpace(toString(res.Data["log_text"]))
	wantLog := "用户 u1 删除成功\n用户 u2 删除失败：执行失败\n用户 u3 删除成功\n用户 missing 删除失败：用户不存在"
	if logText != wantLog {
		t.Fatalf("unexpected log text: %q", logText)
	}
	if len(events) != 4 || events[3].Processed != 4 || events[3].Total != 4 {
		t.Fatalf("unexpected progress events: %#v", events)
	}
	if events[1].Log != "用户 u2 删除失败：执行失败" {
		t.Fatalf("unexpected progress log: %#v", events[1])
	}
}

func TestADDeleteUserSingleAndEmpty(t *testing.T) {
	deleted := make([]string, 0)
	srv := newADDeleteTestServer(&deleted)
	defer srv.Close()

	oldCfg := runtimeCfg
	SetConfig(Config{ADAPIURL: srv.URL})
	defer SetConfig(oldCfg)

	res := adDeleteUser(srv.Client(), map[string]interface{}{"name": "u1"})
	if !res.OK || res.Message != "删除用户成功" {
		t.Fatalf("unexpected single success result: %+v", res)
	}
	if strings.TrimSpace(toString(res.Data["log_text"])) != "用户 u1 删除成功" {
		t.Fatalf("unexpected single success log: %#v", res.Data)
	}

	res = adDeleteUser(srv.Client(), map[string]interface{}{"name": "missing"})
	if res.OK || res.Error != "用户不存在" || res.Message != "删除用户失败" {
		t.Fatalf("unexpected single failure result: %+v", res)
	}

	res = adDeleteUser(srv.Client(), map[string]interface{}{"name": " ，；/"})
	if res.OK || res.Error != "必填项不能为空" {
		t.Fatalf("unexpected empty result: %+v", res)
	}

	res = adDeleteUser(srv.Client(), map[string]interface{}{
		"users": []interface{}{"u1@vdesktop.sunline.cn", "u3"},
	})
	if !res.OK || res.Message != "删除完成 2/2" {
		t.Fatalf("unexpected array users result: %+v", res)
	}
}
