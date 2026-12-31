package boarddraw

type roughRandom struct {
	seed int32
}

func newRoughRandom(seed int64) *roughRandom {
	s := int32(uint32(seed))
	if s == 0 {
		s = 1
	}
	return &roughRandom{seed: s}
}

func (r *roughRandom) next() float64 {
	r.seed = int32(uint32(48271) * uint32(r.seed))
	return float64(int64(0x7fffffff)&int64(r.seed)) / (1 << 31)
}

func random(o *roughOptions) float64 {
	if o.randomizer == nil {
		o.randomizer = newRoughRandom(o.seed)
	}
	return o.randomizer.next()
}

func offset(minValue, maxValue float64, o *roughOptions, roughnessGain float64) float64 {
	return o.roughness * roughnessGain * ((random(o) * (maxValue - minValue)) + minValue)
}

func offsetOpt(x float64, o *roughOptions, roughnessGain float64) float64 {
	return offset(-x, x, o, roughnessGain)
}

func cloneOptionsAlterSeed(o *roughOptions) *roughOptions {
	result := o.clone()
	result.randomizer = nil
	if o.seed != 0 {
		result.seed = o.seed + 1
	}
	return result
}
