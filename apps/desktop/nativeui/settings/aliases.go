package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/app"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

type Actions = shared.Actions
type AppUpdateInfo = shared.AppUpdateInfo
type AboutRuntimeInfo = shared.AboutRuntimeInfo
type UpdaterPort = shared.UpdaterPort
type ModelPickerBinding = shared.ModelPickerBinding
type PiUpdateInfo = shared.PiUpdateInfo
type PiUpdaterPort = shared.PiUpdaterPort
type PiUpdateStatus = shared.PiUpdateStatus
type PiUpdateStage = shared.PiUpdateStage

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

func PiNavDot(info PiUpdateInfo) (s.Color, bool) {
	return app.PiNavDot(info)
}
