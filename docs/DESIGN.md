# Design System: piggy 原生工作台

只记与 `mygo/ui` 原生渲染契合的视觉偏好与约束；具体色值集中在 [`apps/desktop/nativeui/theme/palette.go`](../apps/desktop/nativeui/theme/palette.go)，本文不重复罗列。

看各状态的实际效果跑 `pnpm designlab`：启动器列出全部场景，每个场景开一个真实 `Workbench` 窗口，数据来自 [`apps/desktop/cmd/designlab`](../apps/desktop/cmd/designlab) 的内存假网关。新增会话状态或界面变体时，在 `fixtures.go` 补一个对应会话。

## 偏好

克制、安静。表面与文字取 Linear 冷灰；唯一强调色 `#5E6AD2`，选中行底色固定为浅 `#EDEFF9`、深 `#1A2143`；青色（`#0891B2` / `#22D3EE`）只用于链接、进行中状态与工具调用标记。

优先级：解决问题 > 易于使用 > 简洁美观。界面不抢注意力，靠布局和原生控件本身说话，不靠说明文案和装饰。

## 规则

1. **一页一个强调色。** 强调色只给主操作、焦点与选中态；进行中走青色；危险操作走实心红；静态容器不铺强调色。
2. **默认扁平，边框优先。** 侧栏、输入卡、问答板、工具行和设置卡只用 1px 细边框与轻微底色差分层，不给静止卡片堆阴影或装饰光晕。
3. **不卡片套卡片。** 分组用标题和细分隔线；长列表一律走虚拟化 `ui.List`。
4. **复用 `mygo/ui` 原生原语。** 优先使用 `ui.List`、`ui/markdown`、`ui/editor`（含 `DiffView`）、`ui.TextArea`、`ui.Select`、`ui.Switch`、`ui.Popover` 和 `ContextMenu`，不自绘重复控件。
5. **层级克制。** 界面字号收束在 11.5–14px，靠字重（400 / 500 / 600）与主次两级文字色区分层级；对话区 Markdown 排版由 `ui/markdown` 负责。
6. **提问板与浮板贴输入卡上方。** `ask_user_question` 问答板、扩展交互请求、以及 `@` / `/` 补全浮板统一紧贴输入卡上方展示，互不叠放。
7. **悬停绘制不触发整树重建。** 自定义行的悬停底色优先在 `Draw` 回调里读 `Hovered()` 绘制，避免指针移动引起全视图重建。
8. **能用控件表达的不加文案。** 不写解释产品本身的废话，保留清晰短标签与无障碍名称。
9. **非交互图标优先用静态图标。** 事件标识、状态标记、折叠箭头等非按钮图标统一用静态 SVG（`theme.StaticIcon` / `theme.StaticIconFor`），不走 kubai 悬停动效；kubai 动效只留给顶栏、侧栏和输入区等可交互按钮。
10. **嵌套圆角同心。** 内圆角 = 外圆角 − 内边距。浮层外框 12px、内边距 4px、行圆角 8px；mygo 自绘菜单的行圆角固定 5px，菜单外框用 9px（`theme.StyleMenu`）。
