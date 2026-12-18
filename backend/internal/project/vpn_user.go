package project

import (
	"fmt"
	"strings"
)

// vpnSplitUserNames 按逗号、分号或斜杠拆分用户名，兼容中英文符号并保持首次出现顺序
func vpnSplitUserNames(v interface{}) []string {
	names := make([]string, 0)
	seen := make(map[string]struct{})
	appendOne := func(text string) {
		for _, one := range strings.FieldsFunc(text, func(r rune) bool {
			return r == ',' || r == '，' || r == ';' || r == '；' || r == '/'
		}) {
			name := strings.TrimSpace(one)
			if name == "" {
				continue
			}
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
			names = append(names, name)
		}
	}
	switch vv := v.(type) {
	case string:
		appendOne(vv)
	case []interface{}:
		for _, one := range vv {
			appendOne(toString(one))
		}
	case []string:
		for _, one := range vv {
			appendOne(one)
		}
	}
	return names
}

// vpnAddOneUser 下发单条新增命令并归一化成功、已存在与执行异常三类结果
func vpnAddOneUser(runner vpnCommandRunner, username, pwd, desc, mail, sec, invalid string) (bool, string, string) {
	cmd := fmt.Sprintf("aaaa user user add name %s invalid %s group %s passwd %s description '%s' mail %s inherit-role yes", username, invalid, sec, pwd, vpnCleanDescription(desc), mail)
	out, err := runner.run(cmd)
	if err != nil && strings.TrimSpace(out) == "" {
		return false, errString(err), out
	}
	if vpnIsUserExists(out) {
		return false, "用户名已存在", out
	}
	if vpnOutputLooksError(out) {
		return false, "命令执行失败", out
	}
	return true, "", out
}

// vpnAddSingleUser 保留单用户新增原有的校验、返回结构与日志格式
func vpnAddSingleUser(runner vpnCommandRunner, username, pwd, desc, mail, sec, invalid string) projectResult {
	if pwd == "" {
		pwd = randomPassword()
	}
	if !isValidStrongPassword(pwd) {
		return projectResult{OK: false, Message: "密码格式不符合要求", Error: "密码至少8位，且包含大小写字母和数字"}
	}

	cmd := fmt.Sprintf("aaaa user user add name %s invalid %s group %s passwd %s description '%s' mail %s inherit-role yes", username, invalid, sec, pwd, vpnCleanDescription(desc), mail)
	out, err := runner.run(cmd)
	if err != nil && strings.TrimSpace(out) == "" {
		return projectResult{OK: false, Message: "新增用户失败", Error: err.Error()}
	}
	if vpnIsUserExists(out) {
		return projectResult{OK: false, Message: "新增用户失败", Error: "用户名已存在", Data: map[string]interface{}{"output": out}}
	}
	if vpnOutputLooksError(out) {
		return projectResult{OK: false, Message: "新增用户失败", Error: "命令执行失败", Data: map[string]interface{}{"output": out}}
	}

	logText := fmt.Sprintf("用户名：%s\n初始密码：%s", username, pwd)
	return projectResult{OK: true, Message: "新增用户成功", Data: map[string]interface{}{"vpn_user": username, "passwd": pwd, "output": out, "log_text": logText}}
}

// vpnAddBatchUsers 按同一父组与状态逐条创建用户，支持统一初始密码或为每个用户生成独立密码
func vpnAddBatchUsers(runner vpnCommandRunner, users []string, pwd, desc, mail, sec, invalid string, randomPwd bool, p map[string]interface{}) projectResult {
	items := make([]map[string]interface{}, 0, len(users))
	successNames := make([]string, 0, len(users))
	successLines := make([]string, 0, len(users))
	failureLogs := make([]string, 0, len(users))
	if !randomPwd && pwd == "" {
		pwd = randomPassword()
	}
	okCount := 0
	for i, username := range users {
		userPwd := pwd
		if randomPwd {
			userPwd = randomPassword()
		}
		ok, reason, out := vpnAddOneUser(runner, username, userPwd, desc, mail, sec, invalid)
		if ok {
			okCount++
			if randomPwd {
				successLines = append(successLines, fmt.Sprintf("用户名：%s   密码：%s", username, userPwd))
			} else {
				successNames = append(successNames, username)
			}
		} else {
			failureLogs = append(failureLogs, fmt.Sprintf("新增失败，用户 %s：%s", username, reason))
		}
		items = append(items, map[string]interface{}{
			"username":     username,
			"password":     userPwd,
			"ok":           ok,
			"error_reason": reason,
			"output":       out,
		})
		emitProgress(p, fmt.Sprintf("处理VPN用户：%s", username), i+1, len(users))
	}

	logParts := make([]string, 0, 2)
	if randomPwd {
		if len(successLines) > 0 {
			logParts = append(logParts, strings.Join(successLines, "\n"))
		}
	} else if len(successNames) > 0 {
		logParts = append(logParts, fmt.Sprintf("用户名：%s\n初始密码：%s", strings.Join(successNames, "、"), pwd))
	}
	if len(failureLogs) > 0 {
		logParts = append(logParts, strings.Join(failureLogs, "\n"))
	}
	data := map[string]interface{}{"items": items, "log_text": strings.Join(logParts, "\n\n")}
	if okCount == 0 {
		return projectResult{OK: false, Message: "新增用户失败", Error: "全部用户新增失败", Data: data}
	}
	return projectResult{
		OK:      true,
		Message: fmt.Sprintf("新增完成 %d/%d", okCount, len(users)),
		Data:    data,
	}
}

func vpnAddUser(runner vpnCommandRunner, p map[string]interface{}) projectResult {
	users := vpnSplitUserNames(p["vpn_users"])
	if len(users) == 0 {
		users = vpnSplitUserNames(p["vpn_user"])
	}
	sec := strings.TrimSpace(toString(p["section"]))
	if sec == "" {
		sec = "default^root"
	}
	pwd := strings.TrimSpace(toString(p["passwd"]))
	desc := strings.TrimSpace(toString(p["description"]))
	mail := strings.TrimSpace(toString(p["mail"]))
	status := strings.TrimSpace(toString(p["status"]))
	randomPwd := len(users) > 1 && strings.EqualFold(strings.TrimSpace(toString(p["vpn_password_mode"])), "random")

	if len(users) == 0 || desc == "" || mail == "" || status == "" {
		return projectResult{OK: false, Message: "新增用户失败", Error: "必填项不能为空"}
	}
	if !randomPwd && pwd != "" && !isValidStrongPassword(pwd) {
		return projectResult{OK: false, Message: "密码格式不符合要求", Error: "密码至少8位，且包含大小写字母和数字"}
	}
	if !isValidEmail(mail) {
		return projectResult{OK: false, Message: "新增用户失败", Error: "邮箱格式不正确"}
	}

	invalid := vpnStatusToInvalid(status)
	if len(users) == 1 {
		return vpnAddSingleUser(runner, users[0], pwd, desc, mail, sec, invalid)
	}
	return vpnAddBatchUsers(runner, users, pwd, desc, mail, sec, invalid, randomPwd, p)
}
