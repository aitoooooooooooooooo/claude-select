## Why

交互式配置列表项较多、名称相似时，仅靠 `>` 前缀很难判断当前选中行，扫视时容易看串行。需要更醒目的当前行视觉反馈。

## What Changes

- 选中行使用与未选中行不同的字体颜色（可辅以加粗），使人眼能一眼锁定当前行
- 保留现有 `>` 光标与文件名展示方式
- 不改变导航键位、确认/退出行为、配置发现逻辑

## Capabilities

### New Capabilities

- `settings-picker`: 交互式 Claude 配置文件选择列表的展示与选中态视觉反馈

### Modified Capabilities

- （无）

## Impact

- 影响代码：`main.go` 中 `model.View` 的列表渲染
- 依赖：将 `github.com/charmbracelet/lipgloss` 从间接依赖提升为直接依赖，用于终端样式
- 无 API / 配置文件格式变更；无破坏性变更
