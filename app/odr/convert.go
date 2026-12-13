package odr

import (
	"sort"
	"strings"
	"time"

	"github.com/wieku/rplpa"
)

// Legacy osu! mod bits for mods that exist in both games.
var legacyModBits = map[string]uint32{
	"NF": 1, "EZ": 2, "HD": 8, "HR": 16, "SD": 32, "DT": 64, "RX": 128,
	"HT": 256, "NC": 512 | 64, "FL": 1024, "AP": 8192, "PF": 16384 | 32,
	"V2": 1 << 29, "MR": 1 << 30,
}

const playfieldHeight = 384

type touchEvent struct {
	time   int32
	finger int
	m      Movement
	seq    int
}

// ToRplpa converts the droid replay into an osu!standard replay.
//
// osu!droid records every finger separately, while .osr has one cursor and
// two keys. Fingers are merged like this:
//   - the cursor follows the most recently pressed finger that is still held;
//     when it lifts, the cursor jumps back to the previous held finger;
//   - each held finger occupies one of the two keys (K1/K2); a third finger
//     steals the key of the oldest held finger (release + press).
func (r *Replay) ToRplpa() *rplpa.Replay {
	hr := r.HasMod("HR")

	events := make([]touchEvent, 0)
	seq := 0
	for f, moves := range r.Fingers {
		for _, m := range moves {
			if hr && m.Type != TouchUp {
				m.Y = playfieldHeight - m.Y
			}
			events = append(events, touchEvent{time: m.Time, finger: f, m: m, seq: seq})
			seq++
		}
	}

	sort.SliceStable(events, func(i, j int) bool {
		if events[i].time != events[j].time {
			return events[i].time < events[j].time
		}
		// process lifts before new presses at the same millisecond
		ui, uj := events[i].m.Type == TouchUp, events[j].m.Type == TouchUp
		if ui != uj {
			return ui
		}
		return events[i].seq < events[j].seq
	})

	nf := len(r.Fingers)
	posX := make([]float32, nf)
	posY := make([]float32, nf)
	slotOf := make([]int, nf)
	for i := range slotOf {
		slotOf[i] = -1
	}
	slotOwner := [2]int{-1, -1}
	held := make([]int, 0, nf) // press order

	var curX, curY float32 = 256, 192
	frames := make([]*rplpa.ReplayData, 0, len(events)+2)
	lastTime := int32(0)
	first := true

	emit := func(t int32) {
		delta := t - lastTime
		if first {
			delta = t
			first = false
		}
		lastTime = t
		k1, k2 := slotOwner[0] >= 0, slotOwner[1] >= 0
		frames = append(frames, &rplpa.ReplayData{
			Time:   float64(delta),
			MouseX: float64(curX),
			MouseY: float64(curY),
			KeyPressed: &rplpa.KeyPressed{
				LeftClick:  k1,
				Key1:       k1,
				RightClick: k2,
				Key2:       k2,
			},
		})
	}

	removeHeld := func(f int) {
		for i, h := range held {
			if h == f {
				held = append(held[:i], held[i+1:]...)
				return
			}
		}
	}

	active := func() int {
		if len(held) == 0 {
			return -1
		}
		return held[len(held)-1]
	}

	// osu! replays conventionally start with a zero frame; danser drops a
	// leading frame whose delta is 0, so keep this one non-zero.
	for _, e := range events {
		f := e.finger
		switch e.m.Type {
		case TouchDown:
			posX[f], posY[f] = e.m.X, e.m.Y
			removeHeld(f)
			held = append(held, f)

			if slotOf[f] < 0 {
				slot := -1
				for s := 0; s < 2; s++ {
					if slotOwner[s] < 0 {
						slot = s
						break
					}
				}
				if slot < 0 {
					// steal from the oldest held finger that owns a key
					for _, h := range held {
						if slotOf[h] >= 0 {
							slot = slotOf[h]
							slotOf[h] = -1
							slotOwner[slot] = -1
							emit(e.time)
							break
						}
					}
				}
				slotOf[f] = slot
				slotOwner[slot] = f
			}

			curX, curY = posX[f], posY[f]
			emit(e.time)
		case TouchMove:
			posX[f], posY[f] = e.m.X, e.m.Y
			if f == active() {
				curX, curY = posX[f], posY[f]
				emit(e.time)
			}
		case TouchUp:
			wasActive := f == active()
			removeHeld(f)
			if slotOf[f] >= 0 {
				slotOwner[slotOf[f]] = -1
				slotOf[f] = -1
			}
			if wasActive {
				if a := active(); a >= 0 {
					curX, curY = posX[a], posY[a]
				}
			}
			emit(e.time)
		}
	}

	if len(frames) > 0 && frames[0].Time == 0 {
		frames[0].Time = -1
	}

	var mods uint32
	modInfos := make([]*rplpa.ModInfo, 0)
	for _, m := range r.Mods {
		if bit, ok := legacyModBits[strings.ToUpper(m.Acronym)]; ok {
			mods |= bit
		}
	}

	replay := &rplpa.Replay{
		PlayMode:   rplpa.OSU,
		OsuVersion: 20250101,
		BeatmapMD5: r.BeatmapMD5,
		Username:   r.PlayerName,
		Count300:   uint16(r.Hit300),
		Count100:   uint16(r.Hit100),
		Count50:    uint16(r.Hit50),
		CountGeki:  uint16(r.Hit300k),
		CountKatu:  uint16(r.Hit100k),
		CountMiss:  uint16(r.Misses),
		Score:      int32(min(r.Score, int64(^uint32(0)>>1))),
		MaxCombo:   uint16(r.MaxCombo),
		Fullcombo:  r.Misses == 0,
		Mods:       mods,
		Timestamp:  time.UnixMilli(r.Time),
		ReplayData: frames,
	}
	_ = modInfos

	return replay
}

// ParseAny parses either a regular .osr or an osu!droid .odr/.edr replay.
func ParseAny(data []byte) (*rplpa.Replay, error) {
	if IsReplayArchive(data) {
		r, err := Parse(data)
		if err != nil {
			return nil, err
		}
		return r.ToRplpa(), nil
	}
	return rplpa.ParseReplay(data)
}
