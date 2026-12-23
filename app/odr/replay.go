// Package odr reads osu!droid replays (.odr / .edr) and converts them into
// rplpa replays so the rest of danser can render them like regular .osr files.
//
// Format reference: osudroid/osu-droid, src/ru/nsu/ccfit/zuev/osu/scoring/Replay.java
package odr

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// TouchType of a single recorded touch event.
type TouchType uint8

const (
	TouchDown TouchType = 0
	TouchMove TouchType = 1
	TouchUp   TouchType = 2
)

// Hit results as stored per object (ResultType.java).
const (
	ResultMiss = 1
	Result50   = 2
	Result100  = 3
	Result300  = 4
)

type Movement struct {
	Time int32 // ms, beatmap time
	Type TouchType
	X, Y float32 // osu!pixels, HardRock flip NOT applied
}

type ObjectData struct {
	Accuracy int16  // hit offset in ms
	TickSet  []byte // java.util.BitSet bytes (little-endian bit order) for slider nested objects
	Result   int8   // see Result* constants, 0 if unknown (replay version 0)
}

// Tick reports whether nested slider object i (0-based, excluding the head) was hit.
func (o ObjectData) Tick(i int) bool {
	if i < 0 || i/8 >= len(o.TickSet) {
		return false
	}
	return o.TickSet[i/8]&(1<<(i%8)) != 0
}

type Mod struct {
	Acronym  string         `json:"acronym"`
	Settings map[string]any `json:"settings,omitempty"`
}

type Replay struct {
	Version        int32
	BeatmapsetName string
	BeatmapName    string
	BeatmapMD5     string

	Time                     int64 // unix ms
	Hit300k, Hit300, Hit100k int32
	Hit100, Hit50, Misses    int32
	Score                    int64
	MaxCombo                 int32
	PlayerName               string
	ModsRaw                  string
	Mods                     []Mod

	Fingers [][]Movement // one slice per finger (pointer id)
	Objects []ObjectData // one entry per hit object
}

// IsReplayArchive reports whether data looks like an .odr/.edr (zip) file rather than .osr.
func IsReplayArchive(data []byte) bool {
	return len(data) > 4 && data[0] == 'P' && data[1] == 'K' && data[2] == 3 && data[3] == 4
}

// IsReplayFile reports whether path has a supported replay extension (.osr, .odr, .edr).
func IsReplayFile(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".osr") || strings.HasSuffix(lower, ".odr") || strings.HasSuffix(lower, ".edr")
}

// Parse reads an .odr (zip with single "data" entry) or an .edr export
// (zip with entry.json + *.odr).
func Parse(data []byte) (*Replay, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		// osu!droid sometimes writes the .odr inside an .edr without a central
		// directory (stream not finished): read the first local entry directly.
		if b, lerr := readFirstLocalEntry(data); lerr == nil {
			return parseData(b)
		}
		return nil, fmt.Errorf("odr: %w", err)
	}

	for _, f := range zr.File {
		if f.Name == "data" {
			b, err := readZipFile(f)
			if err != nil {
				return nil, err
			}
			return parseData(b)
		}
	}

	for _, f := range zr.File {
		if strings.HasSuffix(strings.ToLower(f.Name), ".odr") {
			b, err := readZipFile(f)
			if err != nil {
				return nil, err
			}
			return Parse(b)
		}
	}

	return nil, errors.New("odr: archive contains neither 'data' nor '*.odr'")
}

func readZipFile(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

func parseData(b []byte) (r *Replay, err error) {
	s, err := newJavaStream(b)
	if err != nil {
		return nil, err
	}

	// Collapse the error plumbing: helpers panic with odrErr, recovered here.
	defer func() {
		if rec := recover(); rec != nil {
			if e, ok := rec.(odrErr); ok {
				err = e.error
				r = nil
				return
			}
			panic(rec)
		}
	}()

	r = &Replay{}

	first := must(s.Object())
	switch v := first.(type) {
	case *javaObject:
		if ver, ok := v.Fields["version"].(int32); ok {
			r.Version = ver
		}
		r.BeatmapsetName, _ = must(s.Object()).(string)
	case string:
		r.BeatmapsetName = v // version 0
	}

	r.BeatmapName, _ = must(s.Object()).(string)
	r.BeatmapMD5, _ = must(s.Object()).(string)

	if r.Version >= 3 {
		r.Time = must(s.Long())
		r.Hit300k = must(s.Int())
		r.Hit300 = must(s.Int())
		r.Hit100k = must(s.Int())
		r.Hit100 = must(s.Int())
		r.Hit50 = must(s.Int())
		r.Misses = must(s.Int())

		if r.Version >= 9 {
			r.Score = must(s.Long())
		} else {
			r.Score = int64(must(s.Int()))
		}

		r.MaxCombo = must(s.Int())

		if r.Version < 6 {
			must(s.Float())
			must(s.Bool())
		}

		r.PlayerName, _ = must(s.Object()).(string)

		if r.Version >= 7 {
			r.ModsRaw, _ = must(s.Object()).(string)
			if r.ModsRaw != "" {
				_ = json.Unmarshal([]byte(r.ModsRaw), &r.Mods)
			}
		} else {
			// EnumSet<GameMod>: skip it heuristically, keep the mod names found.
			lm := must(s.skipLegacyMods())
			r.Mods = lm.mods
			if r.Version < 4 {
				lm.extra = ""
			}
			r.fixLegacyMods(lm.extra)
		}
	}

	fingers := must(s.Int())
	r.Fingers = make([][]Movement, 0, fingers)

	for f := int32(0); f < fingers; f++ {
		n := must(s.Int())
		moves := make([]Movement, n)
		for i := range moves {
			t := must(s.Int())
			m := Movement{Time: t >> 2, Type: TouchType(t & 3)}
			if m.Type != TouchUp {
				if r.Version >= 5 {
					m.X = must(s.Float())
					m.Y = must(s.Float())
				} else {
					m.X = float32(must(s.Short()))
					m.Y = float32(must(s.Short()))
				}
			}
			moves[i] = m
		}
		r.Fingers = append(r.Fingers, moves)
	}

	objects := must(s.Int())
	r.Objects = make([]ObjectData, objects)
	for i := range r.Objects {
		o := &r.Objects[i]
		o.Accuracy = must(s.Short())
		l := must(s.Byte())
		if l > 0 {
			o.TickSet = append([]byte(nil), must(s.Bytes(int(l)))...)
		}
		if r.Version >= 1 {
			o.Result = must(s.Byte())
		}
	}

	return r, nil
}

type odrErr struct{ error }

func must[T any](v T, err error) T {
	if err != nil {
		panic(odrErr{err})
	}
	return v
}

// HasMod reports whether the replay has a mod with the given acronym.
func (r *Replay) HasMod(acronym string) bool {
	for _, m := range r.Mods {
		if strings.EqualFold(m.Acronym, acronym) {
			return true
		}
	}
	return false
}
