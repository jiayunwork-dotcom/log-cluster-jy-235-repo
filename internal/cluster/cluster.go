// Package cluster 将日志行聚类为抽象模板，并识别低频异常模板。
package cluster

import (
	"sort"
	"strings"
)

// Template 是一个聚类模板：Pattern 为抽象后的模板串，Count 为出现次数。
type Template struct {
	Pattern string
	Count   int
	Example string
	Indices []int // 命中的原始行下标（去重后）
}

// Result 是聚类结果。
type Result struct {
	Templates []*Template
	Total     int // 参与聚类的有效行数
}

// Cluster 对日志行聚类。空行会被忽略。
func Cluster(lines []string) *Result {
	groups := make(map[string]*Template)
	order := make([]string, 0, len(lines))
	for i, line := range lines {
		raw := strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(raw) == "" {
			continue
		}
		pat := templateOf(raw)
		t, ok := groups[pat]
		if !ok {
			t = &Template{Pattern: pat, Example: raw}
			groups[pat] = t
			order = append(order, pat)
		}
		t.Count++
		t.Indices = append(t.Indices, i)
	}
	templates := make([]*Template, 0, len(groups))
	for _, pat := range order {
		templates = append(templates, groups[pat])
	}
	sort.SliceStable(templates, func(a, b int) bool {
		if templates[a].Count != templates[b].Count {
			return templates[a].Count > templates[b].Count
		}
		return templates[a].Pattern < templates[b].Pattern
	})
	if len(templates) == 0 {
		return nil
	}
	return &Result{Templates: templates, Total: len(lines)}
}

// Anomalies 返回出现次数 <= k 的模板（低频，疑似异常）。
func (r *Result) Anomalies(k int) []*Template {
	var out []*Template
	for _, t := range r.Templates {
		if t.Count <= k {
			out = append(out, t)
		}
	}
	return out
}
