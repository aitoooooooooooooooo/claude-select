package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
)

func testSearchModel(names ...string) model {
	files := make([]string, len(names))
	for i, name := range names {
		files[i] = "/configs/settings." + name + ".json"
		if name == "default" {
			files[i] = "/configs/settings.json"
		}
	}
	return model{files: files, filteredFiles: files, width: 100, height: 24}
}

func searchText(text string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)}
}

func pressSearchKey(m model, key tea.KeyMsg) (model, tea.Cmd) {
	updated, cmd := m.Update(key)
	return updated.(model), cmd
}

func assertSearchResults(t *testing.T, m model, want ...string) {
	t.Helper()
	var names []string
	for _, f := range m.filteredFiles {
		names = append(names, settingsName(f))
	}
	if !slices.Equal(names, want) {
		t.Fatalf("query %q: results = %q, want %q", m.searchQuery, names, want)
	}
}

func TestSearchInput(t *testing.T) {
	tests := []struct {
		name  string
		keys  []tea.KeyMsg
		query string
		want  []string
	}{
		{
			name:  "typed spaces",
			keys:  []tea.KeyMsg{searchText("a"), {Type: tea.KeySpace}, searchText("b")},
			query: "a b", want: []string{"ab", "a-b", "a b", "b-a"},
		},
		{
			name: "batched text", keys: []tea.KeyMsg{searchText("a b")},
			query: "a b", want: []string{"ab", "a-b", "a b", "b-a"},
		},
		{
			name:  "bracketed paste",
			keys:  []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune("a b"), Paste: true}},
			query: "a b", want: []string{"ab", "a-b", "a b", "b-a"},
		},
		{
			name: "quoted phrase", keys: []tea.KeyMsg{searchText(`"a b"`)},
			query: `"a b"`, want: []string{"a b"},
		},
		{
			name: "escaped space", keys: []tea.KeyMsg{searchText(`a\ b`)},
			query: `a\ b`, want: []string{"a b"},
		},
		{
			name: "combined expression", keys: []tea.KeyMsg{searchText("a b | qjk !test")},
			query: "a b | qjk !test", want: []string{"ab", "a-b", "a b", "b-a", "qjk"},
		},
		{
			name:  "paste whitespace and control characters",
			keys:  []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune("a\t\nb\x03\x1b"), Paste: true}},
			query: "a  b", want: []string{"ab", "a-b", "a b", "b-a"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := testSearchModel("alpha", "ab", "a-b", "a b", "b-a", "bbb", "qjk", "qjk-test")
			for _, key := range tt.keys {
				var cmd tea.Cmd
				m, cmd = pressSearchKey(m, key)
				if cmd != nil || m.quitting || m.selected != "" {
					t.Fatal("search input should not select a profile or quit")
				}
			}
			if m.searchQuery != tt.query || m.searchError != nil {
				t.Fatalf("query = %q, error = %v; want %q", m.searchQuery, m.searchError, tt.query)
			}
			assertSearchResults(t, m, tt.want...)
		})
	}
}

func TestSearchTextDoesNotTriggerShortcuts(t *testing.T) {
	for _, text := range []string{"q", "j", "k", "up", "down", "enter", "backspace", "ctrl+c"} {
		for _, paste := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/paste=%t", text, paste), func(t *testing.T) {
				m := testSearchModel("before", text, "after")
				m.cursor = 1
				m, cmd := pressSearchKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text), Paste: paste})
				if m.searchQuery != text || m.quitting || m.selected != "" || cmd != nil {
					t.Fatalf("text %q triggered a shortcut or was truncated", text)
				}
				assertSearchResults(t, m, text)
			})
		}
	}
}

func TestSearchUnicodeBackspace(t *testing.T) {
	m := testSearchModel("北", "北京", "北京-pro", "other")
	m, _ = pressSearchKey(m, searchText("北京"))
	assertSearchResults(t, m, "北京", "北京-pro")
	m, _ = pressSearchKey(m, tea.KeyMsg{Type: tea.KeyBackspace})
	if m.searchQuery != "北" || !utf8.ValidString(m.searchQuery) {
		t.Fatalf("backspace corrupted query: %q", m.searchQuery)
	}
	assertSearchResults(t, m, "北", "北京", "北京-pro")
	m, _ = pressSearchKey(m, tea.KeyMsg{Type: tea.KeyCtrlH})
	if m.searchQuery != "" || m.searchError != nil {
		t.Fatalf("Ctrl+H failed to clear the final character: %q", m.searchQuery)
	}
	assertSearchResults(t, m, "北", "北京", "北京-pro", "other")
	m, cmd := pressSearchKey(m, tea.KeyMsg{Type: tea.KeyBackspace})
	if m.searchQuery != "" || m.quitting || cmd != nil {
		t.Fatal("backspace on an empty query should do nothing")
	}
}

func TestSearchInvalidQueryRecovery(t *testing.T) {
	m := testSearchModel("alpha-one", "alpha-two", "beta", "default")
	m, _ = pressSearchKey(m, searchText("alpha"))
	m, _ = pressSearchKey(m, tea.KeyMsg{Type: tea.KeyDown})
	m, _ = pressSearchKey(m, searchText(" |"))
	if m.searchError == nil || m.cursor != 1 {
		t.Fatal("invalid query should report an error and preserve the cursor")
	}
	assertSearchResults(t, m, "alpha-one", "alpha-two")
	if view := m.View(); !strings.Contains(view, "上次有效结果") || !strings.Contains(view, "Enter 暂不可用") {
		t.Fatalf("missing invalid-query feedback: %s", view)
	}
	m, cmd := pressSearchKey(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.selected != "" || cmd != nil {
		t.Fatal("Enter must not select a stale result while the query is invalid")
	}

	backspaced, _ := pressSearchKey(m, tea.KeyMsg{Type: tea.KeyBackspace})
	if backspaced.searchError != nil || backspaced.searchQuery != "alpha " || backspaced.cursor != 0 {
		t.Fatal("backspace should repair the expression and reset the cursor")
	}
	assertSearchResults(t, backspaced, "alpha-one", "alpha-two")

	cleared, _ := pressSearchKey(m, tea.KeyMsg{Type: tea.KeyEsc})
	if cleared.searchQuery != "" || cleared.searchError != nil || cleared.cursor != 0 || cleared.quitting {
		t.Fatal("Esc should clear the query and error without quitting")
	}
	assertSearchResults(t, cleared, "alpha-one", "alpha-two", "beta", "default")

	m, _ = pressSearchKey(m, searchText(" beta"))
	if m.searchError != nil || m.cursor != 0 {
		t.Fatal("completing an expression should update results and reset the cursor")
	}
	assertSearchResults(t, m, "alpha-one", "alpha-two", "beta")
	if strings.Contains(m.View(), "Enter 暂不可用") {
		t.Fatal("error feedback should disappear after the query is repaired")
	}
}

func TestSearchNavigationAndConfirmation(t *testing.T) {
	m := testSearchModel("default", "z-pro", "a-pro", "mini")
	m, _ = pressSearchKey(m, searchText("PRO"))
	assertSearchResults(t, m, "z-pro", "a-pro")
	for _, step := range []struct {
		key    tea.KeyType
		cursor int
	}{{tea.KeyDown, 1}, {tea.KeyDown, 0}, {tea.KeyUp, 1}} {
		m, _ = pressSearchKey(m, tea.KeyMsg{Type: step.key})
		if m.cursor != step.cursor || m.searchQuery != "PRO" {
			t.Fatalf("navigation: cursor = %d, query = %q", m.cursor, m.searchQuery)
		}
	}
	m, cmd := pressSearchKey(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.selected != "/configs/settings.a-pro.json" || cmd == nil || m.quitting {
		t.Fatalf("Enter selected %q, want the highlighted a-pro profile", m.selected)
	}
}

func TestSearchUsesConfigurationNames(t *testing.T) {
	for _, query := range []string{"settings", "json", "configs"} {
		m := testSearchModel("default", "alpha")
		m, _ = pressSearchKey(m, searchText(query))
		assertSearchResults(t, m)
	}
}

func TestSearchDefaultConfiguration(t *testing.T) {
	m := testSearchModel("work", "default")
	m, _ = pressSearchKey(m, searchText("DEFAULT"))
	assertSearchResults(t, m, "default")
	m, cmd := pressSearchKey(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.selected != "/configs/settings.json" || cmd == nil {
		t.Fatalf("default search selected %q, want settings.json", m.selected)
	}
}

func TestSearchEmptyResultsAndQuit(t *testing.T) {
	m := testSearchModel("default", "alpha")
	m, _ = pressSearchKey(m, searchText("missing"))
	assertSearchResults(t, m)
	if !strings.Contains(m.View(), "未找到匹配的配置文件") {
		t.Fatal("missing empty-state feedback")
	}
	for _, key := range []tea.KeyType{tea.KeyUp, tea.KeyDown, tea.KeyEnter} {
		var cmd tea.Cmd
		m, cmd = pressSearchKey(m, tea.KeyMsg{Type: key})
		if m.cursor != 0 || m.selected != "" || m.quitting || cmd != nil {
			t.Fatal("empty results must not navigate, select, or quit")
		}
	}
	m, cmd := pressSearchKey(m, tea.KeyMsg{Type: tea.KeyCtrlC})
	if !m.quitting || cmd == nil || m.View() != "" {
		t.Fatal("Ctrl+C should quit even when no profiles match")
	}
}

func TestSearchIgnoresAltKeys(t *testing.T) {
	m := testSearchModel("alpha", "beta")
	m, _ = pressSearchKey(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q"), Alt: true})
	if m.searchQuery != "" || m.quitting || m.cursor != 0 {
		t.Fatal("Alt-modified input should not change the search")
	}
	assertSearchResults(t, m, "alpha", "beta")
}

func TestSearchViewGuidanceAndViewport(t *testing.T) {
	var names []string
	for i := 0; i < 30; i++ {
		names = append(names, fmt.Sprintf("profile-%02d", i))
	}
	m := testSearchModel(names...)
	m.cursor = len(names) - 1
	for _, invalid := range []bool{false, true} {
		if invalid {
			m, _ = pressSearchKey(m, searchText("|"))
		}
		for _, height := range []int{12, 24, 40} {
			updated, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: height})
			m = updated.(model)
			view := m.View()
			for _, hint := range []string{"搜索:", "AND", "OR", "排除", "短语", "Esc 清空", "Ctrl+C 退出", "> settings.profile-29.json"} {
				if !strings.Contains(view, hint) {
					t.Errorf("view is missing %q", hint)
				}
			}
			if lines := strings.Count(view, "\n"); lines > height {
				t.Errorf("view has %d lines, exceeds height %d (invalid=%t)", lines, height, invalid)
			}
			if height < 40 && strings.Contains(view, "settings.profile-00.json") {
				t.Errorf("viewport should scroll past the first profile at height %d", height)
			}
		}
	}
}

func TestSearchInvalidQueryAfterEmptyResults(t *testing.T) {
	m := testSearchModel("default", "alpha")
	m, _ = pressSearchKey(m, searchText("missing"))
	m, _ = pressSearchKey(m, searchText(" |"))
	assertSearchResults(t, m)
	if m.searchError == nil || !strings.Contains(m.View(), "上次有效搜索未找到匹配的配置文件") {
		t.Fatal("invalid query should explain that the previous valid search was empty")
	}
	m, cmd := pressSearchKey(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.selected != "" || cmd != nil {
		t.Fatal("Enter should not select or quit for an invalid query with no results")
	}
	m, _ = pressSearchKey(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.searchError != nil || m.searchQuery != "" {
		t.Fatal("Esc should clear an invalid query even when there are no previous results")
	}
	assertSearchResults(t, m, "default", "alpha")
}

func TestSearchWhitespaceRestoresFiles(t *testing.T) {
	m := testSearchModel("default", "alpha", "beta")
	m.cursor = 2
	m, _ = pressSearchKey(m, searchText(" \t\u3000 "))
	if m.searchError != nil || m.cursor != 0 {
		t.Fatal("whitespace-only search should reset the cursor and show all files")
	}
	assertSearchResults(t, m, "default", "alpha", "beta")
}
