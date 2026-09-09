package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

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

// settingsName 提取配置名，避免公共前后缀干扰搜索；默认配置使用 default。
func settingsName(path string) string {
	name := filepath.Base(path)
	if name == "settings.json" {
		return "default"
	}
	return strings.TrimSuffix(strings.TrimPrefix(name, "settings."), ".json")
}

// model 实现 bubbletea Model，用于 TUI 文件选择
type model struct {
	files         []string // 可选文件列表（原始）
	filteredFiles []string // 过滤后的文件列表
	cursor        int      // 当前光标位置
	selected      string   // 已选中的文件路径
	quitting      bool     // 是否正在退出
	searchQuery   string   // 搜索表达式
	searchError   error    // 当前表达式错误，非空时保留上次有效结果
	width         int      // 终端宽度
	height        int      // 终端高度
}

// Init 初始化 Model
func (m model) Init() tea.Cmd {
	return tea.WindowSize()
}

// filterFiles 根据搜索表达式过滤配置名，保持原有列表顺序。
func (m *model) filterFiles() {
	expression, err := parseSearchExpression(m.searchQuery)
	m.searchError = err
	if err != nil {
		return
	}
	m.cursor = 0
	if len(expression) == 0 {
		m.filteredFiles = m.files
		return
	}
	var filtered []string
	for _, f := range m.files {
		if expression.matches(settingsName(f)) {
			filtered = append(filtered, f)
		}
	}
	m.filteredFiles = filtered
}

// appendSearchRunes 接收完整输入或粘贴，将换行等空白转为空格并忽略控制字符。
func (m *model) appendSearchRunes(runes []rune) {
	var input strings.Builder
	for _, r := range runes {
		switch {
		case unicode.IsPrint(r):
			input.WriteRune(r)
		case unicode.IsSpace(r):
			input.WriteByte(' ')
		}
	}
	if input.Len() > 0 {
		m.searchQuery += input.String()
		m.filterFiles()
	}
}

// Update 处理用户输入
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		if msg.Alt {
			return m, nil
		}
		// 按键类型区分控制键和文字，避免粘贴内容被误识别为快捷键。
		switch msg.Type {
		case tea.KeyCtrlC:
			m.quitting = true
			return m, tea.Quit
		case tea.KeyUp:
			if len(m.filteredFiles) > 0 {
				m.cursor = (m.cursor - 1 + len(m.filteredFiles)) % len(m.filteredFiles)
			}
		case tea.KeyDown:
			if len(m.filteredFiles) > 0 {
				m.cursor = (m.cursor + 1) % len(m.filteredFiles)
			}
		case tea.KeyEnter:
			if m.searchError == nil && len(m.filteredFiles) > 0 {
				m.selected = m.filteredFiles[m.cursor]
				return m, tea.Quit
			}
		case tea.KeyBackspace, tea.KeyCtrlH:
			if len(m.searchQuery) > 0 {
				_, size := utf8.DecodeLastRuneInString(m.searchQuery)
				m.searchQuery = m.searchQuery[:len(m.searchQuery)-size]
				m.filterFiles()
			}
		case tea.KeyEsc:
			m.searchQuery = ""
			m.filterFiles()
		case tea.KeySpace:
			m.appendSearchRunes([]rune{' '})
		case tea.KeyRunes:
			m.appendSearchRunes(msg.Runes)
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
	fmt.Fprintf(&b, "搜索: %s\n", m.searchQuery)
	b.WriteString("空格: AND  |: OR  !: 排除  \"短语\": 连续匹配\n\n")

	if m.searchError != nil {
		fmt.Fprintf(&b, "搜索提示: %s\n", m.searchError)
		b.WriteString("当前显示上次有效结果，Enter 暂不可用；请继续编辑。\n\n")
	}

	const controls = "\n(↑/↓ 导航，Enter 确认，Esc 清空，Ctrl+C 退出)\n"
	// 空状态
	if len(m.filteredFiles) == 0 {
		if m.searchError != nil {
			b.WriteString("  上次有效搜索未找到匹配的配置文件\n")
		} else {
			b.WriteString("  未找到匹配的配置文件\n")
		}
		if m.searchQuery != "" {
			b.WriteString("  (按 Esc 或删空搜索词清空)\n")
		}
		b.WriteString(controls)
		return b.String()
	}

	// 根据提示行数和真实终端高度计算视口，收到窗口尺寸前使用默认高度。
	height := m.height
	if height <= 0 {
		height = 24
	}
	overhead := strings.Count(b.String(), "\n") + strings.Count(controls, "\n")
	viewHeight := max(1, height-overhead)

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

	b.WriteString(controls)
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
