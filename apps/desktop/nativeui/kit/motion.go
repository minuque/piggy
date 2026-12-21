package kit

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type sendFlight struct{}

var (
	ChatEase     = ui.CubicBezier(0.1991947, 0.0106445, 0.2792094, 0.9102539)
	SendFlightTx = &ui.Transition{
		Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: ChatEase},
		Match:     sendFlight{},
	}
	SendLandTx = &ui.Transition{
		Animation: SendFlightTx.Animation,
		Match:     sendFlight{},
		Fly:       true,
	}
)
