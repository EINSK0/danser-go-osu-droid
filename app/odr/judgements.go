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
