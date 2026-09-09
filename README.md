# claude-select

在多个 Claude Code 配置文件之间快速切换的 CLI 启动器。

## 安装

```bash
go install github.com/aitoooooooooooooooo/claude-select@latest
```

或从源码构建：

```bash
git clone https://github.com/aitoooooooooooooooo/claude-select.git
cd claude-select
make build
```

## 使用

```bash
claude-select
```

工具会扫描 `~/.claude/` 目录下的 `settings.*.json` 文件，通过交互式列表选择后自动启动 `claude --settings <选中的配置文件>`。

- `↑`/`↓` — 循环导航，列表随终端高度滚动
- `Enter` — 确认选择
- `Backspace` / `Ctrl+H` — 删除最后一个字符
- `Esc` — 清空搜索，恢复全部配置
- `Ctrl+C` — 退出

普通字符直接用于搜索，`q`、`j`、`k` 也作为搜索文字。支持多字符粘贴和 Unicode 输入；粘贴中的换行、制表符转换为空格。

### 多条件搜索

搜索针对配置名，不区分大小写，并保持列表原有顺序。例如，`settings.work.json` 的配置名是 `work`，`settings.json` 使用 `default`；目录、`settings.` 前缀和 `.json` 后缀不参与匹配。列表仍显示完整文件名。

每个关键词按连续子串匹配：

| 输入 | 匹配规则 |
|------|----------|
| `a b c` | 同时包含 a、b、c，顺序不限 |
| `deepseek pro !test` | 同时包含 deepseek、pro，且不包含 test |
| `deepseek \| openai` | 包含 deepseek 或 openai |
| `"a b"` | 包含完整的 `a b`，保留中间空格 |
| `!"a b"` | 排除包含完整短语 `a b` 的配置 |

优先级为 `!`、空格 AND、`|` OR。例如：

```text
deepseek pro | openai !test
```

表示“同时包含 deepseek、pro”，或“包含 openai 且不包含 test”。排除条件作用于它所在的 OR 分组。

引号外的首尾空白和连续空白会被忽略，全空白搜索显示全部配置。双引号内的空格和操作符按字面匹配。也可以用反斜杠转义下一个字符，例如 `a\|b` 搜索字面的 `a|b`，`\!test` 搜索 `!test`。

表达式不完整或无效时（例如 `a |`、`!`、未闭合引号），界面会显示提示，暂时保留最近有效查询的结果，并禁用 Enter 确认。继续编辑或按 Esc 清空即可恢复。

## 构建

```bash
make build    # 编译到 ~/go/bin/claude-select
make clean    # 清理编译产物
```

## 配置文件命名

在 `~/.claude/` 目录下创建配置文件，命名格式：

```
settings.work.json
settings.personal.json
settings.project-a.json
```

`settings.json`（如存在）默认高亮选中。
