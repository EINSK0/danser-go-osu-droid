package states

import (
	"github.com/wieku/danser-go/app/bmath/camera"
	"github.com/wieku/danser-go/app/graphics"
	"github.com/wieku/danser-go/app/odr"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/framework/graphics/batch"
	color2 "github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

// How long (ms) a finger cursor fades out after the finger is lifted.
const droidFingerFade = 120.0

// droidFingerCursors draws every finger of an osu!droid replay as its own
// cursor, visible while the finger touches the screen. The merged cursor that
// drives the ruleset is hidden instead.
type droidFingerCursors struct {
	player   string
	cursors  []*graphics.Cursor
	alpha    []float32
	lastDown []int32
	lastTime float64
	init     bool
}

func newDroidFingerCursors(player string) *droidFingerCursors {
	n := odr.FingerCount(player)
	if n == 0 {
		return nil
	}
	d := &droidFingerCursors{
		player:   player,
		cursors:  make([]*graphics.Cursor, n),
		alpha:    make([]float32, n),
		lastDown: make([]int32, n),
	}
	for i := range d.cursors {
		c := graphics.NewCursor()
		c.IsReplay = true
		d.cursors[i] = c
		d.lastDown[i] = -1 << 30
	}
	return d
}

// Margin (osu!px) kept between a clamped finger and the frame edge.
const droidFingerEdge = 12.0

// update moves the finger cursors to time t. Fingers outside the visible
// frame (droid tap players often tap far left/right of the playfield, outside
// a 16:9 frame) are pinned to the frame edge so their taps stay visible.
func (d *droidFingerCursors) update(t float64, view camera.Rectangle) {
	delta := t - d.lastTime
	if !d.init {
		delta = 0
		d.init = true
	}
	d.lastTime = t

	for i, c := range d.cursors {
		p := odr.FingerAt(d.player, i, t)
		if !p.Valid {
			d.alpha[i] = 0
			c.LeftKey = false
			c.Update(delta)
			continue
		}

		pos := vector.NewVec2f(clampEdge(p.X, view.MinX, view.MaxX), clampEdge(p.Y, view.MinY, view.MaxY))
		if p.Held && p.Down != d.lastDown[i] {
			// new touch: jump there without a trail from the old spot
			d.lastDown[i] = p.Down
			c.Teleport(pos)
		} else {
			c.SetPos(pos)
		}

		c.LeftKey = p.Held
		c.Update(delta)

		if p.Held {
			d.alpha[i] = 1
		} else {
			d.alpha[i] = float32(max(0, 1-p.Since/droidFingerFade))
		}
	}
}

func clampEdge(v, lo, hi float32) float32 {
	if hi-lo <= 2*droidFingerEdge {
		return v
	}
	return min(max(v, lo+droidFingerEdge), hi-droidFingerEdge)
}

func (d *droidFingerCursors) draw(scale float64, b *batch.QuadBatch, col1, col2 color2.Color) {
	for i, c := range d.cursors {
		if d.alpha[i] <= 0.001 {
			continue
		}
		c1, c2 := col1, col2
		c1.A *= d.alpha[i]
		c2.A *= d.alpha[i]
		c.UpdateRenderer()
		c.DrawM(scale, b, c1, c2)
	}
}

// droidFingersFor returns the finger cursors for a replay cursor, or nil if it
// is not an osu!droid replay or the option is off.
func (player *Player) droidFingersFor(g *graphics.Cursor) *droidFingerCursors {
	if !settings.Cursor.DroidFingerCursors || !g.IsReplay {
		return nil
	}
	if player.droidFingers == nil {
		player.droidFingers = map[*graphics.Cursor]*droidFingerCursors{}
	}
	d, ok := player.droidFingers[g]
	if !ok {
		d = newDroidFingerCursors(g.Name)
		player.droidFingers[g] = d
	}
	return d
}
