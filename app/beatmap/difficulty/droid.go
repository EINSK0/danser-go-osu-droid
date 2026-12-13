package difficulty

import (
	"math"
	"strings"
)

// DroidMode is set when an osu!droid replay (.odr) is loaded. Circle size and
// hit windows are then calculated with osu!droid formulas
// (osu-droid CircleSizeCalculator.kt / DroidHitWindow.kt).
var DroidMode = false

// DroidReplayVersion is the version of the loaded .odr. Replays older than
// version 7 used a different circle size formula.
var DroidReplayVersion int32 = 9

// DroidModConfig holds the osu!droid mod settings that danser's own mods don't
// model. The .odr loader (app/odr) fills DroidMods.
type DroidModConfig struct {
	// Difficulty Adjust overrides; nil means the value is not overridden.
	CS, AR, OD, HP *float64

	SmallCircle bool // CS + 4
	ReallyEasy  bool
	Precise     bool // stricter hit windows
	ReplayV6    bool // pre-v7 circle size and forced AR rules

	// Rate is the combined track rate of DT/NC/HT/CS (0: no rate mod).
	Rate float64
	// CustomSpeed is set when the Custom Speed mod is used.
	CustomSpeed bool

	// Extra lists droid-only mods for display: icon names (selection-mod-<name>)
	// with optional ":"-separated captions, and their acronyms.
	Extra    []string
	ExtraAcr []string
}

var DroidMods DroidModConfig

const droidStandardCSOffset = 6.855634
const droidAssumedHeight = 681.0

// DroidRadius converts osu!droid CS to an osu!standard radius in osu!pixels.
func DroidRadius(cs float64) float64 {
	scale := math.Max(1e-3, (1-0.7*(cs-droidStandardCSOffset-5)/5)/2*1.00041)
	return 64 * scale / (droidAssumedHeight * 0.85 / 384)
}

// oldDroidRadius converts osu!droid CS to an osu!standard radius the way
// replays before version 7 did (CircleSizeCalculator.droidCSToOldDroidDifficultyScale
// + droidScaleToStandardRadius, as in ModReplayV6). EZ/RE (+1 step) and HR
// (-1 step) changed the scale by 0.125 screen pixels instead of scaling CS.
func oldDroidRadius(cs float64, steps int) float64 {
	const oldMultiplier = 0.5 * (11 - 5.2450170716245195) / 5
	scale := droidAssumedHeight/480*(54.42-cs*4.48)/64 + oldMultiplier
	scale += float64(steps) * 0.125 * 480 / droidAssumedHeight
	scale = math.Max(1e-3, scale)
	return 64 * scale / (droidAssumedHeight * 0.85 / 384)
}

func droidOld() bool {
	return DroidReplayVersion < 7 || DroidMods.ReplayV6
}

func droidRate() float64 {
	if DroidMods.Rate > 0 {
		return DroidMods.Rate
	}
	return 1
}

// droidValues applies osu!droid difficulty mods the way osu!droid does
// (Beatmap.kt): EZ/HR/SC first, then Really Easy, then Difficulty Adjust,
// which overrides only the values it sets. oldSteps is the pre-v7 circle
// scale adjustment (see oldDroidRadius).
func (diff *Difficulty) droidValues() (hp, cs, od, ar float64, oldSteps int) {
	m := &DroidMods
	old := droidOld()
	hp, cs, od, ar = diff.baseHP, diff.baseCS, diff.baseOD, diff.baseAR

	if diff.Mods&Easy > 0 {
		if old {
			oldSteps++
		} else {
			cs *= 0.5
		}
		ar *= 0.5
		od *= 0.5
		hp *= 0.5
	}

	if diff.Mods&HardRock > 0 {
		if old {
			oldSteps--
		} else {
			cs = min(cs*1.3, 10)
		}
		ar = min(ar*1.4, 10)
		od = min(od*1.4, 10)
		hp = min(hp*1.4, 10)
	}

	if m.SmallCircle {
		cs += 4
	}

	if m.ReallyEasy {
		if m.AR == nil {
			if diff.Mods&Easy > 0 {
				ar = ar*2 - 0.5
			}
			ar -= 0.5
			ar -= droidRate() - 1
		}
		if m.CS == nil {
			if old {
				oldSteps++
			} else {
				cs *= 0.5
			}
		}
		if m.OD == nil {
			od *= 0.5
		}
		if m.HP == nil {
			hp *= 0.5
		}
	}

	if m.CS != nil {
		cs = *m.CS
		oldSteps = 0
	}
	if m.AR != nil {
		ar = *m.AR
		if old { // forced AR is constant in game time before v7
			ar = DiffFromRate(DifficultyRate(ar, 1800, 1200, 450)*droidRate(), 1800, 1200, 450)
		}
	}
	if m.OD != nil {
		od = *m.OD
	}
	if m.HP != nil {
		hp = *m.HP
	}

	// values shown as Difficulty Adjust (danser shows ar/cs/od/hp that differ from the beatmap)
	diff.hp, diff.cs, diff.od, diff.ar = diff.baseHP, diff.baseCS, diff.baseOD, diff.baseAR
	if m.SmallCircle {
		diff.cs += 4
	}
	if m.CS != nil {
		diff.cs = *m.CS
	}
	if m.AR != nil {
		diff.ar = *m.AR
	}
	if m.OD != nil {
		diff.od = *m.OD
	}
	if m.HP != nil {
		diff.hp = *m.HP
	}

	return
}

func (diff *Difficulty) applyDroid(cs, od float64, oldSteps int) {
	r := DroidRadius(cs)
	if droidOld() {
		r = oldDroidRadius(cs, oldSteps)
	}
	diff.CircleRadius = r
	diff.CircleRadiusU = r / 1.00041
	diff.CircleScaleL = float32(r / 64)
	diff.CircleRadiusL = r

	// DroidHitWindow.kt / PreciseDroidHitWindow.kt
	h300 := 75 + 5*(5-od)
	h100 := 150 + 10*(5-od)
	h50 := 250 + 10*(5-od)

	if DroidMods.Precise {
		h300 = 55 + 6*(5-od)
		h100 = 120 + 8*(5-od)
		h50 = 180 + 10*(5-od)
	}

	diff.Hit300U, diff.Hit100U, diff.Hit50U = math.Floor(h300)-0.5, math.Floor(h100)-0.5, math.Floor(h50)-0.5
	diff.Hit300, diff.Hit100, diff.Hit50 = int64(h300), int64(h100), int64(h50)
}

// applyDroidSpeed sets the playback rate from the droid rate mods (custom
// DT/NC/HT rates, Custom Speed, old Night Core). Only NC changes the pitch.
func (diff *Difficulty) applyDroidSpeed() {
	if DroidMods.Rate > 0 {
		diff.Speed = DroidMods.Rate
		diff.adjustPitch = diff.Mods&Nightcore > 0
	}
}

// DroidExtraModNames returns the droid-only mods as danser mod icon names.
func DroidExtraModNames() []string {
	if !DroidMode {
		return nil
	}
	res := make([]string, 0, len(DroidMods.Extra))
	for _, s := range DroidMods.Extra {
		res = append(res, strings.Split(s, ":")[0])
	}
	return res
}

// DroidPlayableOD returns the OD after all osu!droid difficulty mods
// (ScoreMultiplierCalculator's applied difficulty, used by Precise).
func (diff *Difficulty) DroidPlayableOD() float64 {
	_, _, od, _, _ := diff.droidValues()
	return od
}
