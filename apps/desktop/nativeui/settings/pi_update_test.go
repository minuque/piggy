package settings

import "testing"

func TestComparePiVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
		ok   bool
	}{
		{"1.8.0", "1.7.0", 1, true},
		{"1.7.0", "1.8.0", -1, true},
		{"v1.7.0", "1.7.0", 0, true},
		{"2.0.0", "1.99.99", 1, true},
		{"1.7.1", "1.7.0", 1, true},
		{"1.7.0-beta.1", "1.7.0", -1, true},
		{"1.7.0", "1.7.0-beta.1", 1, true},
		{"1.7.0-alpha.2", "1.7.0-alpha.10", -1, true},
		{"1.7.0+build", "1.7.0", 0, true},
		{"not-a-version", "1.7.0", 0, false},
		{"1.7", "1.7.0", 0, false},
	}
	for _, tc := range cases {
		got, ok := ComparePiVersions(tc.a, tc.b)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("ComparePiVersions(%q,%q) = %d,%v want %d,%v", tc.a, tc.b, got, ok, tc.want, tc.ok)
		}
	}
}

func TestIsPiVersionNewer(t *testing.T) {
	if !IsPiVersionNewer("1.8.0", "1.7.0") {
		t.Fatal("1.8.0 should be newer than 1.7.0")
	}
	if IsPiVersionNewer("1.7.0", "1.7.0") || IsPiVersionNewer("v1.6.9", "1.7.0") {
		t.Fatal("older or equal version must not be newer")
	}
	if !IsPiVersionNewer("custom-next", "1.7.0") {
		t.Fatal("unparseable differing candidate counts as newer, mirroring upstream")
	}
}

func TestPiManualCommandFor(t *testing.T) {
	npm := "npm install -g @earendil-works/pi-coding-agent@latest"
	cases := map[string]string{
		"managed":   "pi update self",
		"path":      "pi update self",
		"global":    npm,
		"env":       "pi update self",
		"workspace": "pi update self",
		"":          "pi update self",
	}
	for source, want := range cases {
		if got := PiManualCommandFor(source); got != want {
			t.Fatalf("PiManualCommandFor(%q) = %q, want %q", source, got, want)
		}
	}
}

func TestPiCanAutoUpdate(t *testing.T) {
	for _, source := range []string{"managed", "path", "global"} {
		if !PiCanAutoUpdate(source) {
			t.Fatalf("%q should allow automatic updates", source)
		}
	}
	for _, source := range []string{"env", "workspace", "", "unknown"} {
		if PiCanAutoUpdate(source) {
			t.Fatalf("%q must not allow automatic updates", source)
		}
	}
}

func TestPiUpdateInfoDeriveStatus(t *testing.T) {
	cases := []struct {
		info PiUpdateInfo
		want PiUpdateStatus
	}{
		{PiUpdateInfo{CurrentVersion: "1.7.0", LatestVersion: "1.8.0", Source: "managed"}, PiStatusAvailable},
		{PiUpdateInfo{CurrentVersion: "1.8.0", LatestVersion: "1.8.0", Source: "managed", Checked: true}, PiStatusLatest},
		{PiUpdateInfo{CurrentVersion: "1.9.0", LatestVersion: "1.8.0", Source: "global", Checked: true}, PiStatusLatest},
		{PiUpdateInfo{CurrentVersion: "1.7.0", Source: "managed"}, PiStatusUnknown},
		{PiUpdateInfo{CurrentVersion: "1.7.0", LatestVersion: "1.8.0", Source: "env"}, PiStatusCustom},
		{PiUpdateInfo{CurrentVersion: "1.7.0", LatestVersion: "1.8.0", Source: "workspace"}, PiStatusCustom},
	}
	for _, tc := range cases {
		if got := tc.info.DeriveStatus(); got != tc.want {
			t.Fatalf("%+v DeriveStatus = %q, want %q", tc.info, got, tc.want)
		}
	}
}
