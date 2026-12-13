package odr

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
)

// Enum constant names of the legacy osu!droid GameMod (replay versions < 7).
var legacyModNames = []struct{ name, acronym string }{
	{"MOD_NOFAIL", "NF"}, {"MOD_EASY", "EZ"}, {"MOD_HIDDEN", "HD"}, {"MOD_HARDROCK", "HR"},
	{"MOD_SUDDENDEATH", "SD"}, {"MOD_PERFECT", "PF"}, {"MOD_DOUBLETIME", "DT"}, {"MOD_NIGHTCORE", "NC"},
	{"MOD_HALFTIME", "HT"}, {"MOD_FLASHLIGHT", "FL"}, {"MOD_RELAX", "RX"}, {"MOD_AUTOPILOT", "AP"},
	{"MOD_AUTO", "AT"}, {"MOD_PRECISE", "PR"}, {"MOD_SMALLCIRCLE", "SC"}, {"MOD_REALLYEASY", "RE"},
	{"MOD_SCOREV2", "V2"}, {"MOD_TRACEABLE", "TC"},
}

// skipLegacyMods skips the serialized EnumSet<GameMod> of an old replay and
// returns the mods found in it. It looks for the block data that starts the
// finger section (finger count 1..20 followed by a sane movement count).
type legacyMods struct {
	mods  []Mod
	extra string // extra mod string (replay versions 4-6), "" if not found
}

func (s *javaStream) skipLegacyMods() (legacyMods, error) {
	b := s.b
	for i := s.p; i+10 <= len(b); i++ {
		var off int
		switch {
		case b[i] == tcBlockData && int(b[i+1]) >= 8:
			off = i + 2
		case b[i] == tcBlockDataLong && i+13 <= len(b) && binary.BigEndian.Uint32(b[i+1:]) >= 8:
			off = i + 5
		default:
			continue
		}
		fingers := int32(binary.BigEndian.Uint32(b[off:]))
		n := int32(binary.BigEndian.Uint32(b[off+4:]))
		if fingers < 1 || fingers > 20 || n < 0 || n > 10_000_000 {
			continue
		}
		region := b[s.p:i]
		var mods []Mod
		for _, m := range legacyModNames {
			pat := append([]byte{tcString, 0, byte(len(m.name))}, m.name...)
			if bytes.Contains(region, pat) {
				mods = append(mods, Mod{Acronym: m.acronym})
			}
		}
		s.p = i
		s.blk = nil
		return legacyMods{mods: mods, extra: trailingString(region)}, nil
	}
	return legacyMods{}, errors.New("odr: could not skip legacy mods")
}

// trailingString returns the serialized String (TC_STRING) that ends exactly at
// the end of region: the extra mod string written right after the mods. Enum
// constant names (MOD_*) are not it.
func trailingString(region []byte) string {
	for k := len(region) - 3; k >= 0 && k >= len(region)-512; k-- {
		if region[k] != tcString {
			continue
		}
		n := int(binary.BigEndian.Uint16(region[k+1:]))
		if k+3+n != len(region) {
			continue
		}
		str := string(region[k+3:])
		if strings.HasPrefix(str, "MOD_") {
			return ""
		}
		return str
	}
	return ""
}
