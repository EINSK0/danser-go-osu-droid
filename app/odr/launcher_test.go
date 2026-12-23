package odr

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/wieku/danser-go/app/beatmap/difficulty"
)

func TestIsReplayFile(t *testing.T) {
	cases := map[string]bool{
		"foo.osr":       true,
		"FOO.OSR":       true,
		"bar.odr":       true,
		"BAR.ODR":       true,
		"export.edr":    true,
		"EXPORT.EDR":    true,
		"notes.txt":     false,
		"replay.osr.gz": false,
	}
	for name, want := range cases {
		if got := IsReplayFile(name); got != want {
			t.Errorf("IsReplayFile(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestFormatMods(t *testing.T) {
	mods := []Mod{
		{Acronym: "HR"},
		{Acronym: "DT", Settings: map[string]any{"rateMultiplier": 1.25}},
		{Acronym: "CS", Settings: map[string]any{"rateMultiplier": 0.9}},
		{Acronym: "HD", Settings: map[string]any{"onlyFadeApproachCircles": true}},
		{Acronym: "MR", Settings: map[string]any{"flippedAxes": float64(2)}},
		{Acronym: "DA", Settings: map[string]any{"ar": 9.5, "cs": map[string]any{"adjusted": 4.2}}},
		{Acronym: "PR"},
		{Acronym: "WU", Settings: map[string]any{"initialRate": 1.0, "finalRate": 1.5}},
	}
	got := FormatMods(mods)
	want := "HR DT1.25x CS0.9x HD(AC) MR:HV DA(CS4.2,AR9.5) PR WU(1x-1.5x)"
	if got != want {
		t.Fatalf("FormatMods() = %q, want %q", got, want)
	}
	if FormatMods(nil) != "" {
		t.Fatalf("FormatMods(nil) = %q, want empty", FormatMods(nil))
	}
}

// buildSyntheticV9ODR constructs a minimal valid v9 Java ObjectOutputStream .odr zip.
func buildSyntheticV9ODR(t *testing.T, player, md5 string, score int64, modsJSON string) []byte {
	t.Helper()

	var stream bytes.Buffer
	write := func(v any) {
		if err := binary.Write(&stream, binary.BigEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	writeTCString := func(s string) {
		stream.WriteByte(tcString)
		write(uint16(len(s)))
		stream.WriteString(s)
	}

	// Java serialization header
	write(uint16(0xaced))
	write(uint16(0x0005))

	// TC_OBJECT ReplayVersion { int version = 9 }
	stream.WriteByte(tcObject)
	stream.WriteByte(tcClassDesc)
	className := "ru.nsu.ccfit.zuev.osu.scoring.ReplayVersion"
	write(uint16(len(className)))
	stream.WriteString(className)
	write(int64(1))     // serialVersionUID
	stream.WriteByte(2) // SC_SERIALIZABLE
	write(uint16(1))    // 1 field
	stream.WriteByte('I')
	write(uint16(len("version")))
	stream.WriteString("version")
	stream.WriteByte(tcEndBlockData)
	stream.WriteByte(tcNull)
	write(int32(9))

	writeTCString("Set")
	writeTCString("Map")
	writeTCString(md5)

	// Block data: time, 300k, 300, 100k, 100, 50, miss, score (long v9), maxCombo
	var block bytes.Buffer
	bw := func(v any) {
		if err := binary.Write(&block, binary.BigEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	bw(int64(1700000000000)) // time
	bw(int32(10))            // 300k
	bw(int32(100))           // 300
	bw(int32(2))             // 100k
	bw(int32(5))             // 100
	bw(int32(1))             // 50
	bw(int32(0))             // miss
	bw(score)                // score (int64 in v9)
	bw(int32(150))           // maxCombo
	stream.WriteByte(tcBlockData)
	stream.WriteByte(byte(block.Len()))
	stream.Write(block.Bytes())

	writeTCString(player)
	writeTCString(modsJSON)

	// Block data: fingers=1, size=2 (down + up), objects=1
	block.Reset()
	bw(int32(1))         // fingers
	bw(int32(2))         // moves
	bw(int32(1000 << 2)) // DOWN at 1000ms
	bw(float32(256))
	bw(float32(192))
	bw(int32((1100 << 2) | 2)) // UP at 1100ms
	bw(int32(1))               // objects
	bw(int16(0))               // accuracy
	bw(uint8(0))               // tickSet len
	bw(int8(Result300))        // result
	stream.WriteByte(tcBlockData)
	stream.WriteByte(byte(block.Len()))
	stream.Write(block.Bytes())

	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	f, err := zw.Create("data")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write(stream.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return zbuf.Bytes()
}

func TestParseAnyReadOnlyNoGlobalState(t *testing.T) {
	origMode := difficulty.DroidMode
	origVer := difficulty.DroidReplayVersion
	origMods := difficulty.DroidMods
	difficulty.DroidMode = false
	difficulty.DroidReplayVersion = 9
	difficulty.DroidMods = difficulty.DroidModConfig{}
	defer func() {
		difficulty.DroidMode = origMode
		difficulty.DroidReplayVersion = origVer
		difficulty.DroidMods = origMods
	}()

	const bigScore int64 = 3_000_000_000
	data := buildSyntheticV9ODR(t, "readonly-tester", "deadbeef", bigScore, `[{"acronym":"HR"},{"acronym":"PR"}]`)

	rp, dr, err := ParseAnyReadOnly(data)
	if err != nil {
		t.Fatalf("ParseAnyReadOnly failed: %v", err)
	}
	if dr == nil {
		t.Fatal("expected non-nil droid replay")
	}
	if dr.Score != bigScore {
		t.Fatalf("got score %d, want %d", dr.Score, bigScore)
	}
	if rp.BeatmapMD5 != "deadbeef" || rp.Username != "readonly-tester" {
		t.Fatalf("unexpected rplpa metadata: %+v", rp)
	}
	if difficulty.DroidMode {
		t.Fatal("ParseAnyReadOnly mutated difficulty.DroidMode")
	}
	if len(difficulty.DroidMods.Extra) != 0 || difficulty.DroidMods.Precise {
		t.Fatalf("ParseAnyReadOnly mutated difficulty.DroidMods: %+v", difficulty.DroidMods)
	}
	if HasRecorded("readonly-tester") {
		t.Fatal("ParseAnyReadOnly registered judgements globally")
	}
	if FingerCount("readonly-tester") != 0 {
		t.Fatal("ParseAnyReadOnly registered finger tracks globally")
	}
	if _, ok := ModsFor("readonly-tester"); ok {
		t.Fatal("ParseAnyReadOnly registered mods globally")
	}
}
