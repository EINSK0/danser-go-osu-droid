package difficulty

import "math"

// DroidMode is set when an osu!droid replay (.odr) is loaded. Circle size and
// hit windows are then calculated with osu!droid formulas
// (osu-droid CircleSizeCalculator.kt / DroidHitWindow.kt).
var DroidMode = false

const droidStandardCSOffset = 6.855634
const droidAssumedHeight = 681.0

// DroidRadius converts osu!droid CS to an osu!standard radius in osu!pixels.
func DroidRadius(cs float64) float64 {
	scale := math.Max(1e-3, (1-0.7*(cs-droidStandardCSOffset-5)/5)/2*1.00041)
	return 64 * scale / (droidAssumedHeight * 0.85 / 384)
}

func (diff *Difficulty) applyDroid(cs, od float64) {
	r := DroidRadius(cs)
	diff.CircleRadius = r
	diff.CircleRadiusU = r / 1.00041
	diff.CircleScaleL = float32(r / 64)
	diff.CircleRadiusL = r

	h300 := 75 + 5*(5-od)
	h100 := 150 + 10*(5-od)
	h50 := 250 + 10*(5-od)

	diff.Hit300U, diff.Hit100U, diff.Hit50U = math.Floor(h300)-0.5, math.Floor(h100)-0.5, math.Floor(h50)-0.5
	diff.Hit300, diff.Hit100, diff.Hit50 = int64(h300), int64(h100), int64(h50)
}
