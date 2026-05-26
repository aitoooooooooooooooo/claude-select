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

- `↑`/`↓` 或 `j`/`k` — 导航
- `Enter` — 确认选择
- `q` — 退出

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
