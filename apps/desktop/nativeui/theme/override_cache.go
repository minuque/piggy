package theme

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const overrideCacheFile = "native-theme.json"

type overrideCache struct {
	Override int `json:"override"`
}

func loadOverride() int {
	p := StateFilePath(overrideCacheFile)
	if p == "" {
		return 0
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return 0
	}
	var c overrideCache
	if json.Unmarshal(raw, &c) != nil || c.Override < 0 || c.Override > 2 {
		return 0
	}
	return c.Override
}

func saveOverride(override int) {
	p := StateFilePath(overrideCacheFile)
	if p == "" {
		return
	}
	raw, err := json.Marshal(overrideCache{Override: override})
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	_ = os.WriteFile(p, raw, 0o644)
}

func (ts *ThemeState) RestoreOverride() int {
	ts.savedOverride = loadOverride()
	ts.ThemeOverride.Set(ts.savedOverride)
	return ts.savedOverride
}
