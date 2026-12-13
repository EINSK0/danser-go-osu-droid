package difficulty

import "math"

// DroidMode is set when an osu!droid replay (.odr) is loaded. Circle size and
// hit windows are then calculated with osu!droid formulas
// (osu-droid CircleSizeCalculator.kt / DroidHitWindow.kt).
var DroidMode = false

// DroidReplayVersion is the version of the loaded .odr. Replays older than
// version 7 used a different circle size formula.
var DroidReplayVersion int32 = 9

const droidStandardCSOffset = 6.855634
const droidAssumedHeight = 681.0

// DroidRadius converts osu!droid CS to an osu!standard radius in osu!pixels.
func DroidRadius(cs float64) float64 {
	scale := math.Max(1e-3, (1-0.7*(cs-droidStandardCSOffset-5)/5)/2*1.00041)
	return 64 * scale / (droidAssumedHeight * 0.85 / 384)
}

// oldDroidRadius converts osu!droid CS to an osu!standard radius the way
// replays before version 7 did (CircleSizeCalculator.droidCSToOldDroidDifficultyScale
// + droidScaleToStandardRadius, as in ModReplayV6). HR/EZ changed the scale by
// 0.125 screen pixels instead of scaling CS.
func oldDroidRadius(cs float64, hr, ez bool) float64 {
	const oldMultiplier = 0.5 * (11 - 5.2450170716245195) / 5
	scale := droidAssumedHeight/480*(54.42-cs*4.48)/64 + oldMultiplier
	adj := 0.125 * 480 / droidAssumedHeight
	if hr {
		scale -= adj
	}
	if ez {
		scale += adj
	}
	scale = math.Max(1e-3, scale)
	return 64 * scale / (droidAssumedHeight * 0.85 / 384)
}

func (diff *Difficulty) applyDroid(cs, od float64) {
	r := DroidRadius(cs)
	if DroidReplayVersion < 7 {
		r = oldDroidRadius(diff.cs, diff.Mods&HardRock > 0, diff.Mods&Easy > 0)
	}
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
