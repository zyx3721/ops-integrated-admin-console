package project

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

const printNewDefaultRoleID = "3"

var printNewSexMap = map[string]int{"male": 1, "female": 2, "unknown": 0}

var printNewStatusMap = map[string]int{"enabled": 1, "disabled": 2}

type printNewSearchItem struct {
	Name     string `json:"name"`
	Fullname string `json:"fullname"`
	Email    string `json:"email"`
	Dept     string `json:"dept"`
	Role     string `json:"role"`
}

func printNewStripRootLevel(path string) string {
	if path != "" && strings.Contains(path, "/") {
		return strings.SplitN(path, "/", 2)[1]
	}
	return path
}

func printNewFormatRoleTitle(roleTitle string) string {
	text := strings.TrimSpace(roleTitle)
	if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
		text = text[1 : len(text)-1]
	}
	parts := make([]string, 0)
	for _, one := range strings.Split(text, ",") {
		if strings.TrimSpace(one) == "" {
			continue
		}
		parts = append(parts, one)
	}
	return strings.Join(parts, "|")
}

func printNewBuildDeptOptions(deptList []interface{}) ([]string, map[string]string) {
	displayMap := make(map[string]string)
	for _, one := range deptList {
		dept, ok := one.(map[string]interface{})
		if !ok {
			continue
		}
		seqName := toString(dept["seqName"])
		if seqName == "" {
			seqName = toString(dept["departName"])
		}
		if seqName == "" || !strings.Contains(seqName, "/") {
			continue
		}
		displayMap[printNewStripRootLevel(seqName)] = seqName
	}
	displays := make([]string, 0, len(displayMap))
	for key := range displayMap {
		displays = append(displays, key)
	}
	sort.Strings(displays)
	return displays, displayMap
}

func printNewGetDeptID(ctx *printNewCtx, section string) (string, error) {
	deptList, err := printNewGetDeptList(ctx)
	if err != nil {
		return "", err
	}
	for _, one := range deptList {
		dept, ok := one.(map[string]interface{})
		if ok && toString(dept["seqName"]) == section {
			return toString(dept["departId"]), nil
		}
	}
	return "", nil
}

func printNewAllowedSearchKey(v interface{}) string {
	switch strings.TrimSpace(toString(v)) {
	case "userAccount", "userName", "userEmail":
		return strings.TrimSpace(toString(v))
	default:
		return "userName"
	}
}

func printNewSexText(userSex interface{}) string {
	if text, ok := map[int]string{1: "male", 2: "female"}[toInt(userSex)]; ok {
		return text
	}
	return "unknown"
}

func printNewStatusText(userStatus interface{}) string {
	if toInt(userStatus) == 1 {
		return "enabled"
	}
	return "disabled"
}

func printNewParseRoleIDs(userRoleID interface{}) []string {
	raw := strings.TrimSpace(toString(userRoleID))
	ids := make([]string, 0)
	if raw == "" {
		return ids
	}
	var parsed []interface{}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return ids
	}
	for _, one := range parsed {
		id := strings.TrimSpace(toString(one))
		if id == "" {
			continue
		}
		ids = append(ids, id)
	}
	return ids
}

func printNewNormalizeRoleIDs(v interface{}) []string {
	raw := make([]string, 0)
	switch vv := v.(type) {
	case string:
		raw = strings.Split(vv, ",")
	case []interface{}:
		for _, one := range vv {
			raw = append(raw, toString(one))
		}
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, len(raw))
	for _, one := range raw {
		id := strings.TrimSpace(one)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func printNewFindUser(ctx *printNewCtx, searchKey, searchContent string) (map[string]interface{}, bool, error) {
	records, err := printNewSearchUsers(ctx, searchKey, searchContent)
	if err != nil {
		return nil, false, err
	}
	for _, one := range records {
		record, ok := one.(map[string]interface{})
		if !ok {
			continue
		}
		field := strings.TrimSpace(toString(record[searchKey]))
		if field == strings.TrimSpace(searchContent) {
			return record, true, nil
		}
	}
	return nil, false, nil
}

func printNewOperate(ctx *printNewCtx, action string, p map[string]interface{}) projectResult {
	switch action {
	case "add_user":
		return printNewAddUserAction(ctx, p)
	case "search_user":
		return printNewSearchUserAction(ctx, p)
	case "get_user":
		return printNewGetUserAction(ctx, p)
	case "reset_password":
		return printNewResetPasswordAction(ctx, p)
	case "modify_user":
		return printNewModifyUserAction(ctx, p)
	case "delete_user":
		return printNewDeleteUserAction(ctx, p)
	case "get_meta":
		return printNewGetMetaAction(ctx)
	default:
		return projectResult{OK: false, Message: "不支持的新打印管理操作", Error: "不支持的操作"}
	}
}

func printNewAddUserAction(ctx *printNewCtx, p map[string]interface{}) projectResult {
	name := strings.TrimSpace(toString(p["name"]))
	fullname := strings.TrimSpace(toString(p["fullname"]))
	sex := strings.TrimSpace(toString(p["sex"]))
	email := strings.TrimSpace(toString(p["email"]))
	section := strings.TrimSpace(toString(p["section"]))
	if name == "" || fullname == "" || sex == "" || section == "" {
		return projectResult{OK: false, Message: "添加失败", Error: "必填项不能为空"}
	}
	if email != "" && !isValidEmail(email) {
		return projectResult{OK: false, Message: "添加失败", Error: "邮箱格式不正确"}
	}
	deptID, err := printNewGetDeptID(ctx, section)
	if err != nil {
		return projectResult{OK: false, Message: "添加失败", Error: err.Error()}
	}
	if deptID == "" {
		return projectResult{OK: false, Message: "添加失败", Error: "无法获取到部门对应的ID信息"}
	}
	rolesJSON, _ := json.Marshal([]string{printNewDefaultRoleID})
	form := map[string]interface{}{
		"userName":       fullname,
		"nickName":       "",
		"userSex":        printNewSexMap[sex],
		"userAccount":    name,
		"userPhone":      "",
		"departmentId":   deptID,
		"departmentName": section,
		"userEmail":      email,
		"userEmpStatus":  1,
		"roles":          string(rolesJSON),
		"billingId":      "",
		"billingTitle":   "",
		"clientId":       "",
		"scanHome":       "",
		"language":       "zh_CN",
	}
	data, err := printNewAddUser(ctx, form)
	if err != nil {
		return projectResult{OK: false, Message: "添加失败", Error: err.Error()}
	}
	if toInt(data["code"]) == 200 {
		msg := fmt.Sprintf("添加打印机用户 %s 成功！初始密码为系统默认密码。", name)
		return projectResult{OK: true, Message: msg, Data: map[string]interface{}{"raw": data, "log_text": msg}}
	}
	return projectResult{OK: false, Message: "添加失败", Error: toString(data["msg"]), Data: map[string]interface{}{"raw": data}}
}

func printNewSearchUserAction(ctx *printNewCtx, p map[string]interface{}) projectResult {
	searchKey := printNewAllowedSearchKey(p["search_key"])
	searchContent := strings.TrimSpace(toString(p["search_content"]))
	if searchContent == "" {
		return projectResult{OK: false, Message: "查询用户失败", Error: "查询值不能为空"}
	}
	records, err := printNewSearchUsers(ctx, searchKey, searchContent)
	if err != nil {
		return projectResult{OK: false, Message: "查询用户失败", Error: err.Error()}
	}
	items := make([]printNewSearchItem, 0)
	var logBuilder strings.Builder
	for _, one := range records {
		record, ok := one.(map[string]interface{})
		if !ok {
			continue
		}
		item := printNewSearchItem{
			Name:     toString(record["userAccount"]),
			Fullname: toString(record["userName"]),
			Email:    toString(record["userEmail"]),
			Dept:     printNewStripRootLevel(toString(record["departmentName"])),
			Role:     printNewFormatRoleTitle(toString(record["roleTitle"])),
		}
		items = append(items, item)

		if logBuilder.Len() > 0 {
			logBuilder.WriteString("\n\n")
		}
		logBuilder.WriteString("用户名：")
		logBuilder.WriteString(item.Name)
		logBuilder.WriteString("\n姓名：")
		logBuilder.WriteString(item.Fullname)
		logBuilder.WriteString("\n邮箱：")
		logBuilder.WriteString(item.Email)
		logBuilder.WriteString("\n部门：")
		logBuilder.WriteString(item.Dept)
		logBuilder.WriteString("\n角色：")
		logBuilder.WriteString(item.Role)
		emitProgress(p, fmt.Sprintf("匹配到新打印用户：%s", item.Name), len(items), 0)
	}
	logText := strings.TrimSpace(logBuilder.String())
	if logText == "" {
		logText = "未查询到相关搜索信息"
	}
	return projectResult{
		OK:      true,
		Message: fmt.Sprintf("查询完成，共 %d 条", len(items)),
		Data: map[string]interface{}{
			"items":    items,
			"log_text": logText,
		},
	}
}

func printNewGetUserAction(ctx *printNewCtx, p map[string]interface{}) projectResult {
	searchKey := printNewAllowedSearchKey(p["search_key"])
	searchContent := strings.TrimSpace(toString(p["search_content"]))
	if searchContent == "" {
		return projectResult{OK: false, Message: "查询用户失败", Error: "查询值不能为空"}
	}
	user, found, err := printNewFindUser(ctx, searchKey, searchContent)
	if err != nil {
		return projectResult{OK: false, Message: "查询用户失败", Error: err.Error()}
	}
	if !found {
		return projectResult{OK: false, Message: "查询用户失败", Error: "该打印机用户不存在"}
	}
	roleNames := printNewFormatRoleTitle(toString(user["roleTitle"]))
	return projectResult{
		OK:      true,
		Message: "查询成功",
		Data: map[string]interface{}{
			"item": map[string]interface{}{
				"id":         toString(user["userId"]),
				"name":       toString(user["userAccount"]),
				"fullname":   toString(user["userName"]),
				"sex":        printNewSexText(user["userSex"]),
				"status":     printNewStatusText(user["userStatus"]),
				"email":      toString(user["userEmail"]),
				"section":    toString(user["departmentName"]),
				"roles":      printNewParseRoleIDs(user["roleId"]),
				"role_names": roleNames,
			},
		},
	}
}

func printNewResetPasswordAction(ctx *printNewCtx, p map[string]interface{}) projectResult {
	searchKey := printNewAllowedSearchKey(p["search_key"])
	searchContent := strings.TrimSpace(toString(p["search_content"]))
	if searchContent == "" {
		return projectResult{OK: false, Message: "重置密码失败", Error: "查询值不能为空"}
	}
	user, found, err := printNewFindUser(ctx, searchKey, searchContent)
	if err != nil {
		return projectResult{OK: false, Message: "重置密码失败", Error: err.Error()}
	}
	if !found {
		return projectResult{OK: false, Message: "重置密码失败", Error: "该打印机用户不存在"}
	}
	data, err := printNewResetPassword(ctx, toString(user["userId"]))
	if err != nil {
		return projectResult{OK: false, Message: "重置密码失败", Error: err.Error()}
	}
	if toInt(data["code"]) == 200 {
		msg := "重置密码成功！密码已重置为系统默认密码。"
		return projectResult{OK: true, Message: msg, Data: map[string]interface{}{"raw": data, "log_text": msg}}
	}
	return projectResult{OK: false, Message: "重置密码失败", Error: toString(data["msg"]), Data: map[string]interface{}{"raw": data}}
}

func printNewModifyUserAction(ctx *printNewCtx, p map[string]interface{}) projectResult {
	userID := strings.TrimSpace(toString(p["user_id"]))
	name := strings.TrimSpace(toString(p["name"]))
	fullname := strings.TrimSpace(toString(p["fullname"]))
	sex := strings.TrimSpace(toString(p["sex"]))
	status := strings.TrimSpace(toString(p["status"]))
	email := strings.TrimSpace(toString(p["email"]))
	section := strings.TrimSpace(toString(p["section"]))
	roleIDs := printNewNormalizeRoleIDs(p["roles"])

	if name == "" || fullname == "" || sex == "" || status == "" || section == "" {
		return projectResult{OK: false, Message: "修改失败", Error: "必填项不能为空"}
	}
	if _, ok := printNewSexMap[sex]; !ok {
		return projectResult{OK: false, Message: "修改失败", Error: "性别参数不正确"}
	}
	if _, ok := printNewStatusMap[status]; !ok {
		return projectResult{OK: false, Message: "修改失败", Error: "状态参数不正确"}
	}
	if email != "" && !isValidEmail(email) {
		return projectResult{OK: false, Message: "修改失败", Error: "邮箱格式不正确"}
	}
	if len(roleIDs) == 0 {
		return projectResult{OK: false, Message: "修改失败", Error: "角色未选择"}
	}
	deptID, err := printNewGetDeptID(ctx, section)
	if err != nil {
		return projectResult{OK: false, Message: "修改失败", Error: err.Error()}
	}
	if deptID == "" {
		return projectResult{OK: false, Message: "修改失败", Error: "无法获取到部门对应的ID信息"}
	}

	infoData, err := printNewGetUserInfo(ctx, userID)
	if err != nil {
		return projectResult{OK: false, Message: "修改失败", Error: err.Error()}
	}

	payload := make(map[string]interface{}, len(infoData)+2)
	for k, v := range infoData {
		payload[k] = v
	}
	delete(payload, "userAuth")
	payload["userAccount"] = name
	payload["userName"] = fullname
	payload["userSex"] = printNewSexMap[sex]
	payload["userEmail"] = email
	payload["departmentId"] = deptID
	payload["departmentName"] = section
	roleIDValues := make([]string, 0, len(roleIDs))
	for _, one := range roleIDs {
		roleIDValues = append(roleIDValues, one)
	}
	rolesJSON, _ := json.Marshal(roleIDValues)
	payload["roles"] = string(rolesJSON)
	payload["language"] = "zh_CN"

	oldStatus := toInt(payload["userStatus"])
	modifyData, err := printNewModifyUser(ctx, userID, payload)
	if err != nil {
		return projectResult{OK: false, Message: "修改失败", Error: err.Error()}
	}
	if toInt(modifyData["code"]) != 200 {
		return projectResult{OK: false, Message: "修改失败", Error: toString(modifyData["msg"]), Data: map[string]interface{}{"raw": modifyData}}
	}

	newStatus := printNewStatusMap[status]
	if newStatus != oldStatus {
		statusData, err := printNewSetUserStatus(ctx, userID, newStatus)
		if err != nil {
			return projectResult{OK: false, Message: "修改失败", Error: err.Error()}
		}
		if toInt(statusData["code"]) != 200 {
			return projectResult{OK: false, Message: "修改失败", Error: fmt.Sprintf("用户状态修改失败！%s。", toString(statusData["msg"]))}
		}
	}
	msg := fmt.Sprintf("修改打印机用户 %s 成功！", name)
	return projectResult{OK: true, Message: msg, Data: map[string]interface{}{"raw": modifyData, "log_text": msg}}
}

// printNewDeleteOneUser 按查询字段定位单个新打印用户并删除，返回用户名、是否成功与失败原因
func printNewDeleteOneUser(ctx *printNewCtx, searchKey, value string) (string, bool, string) {
	user, found, err := printNewFindUser(ctx, searchKey, value)
	if err != nil {
		return value, false, err.Error()
	}
	if !found {
		return value, false, "该打印机用户不存在"
	}
	username := strings.TrimSpace(toString(user["userAccount"]))
	if username == "" {
		username = value
	}
	data, err := printNewDeleteUsers(ctx, []string{toString(user["userId"])})
	if err != nil {
		return username, false, err.Error()
	}
	if toInt(data["code"]) == 200 {
		return username, true, ""
	}
	reason := strings.TrimSpace(toString(data["msg"]))
	if reason == "" {
		reason = "执行失败"
	}
	return username, false, reason
}

// printNewDeleteUserAction 支持单个或多个查询值批量删除，逐条定位并执行
func printNewDeleteUserAction(ctx *printNewCtx, p map[string]interface{}) projectResult {
	searchKey := printNewAllowedSearchKey(p["search_key"])
	values := splitMultiValues(p["search_values"])
	if len(values) == 0 {
		values = splitMultiValues(p["search_content"])
	}
	if len(values) == 0 {
		return projectResult{OK: false, Message: "删除用户失败", Error: "查询值不能为空"}
	}

	items := make([]map[string]interface{}, 0, len(values))
	logs := make([]string, 0, len(values))
	okCount := 0
	for idx, value := range values {
		username, ok, reason := printNewDeleteOneUser(ctx, searchKey, value)
		items = append(items, map[string]interface{}{
			"username": username,
			"ok":       ok,
			"error":    reason,
		})
		if ok {
			okCount++
			logs = append(logs, fmt.Sprintf("用户 %s 删除成功", username))
			emitProgress(p, fmt.Sprintf("用户 %s 删除成功", username), idx+1, len(values))
		} else {
			logs = append(logs, fmt.Sprintf("用户 %s 删除失败：%s", username, reason))
			emitProgress(p, fmt.Sprintf("用户 %s 删除失败：%s", username, reason), idx+1, len(values))
		}
	}

	data := map[string]interface{}{"items": items, "log_text": strings.Join(logs, "\n")}
	if len(values) == 1 {
		if okCount == 1 {
			return projectResult{OK: true, Message: "删除用户成功", Data: data}
		}
		return projectResult{OK: false, Message: "删除用户失败", Error: toString(items[0]["error"]), Data: data}
	}
	return projectResult{OK: true, Message: fmt.Sprintf("删除完成 %d/%d", okCount, len(values)), Data: data}
}

func printNewGetMetaAction(ctx *printNewCtx) projectResult {
	deptList, err := printNewGetDeptList(ctx)
	if err != nil {
		return projectResult{OK: false, Message: "获取部门与角色失败", Error: err.Error()}
	}
	displays, displayMap := printNewBuildDeptOptions(deptList)
	deptOptions := make([]map[string]string, 0, len(displays))
	for _, display := range displays {
		deptOptions = append(deptOptions, map[string]string{"display": display, "seq_name": displayMap[display]})
	}

	roleList, err := printNewGetRoleList(ctx)
	if err != nil {
		return projectResult{OK: false, Message: "获取部门与角色失败", Error: err.Error()}
	}
	roles := make([]map[string]string, 0, len(roleList))
	for _, one := range roleList {
		role, ok := one.(map[string]interface{})
		if !ok {
			continue
		}
		roleID := toString(role["id"])
		if roleID == "" {
			continue
		}
		title := toString(role["title"])
		if title == "" {
			title = roleID
		}
		roles = append(roles, map[string]string{"id": roleID, "title": title})
	}
	return projectResult{
		OK:      true,
		Message: "获取部门与角色成功",
		Data: map[string]interface{}{
			"dept_options": deptOptions,
			"roles":        roles,
		},
	}
}
