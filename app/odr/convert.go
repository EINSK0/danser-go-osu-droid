package odr

import (
	"sort"
	"strings"
	"time"

	"github.com/wieku/danser-go/app/beatmap/difficulty"
	"github.com/wieku/rplpa"
)

// Legacy osu! mod bits for mods that exist in both games.
var legacyModBits = map[string]uint32{
	"NF": 1, "EZ": 2, "HD": 8, "HR": 16, "SD": 32, "DT": 64, "RX": 128,
	"HT": 256, "NC": 512 | 64, "FL": 1024, "AP": 8192, "PF": 16384 | 32,
	"V2": 1 << 29, "MR": 1 << 30,
}

const (
	playfieldWidth  = 512
	playfieldHeight = 384
	// How far outside the playfield a finger may be and still drive the cursor.
	aimMargin = 48
)

type touchEvent struct {
	time   int32
	finger int
	m      Movement
	seq    int
}

func onPlayfield(x, y float32) bool {
	return x >= -aimMargin && x <= playfieldWidth+aimMargin &&
		y >= -aimMargin && y <= playfieldHeight+aimMargin
}

// ToRplpa converts the droid replay into an osu!standard replay.
//
// osu!droid records every finger separately, while .osr has one cursor and
// two keys. In osu!droid a press hits an object when either the pressing
// finger or any other held finger is on it, so many players aim with one held
// finger and tap with others somewhere off the playfield. Fingers are merged
// like this:
//   - only fingers on (or near) the playfield drive the cursor; the cursor
//     follows the most recently pressed or moved such finger, and stays with
//     the current one while it is held and others merely move;
//   - fingers that tap outside the playfield only press keys;
//   - each held finger occupies one of the two keys (K1/K2); when both are
//     taken, a new press steals the key of the oldest held finger that is not
//     the cursor finger (release + press), so the aiming finger keeps holding
//     its key and sliders stay tracked.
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
	isHeld := make([]bool, nf)
	slotOf := make([]int, nf)
	for i := range slotOf {
		slotOf[i] = -1
	}
	slotOwner := [2]int{-1, -1}
	held := make([]int, 0, nf) // press order, oldest first
	aimOrder := make([]int, 0, nf)

	cursorFinger := -1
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

	remove := func(list []int, f int) []int {
		for i, h := range list {
			if h == f {
				return append(list[:i], list[i+1:]...)
			}
		}
		return list
	}

	// most recently active held finger that is on the playfield
	pickCursor := func() int {
		for i := len(aimOrder) - 1; i >= 0; i-- {
			f := aimOrder[i]
			if isHeld[f] && onPlayfield(posX[f], posY[f]) {
				return f
			}
		}
		return -1
	}

	touchAim := func(f int) {
		aimOrder = remove(aimOrder, f)
		aimOrder = append(aimOrder, f)
	}

	syncCursor := func() {
		if cursorFinger >= 0 {
			curX, curY = posX[cursorFinger], posY[cursorFinger]
		}
	}

	for _, e := range events {
		f := e.finger
		switch e.m.Type {
		case TouchDown:
			posX[f], posY[f] = e.m.X, e.m.Y
			isHeld[f] = true
			held = remove(held, f)
			held = append(held, f)

			if onPlayfield(e.m.X, e.m.Y) {
				touchAim(f)
				cursorFinger = f
			} else if cursorFinger >= 0 && !isHeld[cursorFinger] {
				cursorFinger = pickCursor()
			}
			syncCursor()

			if slotOf[f] < 0 {
				slot := -1
				for s := 0; s < 2; s++ {
					if slotOwner[s] < 0 {
						slot = s
						break
					}
				}
				if slot < 0 {
					victim := -1
					for _, h := range held {
						if h != f && h != cursorFinger && slotOf[h] >= 0 {
							victim = h
							break
						}
					}
					if victim < 0 {
						for _, h := range held {
							if h != f && slotOf[h] >= 0 {
								victim = h
								break
							}
						}
					}
					slot = slotOf[victim]
					slotOf[victim] = -1
					slotOwner[slot] = -1
					emit(e.time)
				}
				slotOf[f] = slot
				slotOwner[slot] = f
			}

			emit(e.time)
		case TouchMove:
			posX[f], posY[f] = e.m.X, e.m.Y
			if onPlayfield(e.m.X, e.m.Y) {
				if cursorFinger < 0 || !isHeld[cursorFinger] || cursorFinger == f {
					touchAim(f)
					cursorFinger = f
				}
			} else if f == cursorFinger {
				// the aiming finger left the playfield: hand over if possible
				if next := pickCursor(); next >= 0 && next != f {
					cursorFinger = next
				}
			}
			if f == cursorFinger {
				syncCursor()
				emit(e.time)
			}
		case TouchUp:
			isHeld[f] = false
			held = remove(held, f)
			if slotOf[f] >= 0 {
				slotOwner[slotOf[f]] = -1
				slotOf[f] = -1
			}
			if f == cursorFinger {
				if next := pickCursor(); next >= 0 {
					cursorFinger = next
					syncCursor()
				}
			}
			emit(e.time)
		}
	}

	// danser drops a leading frame whose delta is 0, so keep this one non-zero.
	if len(frames) > 0 && frames[0].Time == 0 {
		frames[0].Time = -1
	}

	var mods uint32
	for _, m := range r.Mods {
		if bit, ok := legacyModBits[strings.ToUpper(m.Acronym)]; ok {
			mods |= bit
		}
	}

	var scoreInfo *rplpa.ScoreInfo
	if infos, _ := danserMods(r.Mods); len(infos) > 0 {
		scoreInfo = &rplpa.ScoreInfo{Mods: infos}
	}

	return &rplpa.Replay{
		ScoreInfo:  scoreInfo,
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
}

// ParseAnyReadOnly parses either a regular .osr or an osu!droid .odr/.edr
// replay without updating global droid renderer state (judgements, finger
// tracks, mod registries, or difficulty.DroidMode). For droid replays, the
// parsed *Replay is also returned so callers can display full 64-bit scores
// and droid-only mods.
func ParseAnyReadOnly(data []byte) (*rplpa.Replay, *Replay, error) {
	if IsReplayArchive(data) {
		r, err := Parse(data)
		if err != nil {
			return nil, nil, err
		}
		return r.ToRplpa(), r, nil
	}
	rp, err := rplpa.ParseReplay(data)
	return rp, nil, err
}

// ParseAny parses either a regular .osr or an osu!droid .odr/.edr replay.
func ParseAny(data []byte) (*rplpa.Replay, error) {
	if IsReplayArchive(data) {
		r, err := Parse(data)
		if err != nil {
			return nil, err
		}
		registerJudgements(r)
		registerFingers(r)
		registerMods(r)
		difficulty.DroidMode = true
		difficulty.DroidReplayVersion = r.Version
		_, difficulty.DroidMods = danserMods(r.Mods)
		return r.ToRplpa(), nil
	}
	return rplpa.ParseReplay(data)
}
