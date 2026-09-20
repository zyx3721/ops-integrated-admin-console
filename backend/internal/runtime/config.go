package runtime

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func loadEnvFiles(paths ...string) {
	for _, p := range paths {
		_ = loadEnvFile(p)
	}
}

func loadEnvFile(path string) error {
	b, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return err
	}
	lines := strings.Split(string(b), "\n")
	for _, line := range lines {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		idx := strings.Index(s, "=")
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(s[:idx])
		val := strings.TrimSpace(s[idx+1:])
		val = strings.Trim(val, `"'`)
		if key == "" {
			continue
		}
		if _, ok := os.LookupEnv(key); ok {
			continue
		}
		_ = os.Setenv(key, val)
	}
	return nil
}

func loadAppConfig() appConfig {
	ttlMinutes := envInt("PROJECT_CACHE_TTL_MINUTES", 10)
	if ttlMinutes <= 0 {
		ttlMinutes = 10
	}
	idleMinutes := envInt("SESSION_IDLE_TTL_MINUTES", 60)
	if idleMinutes <= 0 {
		idleMinutes = 60
	}
	return appConfig{
		ADAPIURL:        normalizeBaseURL(envString("AD_API_URL", "http://ad.example.internal/")),
		PrintAPIURL:     normalizeBaseURL(envString("PRINT_API_URL", "http://print.example.internal/printhub/")),
		PrintNewAPIURL:  normalizeBaseURL(envString("PRINT_NEW_API_URL", "https://10.24.1.122:8085/cpms")),
		VPNSshAddr:      strings.TrimSpace(envString("VPN_SSH_ADDR", "vpn.example.internal")),
		FirewallSSHAddr: strings.TrimSpace(envString("FIREWALL_SSH_ADDR", "firewall.example.internal")),
		CredentialKey:   envString("CREDENTIAL_SECRET", "change-me-ops-credential-secret"),
		ProjectCacheTTL: time.Duration(ttlMinutes) * time.Minute,
		SessionIdleTTL:  time.Duration(idleMinutes) * time.Minute,
	}
}

func envString(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	return v
}

func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func normalizeBaseURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return s
	}
	return strings.TrimRight(s, "/")
}

func joinBaseURL(base, path string) string {
	base = normalizeBaseURL(base)
	if base == "" {
		return "/" + strings.TrimLeft(path, "/")
	}
	return base + "/" + strings.TrimLeft(path, "/")
}

func adEndpoint(path string) string {
	return joinBaseURL(runtimeCfg.ADAPIURL, path)
}

func printEndpoint(path string) string {
	return joinBaseURL(runtimeCfg.PrintAPIURL, path)
}
