# Design System: piggy 原生工作台

只记与 `mygo/ui` 原生渲染契合的视觉偏好与约束。设计 token 集中在 [`apps/desktop/nativeui/theme`](../apps/desktop/nativeui/theme)：`palette.go` 放颜色，`tokens.go` 放字号、字重、间距、圆角、控件高、图标尺寸、阴影与动效。界面代码只引用 token，写死数值会被 `nativeui/arch_test.go` 拦下。

- **字号与字距** 用 `theme.Text`，测量用 `theme.TextNow`；大标题用 `DisplayText` / `HeroText` 收负字距紧行高，全大写微标签用 `TextTrack(..., TrackCaps)`；动态数字开 `tnum`，数值单位用 `FormatUnit`。
- **Markdown** 只有正文一套排版（默认 14px / 1.6 / 800px，行内代码沿用正文字体），取 `ts.MarkdownTheme` / `MarkdownOptions`；预览宽同对话区；整页弹窗用 `PageDialogSurface`。
- **状态色** 文字、图标、圆点与边框用 `Palette.Success`、`Palette.Warning`、`Palette.Danger` 与 `theme.Cyan`；浅底用同色相派生的 `*Subtle`；`DangerSolid` 只做白字白图标的实心底。停止类文字按钮平时中性，悬停转 `Danger`，用 `kit.StopButton` 或 `kit.StopHover`。悬停与按下态从底色 `Mix` 派生，不单设 token。状态描边用 `theme.Line`。
- **配色方案** 切换方案时不许新建 `s.LightDark`（全局只有 224 对）：跟随方案的颜色用 `Palette` 色或其半透明，`AccentInk`、`SurfaceCard` 借用 `Palette.Inverse*`。代码固定 GitHub 配色。
- **间距与分隔线** 4px 基准，2px 半档仅给紧凑列表与徽标；设置卡片内保留通栏 `ui.Divider()` 贴合外边框，行保持静默无焦点。
- **图标尺寸** 默认 `IconMD`（14px）、小图标 `IconSM`（10px）；同行图标用 `TextIcon` / `InlineIcon` 随文字缩放，纯图标按钮与固定框保持固定。
- **弹层** 用 `PopoverSurface`、`DialogSurface`、`TooltipSurface`，不另写阴影与边框。
- **弹层动画** 对话框用 `kit.Dialog`、`kit.DialogBase`、`kit.DialogFor` 打开，入场出场只用 kit 现成的：对话框面板 `kit.DialogPanelMotion`、遮罩 `kit.DialogBackdropMotion`、弹层 `kit.PopoverMotion`，不另写也不省略，漏接时 `nativeui/arch_test.go` 会报错。
- **列表弹层** 用 `kit.PopoverSearch`、`kit.PopoverList`、`kit.PopoverRow` 组合，行圆角由弹层圆角减 `theme.PopoverInset` 得出；其他嵌套容器也按「内圆角 = 外圆角 − 内边距」取值。
- **小组件** 徽标一律用小号的 `kit.Tag`，定宽图标按钮用 `kit.SquareButton`；键帽用 `kit.KeyCap`，强调色底上用 `kit.AccentKeyCap`；搜索框用 `kit.SearchField`、`kit.SmallSearchField`，弹层顶部用 `kit.PopoverSearch`；文本框、多行框、下拉框用 `kit.TextInput`、`kit.TextArea`、`kit.Select`，与次要按钮共用 `theme.Field*` 的白底细边框；设置页边距用 `shared.PanePadding`、`shared.ScrollPane`，上下等距。

看各状态的实际效果跑 `pnpm designlab`：左侧按场景、组件、空状态与设计 Token 分页，场景点「打开」会开一个真实 `Workbench` 窗口，数据来自 [`apps/desktop/cmd/designlab`](../apps/desktop/cmd/designlab) 的内存假网关。新增会话状态或界面变体时，在 `fixtures.go` 补一个对应会话，它会自动出现在「会话状态」页；新增通用组件时在 `component_parts.go` 补一节。在 `theme` 新增 token 后要登记到 `token_gallery.go`，漏登记测试会失败。

## 偏好

克制、安静，不抢注意力，靠布局和原生控件本身说话。样式取自 shadcn/ui（参考 [shadcn-mygo](https://github.com/mingslife/shadcn-mygo)，MIT）：中性灰、细边框、扁平按钮；只搬样式，不引依赖。进行中走青色，危险操作走实心红。取舍顺序见 [`PRODUCT.md`](PRODUCT.md)。

## 原则

1. **一页一个强调色。** 强调色是加深的品牌蓝，分两档：`Palette.Accent` 只做主操作、焦点与开关、单选、多选的底和边框，强调文字、图标与链接用 `theme.AccentInk`；列表与导航的选中行用中性灰 `theme.SelectedBg`，静态容器不铺；数据可视化按分类着色时只用于数据，不用于控件。
2. **容器扁平。** 用细边框与轻微底色差分层，不堆阴影或装饰光晕。
3. **凸起只给凹槽上的选中项与主区卡片。** light 主题用窗口底白加 1px 下投影（`theme.RaisedBg`、`RaisedLift`、`RaisedTrack`），与原生 `ui.Segmented` 选中段一致；dark 主题不加投影，保留原选中色与边框。弹层、菜单这类白底上的列表不用。
4. **不卡片套卡片。** 分组用标题和细分隔线；长列表一律虚拟化。
5. **复用 `mygo/ui` 原生原语。** `ui.List`、`ui/markdown`、`ui/richtext`、`ui/editor`、`ui.TextArea`、`ui.Select`、`ui.Switch`、`ui.Popover`、`ContextMenu`，不自绘重复控件。
6. **层级克制。** 字号收束，靠字重与主次两级文字色区分层级。
7. **能用控件表达的不加文案。** 不写解释产品本身的废话，保留清晰短标签与无障碍名称。
8. **提问板与浮板贴输入卡上方。** `@` / `/` 补全、问答与扩展交互请求统一紧贴输入卡，互不叠放。带界面的提问在对话流里，输入框上方只留提示条，点它滚到卡片并高亮；有问答板或扩展请求时提示条让位。
9. **左侧主对话常驻，右侧独占面板。** 文件、Git、终端、浏览器、画板与侧聊共用右侧面板，同一时刻只开一个；可拖拽调宽、一键全屏，过窄时自动全屏。每日笔记独立占满主区。
10. **只有主区是卡片。** 侧边栏直接落在窗口底色上；玻璃背景开启时窗口底是半透明材质，主区卡片保持不透明，用玻璃边缘与窗口区分。
11. **品牌渐变只属于首启引导。** `theme.BrandSky*` 与小猪配色只在 `nativeui/onboarding` 出现；小猪轮廓取自 `resources/icon.svg`，最后一步的姿态与应用图标一致，升起高度就是进度，不另画步骤条。
