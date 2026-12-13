// odr2osr converts an osu!droid replay (.odr/.edr) into an osu! .osr replay.
//
//	go run ./tools/odr2osr input.odr [output.osr]
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/wieku/danser-go/app/odr"
	"github.com/wieku/rplpa"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: odr2osr input.odr [output.osr]")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	r, err := odr.Parse(data)
	if err != nil {
		panic(err)
	}

	fmt.Printf("version %d | %s | %s | md5 %s\n", r.Version, r.PlayerName, r.BeatmapName, r.BeatmapMD5)
	fmt.Printf("300 %d (k %d) 100 %d (k %d) 50 %d miss %d | combo %d | score %d | mods %s\n",
		r.Hit300, r.Hit300k, r.Hit100, r.Hit100k, r.Hit50, r.Misses, r.MaxCombo, r.Score, r.ModsRaw)
	for i, f := range r.Fingers {
		if len(f) > 0 {
			fmt.Printf("finger %d: %d events\n", i, len(f))
		}
	}

	out := strings.TrimSuffix(os.Args[1], ".odr") + ".osr"
	if len(os.Args) > 2 {
		out = os.Args[2]
	}

	conv := r.ToRplpa()
	b, err := rplpa.WriteReplay(conv)
	if err != nil {
		panic(err)
	}

	if err = os.WriteFile(out, b, 0644); err != nil {
		panic(err)
	}

	fmt.Printf("wrote %s (%d frames)\n", out, len(conv.ReplayData))
}
