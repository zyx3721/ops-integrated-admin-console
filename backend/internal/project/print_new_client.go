package project

import (
	"bytes"
	crand "crypto/rand"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	printNewSignURIPrefix = "/cpms"
	printNewSM4KeyText    = "#iSn##s$olu.@@sm"
	printNewSignSalt      = "eebc76c9ed0d44fbbd42ab2ab43df333:36fcbd2d8bab41f99375413c6b7b666b"
)

type printNewCtx struct {
	client *http.Client
	token  string
}

type printNewRequestOptions struct {
	method   string
	path     string
	data     map[string]interface{}
	params   map[string]interface{}
	jsonBody map[string]interface{}
	formData map[string]interface{}
}

func printNewEndpoint(path string) string {
	return joinBaseURL(runtimeCfg.PrintNewAPIURL, path)
}

func printNewCanonicalValue(v interface{}) string {
	return toString(v)
}

func printNewFlattenCanonical(value interface{}, formMode bool) ([]string, map[string]string) {
	keys := make([]string, 0)
	objMap := make(map[string]string)
	var rec func(v interface{}, prefix string)
	rec = func(v interface{}, prefix string) {
		switch item := v.(type) {
		case []interface{}:
			for i, one := range item {
				rec(one, fmt.Sprintf("%s[%d]", prefix, i))
			}
		case map[string]interface{}:
			for k, one := range item {
				child := ""
				if formMode && prefix != "" {
					child = prefix + "[" + k + "]"
				} else if prefix != "" {
					child = prefix + "." + k
				} else {
					child = k
				}
				rec(one, child)
			}
		default:
			if item == nil {
				return
			}
			if s, ok := item.(string); ok && strings.TrimSpace(s) == "" {
				return
			}
			keys = append(keys, prefix)
			objMap[prefix] = printNewCanonicalValue(item)
		}
	}
	rec(value, "")
	return keys, objMap
}

func printNewCanonicalPart(value map[string]interface{}, path string, formMode bool) string {
	merged := make(map[string]interface{}, len(value)+1)
	for k, v := range value {
		merged[k] = v
	}
	merged["requestURI"] = path
	keys, objMap := printNewFlattenCanonical(merged, formMode)
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+objMap[k])
	}
	return strings.Join(parts, "&")
}

func printNewBuildRequestMD5(path string, data map[string]interface{}, dataFormMode bool, params map[string]interface{}, paramsFormMode bool) string {
	sPart := ""
	oPart := ""
	hasData := data != nil
	hasParams := params != nil
	if hasData {
		sPart = printNewCanonicalPart(data, path, dataFormMode)
	}
	if hasParams {
		oPart = printNewCanonicalPart(params, path, paramsFormMode)
	}
	canonical := ""
	switch {
	case hasData && hasParams:
		canonical = sPart + "&" + oPart
	case hasData:
		canonical = sPart
	case hasParams:
		canonical = oPart
	default:
		canonical = "requestURI=" + path
	}
	return md5Hex(canonical)
}

func md5Hex(text string) string {
	sum := md5.Sum([]byte(text))
	return fmt.Sprintf("%x", sum)
}

func printNewUUID() (string, error) {
	b := make([]byte, 16)
	if _, err := crand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func printNewBuildAccessSign(md5HexValue string) (string, error) {
	nonce, err := printNewUUID()
	if err != nil {
		return "", err
	}
	msg := fmt.Sprintf("%s:%d:%s:web:%s", printNewSignSalt, time.Now().UnixMilli(), nonce, md5HexValue)
	return aesECBEncryptBase64(msg, printNewSM4KeyText)
}

func printNewStringMap(value map[string]interface{}) map[string]string {
	out := make(map[string]string, len(value))
	for k, v := range value {
		if v == nil {
			out[k] = ""
			continue
		}
		out[k] = toString(v)
	}
	return out
}

func printNewSortedKeys(value map[string]string) []string {
	keys := make([]string, 0, len(value))
	for k := range value {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func printNewRequest(ctx *printNewCtx, opts printNewRequestOptions) (map[string]interface{}, error) {
	signPath := printNewSignURIPrefix + opts.path
	endpoint := printNewEndpoint(opts.path)

	var (
		req    *http.Request
		rawErr error
		md5HexValue string
	)
	switch {
	case opts.formData != nil:
		md5HexValue = printNewBuildRequestMD5(signPath, opts.formData, true, nil, false)
		formStrings := printNewStringMap(opts.formData)
		body := &strings.Builder{}
		writer := multipart.NewWriter(body)
		for _, k := range printNewSortedKeys(formStrings) {
			if err := writer.WriteField(k, formStrings[k]); err != nil {
				return nil, err
			}
		}
		if err := writer.Close(); err != nil {
			return nil, err
		}
		req, rawErr = http.NewRequest(opts.method, endpoint, strings.NewReader(body.String()))
		if rawErr != nil {
			return nil, rawErr
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())
	case opts.jsonBody != nil:
		md5HexValue = printNewBuildRequestMD5(signPath, opts.jsonBody, false, nil, false)
		buf := &bytes.Buffer{}
		encoder := json.NewEncoder(buf)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(opts.jsonBody); err != nil {
			return nil, err
		}
		req, rawErr = http.NewRequest(opts.method, endpoint, bytes.NewReader(buf.Bytes()))
		if rawErr != nil {
			return nil, rawErr
		}
		req.Header.Set("Content-Type", "application/json")
	case opts.data != nil:
		md5HexValue = printNewBuildRequestMD5(signPath, opts.data, true, nil, false)
		formStrings := printNewStringMap(opts.data)
		form := url.Values{}
		for k, v := range formStrings {
			form.Set(k, v)
		}
		req, rawErr = http.NewRequest(opts.method, endpoint, strings.NewReader(form.Encode()))
		if rawErr != nil {
			return nil, rawErr
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	default:
		md5HexValue = printNewBuildRequestMD5(signPath, nil, false, opts.params, false)
		if opts.params != nil {
			form := url.Values{}
			for k, v := range printNewStringMap(opts.params) {
				form.Set(k, v)
			}
			endpoint = endpoint + "?" + form.Encode()
		}
		req, rawErr = http.NewRequest(opts.method, endpoint, nil)
		if rawErr != nil {
			return nil, rawErr
		}
	}

	sign, err := printNewBuildAccessSign(md5HexValue)
	if err != nil {
		return nil, err
	}
	req.Header.Set("client", "web")
	req.Header.Set("platform", "windows")
	req.Header.Set("Accept-Language", "zh-CN")
	req.Header.Set("access_sign", sign)
	if ctx.token != "" {
		req.Header.Set("Authorization", ctx.token)
	}

	resp, err := ctx.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("接口异常。状态码: %d, 响应: %s", resp.StatusCode, truncate(string(body), 200))
	}
	var out map[string]interface{}
	if err = json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("json decode failed: %w", err)
	}
	return out, nil
}

func printNewLogin(username, password string) (*printNewCtx, error) {
	ctx := &printNewCtx{client: newHTTPClient(30 * time.Second)}
	pwdEnc, err := sm4EncryptHex(printNewSM4KeyText, password)
	if err != nil {
		return nil, err
	}
	result, err := printNewRequest(ctx, printNewRequestOptions{
		method: http.MethodPost,
		path:   "/api/login/userLogin",
		data: map[string]interface{}{
			"loginType":   "1",
			"userName":    username,
			"password":    pwdEnc,
			"loginClient": "web",
		},
	})
	if err != nil {
		return nil, err
	}
	if toInt(result["code"]) != 200 {
		return nil, fmt.Errorf("login failed: %s", toString(result["msg"]))
	}
	data, _ := result["data"].(map[string]interface{})
	token := ""
	if data != nil {
		token = toString(data["token"])
	}
	if token == "" {
		return nil, fmt.Errorf("login failed: token is missing")
	}
	ctx.token = token
	return ctx, nil
}

func printNewMapSlice(result map[string]interface{}, field string) []interface{} {
	data, _ := result["data"].(map[string]interface{})
	if data == nil {
		return []interface{}{}
	}
	return toSlice(data[field])
}

func printNewGetDeptList(ctx *printNewCtx) ([]interface{}, error) {
	result, err := printNewRequest(ctx, printNewRequestOptions{
		method: http.MethodGet,
		path:   "/api/departManager/list",
		params: map[string]interface{}{"pageNumber": "1", "pageSize": "100"},
	})
	if err != nil {
		return nil, err
	}
	return printNewMapSlice(result, "records"), nil
}

func printNewGetRoleList(ctx *printNewCtx) ([]interface{}, error) {
	result, err := printNewRequest(ctx, printNewRequestOptions{
		method: http.MethodPost,
		path:   "/api/role/info/list",
		data:   map[string]interface{}{"pageNumber": "1", "pageSize": "50"},
	})
	if err != nil {
		return nil, err
	}
	return printNewMapSlice(result, "records"), nil
}

func printNewSearchUsers(ctx *printNewCtx, searchKey, searchContent string) ([]interface{}, error) {
	params := map[string]interface{}{"pageNumber": "1", "pageSize": "500"}
	if searchKey != "" {
		paramKey := searchKey
		if searchKey == "userEmail" {
			paramKey = "email"
		}
		params[paramKey] = searchContent
	}
	result, err := printNewRequest(ctx, printNewRequestOptions{
		method: http.MethodGet,
		path:   "/api/userManager/list",
		params: params,
	})
	if err != nil {
		return nil, err
	}
	return printNewMapSlice(result, "records"), nil
}

func printNewGetUserInfo(ctx *printNewCtx, userID string) (map[string]interface{}, error) {
	result, err := printNewRequest(ctx, printNewRequestOptions{
		method: http.MethodGet,
		path:   "/api/userManager/getUserInfo/" + userID,
	})
	if err != nil {
		return nil, err
	}
	if toInt(result["code"]) != 200 {
		return nil, fmt.Errorf("无法获取用户详情")
	}
	data, _ := result["data"].(map[string]interface{})
	if data == nil {
		return nil, fmt.Errorf("无法获取用户详情")
	}
	return data, nil
}

func printNewAddUser(ctx *printNewCtx, form map[string]interface{}) (map[string]interface{}, error) {
	return printNewRequest(ctx, printNewRequestOptions{
		method:   http.MethodPost,
		path:     "/api/userManager/add",
		formData: form,
	})
}

func printNewModifyUser(ctx *printNewCtx, userID string, payload map[string]interface{}) (map[string]interface{}, error) {
	return printNewRequest(ctx, printNewRequestOptions{
		method:   http.MethodPost,
		path:     "/api/userManager/modify/" + userID,
		jsonBody: payload,
	})
}

func printNewResetPassword(ctx *printNewCtx, userID string) (map[string]interface{}, error) {
	return printNewRequest(ctx, printNewRequestOptions{
		method: http.MethodPost,
		path:   "/api/userManager/resetPassword/" + userID,
		data:   map[string]interface{}{},
	})
}

func printNewSetUserStatus(ctx *printNewCtx, userID string, userStatus int) (map[string]interface{}, error) {
	return printNewRequest(ctx, printNewRequestOptions{
		method: http.MethodPost,
		path:   "/api/userManager/forbidden/" + userID,
		data:   map[string]interface{}{"userStatus": userStatus},
	})
}

func printNewDeleteUsers(ctx *printNewCtx, userIDs []string) (map[string]interface{}, error) {
	ids := make([]interface{}, 0, len(userIDs))
	for _, one := range userIDs {
		ids = append(ids, one)
	}
	return printNewRequest(ctx, printNewRequestOptions{
		method:   http.MethodPost,
		path:     "/api/userManager/batchDelete",
		jsonBody: map[string]interface{}{"userIds": ids},
	})
}
