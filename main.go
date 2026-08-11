package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// 选中行：醒目前景色 + 加粗；未选中行保持默认
var (
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	normalStyle   = lipgloss.NewStyle()
)

// discoverSettings 读取 ~/.claude/ 目录，返回所有 settings.*.json 文件的完整路径
func discoverSettings() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("获取用户主目录失败: %w", err)
	}

	claudeDir := filepath.Join(home, ".claude")
	entries, err := os.ReadDir(claudeDir)
	if err != nil {
		return nil, fmt.Errorf("读取 ~/.claude/ 目录失败: %w", err)
	}

	var files []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, "settings.") && strings.HasSuffix(name, ".json") {
			files = append(files, filepath.Join(claudeDir, name))
		}
	}

	sort.Strings(files)
	return files, nil
}

// model 实现 bubbletea Model，用于 TUI 文件选择
type model struct {
	files          []string // 可选文件列表（原始）
	filteredFiles  []string // 过滤后的文件列表
	cursor         int      // 当前光标位置
	selected       string   // 已选中的文件路径
	quitting       bool     // 是否正在退出
	searchQuery    string   // 搜索关键词
	width          int      // 终端宽度
	height         int      // 终端高度
}

// Init 初始化 Model
func (m model) Init() tea.Cmd {
	return tea.WindowSize()
}

// filterFiles 根据搜索关键词过滤文件列表
func (m *model) filterFiles() {
	if m.searchQuery == "" {
		m.filteredFiles = m.files
		return
	}
	query := strings.ToLower(m.searchQuery)
	var filtered []string
	for _, f := range m.files {
		if strings.Contains(strings.ToLower(filepath.Base(f)), query) {
			filtered = append(filtered, f)
		}
	}
	m.filteredFiles = filtered
	// 光标不能超过列表边界
	if m.cursor >= len(m.filteredFiles) {
		m.cursor = max(0, len(m.filteredFiles)-1)
	}
}

// Update 处理用户输入
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if len(m.filteredFiles) > 0 {
				m.cursor = (m.cursor - 1 + len(m.filteredFiles)) % len(m.filteredFiles)
			}
		case "down", "j":
			if len(m.filteredFiles) > 0 {
				m.cursor = (m.cursor + 1) % len(m.filteredFiles)
			}
		case "enter":
			if len(m.filteredFiles) > 0 {
				m.selected = m.filteredFiles[m.cursor]
				return m, tea.Quit
			}
		case "backspace":
			if len(m.searchQuery) > 0 {
				m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
				m.filterFiles()
			}
		case "esc":
			if m.searchQuery != "" {
				m.searchQuery = ""
				m.filterFiles()
			}
		default:
			// 字符输入用于搜索：a-z A-Z 0-9 - _
			if len(msg.Runes) > 0 {
				r := msg.Runes[0]
				if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
					(r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
					m.searchQuery += string(r)
					m.filterFiles()
				}
			}
		}
	}
	return m, nil
}

// View 渲染 TUI 界面
func (m model) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder
	b.WriteString("选择 Claude 配置文件:\n\n")

	// 显示搜索关键词
	if m.searchQuery != "" {
		b.WriteString(m.searchQuery)
		b.WriteString("\n\n")
	}

	// 空状态
	if len(m.filteredFiles) == 0 {
		b.WriteString("  未找到匹配的配置文件\n")
		if m.searchQuery != "" {
			b.WriteString("  (按 Esc 或删空搜索词清空)\n")
		}
		b.WriteString("\n  (↑/↓ 导航，Enter 确认，q 退出)\n")
		return b.String()
	}

	// 计算视口
	overhead := 6 // header + search query line + blank lines + hint
	if m.searchQuery == "" {
		overhead = 4
	}
	viewHeight := max(1, m.height-overhead)

	// 计算可见范围，以光标为中心
	halfView := viewHeight / 2
	start := max(0, m.cursor-halfView)
	end := start + viewHeight
	if end > len(m.filteredFiles) {
		end = len(m.filteredFiles)
		start = max(0, end-viewHeight)
	}

	for i := start; i < end; i++ {
		name := filepath.Base(m.filteredFiles[i])
		cursor := "  "
		style := normalStyle
		if i == m.cursor {
			cursor = "> "
			style = selectedStyle
		}
		fmt.Fprintf(&b, "%s\n", style.Render(cursor+name))
	}

	b.WriteString("\n(↑/↓ 导航，Enter 确认，q 退出)\n")
	return b.String()
}

// execClaude 使用 syscall.Exec 启动 claude --settings <path>
func execClaude(settingsPath string) error {
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		return fmt.Errorf("未找到 claude 可执行文件: %w", err)
	}

	// syscall.Exec 会替换当前进程，不会返回（成功时）
	return syscallExec(claudePath, []string{"claude", "--settings", settingsPath})
}

func main() {
	files, err := discoverSettings()
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}

	if len(files) == 0 {
		fmt.Fprintf(os.Stderr, "错误: 在 ~/.claude/ 目录下未找到 settings.*.json 文件\n")
		os.Exit(1)
	}

	// 默认高亮 settings.json（如果存在），否则选中第一项
	initialCursor := 0
	for i, f := range files {
		if filepath.Base(f) == "settings.json" {
			initialCursor = i
			break
		}
	}

	m := model{
		files:         files,
		filteredFiles: files,
		cursor:        initialCursor,
	}

	result, err := tea.NewProgram(m).Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "TUI 运行错误: %v\n", err)
		os.Exit(1)
	}

	finalModel := result.(model)
	if finalModel.quitting || finalModel.selected == "" {
		fmt.Println("已取消")
		os.Exit(0)
	}

	if err := execClaude(finalModel.selected); err != nil {
		fmt.Fprintf(os.Stderr, "启动 claude 失败: %v\n", err)
		os.Exit(1)
	}
}
