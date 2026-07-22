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
	files    []string // 可选文件列表
	cursor   int      // 当前光标位置
	selected string   // 已选中的文件路径
	quitting bool     // 是否正在退出
}

// Init 初始化 Model
func (m model) Init() tea.Cmd {
	return nil
}

// Update 处理用户输入
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.files)-1 {
				m.cursor++
			}
		case "enter":
			m.selected = m.files[m.cursor]
			return m, tea.Quit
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

	for i, file := range m.files {
		name := filepath.Base(file)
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
		files:  files,
		cursor: initialCursor,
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
