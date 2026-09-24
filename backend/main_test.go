package main

import "testing"

// TestOverridesFromFlags 验证空值过滤、空白裁剪与时长参数映射
func TestOverridesFromFlags(t *testing.T) {
	f := &flagValues{addr: " :9090 ", adAPIURL: "http://ad/", projectCacheTTL: 30}
	overrides := overridesFromFlags(f)
	if overrides["ADDR"] != ":9090" {
		t.Fatalf("ADDR = %q, want :9090", overrides["ADDR"])
	}
	if overrides["AD_API_URL"] != "http://ad/" {
		t.Fatalf("AD_API_URL = %q, want http://ad/", overrides["AD_API_URL"])
	}
	if overrides["PROJECT_CACHE_TTL_MINUTES"] != "30" {
		t.Fatalf("PROJECT_CACHE_TTL_MINUTES = %q, want 30", overrides["PROJECT_CACHE_TTL_MINUTES"])
	}
	for _, key := range []string{"PRINT_API_URL", "PRINT_NEW_API_URL", "VPN_SSH_ADDR", "FIREWALL_SSH_ADDR", "CREDENTIAL_SECRET", "SESSION_IDLE_TTL_MINUTES"} {
		if _, ok := overrides[key]; ok {
			t.Fatalf("%s should be absent when flag is empty", key)
		}
	}
}
