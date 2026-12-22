package kit

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type sendFlight struct{}

var (
	ChatEase     = ui.CubicBezier(0.1991947, 0.0106445, 0.2792094, 0.9102539)
	SendFlightTx = &ui.Transition{
		Animation: ui.Animation{Duration: theme.MotionSlow, Ease: ChatEase},
		Match:     sendFlight{},
	}
	SendLandTx = &ui.Transition{
		Animation: SendFlightTx.Animation,
		Match:     sendFlight{},
		Fly:       true,
	}
)
