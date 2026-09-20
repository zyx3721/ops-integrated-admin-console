package project

import (
	"testing"
)

func TestPrintNewBuildRequestMD5ParamsOnly(t *testing.T) {
	got := printNewBuildRequestMD5("/cpms/api/departManager/list", nil, false,
		map[string]interface{}{"pageNumber": "1", "pageSize": "100"}, false)
	want := printNewMD5ForTest("pageNumber=1&pageSize=100&requestURI=/cpms/api/departManager/list")
	if got != want {
		t.Fatalf("md5 mismatch: got %s want %s", got, want)
	}
}

func TestPrintNewBuildRequestMD5SkipsEmptyValues(t *testing.T) {
	got := printNewBuildRequestMD5("/cpms/api/login/userLogin",
		map[string]interface{}{"loginType": "1", "userName": "admin", "password": "x", "loginClient": "web", "empty": ""}, true, nil, false)
	want := printNewMD5ForTest("loginClient=web&loginType=1&password=x&requestURI=/cpms/api/login/userLogin&userName=admin")
	if got != want {
		t.Fatalf("md5 mismatch: got %s want %s", got, want)
	}
}

func TestPrintNewBuildRequestMD5EmptyData(t *testing.T) {
	got := printNewBuildRequestMD5("/cpms/api/userManager/resetPassword/1", map[string]interface{}{}, true, nil, false)
	want := printNewMD5ForTest("requestURI=/cpms/api/userManager/resetPassword/1")
	if got != want {
		t.Fatalf("md5 mismatch: got %s want %s", got, want)
	}
}

func TestPrintNewStripRootLevel(t *testing.T) {
	cases := map[string]string{
		"集团总公司/长亮科技/运营中心": "长亮科技/运营中心",
		"集团总公司":            "集团总公司",
		"":                 "",
	}
	for input, want := range cases {
		if got := printNewStripRootLevel(input); got != want {
			t.Fatalf("strip root level %q: got %q want %q", input, got, want)
		}
	}
}

func TestPrintNewFormatRoleTitle(t *testing.T) {
	cases := map[string]string{
		"[默认角色,彩色权限]": "默认角色|彩色权限",
		"默认角色":        "默认角色",
		"[默认角色]":      "默认角色",
		"":            "",
		"[,默认角色,]":    "默认角色",
	}
	for input, want := range cases {
		if got := printNewFormatRoleTitle(input); got != want {
			t.Fatalf("format role title %q: got %q want %q", input, got, want)
		}
	}
}

func TestPrintNewBuildDeptOptions(t *testing.T) {
	deptList := []interface{}{
		map[string]interface{}{"departId": "1", "seqName": "集团总公司"},
		map[string]interface{}{"departId": "2", "seqName": "集团总公司/长亮科技/运营中心"},
		map[string]interface{}{"departId": "3", "seqName": "集团总公司/长亮金服"},
	}
	displays, displayMap := printNewBuildDeptOptions(deptList)
	if len(displays) != 2 {
		t.Fatalf("expected 2 options, got %d", len(displays))
	}
	if displays[0] != "长亮科技/运营中心" || displays[1] != "长亮金服" {
		t.Fatalf("unexpected sorted displays: %v", displays)
	}
	if displayMap["长亮科技/运营中心"] != "集团总公司/长亮科技/运营中心" {
		t.Fatalf("unexpected seq mapping: %v", displayMap)
	}
}

func TestPrintNewNormalizeRoleIDs(t *testing.T) {
	fromArray := printNewNormalizeRoleIDs([]interface{}{"3", "5", "3", ""})
	if len(fromArray) != 2 || fromArray[0] != "3" || fromArray[1] != "5" {
		t.Fatalf("unexpected role ids from array: %v", fromArray)
	}
	fromString := printNewNormalizeRoleIDs("3,5,5")
	if len(fromString) != 2 {
		t.Fatalf("unexpected role ids from string: %v", fromString)
	}
}

func TestPrintNewAllowedSearchKey(t *testing.T) {
	if got := printNewAllowedSearchKey("userEmail"); got != "userEmail" {
		t.Fatalf("got %s", got)
	}
	if got := printNewAllowedSearchKey("unknown"); got != "userName" {
		t.Fatalf("got %s", got)
	}
}

func printNewMD5ForTest(text string) string {
	return md5Hex(text)
}
