package osu

import (
	"math"

	"github.com/wieku/danser-go/app/odr"
)

// droidHead tells how the head of a hit object was judged in the osu!droid
// replay. recorded=false means danser has to decide by itself (no data).
// Otherwise hit says whether the head was hit and at says when (start+offset).
// osu!droid accepts a press from any finger, so cursor position is ignored.
func droidHead(player *difficultyPlayer, number int64, start float64) (recorded, hit bool, at int64) {
	if !odr.HasRecorded(player.cursor.Name) {
		return false, false, 0
	}

	rec, ok := odr.RecordedObject(player.cursor.Name, number)
	if !ok || rec.Result == 0 {
		return false, false, 0
	}

	if rec.Result == odr.ResultMiss || math.Abs(float64(rec.Accuracy)) > float64(player.diff.Hit50) {
		return true, false, 0
	}

	return true, true, int64(math.Round(start)) + int64(rec.Accuracy)
}
