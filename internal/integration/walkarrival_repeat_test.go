package integration_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/player"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestRepeatWalkQueuesOnlyPastTheArrivalFrame pins the RepeatWalk frame gate.
func TestRepeatWalkQueuesOnlyPastTheArrivalFrame(t *testing.T) {
	cases := []struct {
		name  string
		mode  entities.Mode
		frame int8
		want  int
	}{
		{name: "mid-step frame 5 queues nothing", mode: entities.ModeWalk, frame: 5, want: 0},
		{name: "arrival frame 7 queues one MouseWalk", mode: entities.ModeWalk, frame: 7, want: 1},
		{name: "attack mode queues nothing", mode: entities.ModeAttack, frame: 9, want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// when RepeatWalk runs
			got := repeatWalkQueued(tc.mode, tc.frame)
			// then it queues exactly the case's count
			if got != tc.want {
				t.Fatalf("queued = %d, want %d", got, tc.want)
			}
		})
	}
}

func repeatWalkQueued(mode entities.Mode, frame int8) int {
	hero := &entities.Player{Mode: mode}
	hero.Position.Future = engine.Point{X: 20, Y: 20}
	hero.AnimInfo = animation.Info{NumberOfFrames: 8, CurrentFrame: frame, TicksPerFrame: 1}
	for i := range hero.Walkpath {
		hero.Walkpath[i] = player.WalkNone
	}
	tile := world.Tile{X: 21, Y: 20}
	lane := &tapeLane{
		state:   world.NewState(),
		hero:    hero,
		tracker: game.NewCursorTracker(game.ScreenGeometry{Width: 768, Height: 480}, nil, tile),
	}
	queued := 0
	lane.queueFrame = func(kernel.Command) { queued++ }
	lane.repeatWalk(0)
	return queued
}
