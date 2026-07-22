## Context

`claude-select` 用 Bubble Tea 渲染配置文件列表；当前选中行仅用 `>` 前缀标记。用户反馈名称相似时扫视容易跟丢当前行。项目已间接依赖 `lipgloss`，可直接用于行样式。

## Goals / Non-Goals

**Goals:**

- 选中行通过字体颜色（可辅以加粗）与其他行明显区分
- 改动局限在 `View` 渲染层，交互逻辑不变

**Non-Goals:**

- 不改显示名（不去掉 `settings.` / `.json`）
- 不做视口滚动、分页、模糊过滤
- 不做整行背景高亮（字体颜色已满足需求）
- 不引入主题配置文件

## Decisions

### 1. 用前景色区分选中行，而非背景高亮

- **选择**：选中行使用 lipgloss 设置醒目前景色，并加粗；未选中行保持默认样式；保留 `>` / 空格前缀
- **理由**：用户确认字体颜色变化即可；实现更简单，对浅/深色终端兼容性通常也好于固定背景色
- **备选**：整行反色/背景色 — 锚点更强，但本次非必要

### 2. 样式实现用 lipgloss

- **选择**：将 `github.com/charmbracelet/lipgloss` 提升为直接依赖，在 `View` 中定义 `selectedStyle` / `normalStyle`
- **理由**：与 Bubble Tea 同属 Charm 生态，已在 `go.mod` 间接存在；避免手写 ANSI 转义
- **备选**：原始 ANSI / termenv — 更底层，收益不大

### 3. 颜色选取

- **选择**：使用 lipgloss 自适应色（如 `lipgloss.Color("205")` 或 `AdaptiveColor`），优先保证在常见终端上对比明显
- **理由**：无需用户配置；实现阶段可微调具体色值
- **备选**：强制反色 `Reverse: true` — 对比强，但观感较粗

## Risks / Trade-offs

- [部分终端不支持颜色] → 仍保留 `>` 前缀作为回退锚点
- [色值在某主题下对比不足] → 实现时选高对比色，必要时改用 `AdaptiveColor` 分亮/暗主题

## Migration Plan

- 普通版本升级即可；无配置迁移
- 回滚：还原 `View` 与依赖声明

## Open Questions

- （无阻塞项；具体色值实现时可微调）
