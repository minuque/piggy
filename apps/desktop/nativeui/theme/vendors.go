package theme

import (
	"embed"
	"strings"
	"sync"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed vendors/*.svg
var vendorFS embed.FS

type vendorSpec struct {
	file   string
	tinted bool
}

var vendorNames = map[string]string{
	"openai":      "OpenAI",
	"anthropic":   "Anthropic",
	"xai":         "xAI",
	"google":      "Google",
	"gemini":      "Gemini",
	"geminicli":   "Gemini CLI",
	"vertexai":    "Vertex AI",
	"azure":       "Azure",
	"openrouter":  "OpenRouter",
	"deepseek":    "DeepSeek",
	"copilot":     "GitHub Copilot",
	"github":      "GitHub",
	"mistral":     "Mistral",
	"groq":        "Groq",
	"bedrock":     "Amazon Bedrock",
	"qwen":        "Qwen",
	"zhipu":       "Zhipu AI",
	"kimi":        "Kimi",
	"minimax":     "MiniMax",
	"huggingface": "Hugging Face",
	"nvidia":      "NVIDIA",
	"vercel":      "Vercel",
	"cerebras":    "Cerebras",
	"cloudflare":  "Cloudflare",
	"workersai":   "Workers AI",
	"fireworks":   "Fireworks",
	"together":    "Together",
	"xiaomi":      "Xiaomi",
	"opencode":    "OpenCode",
	"ollama":      "Ollama",
	"ant-ling":    "Ant Ling",
	"baseten":     "Baseten",
}

var vendorAliases = map[string]string{
	"azure-openai-responses": "azure",
	"openai-codex":           "openai",
	"github-copilot":         "copilot",
	"google-gemini-cli":      "geminicli",
	"google-vertex":          "vertexai",
	"amazon-bedrock":         "bedrock",
	"moonshot":               "kimi",
	"kimi-coding":            "kimi",
	"vercel-ai-gateway":      "vercel",
	"zai":                    "zhipu",
	"cloudflare-workers-ai":  "workersai",
	"cloudflare-ai-gateway":  "cloudflare",
	"claude":                 "anthropic",
	"claude-code":            "anthropic",
	"claudecode":             "anthropic",
	"opencode":               "anthropic",
	"opencode-go":            "opencode",
}

var vendorSpecs = map[string]vendorSpec{
	"openai":      {file: "openai.svg", tinted: true},
	"anthropic":   {file: "claude-color.svg", tinted: false},
	"xai":         {file: "grok.svg", tinted: true},
	"google":      {file: "google-color.svg", tinted: false},
	"gemini":      {file: "gemini-color.svg", tinted: false},
	"geminicli":   {file: "geminicli-color.svg", tinted: false},
	"vertexai":    {file: "vertexai-color.svg", tinted: false},
	"azure":       {file: "azure-color.svg", tinted: false},
	"openrouter":  {file: "openrouter-color.svg", tinted: false},
	"deepseek":    {file: "deepseek-color.svg", tinted: false},
	"copilot":     {file: "copilot-color.svg", tinted: false},
	"github":      {file: "github.svg", tinted: true},
	"mistral":     {file: "mistral-color.svg", tinted: false},
	"groq":        {file: "groq.svg", tinted: true},
	"bedrock":     {file: "bedrock-color.svg", tinted: false},
	"qwen":        {file: "qwen-color.svg", tinted: false},
	"zhipu":       {file: "zhipu-color.svg", tinted: false},
	"kimi":        {file: "kimi.svg", tinted: true},
	"minimax":     {file: "minimax-color.svg", tinted: false},
	"huggingface": {file: "huggingface-color.svg", tinted: false},
	"nvidia":      {file: "nvidia-color.svg", tinted: false},
	"vercel":      {file: "vercel.svg", tinted: true},
	"cerebras":    {file: "cerebras-color.svg", tinted: false},
	"cloudflare":  {file: "cloudflare-color.svg", tinted: false},
	"workersai":   {file: "workersai-color.svg", tinted: false},
	"fireworks":   {file: "fireworks-color.svg", tinted: false},
	"together":    {file: "together-color.svg", tinted: false},
	"xiaomi":      {file: "xiaomimimo.svg", tinted: true},
	"opencode":    {file: "opencode.svg", tinted: true},
	"ollama":      {file: "ollama.svg", tinted: true},
	"ant-ling":    {file: "antgroup-color.svg", tinted: false},
	"baseten":     {file: "baseten.svg", tinted: true},
}

type parsedVendor struct {
	svg    *ui.SVG
	tinted bool
}

var (
	vendorCacheMu sync.Mutex
	vendorCache   map[string]parsedVendor
)

func vendorFamily(id string) string {
	key := strings.ToLower(strings.TrimSpace(id))
	if key == "" {
		return ""
	}
	if mapped, ok := vendorAliases[key]; ok {
		return mapped
	}
	if _, ok := vendorNames[key]; ok {
		return key
	}
	if _, ok := vendorSpecs[key]; ok {
		return key
	}
	switch {
	case strings.HasPrefix(key, "qwen"):
		return "qwen"
	case strings.HasPrefix(key, "zai"):
		return "zhipu"
	case strings.HasPrefix(key, "kimi"), strings.HasPrefix(key, "moonshot"):
		return "kimi"
	case strings.HasPrefix(key, "minimax"):
		return "minimax"
	case strings.HasPrefix(key, "xiaomi"):
		return "xiaomi"
	case strings.HasPrefix(key, "cloudflare-workers"):
		return "workersai"
	case strings.HasPrefix(key, "cloudflare"):
		return "cloudflare"
	case strings.HasPrefix(key, "vercel"):
		return "vercel"
	case strings.HasPrefix(key, "github"):
		return "copilot"
	case strings.HasPrefix(key, "google-gemini"):
		return "gemini"
	case strings.HasPrefix(key, "google"):
		return "google"
	}
	return key
}

func VendorDisplayName(id string) string {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return ""
	}
	if name, ok := vendorNames[vendorFamily(trimmed)]; ok {
		return name
	}
	return trimmed
}

func lookupVendorSVG(id string) (parsedVendor, bool) {
	fam := vendorFamily(id)
	spec, ok := vendorSpecs[fam]
	if !ok {
		return parsedVendor{}, false
	}
	vendorCacheMu.Lock()
	defer vendorCacheMu.Unlock()
	if vendorCache == nil {
		vendorCache = make(map[string]parsedVendor, len(vendorSpecs))
	}
	if cached, found := vendorCache[fam]; found {
		return cached, cached.svg != nil
	}
	data, err := vendorFS.ReadFile("vendors/" + spec.file)
	if err != nil {
		vendorCache[fam] = parsedVendor{}
		return parsedVendor{}, false
	}
	parsed, err := ui.ParseSVG(data)
	if err != nil {
		vendorCache[fam] = parsedVendor{}
		return parsedVendor{}, false
	}
	entry := parsedVendor{svg: parsed, tinted: spec.tinted}
	vendorCache[fam] = entry
	return entry, true
}

func VendorLogo(provider string, size float32) ui.Element {
	if entry, ok := lookupVendorSVG(provider); ok {
		if entry.tinted {
			col := s.Palette.Text
			return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Icon(entry.svg, r, col)
			})
		}
		return ui.Image(entry.svg).Style(s.Width(size), s.Height(size), s.NoShrink(true))
	}
	label := VendorDisplayName(provider)
	initial := "?"
	for _, r := range label {
		initial = string(unicode.ToUpper(r))
		break
	}
	return ui.Box().Style(s.Width(size), s.Height(size), s.Radius(size/2), s.NoShrink(true), s.Background(s.Palette.
		SurfaceHover), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
		ui.Text(initial).Style(s.FontSize(max(9, size*0.58)), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
	})
}
