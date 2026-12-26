package theme

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const overrideCacheFile = "native-theme.json"

type overrideCache struct {
	Override int    `json:"override"`
	Light    string `json:"lightTheme,omitempty"`
	Dark     string `json:"darkTheme,omitempty"`
}

func loadOverride() overrideCache {
	var c overrideCache
	if p := StateFilePath(overrideCacheFile); p != "" {
		if raw, err := os.ReadFile(p); err == nil && json.Unmarshal(raw, &c) != nil {
			c = overrideCache{}
		}
	}
	if c.Override < 0 || c.Override > 2 {
		c.Override = 0
	}
	c.Light = SchemeFor(false, c.Light).ID
	c.Dark = SchemeFor(true, c.Dark).ID
	return c
}

func saveOverride(c overrideCache) {
	p := StateFilePath(overrideCacheFile)
	if p == "" {
		return
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	_ = os.WriteFile(p, raw, 0o644)
}

func (ts *ThemeState) SchemeIDs() SchemeIDs {
	return SchemeIDs{Light: ts.LightScheme.Get(), Dark: ts.DarkScheme.Get()}
}

func (ts *ThemeState) SetSchemes(ids SchemeIDs) {
	ts.LightScheme.Set(SchemeFor(false, ids.Light).ID)
	ts.DarkScheme.Set(SchemeFor(true, ids.Dark).ID)
	ts.persist()
}

func (ts *ThemeState) persist() {
	next := overrideCache{Override: ts.ThemeOverride.Peek(), Light: ts.LightScheme.Peek(), Dark: ts.DarkScheme.Peek()}
	if next != ts.saved {
		ts.saved = next
		saveOverride(next)
	}
}

func (ts *ThemeState) RestoreOverride() int {
	ts.saved = loadOverride()
	ts.ThemeOverride.Set(ts.saved.Override)
	ts.LightScheme.Set(ts.saved.Light)
	ts.DarkScheme.Set(ts.saved.Dark)
	return ts.saved.Override
}
