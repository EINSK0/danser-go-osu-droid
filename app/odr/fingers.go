package odr

import (
	"sort"
	"sync"
)

// Per-finger touch tracks of parsed droid replays, keyed by player name, so
// the renderer can draw every finger as its own cursor like osu!droid does.
// Coordinates are already flipped for HR, same as the merged cursor.
var (
	fingerMu     sync.RWMutex
	fingerTracks = map[string][][]Movement{}
)

func registerFingers(r *Replay) {
	hr := r.HasMod("HR")
	tracks := make([][]Movement, 0, len(r.Fingers))
	for _, moves := range r.Fingers {
		c := make([]Movement, len(moves))
		copy(c, moves)
		if hr {
			for i := range c {
				if c[i].Type != TouchUp {
					c[i].Y = playfieldHeight - c[i].Y
				}
			}
		}
		sort.SliceStable(c, func(i, j int) bool { return c[i].Time < c[j].Time })
		if len(c) > 0 {
			tracks = append(tracks, c)
		}
	}
	fingerMu.Lock()
	defer fingerMu.Unlock()
	fingerTracks[r.PlayerName] = tracks
}

func getTracks(player string) [][]Movement {
	fingerMu.RLock()
	defer fingerMu.RUnlock()
	t, ok := fingerTracks[player]
	if !ok && len(fingerTracks) == 1 {
		for _, v := range fingerTracks {
			t = v
		}
	}
	return t
}

// FingerCount returns how many fingers with touches the player's droid replay has.
func FingerCount(player string) int {
	return len(getTracks(player))
}

// FingerPose is the state of one finger at some time.
type FingerPose struct {
	X, Y  float32
	Held  bool
	Valid bool    // false before the finger touched the screen for the first time
	Since float64 // ms since the last press (if held) or release (if not)
	Down  int32   // time of the last press
}

// FingerAt returns where finger is at time t (ms) and whether it is held.
// Positions between recorded moves are interpolated linearly.
func FingerAt(player string, finger int, t float64) FingerPose {
	tracks := getTracks(player)
	if finger < 0 || finger >= len(tracks) {
		return FingerPose{}
	}
	moves := tracks[finger]

	// last event with Time <= t
	i := sort.Search(len(moves), func(k int) bool { return float64(moves[k].Time) > t }) - 1
	if i < 0 {
		return FingerPose{}
	}

	var p FingerPose
	p.Valid = true

	// last known position and last press at or before i
	lastPos := -1
	for k := i; k >= 0; k-- {
		if moves[k].Type != TouchUp {
			lastPos = k
			break
		}
	}
	for k := i; k >= 0; k-- {
		if moves[k].Type == TouchDown {
			p.Down = moves[k].Time
			break
		}
	}
	if lastPos < 0 {
		return FingerPose{}
	}
	p.X, p.Y = moves[lastPos].X, moves[lastPos].Y

	if moves[i].Type == TouchUp {
		p.Since = t - float64(moves[i].Time)
		return p
	}

	p.Held = true
	p.Since = t - float64(p.Down)
	if i+1 < len(moves) && moves[i+1].Type == TouchMove && moves[i+1].Time > moves[i].Time {
		a, b := moves[i], moves[i+1]
		f := float32((t - float64(a.Time)) / float64(b.Time-a.Time))
		p.X = a.X + (b.X-a.X)*f
		p.Y = a.Y + (b.Y-a.Y)*f
	}
	return p
}
