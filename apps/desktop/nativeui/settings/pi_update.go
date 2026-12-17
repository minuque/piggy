package settings

import "github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"

const (
	PiStatusUnknown        = shared.PiStatusUnknown
	PiStatusChecking       = shared.PiStatusChecking
	PiStatusLatest         = shared.PiStatusLatest
	PiStatusAvailable      = shared.PiStatusAvailable
	PiStatusUpdating       = shared.PiStatusUpdating
	PiStatusPendingRestart = shared.PiStatusPendingRestart
	PiStatusError          = shared.PiStatusError
	PiStatusCustom         = shared.PiStatusCustom
)

const (
	PiStageNone       = shared.PiStageNone
	PiStageUpdating   = shared.PiStageUpdating
	PiStageVerifying  = shared.PiStageVerifying
	PiStageRestarting = shared.PiStageRestarting
)

func PiCanAutoUpdate(source string) bool {
	return shared.PiCanAutoUpdate(source)
}

func PiIsCustomSource(source string) bool {
	return shared.PiIsCustomSource(source)
}

func PiManualCommandFor(source string) string {
	return shared.PiManualCommandFor(source)
}

func TrimPiVersion(v string) string {
	return shared.TrimPiVersion(v)
}

func IsPiVersionNewer(candidate, current string) bool {
	return shared.IsPiVersionNewer(candidate, current)
}

func ComparePiVersions(a, b string) (int, bool) {
	return shared.ComparePiVersions(a, b)
}
