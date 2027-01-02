package theme

import "testing"

func TestVendorSVGsParse(t *testing.T) {
	for id := range vendorSpecs {
		svg, _ := lookupVendorSVG(id)
		if svg == nil {
			t.Fatalf("vendor %q svg failed to parse", id)
		}
	}
	if appLogo() == nil {
		t.Fatal("app logo svg failed to parse")
	}
}

func TestModelVendorFamily(t *testing.T) {
	cases := []struct {
		modelID string
		want    string
	}{
		{"~anthropic/claude-fable-latest", "anthropic"},
		{"claude-opus-5-5", "anthropic"},
		{"opencode-go/muse-ember-1.1-free", "opencode"},
		{"opencode-go/deepseek-v4.1-flash-free", "opencode"},
		{"openai/gpt-oss-120b", "openai"},
		{"o3-mini", "openai"},
		{"gemini-2.5-pro", "gemini"},
		{"@cf/google/gemma-4-26b-a4b-it", "google"},
		{"accounts/fireworks/models/deepseek-v4p1-flash", "deepseek"},
		{"alibaba/qwen-3-32b", "qwen"},
		{"glm-5.2", "zhipu"},
		{"kimi-k2.7-code", "kimi"},
		{"MiniMax-M3", "minimax"},
		{"grok-4.6", "xai"},
		{"codestral-latest", "mistral"},
		{"muse-spark-1.2", "meta"},
		{"mimo-v2.6-pro", "xiaomi"},
		{"amazon.nova-2-lite-v1:0", "bedrock"},
		{"Ling-3.0-flash", "ant-ling"},
		{"CohereLabs/command-a-plus-05-2026-bf16", "cohere"},
		{"faux-1", ""},
	}
	for _, tc := range cases {
		if got := modelVendorFamily(tc.modelID); got != tc.want {
			t.Errorf("modelVendorFamily(%q) = %q, want %q", tc.modelID, got, tc.want)
		}
	}
}

func TestHasModelLogo(t *testing.T) {
	if !HasModelLogo("anthropic", "claude-opus-5-5") {
		t.Error("expected anthropic claude model to have logo")
	}
	if !HasModelLogo("custom", "gpt-5") {
		t.Error("expected gpt-5 model family to have logo")
	}
	if HasModelLogo("unknown-provider", "faux-1") {
		t.Error("expected unknown provider/model to fall back without logo")
	}
}
