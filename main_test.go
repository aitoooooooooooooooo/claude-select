package main

import (
	"strings"
	"testing"
)

func TestView_selectedRowHasPrefixAndDiffersFromOthers(t *testing.T) {
	m := model{
		files: []string{
			"/tmp/settings.a.json",
			"/tmp/settings.b.json",
			"/tmp/settings.c.json",
		},
		cursor: 1,
	}

	out := m.View()
	lines := strings.Split(out, "\n")

	var itemLines []string
	for _, line := range lines {
		if strings.Contains(line, "settings.") {
			itemLines = append(itemLines, line)
		}
	}
	if len(itemLines) != 3 {
		t.Fatalf("期望 3 行列表项，得到 %d: %q", len(itemLines), itemLines)
	}

	// 选中行应含 "> "，且样式渲染后与其它行文本不同
	if !strings.Contains(itemLines[1], ">") {
		t.Errorf("选中行应包含 > 前缀: %q", itemLines[1])
	}
	if itemLines[0] == itemLines[1] {
		t.Errorf("选中行样式应与未选中行不同")
	}
	if itemLines[1] == itemLines[2] {
		t.Errorf("选中行样式应与未选中行不同")
	}
}
