package odr

import (
	"math"
	"sync"
)

// Mods of parsed droid replays, keyed by player name.
var (
	modsMu     sync.RWMutex
	replayMods = map[string][]Mod{}
)

func registerMods(r *Replay) {
	modsMu.Lock()
	defer modsMu.Unlock()
	replayMods[r.PlayerName] = r.Mods
}

// ModsFor returns the droid mods of the player's replay (see RecordedResult
// for the single-replay fallback).
func ModsFor(player string) ([]Mod, bool) {
	modsMu.RLock()
	defer modsMu.RUnlock()
	m, ok := replayMods[player]
	if !ok && len(replayMods) == 1 {
		for _, v := range replayMods {
			m = v
		}
		ok = true
	}
	return m, ok
}

func (m Mod) float(key string, def float64) float64 {
	if v, ok := m.Settings[key].(float64); ok {
		return v
	}
	return def
}

func (m Mod) has(key string) bool {
	_, ok := m.Settings[key].(float64)
	return ok
}

func (m Mod) bool(key string, def bool) bool {
	if v, ok := m.Settings[key].(bool); ok {
		return v
	}
	return def
}

func halfTimeMult(rate float64) float64   { return math.Max(0.1, rate*1.5-0.5) }
func doubleTimeMult(rate float64) float64 { return 1 + (rate-1)*0.46 }

func rateMult(rate float64) float64 {
	if rate < 1 {
		return halfTimeMult(rate)
	}
	return doubleTimeMult(rate)
}

// TrackRate returns the combined playback rate of the droid rate mods.
func TrackRate(mods []Mod) float64 {
	rate := float32(1)
	for _, m := range mods {
		switch m.Acronym {
		case "DT", "NC":
			rate *= float32(m.float("rateMultiplier", 1.5))
		case "HT":
			rate *= float32(m.float("rateMultiplier", 0.75))
		case "CS":
			rate *= float32(m.float("rateMultiplier", 1))
		}
	}
	return float64(rate)
}

// ScoreMultiplier is osu!droid's ScoreMultiplierCalculator. cs and od are the
// beatmap's own values, appliedOD the OD after difficulty mods (for Precise).
func ScoreMultiplier(mods []Mod, cs, od, appliedOD float64) float64 {
	set := map[string]Mod{}
	for _, m := range mods {
		if m.Acronym == "SC" { // migrated to Difficulty Adjust CS+4
			if _, ok := set["DA"]; !ok {
				m = Mod{Acronym: "DA", Settings: map[string]any{"cs": cs + 4}}
			}
		}
		set[m.Acronym] = m
	}

	mult := 1.0

	if fl, ok := set["FL"]; ok {
		v := math.Min(1.2, math.Max(1.02, 1.2-0.2*(fl.float("sizeMultiplier", 1)-1)))
		if !fl.bool("comboBasedSize", true) {
			v = 1 + (v-1)/5
		}
		if _, ff := set["FR"]; ff {
			v = 1 + (v-1)/2
		}
		mult *= v
	}

	hasRate := false
	for _, a := range []string{"DT", "NC", "HT", "CS"} {
		if _, ok := set[a]; ok {
			hasRate = true
		}
	}
	if hasRate {
		mult *= rateMult(TrackRate(mods))
	}

	for a, m := range set {
		switch a {
		case "EZ":
			mult *= 0.8
		case "NF":
			mult *= 0.5
		case "RE":
			mult *= 0.3
		case "HR":
			mult *= 1.04
		case "PR":
			mult *= 1.02 + 0.08*math.Pow(appliedOD/10, 2)
		case "HD":
			v := 1.06
			if m.bool("onlyFadeApproachCircles", false) {
				v -= 0.03
			}
			mult *= v
		case "TC":
			mult *= 1.03
		case "DA":
			if v, ok := m.daValue("cs"); ok {
				d := float64(float32(v) - float32(cs))
				if d >= 0 {
					mult *= 1 + 0.0075*math.Pow(d, 1.5)
				} else {
					mult *= 2 / (1 + math.Exp(-0.5*d))
				}
			}
			if v, ok := m.daValue("od"); ok {
				d := float64(float32(v) - float32(od))
				if d >= 0 {
					mult *= 1 + 0.005*math.Pow(d, 1.3)
				} else {
					mult *= 2 / (1 + math.Exp(-0.25*d))
				}
			}
		case "RX", "AP":
			mult *= 1e-3
		case "WU", "WD":
			i, f := 1.0, 1.5
			if a == "WD" {
				f = 0.75
			}
			i, f = float64(float32(m.float("initialRate", i))), float64(float32(m.float("finalRate", f)))
			mult *= 0.8*rateMult(math.Min(i, f)) + 0.2*rateMult(math.Max(i, f))
		case "RD", "AD":
			mult *= 0.7
		case "SY":
			mult *= 0.99
		}
	}
	return mult
}
