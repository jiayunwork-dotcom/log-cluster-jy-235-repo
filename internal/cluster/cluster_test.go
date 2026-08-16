package cluster

import (
	"reflect"
	"strings"
	"testing"
)

func TestTemplateOf(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"GET /api/v1/user id=42 status=200", "GET <*> id = <*> status = <*>"},
		{"connection from 10.0.0.1 established", "connection from <*> established"},
		{"user abc123 logged in", "user <*> logged in"},
		{"req 0x1f3a done", "req <*> done"},
		{"plain text line", "plain text line"},
		{"uuid 550e8400-e29b-41d4-a716-446655440000 ok", "uuid <*> ok"},
	}
	for _, c := range cases {
		if got := templateOf(c.in); got != c.want {
			t.Errorf("templateOf(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestClusterBasic(t *testing.T) {
	lines := []string{
		"GET /api/v1/user id=42 status=200",
		"GET /api/v1/user id=7 status=500",
		"GET /api/v1/user id=7 status=200",
		"connection from 10.0.0.1 established",
		"connection from 10.0.0.9 established",
		"connection from 10.0.0.12 established",
		"unexpected token at position 999", // 低频 -> 异常
		"",                                  // 空行忽略
	}
	r := Cluster(lines)
	if r.Total != len(lines) {
		t.Errorf("Total = %d, want %d", r.Total, len(lines))
	}
	if len(r.Templates) != 3 {
		t.Fatalf("模板数 = %d, want 3", len(r.Templates))
	}
	if r.Templates[0].Count != 3 {
		t.Errorf("首模板 Count = %d, want 3", r.Templates[0].Count)
	}
	anoms := r.Anomalies(2)
	if len(anoms) != 1 {
		t.Errorf("Anomalies(2) = %d 条, want 1", len(anoms))
	}
	if anoms[0].Count > 2 {
		t.Errorf("异常模板 Count = %d, 应 <=2", anoms[0].Count)
	}
}

func TestClusterDeterministic(t *testing.T) {
	lines := []string{
		"a=1 b=2",
		"a=3 b=4",
		"x=9 y=8",
		"x=7 y=6",
	}
	r1 := Cluster(lines)
	r2 := Cluster(lines)
	if !reflect.DeepEqual(r1.Templates, r2.Templates) {
		t.Error("聚类结果不稳定（非确定性）")
	}
}

func TestAnomaliesThreshold(t *testing.T) {
	lines := []string{"only once", "repeat", "repeat", "repeat"}
	r := Cluster(lines)
	if len(r.Anomalies(1)) != 1 {
		t.Error("k=1 时应有 1 个异常（仅出现 1 次）")
	}
	if len(r.Anomalies(3)) != 2 {
		t.Error("k=3 时（出现<=3）repeat 与 only once 都应算异常，应为 2")
	}
	if len(r.Anomalies(0)) != 0 {
		t.Error("k=0 时（出现<=0）不应有异常")
	}
}

func TestAnomaliesInclusiveAtK(t *testing.T) {
	lines := []string{"once", "twice", "twice"}
	r := Cluster(lines)
	anoms := r.Anomalies(2)
	if len(anoms) != 2 {
		t.Fatalf("Anomalies(2) = %d 条, want 2（含 Count==2 的 twice）", len(anoms))
	}
	for _, a := range anoms {
		if a.Count > 2 {
			t.Errorf("异常模板 Count=%d > k=2", a.Count)
		}
	}
}

func TestClusterIndicesIndependent(t *testing.T) {
	lines := []string{
		"alpha=1",
		"beta=2",
		"alpha=3",
	}
	r := Cluster(lines)
	var alpha, beta *Template
	for _, tmpl := range r.Templates {
		switch {
		case strings.Contains(tmpl.Pattern, "alpha"):
			alpha = tmpl
		case strings.Contains(tmpl.Pattern, "beta"):
			beta = tmpl
		}
	}
	if alpha == nil || beta == nil {
		t.Fatalf("未找到 alpha/beta 模板: %+v", r.Templates)
	}
	if !reflect.DeepEqual(alpha.Indices, []int{0, 2}) {
		t.Errorf("alpha.Indices = %v, want [0 2]", alpha.Indices)
	}
	if !reflect.DeepEqual(beta.Indices, []int{1}) {
		t.Errorf("beta.Indices = %v, want [1]", beta.Indices)
	}
	beta.Indices[0] = 99
	if alpha.Indices[0] == 99 {
		t.Error("修改 beta.Indices 影响了 alpha：Indices 共享了底层数组")
	}
}

func TestTemplateOfMasksIPv4(t *testing.T) {
	got := templateOf("peer 192.168.0.10 connected")
	want := "peer <*> connected"
	if got != want {
		t.Errorf("templateOf(%q) = %q, want %q", "peer 192.168.0.10 connected", got, want)
	}
}

func TestClusterExampleKeepsFirst(t *testing.T) {
	lines := []string{
		"GET /x id=1",
		"GET /x id=2",
	}
	r := Cluster(lines)
	if len(r.Templates) != 1 {
		t.Fatalf("模板数 = %d, want 1", len(r.Templates))
	}
	if r.Templates[0].Example != lines[0] {
		t.Errorf("Example = %q, want 首条命中 %q", r.Templates[0].Example, lines[0])
	}
}

func TestClusterBlankOnlyNonNil(t *testing.T) {
	r := Cluster([]string{"", "  \t", "\n"})
	if r == nil {
		t.Fatal("Cluster(全空白行) 返回了 nil，应返回非 nil 空结果")
	}
	if len(r.Templates) != 0 {
		t.Errorf("Templates = %d, want 0", len(r.Templates))
	}
	if r.Total != 3 {
		t.Errorf("Total = %d, want 3", r.Total)
	}
}
