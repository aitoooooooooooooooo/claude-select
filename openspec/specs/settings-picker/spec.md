# settings-picker Spec

## Purpose

交互式 Claude 配置文件选择列表的展示与选中态视觉反馈。

## Requirements

### Requirement: Selected row uses distinct text color

交互式配置文件列表 MUST 以不同于未选中行的字体颜色渲染当前光标所在行，使用户能通过颜色识别选中项。

#### Scenario: Cursor on a middle item

- **WHEN** 用户将光标移动到列表中的某一项
- **THEN** 该项以与其他项不同的字体颜色显示
- **AND** 其余项保持默认（未选中）样式

#### Scenario: Cursor moves to another item

- **WHEN** 用户将光标从一项移动到另一项
- **THEN** 新光标行使用选中样式（区分色）
- **AND** 原光标行恢复为未选中样式

### Requirement: Cursor prefix remains

列表 MUST 继续用前缀标记当前行（例如 `>`），不得仅依赖颜色作为唯一选中指示。

#### Scenario: Selected row shows prefix and color

- **WHEN** 某行处于选中状态
- **THEN** 该行同时显示选中前缀与区分色字体
