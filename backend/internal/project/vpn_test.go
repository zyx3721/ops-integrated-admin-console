package project

import (
	"strings"
	"testing"
)

const vpnGroupTreeSample = `{"text":"root","state":"open","children":[{"text":"anonymous","invalid":"yes"},{"text":"default","invalid":"no"},{"text":
"Manager","invalid":"no"},{"text":"temp","invalid":"no"},{"text":"数据总部","invalid":"no"},{"text":"数金总部","invalid":
"no"},{"text":"长亮合度","invalid":"no"},{"text":"长亮控股","invalid":"no"},{"text":"长亮智能","invalid":"no"},{"text":"
长亮科技","state":"closed","invalid":"no","children":[{"text":"人力资源中心","invalid":"no"},{"text":"信息服务中心","inva
lid":"no"},{"text":"健康督导办公室","invalid":"no"},{"text":"公共关系部","invalid":"no"},{"text":"共享服务中心","invalid"
:"no"},{"text":"内部审计部","invalid":"no"},{"text":"北京运营中心","invalid":"no"},{"text":"咨询业务中心","invalid":"no"}
,{"text":"市场部","invalid":"no"},{"text":"干部部","invalid":"no"},{"text":"总裁办公室","invalid":"no"},{"text":"战略发展
部","invalid":"no"},{"text":"战略规划部","invalid":"no"},{"text":"海外交付支持中心","invalid":"no"},{"text":"研发中心","i
nvalid":"no"},{"text":"研发体系","invalid":"no"},{"text":"税务部","invalid":"no"},{"text":"董事会","invalid":"no"},{"text
":"董事会办公室","invalid":"no"},{"text":"财务中心","invalid":"no"},{"text":"运营中心","invalid":"no"},{"text":"销售总部"
,"invalid":"no"},{"text":"集团产品发展部","invalid":"no"},{"text":"集团总裁办","invalid":"no"},{"text":"集团解决方案部","
invalid":"no"},{"text":"集团项目管理部","invalid":"no"}]},{"text":"长亮金服","invalid":"no"}]}`

func TestVpnParseGroupTree(t *testing.T) {
	sections := vpnParseGroupTree(vpnGroupTreeSample)
	if len(sections) == 0 {
		t.Fatal("expected parsed sections, got empty")
	}

	joined := strings.Join(sections, ",")
	for _, want := range []string{
		"default^root",
		"Manager^root",
		"temp^root",
		"数据总部^root",
		"长亮科技^root",
		"长亮金服^root",
		"共享服务中心^长亮科技^root",
		"海外交付支持中心^长亮科技^root",
		"集团项目管理部^长亮科技^root",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing section %s in %v", want, sections)
		}
	}

	if strings.Contains(joined, "anonymous") {
		t.Fatalf("disabled group anonymous should be excluded: %v", sections)
	}
	if strings.Contains(joined, "root^") {
		t.Fatalf("root itself should be excluded: %v", sections)
	}

	topCount := 0
	subCount := 0
	for _, one := range sections {
		if strings.Count(one, "^") == 1 {
			topCount++
			continue
		}
		subCount++
	}
	if topCount != 10 {
		t.Fatalf("expected 10 top-level groups, got %d: %v", topCount, sections)
	}
	if subCount != 26 {
		t.Fatalf("expected 26 sub groups, got %d", subCount)
	}
}

func TestVpnParseGroupTreeEmpty(t *testing.T) {
	if sections := vpnParseGroupTree(""); len(sections) != 0 {
		t.Fatalf("expected empty sections, got %v", sections)
	}
	if sections := vpnParseGroupTree("not json"); len(sections) != 0 {
		t.Fatalf("expected empty sections, got %v", sections)
	}
}

func TestVpnExtractJSONObject(t *testing.T) {
	out := "TopsecOS# aaaa user group show-tree type default\n" + vpnGroupTreeSample + "\nTopsecOS#"
	got := vpnExtractJSONObject(out)
	if !strings.HasPrefix(got, `{"text":"root"`) {
		t.Fatalf("unexpected json extraction prefix: %s", got)
	}
	if !strings.HasSuffix(got, "}") {
		t.Fatalf("json should end with }: %s", got[len(got)-20:])
	}
	if vpnExtractJSONObject("no json here") != "" {
		t.Fatal("expected empty result for output without json")
	}
}

func TestVpnNormalizeSectionWith(t *testing.T) {
	set := map[string]struct{}{
		"default^root":    {},
		"长亮科技^root":      {},
		"运营中心^长亮科技^root": {},
	}
	if got := vpnNormalizeSectionWith(set, "长亮科技"); got != "长亮科技^root" {
		t.Fatalf("got %s", got)
	}
	if got := vpnNormalizeSectionWith(set, "长亮科技^root"); got != "长亮科技^root" {
		t.Fatalf("got %s", got)
	}
	if got := vpnNormalizeSectionWith(set, ""); got != "default^root" {
		t.Fatalf("got %s", got)
	}
	if got := vpnNormalizeSectionWith(set, "不存在组"); got != "default^root" {
		t.Fatalf("got %s", got)
	}
}
