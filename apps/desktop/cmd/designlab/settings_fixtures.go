package main

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func labProjectInstructions() map[string]gateway.ProjectInstructionsPayload {
	return map[string]gateway.ProjectInstructionsPayload{
		labCwdMain: {
			Files: []gateway.ProjectInstructionFile{
				{
					ID:      "agents",
					Name:    "AGENTS.md",
					Path:    labCwdMain + `\AGENTS.md`,
					Exists:  true,
					Content: "# AGENTS.md\n\n- 定位目录与文件先查 docs/CODEMAP.md。\n- 改 UI 前读 docs/DESIGN.md。\n",
				},
				{
					ID:      "append-system",
					Name:    ".pi/APPEND_SYSTEM.md",
					Path:    labCwdMain + `\.pi\APPEND_SYSTEM.md`,
					Exists:  false,
					Content: "",
				},
			},
		},
		labCwdOther: {
			Files: []gateway.ProjectInstructionFile{
				{
					ID:      "agents",
					Name:    "AGENTS.md",
					Path:    labCwdOther + `\AGENTS.md`,
					Exists:  true,
					Content: "# AGENTS.md\n\n- 复用 mygo/ui 原生控件与渲染原语。\n",
				},
				{
					ID:      "append-system",
					Name:    ".pi/APPEND_SYSTEM.md",
					Path:    labCwdOther + `\.pi\APPEND_SYSTEM.md`,
					Exists:  false,
					Content: "",
				},
			},
		},
	}
}

func labSettings() map[string]any {
	envSrc := "environment"
	storedSrc := "stored"
	openaiHint := "8f2a"
	openrouterModels := []gateway.ProviderModelItem{
		{ID: "anthropic/claude-opus-5-5", Name: "Claude Opus 5.5", Reasoning: true, ContextWindow: 200000, MaxTokens: 64000, Cost: &gateway.ModelCostView{Input: 15, Output: 75}, Enabled: true},
		{ID: "openai/gpt-5.2", Name: "GPT-5.2", Reasoning: true, ContextWindow: 400000, MaxTokens: 32000, Cost: &gateway.ModelCostView{Input: 5, Output: 15}, Enabled: true},
		{ID: "google/gemini-2.5-pro", Name: "Gemini 2.5 Pro", Reasoning: true, ContextWindow: 1000000, MaxTokens: 65536, Enabled: true},
		{ID: "deepseek/deepseek-v4-pro", Name: "DeepSeek V4 Pro", Reasoning: true, ContextWindow: 128000, MaxTokens: 16384, Enabled: true},
		{ID: "alibaba/qwen-3-32b", Name: "Qwen 3 32B", Reasoning: true, ContextWindow: 128000, Enabled: true},
		{ID: "z-ai/glm-5.2", Name: "GLM 5.2", Reasoning: true, ContextWindow: 128000, Enabled: true},
		{ID: "moonshotai/kimi-k2.7-code", Name: "Kimi K2.7 Code", Reasoning: true, ContextWindow: 256000, Enabled: true},
		{ID: "minimaxai/minimax-m3", Name: "MiniMax M3", Reasoning: false, ContextWindow: 128000, Enabled: true},
		{ID: "x-ai/grok-4.6", Name: "Grok 4.6", Reasoning: true, ContextWindow: 256000, Enabled: true},
		{ID: "meta-llama/muse-spark-1.2", Name: "Muse Spark 1.2", Reasoning: false, ContextWindow: 128000, Enabled: false},
	}
	anthropic := providerItem("anthropic", "Anthropic", true, &envSrc, nil, true, true, labModels[0], labModels[1])
	anthropic.Models[0].ThinkingLevel = "high"
	anthropic.Models[0].SamplingParams = map[string]any{"temperature": 0.7}
	anthropic.Models[0].CompactionOverride = &gateway.ModelCompactionOverride{
		ReserveTokens:    intPtr(24576),
		KeepRecentTokens: intPtr(32000),
	}
	anthropic.Status.Label = "ANTHROPIC_API_KEY"
	openai := providerItem("openai", "OpenAI", true, &storedSrc, &openaiHint, true, true, labModels[2])
	openrouter := gateway.ProviderItem{
		ID:           "openrouter",
		Name:         "OpenRouter",
		Kind:         "builtin",
		Capabilities: gateway.ProviderCapabilitiesView{APIKey: true, OAuth: true},
		Models:       openrouterModels,
	}
	openrouter.Status.Configured = true
	openrouter.Status.Source = &storedSrc
	google := providerItem("google", "Google", false, nil, nil, true, false, labModels[3])
	deepseek := providerItem("deepseek", "DeepSeek", false, nil, nil, true, false, labModel{gateway.ModelMetadata{ID: "deepseek-v4-pro", Name: "DeepSeek V4 Pro", Reasoning: true, ContextWindow: 128000}})
	kimi := providerItem("kimi-coding", "Kimi For Coding", false, nil, nil, true, true, labModel{gateway.ModelMetadata{ID: "kimi-k2.7-code", Name: "Kimi K2.7 Code", Reasoning: true, ContextWindow: 256000}})
	minimax := providerItem("minimax-cn", "MiniMax CN", false, nil, nil, true, false, labModel{gateway.ModelMetadata{ID: "minimax-m3", Name: "MiniMax M3", Reasoning: true, ContextWindow: 200000}})
	groq := providerItem("groq", "Groq", false, nil, nil, true, false, labModel{gateway.ModelMetadata{ID: "qwen-3-32b", Name: "Qwen 3 32B", Reasoning: true, ContextWindow: 128000}})
	mistral := providerItem("mistral", "Mistral", false, nil, nil, true, false, labModel{gateway.ModelMetadata{ID: "devstral-medium", Name: "Devstral Medium", ContextWindow: 128000}})
	customProv := gateway.ProviderItem{
		ID:      "local-proxy",
		Name:    "Local Proxy",
		Kind:    "custom",
		BaseURL: "http://127.0.0.1:8080/v1",
		API:     "openai-completions",
		Models: []gateway.ProviderModelItem{
			{ID: "claude-sonnet-4", Name: "Claude Sonnet 4", Reasoning: true, ContextWindow: 200000, MaxTokens: 16384, Enabled: true},
		},
	}
	customProv.Status.Configured = true
	customProv.Status.Source = &storedSrc
	piSettings := gateway.PiSettingsPayload{
		File:         `C:\Users\lab\.pi\settings.json`,
		SteeringMode: "one-at-a-time",
		FollowUpMode: "one-at-a-time",
		Transport:    "sse",
		DefaultTools: []string{"read", "bash", "edit", "write"},
	}
	piSettings.Compaction.Enabled = true
	piSettings.Compaction.ReserveTokens = 16384
	piSettings.Compaction.KeepRecentTokens = 20000
	piSettings.Images.AutoResize = true
	piSettings.CacheWarming = "idle"
	piSettings.HTTPIdleTimeoutMs = 300000
	piSettings.Retry.Enabled = true
	piSettings.Retry.MaxRetries = 3
	piSettings.Codemode.Mode = "on"
	return map[string]any{
		"/api/v1/platform/providers": gateway.ProviderListPayload{
			Providers:          []gateway.ProviderItem{anthropic, openai, openrouter, google, deepseek, kimi, minimax, groq, mistral, customProv},
			DefaultModel:       &gateway.DefaultModelView{Provider: "anthropic", ID: "claude-opus-5-5", ThinkingLevel: "medium"},
			CompactionDefaults: &gateway.CompactionDefaultsView{ReserveTokens: 16384, KeepRecentTokens: 20000},
		},
		"/api/v1/platform/preferences":          gateway.PreferencesResponse{Exists: true, File: `C:\Users\lab\.piggy\preferences.json`},
		"/api/v1/platform/keybindings":          labKeybindings(),
		"/api/v1/platform/pi-settings":          piSettings,
		"/api/v1/platform/project-instructions": labProjectInstructions(),
		"/api/v1/platform/mcp": gateway.McpScopePayload{
			File: `C:\Users\lab\.pi\mcp.json`,
			Servers: []gateway.McpServerItem{
				{Name: "github", Transport: "stdio", Enabled: true, Exposure: "codemode", Config: map[string]any{
					"command":      "npx",
					"args":         []any{"-y", "@modelcontextprotocol/server-github"},
					"toolExposure": map[string]any{"github__search_code": "deferred"},
				}},
				{Name: "notion", Transport: "http", Enabled: true, Exposure: "direct", Config: map[string]any{"url": "https://mcp.notion.com/mcp"}},
				{Name: "linear", Transport: "http", Enabled: false, Exposure: "deferred", Config: map[string]any{"url": "https://mcp.linear.app/mcp"}},
			},
			Inherited: []gateway.McpServerItem{{Name: "filesystem", Transport: "stdio", Enabled: true, Exposure: "direct"}},
			Invalid:   []gateway.McpInvalidEntry{{Name: "broken-mcp", Message: "missing command or url"}},
		},
		"/api/v1/platform/mcp/probes": map[string]any{"probes": map[string]any{
			"github": map[string]any{"status": "ok", "tools": []map[string]string{
				{"name": "github__list_issues", "description": "List issues in a repository with optional state and label filters."},
				{"name": "github__create_pull_request", "description": "Create a new pull request in a GitHub repository."},
				{"name": "github__get_file_contents", "description": "Get the contents of a file or directory from a GitHub repository."},
				{"name": "github__search_code", "description": "Search for code across GitHub repositories."},
			}},
			"notion":     map[string]any{"status": "needs-auth"},
			"linear":     map[string]any{"status": "disabled"},
			"filesystem": map[string]any{"status": "error", "error": "spawn npx ENOENT"},
		}},
		"/api/v1/platform/extensions":        extensionScopeFixture(),
		"/api/v1/platform/extensions/detail": extensionDetailFixtures(),
		"/api/v1/platform/skill-settings": gateway.SkillScopePayload{
			Roots: []string{`C:\Users\lab\.pi\skills`},
			Skills: []gateway.SkillItem{
				{Name: "show-me", Description: "用图解释当前话题", FilePath: `C:\Users\lab\.pi\skills\show-me\SKILL.md`, Enabled: true},
				{Name: "grill-me", Description: "追问计划", FilePath: `C:\Users\lab\.pi\skills\grill-me\SKILL.md`, Enabled: false, DisableModelInvocation: true},
			},
			Inherited: []gateway.SkillItem{
				{Name: "show-me", Description: "用户目录中的同名绘图技能", FilePath: `C:\Users\lab\.agents\skills\show-me\SKILL.md`, Enabled: true},
			},
			Diagnostics: []gateway.DiagnosticItem{
				{Kind: "collision", Name: "show-me", Path: `C:\Users\lab\.agents\skills\show-me\SKILL.md`, Message: "与项目级技能 show-me 同名，已优先使用项目级定义"},
			},
			EnableSkillCommands: true,
		},
		"/api/v1/platform/skill-settings/file": map[string]gateway.SkillFilePayload{
			`C:\Users\lab\.pi\skills\show-me\SKILL.md`: {
				Raw:   "---\nname: show-me\ndescription: 用图解释当前话题\n---\n\n# show-me\n\n把当前话题画成结构图、流程图或对比表。\n",
				Files: []string{"scripts/render.sh"},
			},
			`C:\Users\lab\.pi\skills\grill-me\SKILL.md`: {
				Raw: "---\nname: grill-me\ndescription: 追问计划\ndisable-model-invocation: true\n---\n\n# grill-me\n\n逐轮追问，直到方案的关键假设都被确认。\n",
			},
		},
		"/api/v1/platform/skill-settings/asset": map[string]gateway.FileTextResponse{
			`C:\Users\lab\.pi\skills\show-me\SKILL.md|scripts/render.sh`: {
				Content: "#!/bin/sh\necho render\n",
				Size:    int64(len("#!/bin/sh\necho render\n")),
			},
		},
		"/api/v1/platform/prompt-settings": gateway.PromptScopePayload{
			Roots:   []string{`C:\Users\lab\.pi\prompts`},
			Prompts: []gateway.PromptTemplateItem{{Name: "review", Description: "审查当前改动", ArgumentHint: "<file>", FilePath: `C:\Users\lab\.pi\prompts\review.md`, Enabled: true}},
			Inherited: []gateway.PromptTemplateItem{
				{Name: "commit", Description: "按仓库规范生成提交信息", FilePath: `C:\Users\lab\.piggy\prompts\commit.md`, Enabled: true},
				{Name: "review", Description: "全局的审查模板", ArgumentHint: "<file>", FilePath: `C:\Users\lab\.piggy\prompts\review.md`, Enabled: true},
			},
			Diagnostics: []gateway.DiagnosticItem{
				{Kind: "collision", Name: "review", Path: `C:\Users\lab\.piggy\prompts\review.md`, Message: "与当前作用域模板 review 同名，已覆盖继承模板"},
			},
		},
		"/api/v1/platform/prompt-settings/file": map[string]gateway.PromptFilePayload{
			`C:\Users\lab\.pi\prompts\review.md`: {
				Raw: "---\ndescription: 审查当前改动\nargument-hint: \"<file>\"\n---\n\n请审查 $ARGUMENTS 的改动，先列风险再给建议。\n",
			},
		},
	}
}

func extensionScopeFixture() gateway.ExtensionScopePayload {
	piOff := false
	return gateway.ExtensionScopePayload{
		PiggyDir: `C:\Users\lab\.piggy\extensions`,
		PiDir:    `C:\Users\lab\.pi\agent\extensions`,
		Piggy: []gateway.ExtensionItem{
			{Path: `C:\Users\lab\.piggy\extensions\deploy\index.ts`, Name: "deploy", DisplayName: "Deploy", Description: "一键部署到预发与生产环境", Source: "local", Origin: "piggy", Enabled: true, Loaded: true, Configurable: true, Commands: []string{"deploy", "rollback"}, Tools: []string{"deploy_status"}},
			{Path: `C:\Users\lab\.piggy\extensions\release-notes.ts`, Name: "release-notes", Description: "根据提交生成发布说明", Source: "local", Origin: "piggy", Enabled: true, Error: "TypeError: cannot read properties of undefined (reading 'tag')\n    at release-notes.ts:42:17"},
			{Path: "builtin:file-mentions", Name: "file-mentions", DisplayName: "@ 文件引用", Description: "解析消息中的 @ 文件和目录引用并附带上下文", Source: "piggy", Origin: "builtin", Core: true, Enabled: true, Loaded: true},
			{Path: "builtin:context-references", Name: "context-references", DisplayName: "上下文引用", Description: "解析回复、会话、终端、浏览器与画板引用并提供历史检索工具", Source: "piggy", Origin: "builtin", Core: true, Enabled: true, Loaded: true, Tools: []string{"context_search", "context_read", "context_handoff"}},
			{Path: "builtin:ask", Name: "ask", DisplayName: "提问板", Description: "让模型向你发起结构化单选、多选与自由输入提问", Source: "piggy", Origin: "builtin", Core: true, Enabled: true, Loaded: true, Tools: []string{"ask_user_question"}},
			{Path: "builtin:auto-rename", Name: "auto-rename", DisplayName: "自动命名会话", Description: "首轮回复后按内容为会话命名", Source: "builtin", Origin: "builtin", Enabled: true, Loaded: true, Configurable: true},
			{Path: "builtin:terminal", Name: "terminal", DisplayName: "终端工具", Description: "让模型在原生终端里运行常驻与交互式程序", Source: "builtin", Origin: "builtin", Experimental: true, Enabled: true, Loaded: true, Tools: []string{"terminal_open", "terminal_send", "terminal_read", "terminal_capture", "terminal_list", "terminal_close"}},
			{Path: "builtin:subagent", Name: "subagent", DisplayName: "子代理", Description: "让模型把工作分给独立会话里的子代理，你可以随时打开并插话", Source: "builtin", Origin: "builtin", Experimental: true, Enabled: true, Loaded: true, Tools: []string{"subagent_spawn", "subagent_send", "subagent_answer", "subagent_stop", "subagent_list"}},
			{Path: "builtin:agent-to-agent", Name: "agent-to-agent", DisplayName: "跨会话协作", Description: "让一个会话的主代理给另一个会话发消息、读答复或叫停，对方也能回信", Source: "builtin", Origin: "builtin", Experimental: true, Enabled: true, Loaded: true, Tools: []string{"a2a_list", "a2a_send", "a2a_answer", "a2a_stop", "a2a_inbox"}},
			{Path: "builtin:dispatcher", Name: "dispatcher", DisplayName: "Piggy", Description: "让 Piggy 会话把任务派给独立会话，并跟踪、合入与清理", Source: "builtin", Origin: "builtin", Experimental: true, Enabled: true, Loaded: true, Tools: []string{"dispatch_task", "dispatch_list", "dispatch_handoff_worktree", "dispatch_cleanup", "dispatch_ack"}},
			{Path: "builtin:daily-notes", Name: "daily-notes", DisplayName: "每日笔记", Description: "让模型读写你的每日笔记，处理里面的待办和批注", Source: "builtin", Origin: "builtin", Experimental: true, Enabled: true, Loaded: true, Tools: []string{"daily_read", "daily_list", "daily_edit", "daily_comment_resolve"}},
			{Path: "builtin:model-tools", Name: "model-tools", DisplayName: "模型工具", Description: "让模型调用你已登录的生图模型和分类模型：画图、改图，或给一段内容做判断", Source: "builtin", Origin: "builtin", Enabled: true, Loaded: true, Tools: []string{"model_list", "generate_images", "classify"}},
			{Path: "builtin:board", Name: "board", DisplayName: "会话画板", Description: "给每个会话一块 Excalidraw 画板，你和模型一起画", Source: "builtin", Origin: "builtin", Enabled: true, Loaded: true, Tools: []string{"board_read", "board_add", "board_update", "board_remove", "board_mermaid", "board_view"}},
		},
		Pi: []gateway.ExtensionItem{
			{Path: `C:\Users\lab\.pi\agent\extensions\lint.ts`, Name: "lint", Description: "保存后运行 lint 并回报问题", Source: "local", Origin: "pi", PiEnabled: &piOff, Enabled: true, Loaded: true, Tools: []string{"lint_run", "lint_fix"}, Diagnostics: []gateway.ExtensionDiagnostic{{API: "ctx.ui.setFooter", Count: 3, Note: "TUI only"}, {API: "ctx.ui.custom", Count: 1}}},
			{Path: `C:\Users\lab\.pi\agent\extensions\todo.ts`, Name: "todo", Description: "在会话里维护待办清单", Source: "local", Origin: "pi", Enabled: false, Commands: []string{"todo"}},
		},
	}
}

func extensionDetailFixtures() map[string]gateway.ExtensionDetailPayload {
	return map[string]gateway.ExtensionDetailPayload{
		`C:\Users\lab\.piggy\extensions\deploy\index.ts`: {
			Readme: "# Deploy\n\n一键部署到预发与生产环境。",
			Loaded: true,
			Commands: []gateway.ExtensionCapability{
				{Name: "deploy", Description: "构建并部署到指定环境"},
				{Name: "rollback", Description: "回滚到上一个版本"},
			},
			Tools: []gateway.ExtensionCapability{{Name: "deploy_status", Description: "查询当前部署进度"}},
			Settings: []gateway.ExtensionSettingField{
				{Key: "target", Type: "select", Title: "默认环境", Default: "staging", Options: []gateway.ExtensionSettingOption{{Value: "staging", Label: "staging"}, {Value: "production", Label: "production"}}},
				{Key: "confirm", Type: "boolean", Title: "部署前确认", Default: true},
			},
			Config: map[string]any{"target": "staging", "confirm": true},
		},
		`C:\Users\lab\.piggy\extensions\release-notes.ts`: {
			Error: "TypeError: cannot read properties of undefined (reading 'tag')",
		},
		"builtin:file-mentions": {
			Readme: "# @ 文件引用\n\n自动解析用户消息中的 `@path` 与目录引用，并附上对应文件内容供模型阅读。",
			Loaded: true,
		},
		"builtin:context-references": {
			Readme: "# 上下文引用\n\n支持引用回复、会话、终端输出、浏览器元素与画板元素，并提供历史检索工具。",
			Loaded: true,
			Tools: []gateway.ExtensionCapability{
				{Name: "context_search", Description: "在当前会话历史中按关键词检索消息"},
				{Name: "context_read", Description: "按条目或范围读取较早的对话内容"},
				{Name: "context_handoff", Description: "生成交接摘要并精简当前上下文"},
			},
		},
		"builtin:ask": {
			Readme: "# 提问板\n\n在需要用户决策时弹出结构化单选、多选或自由输入卡片。\n\n![提问板流程](./diagram.svg)\n\n## 何时会用到\n\n当任务存在多个合理分支且无法从代码推断时，模型会调用 `ask_user_question` 贴在输入卡上方收集你的确认。\n\n<details>\n<summary>工具参数与返回结构</summary>\n\n- `questions`: 1-4 个问题，每个包含 `question`、`options`、`is_multi_select`\n- 用户提交后，结果以结构化 JSON 返回给模型继续执行\n\n</details>\n",
			Overview: &gateway.ExtensionOverview{
				Summary: "把模糊的确认问题收拢成结构化提问板，点选即可继续，避免反复来回文字拉扯。",
				Interactive: &gateway.ExtensionOverviewInteractive{
					Kind: "walkthrough",
					Steps: []gateway.ExtensionOverviewStep{
						{
							ID:          "ask-single",
							Label:       "单选确认",
							Title:       "模型先整理选项，再贴输入卡上方提问",
							Description: "推荐项排在第一位，你可以直接点选，也可以输入自己的想法。",
							Preview: &gateway.ExtensionOverviewPreview{
								Header:    "请选择登录方案",
								Badge:     "单选",
								BadgeTone: "accent",
								Lines: []gateway.ExtensionOverviewPreviewLine{
									{Text: "OAuth 2.0 + PKCE（推荐）", Meta: "安全且免维护密钥", Selected: true},
									{Text: "本地 Session Cookie", Meta: "适合单机桌面"},
									{Text: "静态 API Token", Meta: "适合脚本调用"},
								},
								ActionHint: "选择后立即回传给当前会话",
							},
						},
						{
							ID:          "ask-multi",
							Label:       "多选与自由输入",
							Title:       "支持多选组合与补充说明",
							Description: "不想局限于预设选项时，直接填写自定义答案。",
							Preview: &gateway.ExtensionOverviewPreview{
								Header:    "需要同步启用哪些检查？",
								Badge:     "多选",
								BadgeTone: "cyan",
								Lines: []gateway.ExtensionOverviewPreviewLine{
									{Text: "类型检查", Meta: "go test", Selected: true},
									{Text: "架构边界检查", Meta: "arch_test", Selected: true},
									{Text: "端到端冒烟", Meta: "test:e2e"},
								},
							},
						},
					},
					Sandbox: &gateway.ExtensionOverviewSandbox{
						Kind:              "choice",
						Header:            "提问板实时预览",
						Prompt:            "选一个测试策略，体验提交后的反馈：",
						AllowCustom:       true,
						CustomPlaceholder: "或者直接输入你的方案…",
						Options: []gateway.ExtensionOverviewSandboxOption{
							{
								ID:          "fast",
								Label:       "仅跑受影响单测（推荐）",
								Description: "耗时最短，适合日常迭代",
								ResultTitle: "已选择：仅跑受影响单测",
								ResultText:  "模型将执行 go test ./nativeui/settings/extensions/... 并汇总结果。",
								ResultTone:  "success",
								PreviewLines: []gateway.ExtensionOverviewPreviewLine{
									{Text: "状态：已提交选择", Meta: "fast", Tone: "success", Selected: true},
									{Text: "预计耗时：约 3 秒", Meta: "本地执行"},
								},
							},
							{
								ID:          "full",
								Label:       "全量测试 + E2E",
								Description: "发版或大改动前使用",
								ResultTitle: "已选择：全量测试 + E2E",
								ResultText:  "模型将依次运行 check:touched 与 pnpm test:e2e，耗时较长。",
								ResultTone:  "warning",
								PreviewLines: []gateway.ExtensionOverviewPreviewLine{
									{Text: "状态：已提交选择", Meta: "full", Tone: "warning", Selected: true},
									{Text: "预计耗时：约 90 秒", Meta: "隔离实例"},
								},
							},
						},
					},
				},
				Architecture: &gateway.ExtensionOverviewArchitecture{
					Title:   "提问板交互链路",
					Caption: "模型发起 tool_call 后，桌面端原生提问板接管输入焦点并回传结构化结果。",
					Mermaid: "sequenceDiagram\n  participant M as 模型\n  participant G as Gateway\n  participant U as 原生提问板\n  M->>G: ask_user_question\n  G->>U: 推送结构化问题\n  U-->>G: 用户提交选项/输入\n  G-->>M: 返回 JSON 答案",
				},
				Highlights: []gateway.ExtensionOverviewHighlight{
					{Kicker: "原生贴合", Title: "紧贴输入卡上方", Description: "不遮挡历史对话，提交即刻收起。"},
					{Kicker: "结构清晰", Title: "1-4 题分步作答", Description: "支持单选、多选与自由输入补全。"},
					{Kicker: "键盘友好", Title: "数字键与方向键", Description: "高频确认无需离开键盘即可完成。"},
				},
			},
			Loaded: true,
			Tools: []gateway.ExtensionCapability{
				{Name: "ask_user_question", Description: "向用户发起 1-4 个结构化问题"},
			},
		},
		"builtin:auto-rename": {
			Readme:   "# 自动命名会话\n\n首轮回复完成后，根据对话主题自动生成简短的会话标题。",
			Loaded:   true,
			Settings: []gateway.ExtensionSettingField{{Key: "model", Type: "model", Title: "命名模型"}},
		},
		"builtin:terminal": {
			Readme: "# 终端工具\n\n让模型在原生终端面板中启动、读取并管理常驻或交互式进程。",
			Loaded: true,
			Tools: []gateway.ExtensionCapability{
				{Name: "terminal_open", Description: "打开新终端并运行命令"},
				{Name: "terminal_send", Description: "向运行中的终端写入输入"},
				{Name: "terminal_read", Description: "读取终端输出日志"},
				{Name: "terminal_capture", Description: "截取当前终端屏幕文本"},
				{Name: "terminal_list", Description: "列出当前会话的终端"},
				{Name: "terminal_close", Description: "关闭指定终端"},
			},
		},
		"builtin:subagent": {
			Readme: "# 子代理\n\n把独立子任务派发给子会话并行执行，用户可随时打开子会话查看进度或插话。",
			Loaded: true,
			Tools: []gateway.ExtensionCapability{
				{Name: "subagent_spawn", Description: "启动一个新的子代理会话"},
				{Name: "subagent_send", Description: "向指定子代理发送消息"},
				{Name: "subagent_answer", Description: "回复子代理的提问"},
				{Name: "subagent_stop", Description: "停止正在运行的子代理"},
				{Name: "subagent_list", Description: "查看当前会话的所有子代理"},
			},
		},
		"builtin:agent-to-agent": {
			Readme: "# 跨会话协作\n\n允许不同会话的主代理互相发消息、读答复或协作处理跨模块任务。",
			Loaded: true,
			Tools: []gateway.ExtensionCapability{
				{Name: "a2a_list", Description: "列出可联系的其他会话"},
				{Name: "a2a_send", Description: "向目标会话发送消息"},
				{Name: "a2a_answer", Description: "答复来自其他会话的请求"},
				{Name: "a2a_stop", Description: "停止目标会话的当前回合"},
				{Name: "a2a_inbox", Description: "查看收到的跨会话消息"},
			},
		},
		"builtin:dispatcher": {
			Readme: "# Piggy\n\n从主控会话把任务派发给独立工作会话，持续跟踪状态、合入结果并清理工作树。\n\n![调度流程图](./diagram.svg)\n\n## 工作树生命周期\n\n每个派发任务都在独立的 git worktree 中执行，主会话只负责拆解、验收和最终合入。\n\n<details>\n<summary>工具清单与清理策略</summary>\n\n- `dispatch_task`: 创建隔离工作会话并启动任务\n- `dispatch_list`: 查询所有运行中与待验收的任务\n- `dispatch_handoff_worktree`: 把改动安全交接回主工作区\n- `dispatch_cleanup`: 确认无未提交内容后移除临时 worktree\n\n</details>\n",
			Overview: &gateway.ExtensionOverview{
				Summary: "主控会话专注规划与验收，把可并行的开发任务派发到隔离会话中执行。",
				Interactive: &gateway.ExtensionOverviewInteractive{
					Kind: "flow",
					Nodes: []gateway.ExtensionOverviewNode{
						{ID: "coord", Col: 0, Row: 0, Title: "主控会话", Subtitle: "拆解任务", Badge: "统筹", Tone: "accent", Detail: "把大需求拆成互不冲突的小任务，为每个任务写清边界与验收标准。"},
						{ID: "dispatch", Col: 1, Row: 0, Title: "派发器", Subtitle: "dispatch_task", Badge: "隔离", Tone: "cyan", Detail: "为每个任务创建独立 worktree 和子会话，避免工作区文件互相覆盖。"},
						{ID: "worker", Col: 2, Row: 0, Title: "工作会话", Subtitle: "编码与单测", Badge: "并行", Tone: "success", Detail: "在独立目录中完成实现、自测并汇报改动文件列表。"},
						{ID: "review", Col: 2, Row: 1, Title: "交接验收", Subtitle: "handoff", Badge: "检查", Tone: "warning", Detail: "将已验证改动交接回主工作区，跑最终测试检查。"},
						{ID: "cleanup", Col: 1, Row: 1, Title: "清理收尾", Subtitle: "cleanup", Badge: "回收", Tone: "muted", Detail: "验收通过后安全删除临时工作树与无用上下文。"},
					},
					Edges: []gateway.ExtensionOverviewEdge{
						{From: "coord", To: "dispatch", Label: "下发"},
						{From: "dispatch", To: "worker", Label: "隔离启动", Tone: "cyan"},
						{From: "worker", To: "review", Label: "汇报", Tone: "success"},
						{From: "review", To: "cleanup", Label: "已合入", Dashed: true},
						{From: "cleanup", To: "coord", Label: "确认归档", Dashed: true},
					},
					Steps: []gateway.ExtensionOverviewStep{
						{
							ID:          "s1",
							Label:       "1. 派发任务",
							Title:       "拆解边界并创建隔离会话",
							Description: "主控调用 dispatch_task，为子任务分配独立的会话与 worktree。",
							ActiveNodes: []string{"coord", "dispatch"},
							ActiveEdges: []int{0},
						},
						{
							ID:          "s2",
							Label:       "2. 并行执行",
							Title:       "多个工作会话互不干扰",
							Description: "每个子会话只关注自己的模块，在隔离目录运行单测。",
							ActiveNodes: []string{"dispatch", "worker"},
							ActiveEdges: []int{1},
						},
						{
							ID:          "s3",
							Label:       "3. 交接验收",
							Title:       "回到主工作区合入检查",
							Description: "任务完成后触发 handoff，由主控统一验收改动与测试结果。",
							ActiveNodes: []string{"worker", "review"},
							ActiveEdges: []int{2},
						},
						{
							ID:          "s4",
							Label:       "4. 清理归档",
							Title:       "安全回收临时工作树",
							Description: "确认改动已安全合入后清理工作树，保持仓库整洁。",
							ActiveNodes: []string{"review", "cleanup", "coord"},
							ActiveEdges: []int{3, 4},
						},
					},
				},
				Architecture: &gateway.ExtensionOverviewArchitecture{
					Title:   "Piggy 多会话调度架构",
					Caption: "通过独立 worktree 保证并行写代码不发生文件冲突。",
					Mermaid: "flowchart LR\n  A[主控会话] -->|dispatch_task| B[Worktree 隔离]\n  B --> C[子会话 A]\n  B --> D[子会话 B]\n  C --> E[Handoff 验收]\n  D --> E\n  E -->|cleanup| F[主分支提交]",
				},
				Highlights: []gateway.ExtensionOverviewHighlight{
					{Kicker: "隔离安全", Title: "独立 Git Worktree", Description: "多个任务并行改代码也不互相踩脚。"},
					{Kicker: "可观测", Title: "状态实时回流", Description: "随时通过 dispatch_list 查看进度与阻塞。"},
					{Kicker: "闭环清理", Title: "验收后自动收尾", Description: "避免残留无用分支和临时目录。"},
				},
			},
			Loaded: true,
			Tools: []gateway.ExtensionCapability{
				{Name: "dispatch_task", Description: "派发任务到独立会话"},
				{Name: "dispatch_list", Description: "查看已派发任务列表"},
				{Name: "dispatch_handoff_worktree", Description: "交接任务 worktree 到主工作区"},
				{Name: "dispatch_cleanup", Description: "清理已完成任务的工作树"},
				{Name: "dispatch_ack", Description: "确认任务结果通知"},
			},
		},
		"builtin:daily-notes": {
			Readme: "# 每日笔记\n\n读写用户的每日笔记 Markdown 文档，同步待办状态并处理批注。\n\n## 安全边界\n\n每日笔记工具默认先读后改，且只在笔记目录内操作，不会改动仓库源码。\n\n<details>\n<summary>批注与待办同步规则</summary>\n\n- 待办项使用标准 `- [ ]` / `- [x]` 语法\n- 处理完批注后调用 `daily_comment_resolve` 标记解决，保留讨论历史\n\n</details>\n",
			Overview: &gateway.ExtensionOverview{
				Summary: "让助手直接读写你的每日笔记、勾选待办并逐条处理文档批注。",
				Interactive: &gateway.ExtensionOverviewInteractive{
					Kind: "walkthrough",
					Steps: []gateway.ExtensionOverviewStep{
						{
							ID:          "dn-initial",
							Label:       "今日笔记",
							Title:       "带待办与批注的每日 Markdown 文档",
							Description: "点击右侧动作，体验每日笔记的护栏与即时状态变化。",
							Preview: &gateway.ExtensionOverviewPreview{
								Header:    "2026-12-25.md",
								Badge:     "已同步",
								BadgeTone: "success",
								Lines: []gateway.ExtensionOverviewPreviewLine{
									{Text: "- [ ] 完成 Overview 双模式渲染器", Meta: "待办"},
									{Text: "- [x] 抽离 kit/mermaid.go", Meta: "已完成", Tone: "success"},
									{Text: "批注：请补充 designlab 夹具", Meta: "未解决", Tone: "warning"},
								},
							},
						},
					},
					Sandbox: &gateway.ExtensionOverviewSandbox{
						Kind:   "actions",
						Header: "2026-12-25.md",
						Prompt: "点一下操作，查看护栏反馈与文档更新：",
						Options: []gateway.ExtensionOverviewSandboxOption{
							{
								ID:          "append",
								Label:       "追加今日进展",
								Description: "使用 daily_edit 在文末追加记录",
								ResultTitle: "已安全追加",
								ResultText:  "保留原有标题与历史待办，仅在「今日进展」段末追加一行。",
								ResultTone:  "success",
								PreviewLines: []gateway.ExtensionOverviewPreviewLine{
									{Text: "- [x] 完成 Overview 双模式渲染器", Meta: "刚刚更新", Tone: "success", Selected: true},
									{Text: "- [x] 抽离 kit/mermaid.go", Meta: "已完成"},
									{Text: "批注：请补充 designlab 夹具", Meta: "未解决", Tone: "warning"},
								},
							},
							{
								ID:          "resolve",
								Label:       "处理并标记批注",
								Description: "调用 daily_comment_resolve 收起批注",
								ResultTitle: "批注已标记为已解决",
								ResultText:  "回复已写入批注线程并标记 resolve，原文内容不会被删掉。",
								ResultTone:  "cyan",
								PreviewLines: []gateway.ExtensionOverviewPreviewLine{
									{Text: "- [ ] 完成 Overview 双模式渲染器", Meta: "待办"},
									{Text: "- [x] 抽离 kit/mermaid.go", Meta: "已完成"},
									{Text: "批注：已补充 3 个内置夹具", Meta: "已解决", Tone: "cyan", Selected: true},
								},
							},
							{
								ID:          "overwrite",
								Label:       "尝试整篇覆盖",
								Description: "演示破坏性写入时的护栏提示",
								ResultTitle: "护栏拦截：请确认覆盖范围",
								ResultText:  "检测到将替换大段未读内容，工具要求先调用 daily_read 确认版本。",
								ResultTone:  "danger",
								PreviewLines: []gateway.ExtensionOverviewPreviewLine{
									{Text: "已阻止整篇覆盖，文档保持原样", Meta: "保护生效", Tone: "danger", Selected: true},
								},
							},
						},
					},
				},
				Architecture: &gateway.ExtensionOverviewArchitecture{
					Title:   "每日笔记读写护栏",
					Caption: "所有写入前先校验目录边界与版本，批注线程保留完整上下文。",
					Mermaid: "flowchart TD\n  A[用户指令] --> B[daily_read 读取全文]\n  B --> C{操作类型}\n  C -->|追加/勾选| D[daily_edit 增量修改]\n  C -->|批注答复| E[daily_comment_resolve]\n  D --> F[更新本地 Markdown]\n  E --> F",
				},
				Highlights: []gateway.ExtensionOverviewHighlight{
					{Kicker: "先读后改", Title: "增量编辑不丢历史", Description: "优先追加与勾选，避免误覆盖全文。"},
					{Kicker: "批注闭环", Title: "保留讨论上下文", Description: "标记解决而不是直接删除批注。"},
					{Kicker: "目录隔离", Title: "只在笔记库内生效", Description: "不会误触当前项目代码文件。"},
				},
			},
			Loaded: true,
			Tools: []gateway.ExtensionCapability{
				{Name: "daily_read", Description: "读取指定日期的每日笔记与批注"},
				{Name: "daily_list", Description: "列出最近的每日笔记摘要"},
				{Name: "daily_edit", Description: "追加或替换每日笔记内容"},
				{Name: "daily_comment_resolve", Description: "将批注标记为已解决"},
			},
		},
		"builtin:model-tools": {
			Readme: "# 模型工具\n\n调用已登录账号的生图和分类模型，在会话内完成画图、改图与快速判断。",
			Loaded: true,
			Tools: []gateway.ExtensionCapability{
				{Name: "model_list", Description: "列出可用的辅助模型"},
				{Name: "generate_images", Description: "生成或编辑图片"},
				{Name: "classify", Description: "对给定内容执行分类判断"},
			},
		},
		"builtin:board": {
			Readme: "# 会话画板\n\n为每个会话提供一块 Excalidraw 协作画板，支持 Mermaid 导入与图元增删改。",
			Loaded: true,
			Tools: []gateway.ExtensionCapability{
				{Name: "board_read", Description: "读取当前画板图元"},
				{Name: "board_add", Description: "向画板新增图元"},
				{Name: "board_update", Description: "更新已有画板图元"},
				{Name: "board_remove", Description: "删除指定画板图元"},
				{Name: "board_mermaid", Description: "将 Mermaid 图表写入画板"},
				{Name: "board_view", Description: "截取画板预览图"},
			},
		},
		`C:\Users\lab\.pi\agent\extensions\lint.ts`: {
			Loaded: true,
			Tools: []gateway.ExtensionCapability{
				{Name: "lint_run", Description: "对改动文件运行 lint"},
				{Name: "lint_fix", Description: "自动修复可修复的问题"},
			},
			Diagnostics: []gateway.ExtensionDiagnostic{{API: "ctx.ui.setFooter", Count: 3, Note: "TUI only"}, {API: "ctx.ui.custom", Count: 1}},
		},
		`C:\Users\lab\.pi\agent\extensions\todo.ts`: {
			Commands: []gateway.ExtensionCapability{{Name: "todo", Description: "查看或编辑待办"}},
		},
	}
}

func providerItem(id, name string, configured bool, source, hint *string, apiKey, oauth bool, models ...labModel) gateway.ProviderItem {
	p := gateway.ProviderItem{
		ID:           id,
		Name:         name,
		Kind:         "builtin",
		Capabilities: gateway.ProviderCapabilitiesView{APIKey: apiKey, OAuth: oauth},
	}
	p.Status.Configured = configured
	p.Status.Source = source
	p.Status.Hint = hint
	for _, m := range models {
		p.Models = append(p.Models, gateway.ProviderModelItem{ID: m.ID, Name: m.Name, Reasoning: m.Reasoning, ContextWindow: m.ContextWindow, MaxTokens: m.MaxTokens, Enabled: true})
	}
	return p
}

func labKeybindings() gateway.KeybindingsView {
	defaults := []gateway.Keybinding{
		{ID: "piggy.search", Default: "ctrl+k"},
		{ID: "piggy.session.new", Default: "ctrl+n"},
		{ID: "piggy.sidebar.toggle", Default: "ctrl+b"},
		{ID: "piggy.settings.toggle", Default: "ctrl+,"},
		{ID: "piggy.view.files", Default: "ctrl+2"},
		{ID: "piggy.view.git", Default: "ctrl+3"},
		{ID: "piggy.terminal.toggle", Default: "ctrl+`"},
		{ID: "piggy.browser.toggle", Default: "shift+ctrl+b"},
		{ID: "piggy.board.toggle", Default: "ctrl+4"},
		{ID: "piggy.sidechat.toggle", Default: "ctrl+l"},
		{ID: "piggy.daily.toggle", Default: "shift+ctrl+d"},
		{ID: "piggy.usage.toggle", Default: "shift+ctrl+u"},
		{ID: "piggy.session.previousActive", Default: "ctrl+up"},
		{ID: "piggy.session.nextActive", Default: "ctrl+down"},
		{ID: "piggy.interrupt", Default: "escape"},
		{ID: "piggy.model.next", Default: "ctrl+p"},
		{ID: "piggy.model.previous", Default: "alt+p"},
		{ID: "piggy.thinking.cycle", Default: "shift+tab"},
		{ID: "piggy.composer.stash", Default: "ctrl+s"},
	}
	for i := range defaults {
		defaults[i].Key = defaults[i].Default
	}
	return gateway.KeybindingsView{File: `C:\Users\lab\.piggy\keybindings.json`, Bindings: defaults}
}
