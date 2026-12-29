package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	labFieldWidth  = 320
	labNarrowWidth = 180
	labLongPath    = `C:\work\piggy\apps\desktop\nativeui\settings\extensions\extensions_detail.go`
)

func row(body func()) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Wrap(true), s.Align(s.Center)).Children(body)
}

func field(label string, body func()) {
	ui.Column().Style(s.Width(labFieldWidth), s.Gap(theme.Space1)).Children(func() {
		note(label)
		body()
	})
}

func note[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
}

func buttonParts(st *componentGalleryState) []labPart {
	return []labPart{
		{"常规按钮（kit.Button）", st.partButtons},
		{"小号按钮（kit.SmallButton）", st.partSmallButtons},
		{"重试按钮（kit.RetryButton）", st.partRetry},
		{"文案过长（kit.SecondaryButton）", func() {
			row(func() {
				kit.SecondaryButton("打开所在文件夹并选中该文件").Style(s.Width(labNarrowWidth))
				kit.PrimaryButton("Install and restart the application").Style(s.Width(labNarrowWidth))
				kit.SmallButton(kit.ButtonSecondary, "打开所在文件夹并选中该文件").Style(s.Width(120))
			})
		}},
	}
}

func iconButtonParts(st *componentGalleryState) []labPart {
	on := ui.NewSignal(false)
	return []labPart{
		{"图标按钮（theme.IconButton）", st.partIconButtons},
		{"定宽方形按钮（kit.SquareButton）", st.partSquare},
		{"切换态（theme.IconButtonFunc）", func() {
			row(func() {
				theme.IconButtonFunc(func() string {
					if on.Get() {
						return "pin-off"
					}
					return "pin"
				}, func() string {
					if on.Get() {
						return "取消置顶"
					}
					return "置顶"
				}, on.Get).OnClick(func() { on.Set(!on.Peek()) })
				note(func() string {
					if on.Get() {
						return "已置顶"
					}
					return "未置顶"
				})
			})
		}},
		{"状态换操作（kit.StatusAction）", func() {
			row(func() {
				for _, it := range []struct{ state, icon, label string }{{"running", "square", "停止"}, {"unread", "archive", "归档"}, {"error", "rotate-cw", "重试"}} {
					icon, color := kit.StateIcon(it.state)
					ui.Row().Style(s.Gap(theme.Space3), s.Align(s.Center), s.Padding(theme.Space2, theme.Space3), s.Radius(theme.RadiusMD), s.BorderWidth(1), s.BorderColor(theme.BorderSubtle)).Group().Children(func() {
						kit.StatusAction(icon, color, it.icon, it.label, s.Palette.Text)
						ui.Text("悬停后" + it.label).Style(theme.Text(theme.TextMD))
					})
				}
			})
		}},
	}
}

func menuParts() []labPart {
	picked := ui.NewSignal("")
	build := func(m *ui.Menu) {
		kit.StyleMenu(m)
		kit.MenuItem(m, "重命名", "pencil", func() { picked.Set("重命名") })
		kit.MenuItem(m, "复制路径", "copy", func() { picked.Set("复制路径") })
		kit.MenuItem(m, "无图标项", "", func() { picked.Set("无图标项") })
		kit.MenuItem(m, "禁用项", "archive", func() {}).Disabled(true)
		m.Separator()
		kit.DangerItem(m, "删除", "trash-2", func() { picked.Set("删除") })
	}
	result := func() string {
		if v := picked.Get(); v != "" {
			return "选了：" + v
		}
		return ""
	}
	return []labPart{
		{"按钮菜单（kit.MenuItem）", func() {
			row(func() {
				kit.SecondaryButton("打开菜单").Key("lab-menu").Menu(build)
				shared.MoreMenuButton("lab-more", build)
				note(result)
			})
		}},
		{"右键菜单（kit.StyleMenu）", func() {
			ui.Row().Key("lab-context").Style(s.Width(s.Fill), s.Height(96), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusMD), s.Background(theme.SurfaceCard)).ContextMenu(build).Children(func() {
				note("在这里点右键")
			})
		}},
	}
}

func shortcutParts(ts *theme.ThemeState) []labPart {
	return []labPart{
		{"键帽（kit.KeyCap）", func() {
			row(func() {
				for _, k := range []string{"Esc", "Tab", "Enter", "↑↓", "!", kit.KeybindingText("ctrl+k"), kit.KeybindingText("ctrl+shift+p")} {
					kit.KeyCap(k)
				}
			})
		}},
		{"快捷键提示（theme.ShortcutTooltip）", func() {
			row(func() {
				theme.ShortcutTooltip(ts, kit.SecondaryButton("悬停：单条"), func() string { return "全局搜索" }, kit.FixedKeyHint("ctrl+k"))
				theme.ShortcutTooltipEntries(ts, kit.SecondaryButton("悬停：多条"),
					theme.ShortcutEntry{Label: func() string { return "发送" }, Keys: kit.FixedKeyHint("enter")},
					theme.ShortcutEntry{Label: func() string { return "引导" }, Keys: kit.FixedKeyHint("ctrl+enter")})
			})
		}},
	}
}

func inputParts() []labPart {
	empty, filled, secret, off := ui.NewSignal(""), ui.NewSignal("https://api.example.com/v1"), ui.NewSignal("sk-demo-0000"), ui.NewSignal("由项目配置接管")
	search, long, area, areaLong := ui.NewSignal(""), ui.NewSignal(labLongPath), ui.NewSignal(""), ui.NewSignal("第一行\n第二行\n第三行\n第四行\n第五行\n第六行")
	return []labPart{
		{"文本框（shared.LabeledInput）", func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space5), s.Wrap(true)).Children(func() {
				for _, it := range []struct {
					label         string
					value         *ui.Signal[string]
					password, off bool
				}{{"空值", empty, false, false}, {"已填写", filled, false, false}, {"密码", secret, true, false}, {"禁用", off, false, true}, {"超长内容", long, false, false}} {
					ui.Row().Style(s.Width(labFieldWidth)).Children(func() {
						shared.LabeledInput(it.label, it.value, "请输入", "lab-input:"+it.label, it.password, it.off)
					})
				}
			})
		}},
		{"搜索框（kit.SearchField）", func() {
			row(func() {
				field("常规", func() { kit.SearchField(search, "搜索", "lab-field-search").Style(s.Width(s.Fill)) })
				field("小号", func() { kit.SmallSearchField(search, "搜索", "lab-field-search-small").Style(s.Width(s.Fill)) })
			})
		}},
		{"多行输入（ui.TextArea）", func() {
			row(func() {
				field("空值", func() {
					kit.TextArea(area).Lines(2, 4).Placeholder("写点什么").Label("多行空值").Style(s.Width(s.Fill))
				})
				field("超过最大行数", func() { kit.TextArea(areaLong).Lines(2, 4).Label("多行超长").Style(s.Width(s.Fill)) })
			})
		}},
	}
}

func choiceParts() []labPart {
	on, off := ui.NewSignal(true), ui.NewSignal(false)
	seg, radio := ui.NewSignal(0), ui.NewSignal("a")
	model, long := ui.NewSignal("claude-opus"), ui.NewSignal("anthropic/claude-opus-with-a-very-long-model-identifier")
	return []labPart{
		{"下拉选择（ui.Select）", func() {
			row(func() {
				field("常规", func() {
					kit.Select(model, []string{"claude-opus", "gpt", "gemini"}).Label("常规下拉").Style(s.Width(s.Fill))
				})
				field("选项过长", func() {
					kit.Select(long, []string{long.Peek(), "短选项"}).Label("过长下拉").Style(s.Width(labNarrowWidth))
				})
				field("禁用", func() {
					kit.Select(model, []string{"claude-opus"}).Label("禁用下拉").Disabled(true).Style(s.Width(s.Fill))
				})
			})
		}},
		{"开关（ui.Switch）", func() {
			row(func() {
				ui.Switch(on, "开")
				ui.Switch(off, "关")
				ui.Switch(on, "开（禁用）").Disabled(true)
				ui.Switch(off, "关（禁用）").Disabled(true)
			})
		}},
		{"分段选择（ui.Segmented）", func() {
			row(func() {
				ui.Segmented(seg, "对话", "文件", "Git").Label("常规分段")
				ui.Segmented(seg, "对话", "文件", "Git").Label("禁用分段").Disabled(true)
			})
		}},
		{"多选与单选（ui.Checkbox）", func() {
			row(func() {
				ui.Checkbox(on, "已选")
				ui.Checkbox(off, "未选")
				ui.Checkbox(on, "已选（禁用）").Disabled(true)
				ui.Radio(radio, "a", "方案 A")
				ui.Radio(radio, "b", "方案 B")
			})
		}},
	}
}

func settingParts() []labPart {
	auto, changed, name := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal("main")
	return []labPart{
		{"设置分组（shared.Group）", func() {
			shared.Group("常规", func() { kit.SmallGhostButton("全部重置") }, []func(){
				func() {
					shared.Row("lab-row-switch", "自动更新", "启动时检查新版本。", func() { ui.Switch(auto, "").Label("自动更新") })
				},
				func() {
					shared.RowWithReset("lab-row-reset", "默认分支", "改过后标题旁出现恢复按钮。", changed.Get, func() { changed.Set(false); name.Set("main") }, func() {
						kit.TextInput(name).Label("默认分支").Style(s.Width(labNarrowWidth)).OnChange(func() { changed.Set(true) })
					})
				},
				func() {
					shared.Row("lab-row-plain", "没有说明的设置项", "", func() { kit.SmallButton(kit.ButtonSecondary, "选择") })
				},
				func() {
					shared.Row("lab-row-long", "标题和说明都很长的设置项会怎样截断或换行，标题最多一行，超出后悬停显示全文，不会挤掉右侧控件", strings.Repeat("说明最多两行，超出部分截断。", 12), func() { ui.Switch(auto, "").Label("长设置项") })
				},
			}, "")
		}},
		{"空分组（shared.GroupWithEmpty）", func() { shared.Group("自定义规则", nil, nil, "还没有规则") }},
		{"图标框（shared.IconBox）", func() {
			row(func() { shared.IconBox("puzzle"); shared.HeroIconBox("puzzle") })
		}},
	}
}

func numberParts(st *componentGalleryState) []labPart {
	title, live := ui.NewSignal("正在读取文件"), ui.NewSignal(true)
	return []labPart{
		{"动态数字（kit.NumberText）", st.partNumbers},
		{"滚动文字与微光（kit.RollText）", func() {
			row(func() {
				kit.RollText(title, live, theme.Text(theme.TextXL), s.FontWeight(theme.WeightMedium), s.SingleLine(true))
			})
			row(func() {
				kit.SmallButton(kit.ButtonSecondary, "换文字").OnClick(func() {
					if title.Peek() == "正在读取文件" {
						title.Set("已读取 12 个文件")
					} else {
						title.Set("正在读取文件")
					}
				})
				kit.SmallGhostButton("切换微光").OnClick(func() { live.Set(!live.Peek()) })
			})
		}},
	}
}

func overflowParts() []labPart {
	width := ui.NewSignal(1)
	widths := []float32{160, 280, 520}
	box := func(label string, body func()) {
		ui.Column().Style(s.Width(func() float32 { return widths[width.Get()] }), s.Gap(theme.Space1)).Children(func() {
			note(label)
			ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space2), s.Radius(theme.RadiusSM), s.Background(theme.SurfaceCard)).Children(body)
		})
	}
	font := func() s.Attr { return theme.TextNow(theme.TextMD) }
	return []labPart{{"保留关键部分（kit.MiddleText）", func() {
		ui.Segmented(width, "窄", "中", "宽").Label("容器宽度").Style(s.AlignSelf(s.Start))
		box("路径：保留文件名", func() { kit.MiddleText(labLongPath, kit.PathTail(labLongPath), font) })
		file := "2026-12-26-会议纪要-桌面端组件一致性讨论-final-v3.md"
		box("文件名：保留扩展名", func() { kit.MiddleText(file, kit.FileTail(file), font) })
		id := "session-7f3a9c1e-52b4-4d0e-9a77-c0ffee123456"
		box("ID：保留末尾", func() { kit.MiddleText(id, kit.IDTail(id, 6), font) })
		box("尾部省略（kit.CutTip）", func() {
			kit.CutTip(ui.Text("普通文字从尾部省略，悬停时显示完整内容，没有被截断就不出提示").Style(theme.Text(theme.TextMD), s.MaxLines(1), s.MinWidth(0)))
		})
	}}}
}

func toastParts() []labPart {
	seq := 0
	push := func(c *ui.Context, kind, title, desc string) {
		seq++
		c.AddToast(ui.Toast{ID: fmt.Sprintf("lab-toast-%d", seq), Type: kind, Title: title, Description: desc, Timeout: kit.ToastTimeout(3*time.Second, title, desc)})
	}
	return []labPart{
		{"通知类型（kit.ToastViewport）", func() {
			c := ui.Current()
			row(func() {
				for _, it := range [][3]string{{"info", "提示信息", "已切换到设计规范预览模式。"}, {"success", "已保存", "配置变更已写入本地。"}, {"warning", "注意", "当前会话仍有未提交的修改。"}, {"error", "请求失败", "dial tcp 127.0.0.1:4242: connection refused"}} {
					kit.SecondaryButton(it[1]).Key("toast:" + it[0]).OnClick(func() { push(c, it[0], it[1], it[2]) })
				}
			})
		}},
		{"边界内容（kit.ToastTimeout）", func() {
			c := ui.Current()
			row(func() {
				kit.SecondaryButton("只有标题").OnClick(func() { push(c, "success", "已复制", "") })
				kit.SecondaryButton("超长内容").OnClick(func() {
					push(c, "error", "安装失败", strings.Repeat("无法写入目标目录，请检查权限后重试。", 8))
				})
				kit.SecondaryButton("连弹 4 条").OnClick(func() {
					for i := range 4 {
						push(c, "info", fmt.Sprintf("第 %d 条通知", i+1), "检查堆叠和间距。")
					}
				})
			})
		}},
		{"错误文案归类（kit.FriendlyErrorDesc）", func() {
			for _, raw := range []string{"dial tcp 127.0.0.1:4242: connection refused", "context deadline exceeded", "open: permission denied", "404 not found", "502 bad gateway"} {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
					ui.Text(raw).Style(s.Width(labFieldWidth), s.NoShrink(true), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.Font("monospace"))
					ui.Text(kit.FriendlyErrorDesc(raw, "")).Style(theme.Text(theme.TextMD), s.Grow(1), s.MinWidth(0))
				})
			}
		}},
	}
}

func dialogParts() []labPart {
	info, danger, choice, custom, long, longPath := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	result, name := ui.NewSignal(""), ui.NewSignal("")
	done := func(v string) func() { return func() { result.Set("结果：" + v) } }
	return []labPart{{"各种弹框（kit.Confirm）", func() {
		row(func() {
			for _, it := range []struct {
				label string
				open  *ui.Signal[bool]
			}{{"普通确认", info}, {"危险确认", danger}, {"多个选择", choice}, {"带输入内容", custom}, {"超长说明", long}, {"超长路径", longPath}} {
				kit.SecondaryButton(it.label).Key("dialog:" + it.label).OnClick(func() { it.open.Set(true) })
			}
		})
		note(result).Hidden(func() bool { return result.Get() == "" })
		kit.Confirm(info, "切换到新分支？", "未提交的修改会一起带过去。", "取消", "切换", done("已切换"))
		kit.DangerConfirm(danger, "删除这个会话？", "删除后无法恢复。", "取消", done("已取消"), "删除", done("已删除"))
		kit.DangerChoice(choice, "还有任务在运行", "退出会中断正在运行的任务。", "取消", done("已取消"),
			kit.ConfirmAction{Variant: kit.ButtonDanger, Label: "中断并退出", Run: done("中断并退出")},
			kit.ConfirmAction{Variant: kit.ButtonPrimary, Label: "后台运行", Run: done("后台运行")})
		kit.ConfirmWith(custom, "重命名会话", func() {
			kit.TextInput(name).Placeholder("会话名称").Label("会话名称").Style(s.Width(s.Fill))
		}, "取消", "保存", done("已保存"))
		kit.Confirm(long, "这个标题特别长，用来检查窄弹框里标题换行以后图标和按钮的位置是否还正常", strings.Repeat("说明文字会自动换行。", 20), "取消", "确认并继续执行后面的全部步骤", done("已确认"))
		kit.DangerConfirm(longPath, `停止「C:\Program Files\WindowsApps\Microsoft.PowerShell_7.7.1.0_x64__8wekyb3d8b\pwsh.exe」？`, "终端会关闭，里面运行的命令会结束。", "取消", done("已取消"), "停止", done("已停止"))
	}}}
}

func paletteParts() []labPart {
	st := kit.NewPaletteState()
	picked := ui.NewSignal("")
	names := []string{"新建会话", "全局搜索", "打开工作区", "查看变更", "切换终端", "打开浏览器", "偏好设置", "用量统计", "每日笔记"}
	return []labPart{{"搜索与选择（kit.CommandPalette）", func() {
		row(func() {
			kit.PrimaryButton("打开命令面板").Key("open-palette").OnClick(func() { st.Open.Set(true) })
			note(picked)
		})
		text := func(v string) func() string { return func() string { return v } }
		size := ui.Current()
		kit.CommandPalette(st, kit.PaletteOptions{
			Label: text("命令面板"), Placeholder: text("搜索命令"), Empty: text("没有匹配的命令"), EmptyDesc: text("换个关键词试试"),
			TextSize: func() float32 { return size.Theme().FontSize },
		}, func() []kit.PaletteItem {
			var out []kit.PaletteItem
			for _, n := range names {
				if strings.Contains(n, strings.TrimSpace(st.Query.Get())) {
					out = append(out, kit.PaletteItem{ID: n, Title: n, Icon: func() {
						theme.StaticIcon("terminal", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextLG))
					}, Detail: func() { note("命令说明") }})
				}
			}
			return out
		}, func(id string) { picked.Set("选了：" + id); st.Open.Set(false) })
	}}}
}

type labTab struct{ id, title string }

func tabParts() []labPart {
	make := func(titles ...string) func() {
		var list []labTab
		for i, t := range titles {
			list = append(list, labTab{fmt.Sprintf("t%d", i), t})
		}
		items, active := ui.NewSignalFunc(list, nil), ui.NewSignal("t0")
		return func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(theme.ControlXL), s.Align(s.Center), s.Padding(0, theme.Space2), s.Radius(theme.RadiusMD), s.Background(theme.SurfaceCard)).Children(func() {
				kit.PanelTabs(kit.PanelTabsSpec[labTab]{
					Key: "lab-tab-" + titles[0], Label: "标签页", Items: items.Get,
					ID: func(t labTab) string { return t.id }, Title: func(t labTab) string { return t.title },
					Active: active.Get, OnSelect: func(t labTab) { active.Set(t.id) },
					OnClose: func(t labTab) {
						rest := slices.DeleteFunc(slices.Clone(items.Peek()), func(x labTab) bool { return x.id == t.id })
						items.Set(rest)
						if active.Peek() == t.id && len(rest) > 0 {
							active.Set(rest[0].id)
						}
					},
					OnMove: func(from, to int) {
						next := slices.Clone(items.Peek())
						t := next[from]
						next = slices.Insert(slices.Delete(next, from, from+1), to, t)
						items.Set(next)
					},
					Content: func(t labTab, on bool) { kit.PanelTabTitle(t.title, on, labNarrowWidth) },
					FadeBg:  func() s.Color { return theme.SurfaceCard },
				})
			})
		}
	}
	return []labPart{
		{"少量标签（kit.PanelTabs）", make("main.go", "README.md", "一个名字特别特别长的标签页标题.md")},
		{"标签溢出（kit.PanelTabTitle）", make("view.go", "state.go", "tokens.go", "palette.go", "settings.go", "composer.go", "transcript.go", "sidebar.go", "terminal.go", "browser.go", "board.go", "usage.go", "header.go", "splash.go")},
	}
}

func noteParts(ts *theme.ThemeState) []labPart {
	open, text, result := ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal("")
	return []labPart{{"编辑与超长提示（kit.NoteEditor）", func() {
		row(func() {
			anchor := kit.SecondaryButton("添加备注").Key("open-note").OnClick(func() { open.Set(true) })
			kit.NoteEditor(ts, anchor, kit.NoteEditorSpec{
				Open: open, Text: text, Place: ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: theme.Space2},
				Fits: func(v string) bool { return len([]rune(v)) <= 40 },
				Save: func(send bool) {
					if send {
						result.Set("已发送：" + text.Peek())
					} else {
						result.Set("已保存：" + text.Peek())
					}
				},
				Cancel: func() { result.Set("已取消") }, Dismiss: func() { result.Set("点外面关闭") },
			})
			note("超过 40 字会提示并禁用保存")
		})
		note(result).Hidden(func() bool { return result.Get() == "" })
	}}}
}

func dropParts() []labPart {
	return []labPart{{"允许与拒绝（kit.DropHint）", func() {
		row(func() {
			for _, it := range []struct {
				label   string
				color   s.Color
				stacked bool
			}{{"松开以添加文件", theme.AccentInk, false}, {"松开以添加文件", theme.AccentInk, true}, {"不支持这种文件", s.Palette.Danger, false}} {
				ui.ZStack().Style(s.Width(260), s.Height(112), s.Radius(theme.RadiusLG), s.Background(theme.SurfaceCard)).Children(func() {
					veil := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
					color := func() s.Color { return it.color }
					kit.DropHint(veil, kit.DropHintSpec{Icon: "paperclip", Label: it.label, TextSize: theme.TextMD, Radius: theme.RadiusLG, Stacked: it.stacked,
						Veil: func() s.Color { return it.color.Alpha(0.10) }, IconCol: color, TextCol: color})
				})
			}
		})
	}}}
}

func iconGrid(names []string, icon func(string), label func(string) string) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Wrap(true)).Children(func() {
		for _, n := range names {
			ui.Row().Key("icon:"+n).Style(s.Width(200), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				icon(n)
				kit.CutTip(ui.Text(label(n)).Style(theme.Text(theme.TextSM), s.MaxLines(1), s.MinWidth(0)))
			})
		}
	})
}

func fileIconParts() []labPart {
	same := func(n string) string { return n }
	return []labPart{
		{"文件图标（theme.FileIcon）", func() {
			iconGrid([]string{"main.go", "app.tsx", "index.js", "style.css", "index.html", "data.json", "README.md", "config.yaml", "script.py", "lib.rs", "photo.png", "logo.svg", "archive.zip", "report.pdf", "Dockerfile", ".gitignore", "unknown.xyz",
				"go.mod", "package.json", "pnpm-lock.yaml", "Cargo.toml", "Makefile", ".env.local", "LICENSE", "main.zig", "App.java", "schema.sql", "song.mp3", "clip.mp4",
				"util.c", "util.cpp", "Program.cs", "main.kt", "app.rb", "App.swift", "paper.tex", "page.ets", "lib.c3", "notes.txt", "sheet.csv", "font.ttf", "app.exe", "cert.pem", "app.code-workspace"},
				func(n string) { theme.FileIcon(n, false, theme.IconLG) }, same)
		}},
		{"文件夹（theme.FolderIcon）", func() {
			iconGrid([]string{"folder", "folder-open"}, func(n string) {
				isOpen := n == "folder-open"
				theme.FolderIcon(func() bool { return isOpen }, theme.IconLG)
			}, same)
		}},
		{"项目图标（theme.ProjectIcon）", func() {
			iconGrid(theme.ProjectGlyphOrder, func(n string) { theme.ProjectGlyph(n, theme.IconXL, s.Palette.TextMuted) }, same)
		}},
	}
}

func vendorParts() []labPart {
	return []labPart{
		{"供应商（theme.VendorLogo）", func() {
			iconGrid([]string{"openai", "anthropic", "google", "xai", "deepseek", "qwen", "zhipu", "kimi", "minimax", "mistral", "groq", "openrouter", "azure", "bedrock", "copilot", "huggingface", "nvidia", "vercel", "cerebras", "cloudflare", "my-custom-gateway"},
				func(n string) { theme.VendorLogo(n, theme.IconXL) }, theme.VendorDisplayName)
		}},
		{"模型（theme.ModelLogo）", func() {
			iconGrid([]string{"openrouter/anthropic/claude-opus", "openrouter/openai/gpt", "openrouter/google/gemini-pro", "custom/deepseek-chat", "custom/qwen-max", "custom/unknown-model"},
				func(n string) {
					provider, model, _ := strings.Cut(n, "/")
					theme.ModelLogo(provider, model, theme.IconXL)
				}, func(n string) string { return n })
		}},
	}
}
