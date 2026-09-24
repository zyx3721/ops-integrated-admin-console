package main

import (
	"flag"
	"fmt"
	"os"
	goruntime "runtime"
	"strconv"
	"strings"

	"ops-admin-backend/internal/buildinfo"
	"ops-admin-backend/internal/runtime"
)

// versionText 组装 -v/-version 输出的版本信息文本
func versionText() string {
	return fmt.Sprintf("ops-admin-console %s\ncommit: %s\nbuild: %s\ngo: %s\n", buildinfo.Version, buildinfo.Commit, buildinfo.BuildDate, goruntime.Version())
}

// setUsage 自定义 -h/--help 输出：-v 与 -version 合并一行，各参数描述统一换行缩进对齐
func setUsage() {
	flag.Usage = func() {
		w := flag.CommandLine.Output()
		fmt.Fprintf(w, "Usage of %s:\n", os.Args[0])
		flag.VisitAll(func(f *flag.Flag) {
			if f.Name == "version" {
				return
			}
			if f.Name == "v" {
				fmt.Fprintf(w, "  -v, -version\n    \t%s\n", f.Usage)
				return
			}
			fmt.Fprintf(w, "  -%s\n    \t%s\n", f.Name, f.Usage)
		})
	}
}

// flagValues 收集全部命令行参数的解析结果
type flagValues struct {
	showVersion      bool
	envFile          string
	addr             string
	adAPIURL         string
	printAPIURL      string
	printNewAPIURL   string
	vpnSSHAddr       string
	firewallSSHAddr  string
	credentialSecret string
	projectCacheTTL  int
	sessionIdleTTL   int
}

// parseFlags 注册并解析全部命令行参数
func parseFlags() *flagValues {
	f := &flagValues{}
	flag.BoolVar(&f.showVersion, "v", false, "显示版本信息并退出")
	flag.BoolVar(&f.showVersion, "version", false, "显示版本信息并退出")
	flag.StringVar(&f.envFile, "env", "", "自定义 .env 配置文件路径（默认依次加载 .env 与 ../.env）")
	flag.StringVar(&f.addr, "addr", "", "后端监听地址，等价环境变量 ADDR")
	flag.StringVar(&f.adAPIURL, "ad-api-url", "", "AD 服务地址，等价环境变量 AD_API_URL")
	flag.StringVar(&f.printAPIURL, "print-api-url", "", "打印服务地址，等价环境变量 PRINT_API_URL")
	flag.StringVar(&f.printNewAPIURL, "print-new-api-url", "", "新打印服务地址，等价环境变量 PRINT_NEW_API_URL")
	flag.StringVar(&f.vpnSSHAddr, "vpn-ssh-addr", "", "VPN SSH 地址，等价环境变量 VPN_SSH_ADDR")
	flag.StringVar(&f.firewallSSHAddr, "firewall-ssh-addr", "", "防火墙 SSH 地址，等价环境变量 FIREWALL_SSH_ADDR")
	flag.StringVar(&f.credentialSecret, "credential-secret", "", "凭据加密密钥，等价环境变量 CREDENTIAL_SECRET")
	flag.IntVar(&f.projectCacheTTL, "project-cache-ttl", 0, "项目会话缓存时长（分钟），等价环境变量 PROJECT_CACHE_TTL_MINUTES")
	flag.IntVar(&f.sessionIdleTTL, "session-idle-ttl", 0, "登录会话空闲时长（分钟），等价环境变量 SESSION_IDLE_TTL_MINUTES")
	setUsage()
	flag.Parse()
	return f
}

// overridesFromFlags 将非空命令行参数映射为对应环境变量的覆盖值
func overridesFromFlags(f *flagValues) map[string]string {
	overrides := make(map[string]string)
	setIfNotEmpty := func(key, val string) {
		if strings.TrimSpace(val) != "" {
			overrides[key] = strings.TrimSpace(val)
		}
	}
	setIfNotEmpty("ADDR", f.addr)
	setIfNotEmpty("AD_API_URL", f.adAPIURL)
	setIfNotEmpty("PRINT_API_URL", f.printAPIURL)
	setIfNotEmpty("PRINT_NEW_API_URL", f.printNewAPIURL)
	setIfNotEmpty("VPN_SSH_ADDR", f.vpnSSHAddr)
	setIfNotEmpty("FIREWALL_SSH_ADDR", f.firewallSSHAddr)
	setIfNotEmpty("CREDENTIAL_SECRET", f.credentialSecret)
	if f.projectCacheTTL > 0 {
		overrides["PROJECT_CACHE_TTL_MINUTES"] = strconv.Itoa(f.projectCacheTTL)
	}
	if f.sessionIdleTTL > 0 {
		overrides["SESSION_IDLE_TTL_MINUTES"] = strconv.Itoa(f.sessionIdleTTL)
	}
	return overrides
}

func main() {
	f := parseFlags()

	if f.showVersion {
		fmt.Print(versionText())
		os.Exit(0)
	}

	runtime.RunWithOptions(f.envFile, overridesFromFlags(f))
}
