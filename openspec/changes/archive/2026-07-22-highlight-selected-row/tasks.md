## 1. 依赖

- [x] 1.1 将 `github.com/charmbracelet/lipgloss` 提升为直接依赖（`go get` / 更新 `go.mod`）

## 2. 选中行样式

- [x] 2.1 在 `main.go` 中定义选中行 / 未选中行的 lipgloss Style（前景色 + 选中行加粗）
- [x] 2.2 修改 `model.View`：当前光标行用选中样式渲染，其余行用默认样式，保留 `>` 前缀

## 3. 验证

- [x] 3.1 本地运行 `claude-select`，确认上下移动时仅当前行变色，前缀与交互行为不变
- [x] 3.2 如有相关测试则补充/更新；否则手动验证即可并记录结果
