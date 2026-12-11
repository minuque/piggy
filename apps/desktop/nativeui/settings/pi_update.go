package settings

import (
	"strconv"
	"strings"
)

type PiUpdateStatus string

const (
	PiStatusUnknown        PiUpdateStatus = "unknown"
	PiStatusChecking       PiUpdateStatus = "checking"
	PiStatusLatest         PiUpdateStatus = "latest"
	PiStatusAvailable      PiUpdateStatus = "available"
	PiStatusUpdating       PiUpdateStatus = "updating"
	PiStatusPendingRestart PiUpdateStatus = "pending-restart"
	PiStatusError          PiUpdateStatus = "error"
	PiStatusCustom         PiUpdateStatus = "custom"
)

type PiUpdateStage string

const (
	PiStageNone       PiUpdateStage = ""
	PiStageUpdating   PiUpdateStage = "updating"
	PiStageVerifying  PiUpdateStage = "verifying"
	PiStageRestarting PiUpdateStage = "restarting"
)

type PiUpdateInfo struct {
	CurrentVersion string
	LatestVersion  string
	PendingVersion string
	Source         string
	Root           string
	NodeVersion    string
	Status         PiUpdateStatus
	Stage          PiUpdateStage
	Error          string
	FailedAction   string
	Checked        bool
}

func (i PiUpdateInfo) CanAutoUpdate() bool {
	return PiCanAutoUpdate(i.Source)
}

func (i PiUpdateInfo) ManualCommand() string {
	return PiManualCommandFor(i.Source)
}

func (i PiUpdateInfo) DeriveStatus() PiUpdateStatus {
	if PiIsCustomSource(i.Source) {
		return PiStatusCustom
	}
	if i.LatestVersion != "" && i.CurrentVersion != "" && IsPiVersionNewer(i.LatestVersion, i.CurrentVersion) {
		return PiStatusAvailable
	}
	if i.Checked || i.LatestVersion != "" {
		return PiStatusLatest
	}
	return PiStatusUnknown
}

type PiUpdaterPort interface {
	State() PiUpdateInfo
	Watch(onChange func(PiUpdateInfo)) func()
	Check()
	CheckSilent()
	Update()
	Restart()
}

func PiCanAutoUpdate(source string) bool {
	switch strings.TrimSpace(source) {
	case "managed", "path", "global":
		return true
	}
	return false
}

func PiIsCustomSource(source string) bool {
	switch strings.TrimSpace(source) {
	case "env", "workspace":
		return true
	}
	return false
}

func PiManualCommandFor(source string) string {
	if strings.TrimSpace(source) == "global" {
		return "npm install -g @earendil-works/pi-coding-agent@latest"
	}
	return "pi update self"
}

func TrimPiVersion(v string) string {
	return strings.TrimPrefix(strings.TrimSpace(v), "v")
}

func IsPiVersionNewer(candidate, current string) bool {
	cmp, ok := ComparePiVersions(candidate, current)
	if ok {
		return cmp > 0
	}
	return TrimPiVersion(candidate) != TrimPiVersion(current)
}

func ComparePiVersions(a, b string) (int, bool) {
	pa, oka := parsePiVersion(a)
	pb, okb := parsePiVersion(b)
	if !oka || !okb {
		return 0, false
	}
	for i := 0; i < 3; i++ {
		if pa.core[i] != pb.core[i] {
			if pa.core[i] > pb.core[i] {
				return 1, true
			}
			return -1, true
		}
	}
	return comparePiPrerelease(pa.pre, pb.pre), true
}

type piVersionParts struct {
	core [3]int
	pre  string
}

func parsePiVersion(v string) (piVersionParts, bool) {
	s := TrimPiVersion(v)
	if idx := strings.Index(s, "+"); idx >= 0 {
		s = s[:idx]
	}
	pre := ""
	if idx := strings.Index(s, "-"); idx >= 0 {
		pre = s[idx+1:]
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return piVersionParts{}, false
	}
	var out piVersionParts
	out.pre = pre
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return piVersionParts{}, false
		}
		out.core[i] = n
	}
	return out, true
}

func comparePiPrerelease(a, b string) int {
	if a == b {
		return 0
	}
	if a == "" {
		return 1
	}
	if b == "" {
		return -1
	}
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		if as[i] == bs[i] {
			continue
		}
		an, aerr := strconv.Atoi(as[i])
		bn, berr := strconv.Atoi(bs[i])
		switch {
		case aerr == nil && berr == nil:
			if an > bn {
				return 1
			}
			return -1
		case aerr == nil:
			return -1
		case berr == nil:
			return 1
		default:
			if as[i] > bs[i] {
				return 1
			}
			return -1
		}
	}
	if len(as) > len(bs) {
		return 1
	}
	if len(as) < len(bs) {
		return -1
	}
	return 0
}
