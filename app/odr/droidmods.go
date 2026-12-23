package odr

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/wieku/danser-go/app/beatmap/difficulty"
	"github.com/wieku/danser-go/framework/math/mutils"
	"github.com/wieku/rplpa"
)

// oldNightCoreRate is ModOldNightCore's rate (44.1 kHz audio played as 48 kHz),
// used for Night Core in replays of version 3 and older.
const oldNightCoreRate = float64(float32(44.1) * 1.5 / 48)

// daValue reads a Difficulty Adjust value, either a plain number or the
// {"adjusted": x, "original": y} object some replays contain.
func (m Mod) daValue(key string) (float64, bool) {
	switch v := m.Settings[key].(type) {
	case float64:
		return float64(float32(v)), true
	case map[string]any:
		if a, ok := v["adjusted"].(float64); ok {
			return float64(float32(a)), true
		}
	}
	return 0, false
}

// mirrorAxes reads ModMirror's flippedAxes (enum ordinal: 0 horizontal,
// 1 vertical, 2 both), which is also danser's MirrorSettings.FlipMode.
func (m Mod) mirrorAxes() int {
	switch v := m.Settings["flippedAxes"].(type) {
	case float64:
		return int(v)
	case string:
		switch strings.ToLower(v) {
		case "vertical":
			return 1
		case "both":
			return 2
		}
	}
	return 0
}

func fmtRate(v float64) string {
	return mutils.FormatWOZeros(v, 2) + "x"
}

// danserMods maps the replay's osu!droid mods to danser mods (with lazer-style
// settings) and to the droid-only settings danser doesn't model.
func danserMods(mods []Mod) ([]*rplpa.ModInfo, difficulty.DroidModConfig) {
	var (
		infos []*rplpa.ModInfo
		cfg   difficulty.DroidModConfig
		rate  bool
	)

	add := func(acronym string, settings map[string]any) {
		infos = append(infos, &rplpa.ModInfo{Acronym: acronym, Settings: settings})
	}

	extra := func(name, acronym string) {
		cfg.Extra = append(cfg.Extra, name)
		cfg.ExtraAcr = append(cfg.ExtraAcr, acronym)
	}

	floatPtr := func(v float64, ok bool) *float64 {
		if !ok {
			return nil
		}
		return &v
	}

	for _, m := range mods {
		a := strings.ToUpper(m.Acronym)

		switch a {
		case "NF", "SD", "PF", "RX", "AP", "TC", "V2", "HR":
			add(a, nil)
		case "EZ":
			add(a, map[string]any{"retries": 0}) // no extra lives in osu!droid
		case "HD":
			add(a, map[string]any{"only_fade_approach_circles": m.bool("onlyFadeApproachCircles", false)})
		case "FL":
			add(a, map[string]any{
				"follow_delay":     m.float("areaFollowDelay", 0.12) * 1000,
				"size_multiplier":  m.float("sizeMultiplier", 1),
				"combo_based_size": m.bool("comboBasedSize", true),
			})
		case "MR":
			add(a, map[string]any{"reflection": float64(m.mirrorAxes())})
		case "DT", "NC", "HT":
			add(a, nil)
			rate = true
		case "CS": // Custom Speed
			cfg.CustomSpeed = true
			rate = true
		case "DA":
			cfg.CS = floatPtr(m.daValue("cs"))
			cfg.AR = floatPtr(m.daValue("ar"))
			cfg.OD = floatPtr(m.daValue("od"))
			cfg.HP = floatPtr(m.daValue("hp"))
		case "SC":
			cfg.SmallCircle = true
		case "RE":
			cfg.ReallyEasy = true
			extra("ReallyEasy", a)
		case "PR":
			cfg.Precise = true
			extra("Precise", a)
		case "RV6":
			cfg.ReplayV6 = true
		case "AT":
			extra("Autoplay", a)
		case "MU":
			extra("Muted", a)
		case "SY":
			extra("Synesthesia", a)
		case "FR":
			extra("FreezeFrame", a)
		case "AD":
			extra("ApproachDifferent", a)
		case "RD":
			name := "Random"
			if m.has("seed") {
				name += ":seed " + strconv.FormatInt(int64(m.float("seed", 0)), 10)
			}
			extra(name, a)
		case "WU", "WD":
			name, i, f := "WindUp", 1.0, 1.5
			if a == "WD" {
				name, f = "WindDown", 0.75
			}
			i, f = m.float("initialRate", i), m.float("finalRate", f)
			extra(fmt.Sprintf("%s:%s-%s", name, fmtRate(i), fmtRate(f)), a)
		}
	}

	if rate {
		cfg.Rate = TrackRate(mods)
	}

	return infos, cfg
}

// parseExtraModString parses the extra mod string of replays v4-6
// (LegacyModConverter.parseExtraModString): "x1.25" custom speed, CS/AR/OD/HP
// overrides and FLD flashlight follow delay, separated by '|'.
func parseExtraModString(mods []Mod, str string) []Mod {
	num := func(v string) (float64, bool) {
		x, err := strconv.ParseFloat(strings.ReplaceAll(v, ",", "."), 32)
		return float64(float32(x)), err == nil
	}

	var da map[string]any

	for _, s := range strings.Split(str, "|") {
		switch {
		case strings.HasPrefix(s, "x") && len(s) == 5:
			if v, ok := num(s[1:]); ok {
				mods = append(mods, Mod{Acronym: "CS", Settings: map[string]any{"rateMultiplier": v}})
			}
		case strings.HasPrefix(s, "FLD"):
			if v, ok := num(s[3:]); ok {
				found := false
				for i := range mods {
					if mods[i].Acronym == "FL" {
						if mods[i].Settings == nil {
							mods[i].Settings = map[string]any{}
						}
						mods[i].Settings["areaFollowDelay"] = v
						found = true
					}
				}
				if !found {
					mods = append(mods, Mod{Acronym: "FL", Settings: map[string]any{"areaFollowDelay": v}})
				}
			}
		case len(s) > 2 && (strings.HasPrefix(s, "CS") || strings.HasPrefix(s, "AR") ||
			strings.HasPrefix(s, "OD") || strings.HasPrefix(s, "HP")):
			if v, ok := num(s[2:]); ok {
				if da == nil {
					da = map[string]any{}
				}
				da[strings.ToLower(s[:2])] = v
			}
		}
	}

	if da != nil {
		mods = append(mods, Mod{Acronym: "DA", Settings: da})
	}

	return mods
}

// fixLegacyMods completes the mods of replays older than version 7 the way
// osu!droid loads them: extra mod string, Replay V6 and old Night Core.
func (r *Replay) fixLegacyMods(extra string) {
	r.Mods = parseExtraModString(r.Mods, extra)
	r.Mods = append(r.Mods, Mod{Acronym: "RV6"})

	if r.Version <= 3 {
		for i := range r.Mods {
			if r.Mods[i].Acronym == "NC" {
				r.Mods[i].Settings = map[string]any{"rateMultiplier": oldNightCoreRate}
			}
		}
	}
}

// FormatMods renders osu!droid mods into a compact human-readable string for UI
// display (including droid-only mods and custom rates/overrides).
func FormatMods(mods []Mod) string {
	if len(mods) == 0 {
		return ""
	}

	parts := make([]string, 0, len(mods))
	for _, m := range mods {
		a := strings.ToUpper(m.Acronym)
		switch a {
		case "DT", "NC":
			r := m.float("rateMultiplier", 1.5)
			if r != 1.5 {
				parts = append(parts, a+fmtRate(r))
			} else {
				parts = append(parts, a)
			}
		case "HT":
			r := m.float("rateMultiplier", 0.75)
			if r != 0.75 {
				parts = append(parts, a+fmtRate(r))
			} else {
				parts = append(parts, a)
			}
		case "CS":
			parts = append(parts, a+fmtRate(m.float("rateMultiplier", 1)))
		case "HD":
			if m.bool("onlyFadeApproachCircles", false) {
				parts = append(parts, "HD(AC)")
			} else {
				parts = append(parts, "HD")
			}
		case "MR":
			switch m.mirrorAxes() {
			case 1:
				parts = append(parts, "MR:V")
			case 2:
				parts = append(parts, "MR:HV")
			default:
				parts = append(parts, "MR")
			}
		case "DA":
			var ov []string
			for _, k := range []string{"cs", "ar", "od", "hp"} {
				if v, ok := m.daValue(k); ok {
					ov = append(ov, strings.ToUpper(k)+mutils.FormatWOZeros(v, 2))
				}
			}
			if len(ov) > 0 {
				parts = append(parts, "DA("+strings.Join(ov, ",")+")")
			} else {
				parts = append(parts, "DA")
			}
		case "WU", "WD":
			i, f := 1.0, 1.5
			if a == "WD" {
				f = 0.75
			}
			i, f = m.float("initialRate", i), m.float("finalRate", f)
			parts = append(parts, fmt.Sprintf("%s(%s-%s)", a, fmtRate(i), fmtRate(f)))
		default:
			if a != "" {
				parts = append(parts, a)
			}
		}
	}

	return strings.Join(parts, " ")
}
