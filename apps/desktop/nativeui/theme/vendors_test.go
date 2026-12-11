package theme

import "testing"

func TestVendorSVGsParse(t *testing.T) {
	for id := range vendorSpecs {
		entry, ok := lookupVendorSVG(id)
		if !ok || entry.svg == nil {
			t.Fatalf("vendor %q svg failed to parse", id)
		}
	}
	if lookupAppLogo() == nil {
		t.Fatal("app logo png failed to decode")
	}
}

func TestOpenCodeVendorFamily(t *testing.T) {
	if got := vendorFamily("opencode"); got != "opencode" {
		t.Errorf("vendorFamily(%q) = %q, want %q", "opencode", got, "opencode")
	}
	if got := vendorFamily("opencode-go"); got != "opencode" {
		t.Errorf("vendorFamily(%q) = %q, want %q", "opencode-go", got, "opencode")
	}
	if got := VendorDisplayName("opencode"); got != "OpenCode" {
		t.Errorf("VendorDisplayName(%q) = %q, want %q", "opencode", got, "OpenCode")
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
