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
		filteredFiles: []string{
			"/tmp/settings.a.json",
			"/tmp/settings.b.json",
			"/tmp/settings.c.json",
		},
		cursor: 1,
		height: 24, // 设置足够的高度以避免视口计算异常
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

func TestFilterFiles(t *testing.T) {
	m := model{
		files: []string{
			"/tmp/settings.a.json",
			"/tmp/settings.b.json",
			"/tmp/settings.c.json",
			"/tmp/settings.project.json",
		},
		filteredFiles: []string{
			"/tmp/settings.a.json",
			"/tmp/settings.b.json",
			"/tmp/settings.c.json",
			"/tmp/settings.project.json",
		},
		cursor: 0,
	}

	// 测试空搜索
	m.filterFiles()
	if len(m.filteredFiles) != 4 {
		t.Fatalf("空搜索时期望 4 项，得到 %d", len(m.filteredFiles))
	}

	// 测试搜索 "project"
	m.searchQuery = "project"
	m.filterFiles()
	if len(m.filteredFiles) != 1 {
		t.Fatalf("搜索 'project' 时期望 1 项，得到 %d", len(m.filteredFiles))
	}
	if m.filteredFiles[0] != "/tmp/settings.project.json" {
		t.Errorf("期望找到 project， 得到 %s", m.filteredFiles[0])
	}

	// 测试大小写不敏感
	m.searchQuery = "A"
	m.filterFiles()
	if len(m.filteredFiles) != 1 {
		t.Fatalf("搜索 'A' 时期望 1 项，得到 %d", len(m.filteredFiles))
	}

	// 测试清空搜索
	m.searchQuery = ""
	m.filterFiles()
	if len(m.filteredFiles) != 4 {
		t.Fatalf("清空搜索时期望 4 项，得到 %d", len(m.filteredFiles))
	}

	// 测试无匹配
	m.searchQuery = "xyz"
	m.filterFiles()
	if len(m.filteredFiles) != 0 {
		t.Fatalf("无匹配时期望 0 项，得到 %d", len(m.filteredFiles))
	}
}
