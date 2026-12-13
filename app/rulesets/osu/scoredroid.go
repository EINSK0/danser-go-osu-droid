package osu

import (
	"fmt"
	"github.com/wieku/danser-go/app/beatmap/difficulty"
	"log"
	"math"
	"os"
	"sort"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/beatmap/objects"
	"github.com/wieku/danser-go/app/odr"
)

// scoreDroidProcessor shows osu!droid's ScoreV1 score and combo for a droid
// replay. Instead of trusting danser's own judgement order it rebuilds the
// game's event timeline from the recorded per-object data (result, head
// accuracy, tick set) and replays StatisticV2.registerHit / addScore:
//   - circle / slider end / spinner 300,100,50: amount + amount*combo*diffModifier/25
//     (combo before the hit), combo +1 (slider: only if the tail was tracked);
//   - slider head / repeat 30, tick 10: no combo bonus, combo +1;
//   - missed circle, head, tick, repeat or whole slider: combo = 0; a missed tail alone does not break combo;
//   - shown score = round(total * mod multiplier).
type scoreDroidProcessor struct {
	score         int64
	combo         int64
	maxCombo      int64
	diffModifier  float32
	modMultiplier float64

	events  []droidEvent
	next    int
	lastFor map[int64]float64
	logged  bool

	rawScore int64
	maxHits  int64
	accuracy float64
}

const (
	devCircle        = iota // circle, spinner, or a slider's final judgement
	devNested               // head, tick, repeat
	devNestedNoCombo        // spinner spin bonus: score only
)

type droidEvent struct {
	time   float64
	order  int64
	kind   int
	amount int64
	combo  bool // final judgement adds combo
}

func newScoreDroidProcessor() *scoreDroidProcessor {
	return &scoreDroidProcessor{}
}

func (s *scoreDroidProcessor) Init(beatMap *beatmap.BeatMap, player *difficultyPlayer) {
	s.score, s.combo, s.maxCombo, s.rawScore, s.maxHits, s.accuracy = 0, 0, 0, 0, 0, 1
	s.modMultiplier = player.diff.GetScoreMultiplier()
	if mods, ok := odr.ModsFor(player.cursor.Name); ok {
		// osu!droid's own ScoreMultiplierCalculator instead of osu!stable's
		s.modMultiplier = odr.ScoreMultiplier(mods, beatMap.Diff.GetCS(), beatMap.Diff.GetOD(), droidPlayableOD(player.diff))
	}

	// GameScene: 1 + min(OD,10)/10 + min(HP,10)/10 + (min(CS,17.62)-3)/4, in float32.
	od := float32(min(beatMap.Diff.GetOD(), 10))
	hp := float32(min(beatMap.Diff.GetHP(), 10))
	cs := float32(min(beatMap.Diff.GetCS(), 17.62))
	s.diffModifier = 1 + od/10 + hp/10
	s.diffModifier += (cs - 3) / 4

	s.buildTimeline(beatMap, player)
}

func resultAmount(r int8) int64 {
	switch r {
	case odr.Result300:
		return 300
	case odr.Result100:
		return 100
	case odr.Result50:
		return 50
	}
	return 0
}

func (s *scoreDroidProcessor) buildTimeline(beatMap *beatmap.BeatMap, player *difficultyPlayer) {
	s.events = s.events[:0]
	s.next = 0
	s.lastFor = make(map[int64]float64)

	name := player.cursor.Name
	// DroidHitWindow: meh = 250 - 10*(OD-5) ms.
	meh := 250 - 10*(player.diff.GetOD()-5)

	add := func(id int64, sub int64, e droidEvent) {
		e.order = id*4096 + sub
		s.events = append(s.events, e)
		s.lastFor[id] = max(s.lastFor[id], e.time)
	}

	for _, o := range beatMap.HitObjects {
		id := o.GetID()
		rec, ok := odr.RecordedObject(name, id)
		if !ok || rec.Result == 0 {
			continue
		}

		start := o.GetStartTime()
		amount := resultAmount(rec.Result)

		switch obj := o.(type) {
		case *objects.Slider:
			end := obj.GetEndTime()

			headHit := math.Abs(float64(rec.Accuracy)) <= meh
			headTime := start + float64(rec.Accuracy)
			if !headHit {
				headTime = start + meh + 13
			}
			headTime = min(headTime, end)

			hv := int64(0)
			if headHit {
				hv = 30
			}
			add(id, 0, droidEvent{time: headTime, kind: devNested, amount: hv})

			pts := obj.ScorePointsLazer
			for k, p := range pts {
				if k == len(pts)-1 {
					break // tail: judged with the final result
				}
				v := int64(0)
				if rec.TickHit(k) {
					v = 10
					if p.IsReverse {
						v = 30
					}
				}
				add(id, int64(1+k), droidEvent{time: max(p.Time, headTime), kind: devNested, amount: v})
			}

			tracked := len(pts) > 0 && rec.TickHit(len(pts)-1)
			add(id, 4095, droidEvent{time: end, kind: devCircle, amount: amount, combo: tracked})
		case *objects.Spinner:
			// Spin bonus (GameplaySpinner): the replay stores the spins as
			// accuracy/4 = bonusScoreCounter + fullRotations - 1. The first
			// floor(needRotations) spins give 100 each, every spin after
			// the spinner is cleared gives 1000. Neither uses combo.
			spins := int64(rec.Accuracy) / 4
			if spins > 0 {
				rps := 2 + 2*float32(droidPlayableOD(player.diff))/10
				duration := max(float32(obj.GetEndTime()-start)/1000, 0)
				need := rps * duration
				if duration < 0.05 {
					need = 0.1
				}
				pre := min(spins, int64(math.Floor(float64(need))))
				if need <= 0.1 {
					pre = 0
				}
				add(id, 0, droidEvent{time: obj.GetEndTime() - 1, kind: devNestedNoCombo, amount: 100*pre + 1000*(spins-pre)})
			}
			add(id, 1, droidEvent{time: obj.GetEndTime(), kind: devCircle, amount: amount, combo: true})
		default:
			t := start + float64(rec.Accuracy)
			if amount == 0 || math.Abs(float64(rec.Accuracy)) > meh {
				t = start + meh
			}
			add(id, 0, droidEvent{time: t, kind: devCircle, amount: amount, combo: true})
		}
	}

	if fn := os.Getenv("DANSER_DROID_DUMP"); fn != "" {
		if f, err := os.Create(fn); err == nil {
			for _, e := range s.events {
				fmt.Fprintf(f, "%d %d %.3f %d %d %v\n", e.order/4096, e.order%4096, e.time, e.kind, e.amount, e.combo)
			}
			f.Close()
		}
	}

	sort.SliceStable(s.events, func(i, j int) bool {
		if s.events[i].time != s.events[j].time {
			return s.events[i].time < s.events[j].time
		}
		return s.events[i].order < s.events[j].order
	})

	// osu!droid updates objects in list order every frame, so when a later
	// object's judgement falls just before an earlier object's one (e.g. the next
	// slider's head 3 ms before the previous slider's end), both land in the
	// same frame and the earlier object is judged first. Emulate that for gaps
	// up to one 60 fps frame. Verified on the test replay: exact score.
	const sameFrame = 16.0
	for changed := true; changed; {
		changed = false
		for i := 0; i+1 < len(s.events); i++ {
			a, b := s.events[i], s.events[i+1]
			if b.order/4096 < a.order/4096 && b.time-a.time <= sameFrame {
				s.events[i], s.events[i+1] = b, a
				changed = true
			}
		}
	}
}

func (s *scoreDroidProcessor) addScore(amount int64, withCombo bool) {
	s.score += amount
	if withCombo {
		s.score += int64(float32(int32(amount)*int32(s.combo)) * s.diffModifier / 25)
	}
}

func (s *scoreDroidProcessor) advance(t float64) {
	for ; s.next < len(s.events) && s.events[s.next].time <= t; s.next++ {
		e := s.events[s.next]

		switch {
		case e.kind == devNestedNoCombo:
			s.addScore(e.amount, false)
		case e.amount == 0:
			s.combo = 0
		case e.kind == devNested:
			s.addScore(e.amount, false)
			s.combo++
		default:
			s.addScore(e.amount, true)
			if e.combo {
				s.combo++
			}
		}

		s.maxCombo = max(s.maxCombo, s.combo)
	}

	if !s.logged && len(s.events) > 0 && s.next == len(s.events) {
		s.logged = true
		log.Printf("osu!droid final score: %d (raw %d, mod multiplier %.6f), max combo %d", s.GetScore(), s.score, s.modMultiplier, s.maxCombo)
	}
}

func (s *scoreDroidProcessor) AddResult(result JudgementResult) {
	t := float64(result.Time)

	// When danser gives an object's final judgement, make sure everything the
	// game judged for it is counted too (droid's windows can be later).
	if result.HitResult&BaseHitsM > 0 {
		if lt, ok := s.lastFor[result.Number]; ok {
			t = max(t, lt)
		}
	}

	s.advance(t)

	if b := result.HitResult & BaseHitsM; b > 0 {
		s.rawScore += b.ScoreValue()
		s.maxHits++
	}

	if s.maxHits > 0 {
		s.accuracy = float64(s.rawScore) / float64(s.maxHits*300)
	}
}

func (s *scoreDroidProcessor) ModifyResult(result HitResult, _ HitObject) HitResult {
	return result
}

func (s *scoreDroidProcessor) GetScore() int64 {
	return int64(math.Floor(float64(s.score)*s.modMultiplier + 0.5))
}

func (s *scoreDroidProcessor) GetCombo() int64 {
	return s.combo
}

func (s *scoreDroidProcessor) GetMaxCombo() int64 {
	return s.maxCombo
}

func (s *scoreDroidProcessor) GetAccuracy() float64 {
	return s.accuracy
}

// droidPlayableOD is the OD after HR/EZ (and Difficulty Adjust), as
// playableBeatmap.getDifficulty().od in osu!droid.
func droidPlayableOD(diff *difficulty.Difficulty) float64 {
	od := diff.GetOD()
	if diff.CheckModActive(difficulty.HardRock) {
		od = min(od*1.4, 10)
	}
	if diff.CheckModActive(difficulty.Easy) {
		od *= 0.5
	}
	return od
}
