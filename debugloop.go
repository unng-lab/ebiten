package ebiten

import (
	"github.com/hajimehoshi/ebiten/v2/internal/inputstate"
	"github.com/hajimehoshi/ebiten/v2/internal/ui"
	"time"
)

// DebugInput replaces the keyboard and mouse snapshot for one Update.
// Reuse the same instance for consecutive updates to preserve input edges.
// Apply must run on the game goroutine inside DebugBeforeUpdate.
type DebugInput struct {
	Keys                 [KeyMax + 1]bool
	Buttons              [MouseButtonMax + 1]bool
	X, Y, WheelX, WheelY float64
	Text                 string
	previous             ui.InputState
	lastTick             int64
}

func updateDebugTimes(down []bool, pressed, released []ui.InputTime, now, gap ui.InputTime) {
	for k, v := range down {
		if pressed[k] > released[k] {
			if !v {
				released[k] = now
			} else {
				pressed[k] += gap
			}
		} else if v {
			pressed[k] = now
		}
	}
}

// Apply consumes text and wheel deltas once. Hold durations exclude skipped updates.
func (d *DebugInput) Apply() {
	tick := ui.Get().Tick()
	now := ui.NewInputTimeFromTick(tick) + 1
	gap := ui.NewInputTimeFromTick(max(0, tick-d.lastTick-1))
	d.lastTick = tick
	p := &d.previous
	updateDebugTimes(d.Keys[:], p.KeyPressedTimes[:], p.KeyReleasedTimes[:], now, gap)
	updateDebugTimes(d.Buttons[:], p.MouseButtonPressedTimes[:], p.MouseButtonReleasedTimes[:], now, gap)
	inputstate.Get().Update(func(s *ui.InputState) {
		s.KeyPressedTimes, s.KeyReleasedTimes = p.KeyPressedTimes, p.KeyReleasedTimes
		s.MouseButtonPressedTimes, s.MouseButtonReleasedTimes = p.MouseButtonPressedTimes, p.MouseButtonReleasedTimes
		s.CursorX, s.CursorY, s.WheelX, s.WheelY = d.X, d.Y, d.WheelX, d.WheelY
		s.Runes = []rune(d.Text)
	})
	d.Text, d.WheelX, d.WheelY = "", 0, 0
}

// DebugDrawProfiler opts into CPU timing and pre-batching submission counts.
type DebugDrawProfiler interface {
	DebugProfiling() bool
	DebugDrawSample(elapsed time.Duration, submissions, triangles int64)
}

func (g *gameForUI) drawProfiled(p DebugDrawProfiler) {
	ui.DebugSubmissions.Store(0)
	ui.DebugTriangles.Store(0)
	ui.DebugCounting.Store(true)
	start := time.Now()
	g.game.Draw(g.offscreen)
	elapsed := time.Since(start)
	ui.DebugCounting.Store(false)
	p.DebugDrawSample(elapsed, ui.DebugSubmissions.Load(), ui.DebugTriangles.Load())
}
