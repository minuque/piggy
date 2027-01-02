package theme

import (
	"embed"
	"strings"
	"sync"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/resources"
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
	"meta":        "Meta",
	"cohere":      "Cohere",
	"pi":          "Pi",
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
	"opencode-go":            "opencode",
	"x-ai":                   "xai",
	"deepseek-ai":            "deepseek",
	"meta-llama":             "meta",
	"mistralai":              "mistral",
	"minimaxai":              "minimax",
	"z-ai":                   "zhipu",
	"coherelabs":             "cohere",
	"alibaba":                "qwen",
	"moonshotai":             "kimi",
	"google-gemini":          "gemini",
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
	"meta":        {file: "meta-color.svg", tinted: false},
	"cohere":      {file: "cohere-color.svg", tinted: false},
	"pi":          {file: "pi-color.svg", tinted: false},
}

var (
	vendorIcons iconCache[*ui.SVG]
	appLogo     = sync.OnceValue(func() *ui.SVG {
		svg, err := ui.ParseSVG(resources.IconSVG)
		if err != nil {
			return nil
		}
		return svg
	})
)

func AppLogo(size float32) ui.Element {
	src := appLogo()
	if src == nil {
		return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true))
	}
	return ui.Image(src).Fit(ui.Contain).Style(s.Width(size), s.Height(size), s.NoShrink(true))
}

func VendorFamily(id string) string {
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
	case strings.HasPrefix(key, "meta"):
		return "meta"
	case strings.HasPrefix(key, "cohere"):
		return "cohere"
	}
	return key
}

func modelVendorFamily(modelID string) string {
	key := strings.ToLower(strings.TrimSpace(modelID))
	key = strings.TrimPrefix(key, "~")
	if key == "" {
		return ""
	}
	for _, prefix := range []string{"@cf/", "accounts/fireworks/models/"} {
		key = strings.TrimPrefix(key, prefix)
	}
	if slash := strings.IndexByte(key, '/'); slash > 0 {
		ns := key[:slash]
		fam := VendorFamily(ns)
		if _, ok := vendorSpecs[fam]; ok {
			return fam
		}
	}
	name := key
	if slash := strings.LastIndexByte(name, '/'); slash >= 0 {
		name = name[slash+1:]
	}
	for _, region := range []string{"us.", "eu.", "apac.", "global."} {
		name = strings.TrimPrefix(name, region)
	}
	if dot := strings.IndexByte(name, '.'); dot > 0 {
		prefix := name[:dot]
		if prefix == "amazon" {
			return "bedrock"
		}
		if fam := VendorFamily(prefix); fam != prefix {
			if _, ok := vendorSpecs[fam]; ok {
				return fam
			}
		} else if _, ok := vendorSpecs[prefix]; ok {
			return prefix
		}
	}
	switch {
	case strings.HasPrefix(name, "claude"):
		return "anthropic"
	case strings.HasPrefix(name, "gpt"),
		strings.HasPrefix(name, "chatgpt"),
		strings.HasPrefix(name, "codex"),
		matchesOpenAIOReasoning(name):
		return "openai"
	case strings.HasPrefix(name, "gemini"):
		return "gemini"
	case strings.HasPrefix(name, "gemma"), strings.HasPrefix(name, "deep-research"):
		return "google"
	case strings.HasPrefix(name, "deepseek"):
		return "deepseek"
	case strings.HasPrefix(name, "qwen"), strings.HasPrefix(name, "qwq"):
		return "qwen"
	case strings.HasPrefix(name, "glm"), strings.HasPrefix(name, "chatglm"):
		return "zhipu"
	case strings.HasPrefix(name, "kimi"), strings.HasPrefix(name, "moonshot"):
		return "kimi"
	case strings.HasPrefix(name, "minimax"):
		return "minimax"
	case strings.HasPrefix(name, "grok"):
		return "xai"
	case strings.HasPrefix(name, "mistral"),
		strings.HasPrefix(name, "mixtral"),
		strings.HasPrefix(name, "codestral"),
		strings.HasPrefix(name, "devstral"),
		strings.HasPrefix(name, "pixtral"),
		strings.HasPrefix(name, "ministral"),
		strings.HasPrefix(name, "magistral"):
		return "mistral"
	case strings.HasPrefix(name, "llama"), strings.HasPrefix(name, "muse-"):
		return "meta"
	case strings.HasPrefix(name, "mimo"):
		return "xiaomi"
	case strings.HasPrefix(name, "nova"), strings.HasPrefix(name, "titan"):
		return "bedrock"
	case strings.HasPrefix(name, "ling-"), strings.HasPrefix(name, "ring-"), strings.HasPrefix(name, "bailing"):
		return "ant-ling"
	case strings.HasPrefix(name, "command"):
		return "cohere"
	}
	return ""
}

func matchesOpenAIOReasoning(name string) bool {
	if len(name) < 2 || name[0] != 'o' {
		return false
	}
	if name[1] != '1' && name[1] != '3' && name[1] != '4' {
		return false
	}
	return len(name) == 2 || name[2] == '-' || name[2] == '.'
}

func HasModelLogo(provider, modelID string) bool {
	if fam := modelVendorFamily(modelID); fam != "" {
		if svg, _ := lookupVendorSVG(fam); svg != nil {
			return true
		}
	}
	svg, _ := lookupVendorSVG(provider)
	return svg != nil
}

func ModelLogo(provider, modelID string, size float32) ui.Element {
	if fam := modelVendorFamily(modelID); fam != "" {
		return VendorLogo(fam, size)
	}
	return VendorLogo(provider, size)
}

func VendorDisplayName(id string) string {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return ""
	}
	if name, ok := vendorNames[VendorFamily(trimmed)]; ok {
		return name
	}
	return trimmed
}

func lookupVendorSVG(id string) (svg *ui.SVG, tinted bool) {
	fam := VendorFamily(id)
	spec, ok := vendorSpecs[fam]
	if !ok {
		return nil, false
	}
	return vendorIcons.get(fam, func() *ui.SVG {
		data, err := vendorFS.ReadFile("vendors/" + spec.file)
		if err != nil {
			return nil
		}
		svg, _ := ui.ParseSVG(data)
		return svg
	}), spec.tinted
}

func VendorLogo(provider string, size float32) ui.Element {
	if svg, tinted := lookupVendorSVG(provider); svg != nil {
		if tinted {
			return svgIcon(svg, size, s.Palette.Text)
		}
		return ui.Image(svg).Style(s.Width(size), s.Height(size), s.NoShrink(true))
	}
	label := VendorDisplayName(provider)
	initial := "?"
	for _, r := range label {
		initial = string(unicode.ToUpper(r))
		break
	}
	box := ui.Box().Style(s.Width(size), s.Height(size), s.Radius(RadiusFull), s.NoShrink(true), s.Background(s.Palette.
		SurfaceHover), s.Justify(s.Center), s.Align(s.Center))
	side := shownSide(box, size)
	return box.Children(func() {
		ui.Text(initial).Style(s.FontSize(func() float32 { return max(9, side()*0.58) }), s.FontWeight(WeightSemibold), s.TextColor(s.Palette.TextMuted))
	})
}
