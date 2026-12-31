package project

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newPrintNewDeleteTestServer(deleted *[]string, emailSearches *[]string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/userManager/list":
			query := r.URL.Query()
			account := query.Get("userAccount")
			email := query.Get("email")
			if email != "" && emailSearches != nil {
				*emailSearches = append(*emailSearches, email)
			}
			records := make([]map[string]interface{}, 0)
			switch {
			case account == "u1":
				records = append(records, map[string]interface{}{"userId": "1", "userAccount": "u1"})
			case account == "u2":
				records = append(records, map[string]interface{}{"userId": "2", "userAccount": "u2"})
			case account == "u3":
				records = append(records, map[string]interface{}{"userId": "3", "userAccount": "u3"})
			case email == "a@test.com":
				records = append(records, map[string]interface{}{"userId": "10", "userAccount": "userA", "userEmail": "a@test.com"})
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"code": 200,
				"data": map[string]interface{}{"records": records},
			})
		case "/api/userManager/batchDelete":
			var body map[string]interface{}
			_ = json.NewDecoder(r.Body).Decode(&body)
			ids := toSlice(body["userIds"])
			for _, one := range ids {
				id := toString(one)
				*deleted = append(*deleted, id)
				if id == "2" {
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"code": 500, "msg": "无权限"})
					return
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"code": 200, "msg": "ok"})
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestPrintNewDeleteUserBatch(t *testing.T) {
	deleted := make([]string, 0)
	srv := newPrintNewDeleteTestServer(&deleted, nil)
	defer srv.Close()

	oldCfg := runtimeCfg
	SetConfig(Config{PrintNewAPIURL: srv.URL})
	defer SetConfig(oldCfg)

	ctx := &printNewCtx{client: srv.Client(), token: "test-token"}
	events := make([]ProgressEvent, 0, 4)
	res := printNewDeleteUserAction(ctx, map[string]interface{}{
		"search_key":     "userAccount",
		"search_content": "u1，u2/u3/missing",
		"__progress_cb":  ProgressCallback(func(ev ProgressEvent) { events = append(events, ev) }),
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
	if items[1]["username"] != "u2" || items[1]["ok"] != false || items[1]["error"] != "无权限" {
		t.Fatalf("unexpected u2 item: %#v", items[1])
	}
	if items[2]["username"] != "u3" || items[2]["ok"] != true {
		t.Fatalf("unexpected u3 item: %#v", items[2])
	}
	if items[3]["username"] != "missing" || items[3]["ok"] != false || items[3]["error"] != "该打印机用户不存在" {
		t.Fatalf("unexpected missing item: %#v", items[3])
	}
	if len(deleted) != 3 || deleted[0] != "1" || deleted[1] != "2" || deleted[2] != "3" {
		t.Fatalf("unexpected deleted ids: %#v", deleted)
	}
	wantLog := "用户 u1 删除成功\n用户 u2 删除失败：无权限\n用户 u3 删除成功\n用户 missing 删除失败：该打印机用户不存在"
	if strings.TrimSpace(toString(res.Data["log_text"])) != wantLog {
		t.Fatalf("unexpected log text: %q", res.Data["log_text"])
	}
	if len(events) != 4 || events[3].Processed != 4 || events[3].Total != 4 {
		t.Fatalf("unexpected progress events: %#v", events)
	}
}

func TestPrintNewDeleteUserSingleAndEmail(t *testing.T) {
	deleted := make([]string, 0)
	emailSearches := make([]string, 0)
	srv := newPrintNewDeleteTestServer(&deleted, &emailSearches)
	defer srv.Close()

	oldCfg := runtimeCfg
	SetConfig(Config{PrintNewAPIURL: srv.URL})
	defer SetConfig(oldCfg)

	ctx := &printNewCtx{client: srv.Client(), token: "test-token"}
	res := printNewDeleteUserAction(ctx, map[string]interface{}{
		"search_key":     "userAccount",
		"search_content": "u1",
	})
	if !res.OK || res.Message != "删除用户成功" || strings.TrimSpace(toString(res.Data["log_text"])) != "用户 u1 删除成功" {
		t.Fatalf("unexpected single success result: %+v", res)
	}

	res = printNewDeleteUserAction(ctx, map[string]interface{}{
		"search_key":     "userAccount",
		"search_content": "missing",
	})
	if res.OK || res.Error != "该打印机用户不存在" || res.Message != "删除用户失败" {
		t.Fatalf("unexpected single failure result: %+v", res)
	}

	res = printNewDeleteUserAction(ctx, map[string]interface{}{
		"search_key":     "userAccount",
		"search_content": " ，；/",
	})
	if res.OK || res.Error != "查询值不能为空" {
		t.Fatalf("unexpected empty result: %+v", res)
	}

	res = printNewDeleteUserAction(ctx, map[string]interface{}{
		"search_key":     "userEmail",
		"search_content": "a@test.com",
	})
	if !res.OK || strings.TrimSpace(toString(res.Data["log_text"])) != "用户 userA 删除成功" {
		t.Fatalf("unexpected email result: %+v", res)
	}
	if len(emailSearches) != 1 || emailSearches[0] != "a@test.com" {
		t.Fatalf("unexpected email searches: %#v", emailSearches)
	}

	res = printNewDeleteUserAction(ctx, map[string]interface{}{
		"search_key":    "userAccount",
		"search_values": []interface{}{"u1", "u3"},
	})
	if !res.OK || res.Message != "删除完成 2/2" {
		t.Fatalf("unexpected values array result: %+v", res)
	}
}
