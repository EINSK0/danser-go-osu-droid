package odr

import "sync"

// Recorded per-object judgements of parsed droid replays, keyed by player
// name, so the osu! ruleset can show the results the game actually gave
// instead of re-judging the merged cursor with osu! rules.
var (
	judgeMu    sync.RWMutex
	judgements = map[string][]ObjectData{}
)

func registerJudgements(r *Replay) {
	judgeMu.Lock()
	defer judgeMu.Unlock()
	judgements[r.PlayerName] = r.Objects
}

// RecordedResult returns the recorded result (Result* constant) of hit object
// number for the player. If no replay has that exact name but only one droid
// replay was loaded, that one is used.
func RecordedResult(player string, number int64) (int8, bool) {
	judgeMu.RLock()
	defer judgeMu.RUnlock()
	objs, ok := judgements[player]
	if !ok && len(judgements) == 1 {
		for _, v := range judgements {
			objs = v
		}
		ok = true
	}
	if !ok || number < 0 || number >= int64(len(objs)) || objs[number].Result == 0 {
		return 0, false
	}
	return objs[number].Result, true
}

// RecordedObject returns everything recorded for hit object number: result,
// head accuracy (ms) and the tick set of a slider.
func RecordedObject(player string, number int64) (ObjectData, bool) {
	judgeMu.RLock()
	defer judgeMu.RUnlock()
	objs, ok := judgements[player]
	if !ok && len(judgements) == 1 {
		for _, v := range judgements {
			objs = v
		}
		ok = true
	}
	if !ok || number < 0 || number >= int64(len(objs)) {
		return ObjectData{}, false
	}
	return objs[number], true
}

// HasRecorded reports whether droid judgements are known for the player.
func HasRecorded(player string) bool {
	judgeMu.RLock()
	defer judgeMu.RUnlock()
	_, ok := judgements[player]
	return ok || len(judgements) == 1
}

// TickHit reports whether the slider's nested object idx was hit. Index 0 is
// the first tick/repeat after the head, the last index is the tail
// (java.util.BitSet byte order: bit idx%8 of byte idx/8).
func (o ObjectData) TickHit(idx int) bool {
	if idx < 0 || idx/8 >= len(o.TickSet) {
		return false
	}
	return o.TickSet[idx/8]&(1<<(idx%8)) != 0
}
