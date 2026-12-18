package project

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"sync"

	"golang.org/x/crypto/ssh"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

func vpnLogin(username, password, host string, port int) (*ssh.Client, error) {
	cfg := &ssh.ClientConfig{
		User:            username,
		Auth:            []ssh.AuthMethod{ssh.Password(password)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}
	return ssh.Dial("tcp", fmt.Sprintf("%s:%d", host, port), cfg)
}

// vpnCommandRunner 抽象 VPN CLI 命令的下发通道
type vpnCommandRunner interface {
	run(command string) (string, error)
}

// vpnShell 持有 SSH 连接上的常驻交互式 shell；天融信设备要求命令顺序下发到同一 shell，channel 反复开关会被设备端断开连接
type vpnShell struct {
	client  *ssh.Client
	session *ssh.Session
	stdin   io.WriteCloser
	chunks  chan []byte
}

// newVPNShell 在既有 SSH 连接上打开 PTY 交互 shell 并排空登录横幅
func newVPNShell(client *ssh.Client) (*vpnShell, error) {
	s, err := client.NewSession()
	if err != nil {
		return nil, err
	}
	if err = s.RequestPty("vt100", 40, 120, ssh.TerminalModes{}); err != nil {
		_ = s.Close()
		return nil, err
	}
	stdin, err := s.StdinPipe()
	if err != nil {
		_ = s.Close()
		return nil, err
	}
	stdout, err := s.StdoutPipe()
	if err != nil {
		_ = s.Close()
		return nil, err
	}
	stderr, err := s.StderrPipe()
	if err != nil {
		_ = s.Close()
		return nil, err
	}
	if err = s.Shell(); err != nil {
		_ = s.Close()
		return nil, err
	}

	chunks := vpnStartPipeReaders(stdout, stderr)

	shell := &vpnShell{client: client, session: s, stdin: stdin, chunks: chunks}
	shell.drain(200*time.Millisecond, 3*time.Second)
	return shell, nil
}

// vpnReadPipe 持续读取一条输出管道并写入 chunks，读取结束后协程退出；读取协程不关闭通道，避免其他发送方撞上已关闭通道
func vpnReadPipe(r io.Reader, chunks chan<- []byte, wg *sync.WaitGroup) {
	defer wg.Done()
	buf := make([]byte, 4096)
	for {
		n, er := r.Read(buf)
		if n > 0 {
			one := make([]byte, n)
			copy(one, buf[:n])
			chunks <- one
		}
		if er != nil {
			return
		}
	}
}

// vpnStartPipeReaders 为 stdout 与 stderr 各启动一个读取协程，并等全部读取结束后统一关闭 chunks 通道
func vpnStartPipeReaders(stdout, stderr io.Reader) chan []byte {
	chunks := make(chan []byte, 128)
	var wg sync.WaitGroup
	wg.Add(2)
	go vpnReadPipe(stdout, chunks, &wg)
	go vpnReadPipe(stderr, chunks, &wg)
	go func() {
		wg.Wait()
		close(chunks)
	}()
	return chunks
}

// run 向常驻 shell 下发一条命令并收集输出；输出为空且输出通道已关闭时视为连接失效
func (v *vpnShell) run(command string) (string, error) {
	if len(v.chunks) > 0 {
		v.collect(150*time.Millisecond, 600*time.Millisecond)
	}
	if _, err := v.stdin.Write([]byte(command + "\n")); err != nil {
		return "", err
	}
	raw := v.collect(1200*time.Millisecond, 20*time.Second)
	if len(raw) == 0 && v.chunksClosed() {
		return "", io.EOF
	}
	return vpnDecodeOutput(raw), nil
}

// drain 排空 shell 中尚未消费的残留输出
func (v *vpnShell) drain(quiet, maxWait time.Duration) {
	v.collect(quiet, maxWait)
}

// collect 持续收集 shell 输出，静默 quiet 或到达 maxWait 即返回
func (v *vpnShell) collect(quiet, maxWait time.Duration) []byte {
	var out bytes.Buffer
	quietTimer := time.NewTimer(quiet)
	defer quietTimer.Stop()
	deadline := time.Now().Add(maxWait)
	for {
		if time.Now().After(deadline) {
			return out.Bytes()
		}
		select {
		case chunk, ok := <-v.chunks:
			if !ok {
				return out.Bytes()
			}
			if bytes.Contains(chunk, []byte("--More--")) {
				chunk = bytes.ReplaceAll(chunk, []byte("--More--"), []byte(""))
				_, _ = v.stdin.Write([]byte(" "))
			}
			_, _ = out.Write(chunk)
			if !quietTimer.Stop() {
				select {
				case <-quietTimer.C:
				default:
				}
			}
			quietTimer.Reset(quiet)
		case <-quietTimer.C:
			return out.Bytes()
		}
	}
}

// chunksClosed 以非阻塞方式判断输出通道是否已因连接失效而关闭，且不消耗通道内积压输出
func (v *vpnShell) chunksClosed() bool {
	if len(v.chunks) > 0 {
		return false
	}
	select {
	case _, ok := <-v.chunks:
		return !ok
	default:
		return false
	}
}

// Close 关闭常驻 shell 及其底层 SSH 连接
func (v *vpnShell) Close() error {
	_ = v.session.Close()
	return v.client.Close()
}

func vpnDecodeOutput(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	decoded, _, err := transform.String(simplifiedchinese.GB18030.NewDecoder(), string(raw))
	if err == nil {
		return decoded
	}
	reader := transform.NewReader(bytes.NewReader(raw), simplifiedchinese.GB18030.NewDecoder())
	b, readErr := io.ReadAll(reader)
	if readErr == nil {
		return string(b)
	}
	return string(raw)
}

type vpnSearchItem struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Group       string `json:"group"`
	Mail        string `json:"mail"`
	Status      string `json:"status"`
	StatusText  string `json:"status_text"`
}

var vpnErrorCodeRegex = regexp.MustCompile(`-\d{4,}`)
var vpnNameRegex = regexp.MustCompile(`name\s+(\S+)`)
var vpnDescRegex = regexp.MustCompile(`invalid\s+\S+\s+description\s+(.*?)\s+group`)
var vpnGroupRegex = regexp.MustCompile(`group\s+(\S+)\^`)
var vpnMailRegex = regexp.MustCompile(`mail\s+(\S+)`)
var vpnInvalidRegex = regexp.MustCompile(`invalid\s+(\S+)`)

func vpnStatusToInvalid(status string) string {
	switch strings.TrimSpace(strings.ToLower(status)) {
	case "enabled", "enable", "no":
		return "no"
	default:
		return "yes"
	}
}

func vpnGroupTreeCommand() string {
	return "aaaa user group show-tree type default"
}

func vpnExtractJSONObject(out string) string {
	text := strings.ReplaceAll(strings.ReplaceAll(out, "\r\n", "\n"), "\r", "\n")
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		return ""
	}
	return strings.ReplaceAll(text[start:end+1], "\n", "")
}

func vpnWalkGroupTree(nodes []interface{}, parentPath string, out *[]string) {
	for _, one := range nodes {
		node, ok := one.(map[string]interface{})
		if !ok {
			continue
		}
		name := strings.TrimSpace(toString(node["text"]))
		if name == "" || strings.EqualFold(name, "root") {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(toString(node["invalid"])), "yes") {
			continue
		}
		path := name + "^root"
		if parentPath != "" {
			path = name + "^" + parentPath
		}
		*out = append(*out, path)
		vpnWalkGroupTree(toSlice(node["children"]), path, out)
	}
}

func vpnParseGroupTree(jsonText string) []string {
	jsonText = strings.ReplaceAll(strings.ReplaceAll(jsonText, "\r\n", ""), "\r", "")
	jsonText = strings.ReplaceAll(jsonText, "\n", "")
	var root map[string]interface{}
	if err := json.Unmarshal([]byte(jsonText), &root); err != nil {
		return []string{}
	}
	sections := make([]string, 0)
	vpnWalkGroupTree(toSlice(root["children"]), "", &sections)
	return sections
}

func vpnFetchSections(runner vpnCommandRunner) ([]string, error) {
	out, err := runner.run(vpnGroupTreeCommand())
	if err != nil && strings.TrimSpace(out) == "" {
		return nil, err
	}
	sections := vpnParseGroupTree(vpnExtractJSONObject(out))
	if len(sections) == 0 {
		return nil, fmt.Errorf("用户组解析结果为空")
	}
	return sections, nil
}

func vpnGetSections(runner vpnCommandRunner, p map[string]interface{}) projectResult {
	sections, err := vpnFetchSections(runner)
	if err != nil {
		return projectResult{OK: false, Message: "获取所属父组失败", Error: err.Error()}
	}
	return projectResult{
		OK:      true,
		Message: fmt.Sprintf("获取所属父组成功，共 %d 项", len(sections)),
		Data:    map[string]interface{}{"sections": sections},
	}
}

func vpnInvalidToStatus(invalid string) (string, string) {
	if strings.TrimSpace(strings.ToLower(invalid)) == "no" {
		return "enabled", "启用"
	}
	return "disabled", "禁用"
}

func vpnIsUserNotFound(out string) bool {
	l := strings.ToLower(out)
	return strings.Contains(out, "-24501") ||
		strings.Contains(out, "不存") ||
		strings.Contains(l, "not exist") ||
		strings.Contains(l, "notfound") ||
		strings.Contains(l, "no such user")
}

func vpnIsUserExists(out string) bool {
	l := strings.ToLower(out)
	return strings.Contains(out, "已存") || strings.Contains(out, "存在") || strings.Contains(l, "already exist")
}

func vpnOutputLooksError(out string) bool {
	l := strings.ToLower(out)
	return vpnErrorCodeRegex.MatchString(out) || strings.Contains(l, "error") || strings.Contains(l, "failed")
}

func vpnDeleteLooksSuccess(out string) bool {
	l := strings.ToLower(out)
	if strings.TrimSpace(out) == "" {
		return false
	}
	if vpnIsUserNotFound(out) {
		return false
	}
	return !strings.Contains(l, "error") && !strings.Contains(l, "failed")
}

func vpnCleanDescription(desc string) string {
	d := strings.TrimSpace(desc)
	d = strings.ReplaceAll(d, "'", "")
	return d
}

func vpnDisplayGroup(group string) string {
	g := strings.TrimSpace(group)
	lower := strings.ToLower(g)
	if strings.HasSuffix(lower, "^root") && len(g) >= 5 {
		g = g[:len(g)-5]
	}
	return strings.TrimSpace(strings.TrimSuffix(g, "^"))
}

func vpnFormatSearchItemLog(item vpnSearchItem) string {
	return fmt.Sprintf(
		"名称：%s\n描述：%s\n所属父组：%s\n邮箱：%s\n状态：%s",
		item.Name,
		item.Description,
		item.Group,
		item.Mail,
		item.StatusText,
	)
}

func vpnDeleteOneUser(runner vpnCommandRunner, username string, p map[string]interface{}) (bool, bool, string, error) {
	cmd := fmt.Sprintf("aaaa user user delete index-key name index-value %s", username)
	out, err := runner.run(cmd)
	if err != nil && strings.TrimSpace(out) == "" {
		out, err = runner.run(cmd)
	}

	if vpnIsUserNotFound(out) {
		return false, true, out, err
	}
	if vpnDeleteLooksSuccess(out) {
		return true, false, out, err
	}
	return false, false, out, err
}

func vpnBuildSearchResult(out string) ([]vpnSearchItem, string) {
	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		clean := strings.TrimSpace(strings.ReplaceAll(line, "\r", ""))
		commandIdx := strings.Index(clean, "aaaa user user ")
		if commandIdx >= 0 && strings.HasPrefix(clean[commandIdx:], "aaaa user user search") {
			continue
		}
		kept = append(kept, line)
	}
	text := strings.ReplaceAll(strings.Join(kept, "\n"), "\n", "")
	names := vpnNameRegex.FindAllStringSubmatch(text, -1)
	descs := vpnDescRegex.FindAllStringSubmatch(text, -1)
	groups := vpnGroupRegex.FindAllStringSubmatch(text, -1)
	mails := vpnMailRegex.FindAllStringSubmatch(text, -1)
	invalids := vpnInvalidRegex.FindAllStringSubmatch(text, -1)

	n := minInt(len(names), len(descs), len(groups), len(mails), len(invalids))
	if n <= 0 {
		return []vpnSearchItem{}, ""
	}

	items := make([]vpnSearchItem, 0, n)
	var b strings.Builder
	for i := 0; i < n; i++ {
		status, statusText := vpnInvalidToStatus(toString(invalids[i][1]))
		item := vpnSearchItem{
			Name:        strings.TrimSpace(toString(names[i][1])),
			Description: strings.TrimSpace(toString(descs[i][1])),
			Group:       vpnDisplayGroup(toString(groups[i][1])),
			Mail:        strings.TrimSpace(toString(mails[i][1])),
			Status:      status,
			StatusText:  statusText,
		}
		items = append(items, item)
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString("名称：" + item.Name)
		b.WriteString("\n描述：" + item.Description)
		b.WriteString("\n所属父组：" + item.Group)
		b.WriteString("\n邮箱：" + item.Mail)
		b.WriteString("\n状态：" + item.StatusText)
	}
	return items, b.String()
}

func vpnOperate(runner vpnCommandRunner, action string, p map[string]interface{}) projectResult {
	switch action {
	case "add_user":
		return vpnAddUser(runner, p)
	case "search_user":
		return vpnSearchUser(runner, p)
	case "resolve_users":
		return vpnResolveUsers(runner, p)
	case "modify_password":
		return vpnModifyPassword(runner, p)
	case "modify_status":
		return vpnModifyStatus(runner, p)
	case "delete_users":
		return vpnDeleteUsers(runner, p)
	case "get_sections":
		return vpnGetSections(runner, p)
	case "export_excel":
		return projectResult{OK: false, Message: "VPN 功能暂不支持导出 Excel", Error: "暂不支持导出功能"}
	default:
		return projectResult{OK: false, Message: "不支持的VPN操作", Error: "不支持的操作"}
	}
}

func vpnSearchKeyLabel(key string) string {
	switch key {
	case "name":
		return "用户名"
	case "mail":
		return "邮箱"
	default:
		return "描述"
	}
}

func vpnSearchUser(runner vpnCommandRunner, p map[string]interface{}) projectResult {
	searchKey := strings.TrimSpace(toString(p["search_key"]))
	if searchKey == "" {
		searchKey = "description"
	}
	switch searchKey {
	case "description", "name", "mail":
	default:
		return projectResult{OK: false, Message: "查询用户失败", Error: "不支持的查询方式"}
	}
	keyword := strings.TrimSpace(toString(p["search_content"]))
	if keyword == "" {
		keyword = strings.TrimSpace(toString(p["description"]))
	}
	if keyword == "" {
		return projectResult{OK: false, Message: "查询用户失败", Error: vpnSearchKeyLabel(searchKey) + "不能为空"}
	}
	if searchKey == "mail" && !isValidEmail(keyword) {
		return projectResult{OK: false, Message: "查询用户失败", Error: "邮箱格式不正确"}
	}
	out, err := runner.run(fmt.Sprintf("aaaa user user search key-word %s show-type page key-value '%s'", searchKey, vpnCleanDescription(keyword)))
	if err != nil && strings.TrimSpace(out) == "" {
		return projectResult{OK: false, Message: "查询用户失败", Error: err.Error()}
	}
	if vpnOutputLooksError(out) && !strings.Contains(out, "name") {
		return projectResult{OK: false, Message: "查询用户失败", Error: "命令执行失败", Data: map[string]interface{}{"output": out}}
	}

	items, _ := vpnBuildSearchResult(out)
	if len(items) == 0 {
		return projectResult{OK: true, Message: "未查询到记录", Data: map[string]interface{}{"items": []vpnSearchItem{}, "raw": out, "log_text": "未查询到该用户的VPN信息"}}
	}
	logEntries := make([]string, 0, len(items))
	for i, item := range items {
		entry := vpnFormatSearchItemLog(item)
		logEntries = append(logEntries, entry)
		emitProgress(p, entry, i+1, len(items))
	}
	logText := strings.Join(logEntries, "\n\n")
	return projectResult{OK: true, Message: fmt.Sprintf("查询完成，共 %d 条", len(items)), Data: map[string]interface{}{"items": items, "raw": out, "log_text": logText}}
}

func vpnFindUsersBySearch(runner vpnCommandRunner, searchKey, searchContent string) ([]vpnSearchItem, string, error) {
	searchKey = strings.TrimSpace(searchKey)
	if searchKey == "" {
		searchKey = "description"
	}
	switch searchKey {
	case "description", "name", "mail":
	default:
		return nil, "", fmt.Errorf("不支持的查询方式")
	}
	keyword := strings.TrimSpace(searchContent)
	if keyword == "" {
		return nil, "", fmt.Errorf("%s不能为空", vpnSearchKeyLabel(searchKey))
	}
	if searchKey == "name" {
		return []vpnSearchItem{{Name: keyword}}, "", nil
	}
	if searchKey == "mail" && !isValidEmail(keyword) {
		return nil, "", fmt.Errorf("邮箱格式不正确")
	}
	out, err := runner.run(fmt.Sprintf("aaaa user user search key-word %s show-type page key-value '%s'", searchKey, vpnCleanDescription(keyword)))
	if err != nil && strings.TrimSpace(out) == "" {
		return nil, out, err
	}
	items, _ := vpnBuildSearchResult(out)
	matched := make([]vpnSearchItem, 0, len(items))
	for _, item := range items {
		if strings.TrimSpace(item.Name) == "" {
			continue
		}
		if searchKey == "mail" {
			if strings.TrimSpace(item.Mail) == keyword {
				matched = append(matched, item)
			}
			continue
		}
		if strings.TrimSpace(item.Description) == keyword {
			matched = append(matched, item)
		}
	}
	return matched, out, nil
}

func vpnResolveUserBySearch(runner vpnCommandRunner, searchKey, searchContent string) (string, string, error) {
	items, out, err := vpnFindUsersBySearch(runner, searchKey, searchContent)
	if err != nil {
		return "", out, err
	}
	if len(items) == 0 {
		key := strings.TrimSpace(searchKey)
		if key == "" {
			key = "description"
		}
		if key == "description" {
			return "", out, fmt.Errorf("未找到匹配描述的用户")
		}
		return "", out, fmt.Errorf("未找到匹配%s的用户", vpnSearchKeyLabel(key))
	}
	return strings.TrimSpace(items[0].Name), out, nil
}

func vpnResolveUsers(runner vpnCommandRunner, p map[string]interface{}) projectResult {
	items, out, err := vpnFindUsersBySearch(runner, toString(p["search_key"]), toString(p["search_content"]))
	if err != nil {
		return projectResult{OK: false, Message: "查询用户失败", Error: err.Error(), Data: map[string]interface{}{"output": out}}
	}
	return projectResult{
		OK:      true,
		Message: fmt.Sprintf("查询完成，共 %d 条", len(items)),
		Data:    map[string]interface{}{"items": items, "raw": out},
	}
}

func vpnModifyPassword(runner vpnCommandRunner, p map[string]interface{}) projectResult {
	searchKey := strings.TrimSpace(toString(p["search_key"]))
	if searchKey == "" {
		searchKey = "description"
	}
	searchContent := strings.TrimSpace(toString(p["search_content"]))
	if searchContent == "" {
		searchContent = strings.TrimSpace(toString(p["description"]))
	}
	n := strings.TrimSpace(toString(p["vpn_user"]))
	searchOut := ""

	if searchContent != "" {
		resolved, out, err := vpnResolveUserBySearch(runner, searchKey, searchContent)
		searchOut = out
		if err != nil {
			return projectResult{OK: false, Message: "修改密码失败", Error: err.Error(), Data: map[string]interface{}{"output": out}}
		}
		n = resolved
	}
	if n == "" {
		return projectResult{OK: false, Message: "修改密码失败", Error: vpnSearchKeyLabel(searchKey) + "不能为空"}
	}

	pwd := strings.TrimSpace(toString(p["passwd"]))
	if pwd == "" {
		pwd = randomPassword()
	}
	if !isValidStrongPassword(pwd) {
		return projectResult{OK: false, Message: "密码格式不符合要求", Error: "密码至少8位，且包含大小写字母和数字"}
	}

	out, err := runner.run(fmt.Sprintf("aaaa user user modify-info passwd %s index-key name index-value %s", pwd, n))
	if err != nil && strings.TrimSpace(out) == "" {
		return projectResult{OK: false, Message: "修改密码失败", Error: err.Error()}
	}
	if strings.Contains(out, "-24501") {
		return projectResult{OK: false, Message: "修改失败", Error: "用户不存在", Data: map[string]interface{}{"output": out}}
	}
	if strings.Contains(out, "-24316") {
		return projectResult{OK: false, Message: "修改失败", Error: "新旧密码相同", Data: map[string]interface{}{"output": out}}
	}
	if strings.Contains(out, "-23204") {
		return projectResult{OK: false, Message: "修改失败", Error: "密码长度不足8位", Data: map[string]interface{}{"output": out}}
	}
	if vpnOutputLooksError(out) {
		return projectResult{OK: false, Message: "修改密码失败", Error: "命令执行失败", Data: map[string]interface{}{"output": out}}
	}

	logText := fmt.Sprintf("用户名：%s\n新密码：%s", n, pwd)
	return projectResult{OK: true, Message: "修改密码成功", Data: map[string]interface{}{"vpn_user": n, "passwd": pwd, "output": out, "search_output": searchOut, "log_text": logText}}
}

func vpnModifyStatus(runner vpnCommandRunner, p map[string]interface{}) projectResult {
	searchKey := strings.TrimSpace(toString(p["search_key"]))
	if searchKey == "" {
		searchKey = "description"
	}
	searchContent := strings.TrimSpace(toString(p["search_content"]))
	if searchContent == "" {
		searchContent = strings.TrimSpace(toString(p["description"]))
	}
	n := strings.TrimSpace(toString(p["vpn_user"]))
	searchOut := ""

	if searchContent != "" {
		resolved, out, err := vpnResolveUserBySearch(runner, searchKey, searchContent)
		searchOut = out
		if err != nil {
			return projectResult{OK: false, Message: "修改状态失败", Error: err.Error(), Data: map[string]interface{}{"output": out}}
		}
		n = resolved
	}
	if n == "" {
		return projectResult{OK: false, Message: "修改状态失败", Error: vpnSearchKeyLabel(searchKey) + "不能为空"}
	}

	status := strings.TrimSpace(toStringDefault(p["status"], "enabled"))
	invalid := vpnStatusToInvalid(status)
	_, statusText := vpnInvalidToStatus(invalid)

	out, err := runner.run(fmt.Sprintf("aaaa user user modify-info invalid %s index-key name index-value %s", invalid, n))
	if err != nil && strings.TrimSpace(out) == "" {
		return projectResult{OK: false, Message: "修改状态失败", Error: err.Error()}
	}
	if strings.Contains(out, "-24501") {
		return projectResult{OK: false, Message: "修改状态失败", Error: "用户不存在", Data: map[string]interface{}{"output": out}}
	}
	if vpnOutputLooksError(out) {
		return projectResult{OK: false, Message: "修改状态失败", Error: "命令执行失败", Data: map[string]interface{}{"output": out}}
	}

	logText := fmt.Sprintf("用户名：%s\n状态：%s", n, statusText)
	return projectResult{OK: true, Message: "修改状态成功", Data: map[string]interface{}{"vpn_user": n, "status": status, "output": out, "search_output": searchOut, "log_text": logText}}
}

func vpnDeleteUsers(runner vpnCommandRunner, p map[string]interface{}) projectResult {
	users := normalizeUsers(p["vpn_users"])
	if len(users) == 0 {
		users = normalizeUsers(p["vpn_user"])
	}
	if len(users) == 0 {
		users = normalizeUsers(p["vpn_users_text"])
	}
	if len(users) == 0 {
		return projectResult{OK: false, Message: "删除用户失败", Error: "用户名不能为空"}
	}

	items := make([]map[string]interface{}, 0, len(users))
	okCount := 0
	logs := make([]string, 0, len(users)+4)
	totalSteps := len(users)
	progressStep := 0

	for _, u := range users {
		ok, notFound, finalOut, finalErr := vpnDeleteOneUser(runner, u, p)
		if ok {
			okCount++
			logs = append(logs, fmt.Sprintf("用户 %s 删除成功！", u))
		} else if notFound {
			logs = append(logs, fmt.Sprintf("删除失败！用户 %s 不存在！", u))
		} else {
			logs = append(logs, fmt.Sprintf("删除失败！用户 %s 删除异常！", u))
		}
		items = append(items, map[string]interface{}{"vpn_user": u, "ok": ok, "output": finalOut, "error": errString(finalErr)})
		progressStep++
		emitProgress(p, fmt.Sprintf("处理VPN用户：%s", u), progressStep, totalSteps)
	}

	data := map[string]interface{}{"items": items}

	if toBoolDefault(p["remote_firewall"], false) {
		fwConfigured := toBoolDefault(p["__vpn_fw_configured"], false)
		fwAccount := strings.TrimSpace(toString(p["__vpn_fw_account"]))
		fwPassword := strings.TrimSpace(toString(p["__vpn_fw_password"]))
		ritems := make([]map[string]interface{}, 0, len(users))
		rlogs := make([]string, 0, len(users)+4)

		if !fwConfigured || fwAccount == "" || fwPassword == "" {
			msg := "未配置防火墙账号密码，无法同步删除防火墙上的VPN账户"
			if strings.TrimSpace(toString(p["__vpn_fw_error"])) != "" {
				msg += "，原因：" + strings.TrimSpace(toString(p["__vpn_fw_error"]))
			}
			for _, u := range users {
				ritems = append(ritems, map[string]interface{}{"vpn_user": u, "ok": false, "output": "", "error": "防火墙凭据未配置"})
			}
			rlogs = append(rlogs, msg)
			data["remote_error"] = msg
		} else {
			rlogs = append(rlogs, "", "正在前往防火墙系统执行删除vpn用户....", "")
			fritems, flogs := vpnRemoteFirewallDelete(users, fwAccount, fwPassword)
			ritems = append(ritems, fritems...)
			rlogs = append(rlogs, flogs...)
		}

		data["remote_items"] = ritems
		data["remote_log_text"] = strings.Join(rlogs, "\n")
		if len(rlogs) > 0 {
			logs = append(logs, rlogs...)
		}
	}

	logs = append(logs, "")
	data["log_text"] = strings.Join(logs, "\n")
	return projectResult{OK: true, Message: fmt.Sprintf("删除完成 %d/%d", okCount, len(users)), Data: data}
}

// vpnRemoteFirewallDelete 登录防火墙建立常驻 shell 后批量删除 VPN 账户，返回逐用户结果与用户可见日志
func vpnRemoteFirewallDelete(users []string, fwAccount, fwPassword string) ([]map[string]interface{}, []string) {
	ritems := make([]map[string]interface{}, 0, len(users))
	rlogs := make([]string, 0, len(users)+2)
	rcli, loginErr := vpnLogin(fwAccount, fwPassword, runtimeCfg.FirewallSSHAddr, 22)
	if loginErr != nil {
		rlogs = append(rlogs, "远程防火墙系统失败！请检查用户名密码或访问权限！")
		for _, u := range users {
			ritems = append(ritems, map[string]interface{}{"vpn_user": u, "ok": false, "output": "", "error": errString(loginErr)})
		}
		return ritems, rlogs
	}
	rshell, shellErr := newVPNShell(rcli)
	if shellErr != nil {
		rlogs = append(rlogs, "远程防火墙系统失败！请检查用户名密码或访问权限！")
		for _, u := range users {
			ritems = append(ritems, map[string]interface{}{"vpn_user": u, "ok": false, "output": "", "error": errString(shellErr)})
		}
		_ = rcli.Close()
		return ritems, rlogs
	}
	for _, u := range users {
		out, err := rshell.run(fmt.Sprintf("aaaa user user delete index-key name index-value %s", u))
		rok := vpnDeleteLooksSuccess(out)
		notFound := vpnIsUserNotFound(out)
		if rok {
			rlogs = append(rlogs, fmt.Sprintf("用户 %s 删除成功！", u))
		} else if notFound {
			rlogs = append(rlogs, fmt.Sprintf("删除失败！用户 %s 不存在！", u))
		} else {
			rlogs = append(rlogs, fmt.Sprintf("删除失败！用户 %s 删除异常！", u))
		}
		ritems = append(ritems, map[string]interface{}{"vpn_user": u, "ok": rok, "output": out, "error": errString(err)})
	}
	_ = rshell.Close()
	return ritems, rlogs
}
