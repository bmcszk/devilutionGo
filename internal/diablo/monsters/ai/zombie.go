package ai

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
)

// ZombieAi is ZombieAi (monster.cpp:2073-2100): the slow, inattentive walker.
//
// The visibility gate comes FIRST and spends no roll: an unseen Zombie does nothing
// (monster.cpp:2077-2079). Then ONE GenerateRnd(100) decides whether it acts at all
// (`< 2*intelligence + 10`), and inside that branch the distance decides between the
// straight walk (with a second roll for a random facing when the enemy is far), the
// random walk, and `StartAttack` at contact.
//
// Roll count, pinned by the scripted-tape test: 0 when unseen; 1 when the
// action roll fails; 2 or 3 when it succeeds, depending on the branch.
func ZombieAi(s *ai.State, monster *entities.Monster) {
	if monster.Mode != ai.ModeStand {
		return
	}

	if !s.Visible(monster.Position.Tile) {
		return
	}

	if s.Rnd(100) < 2*int(monster.Intelligence)+10 {
		zombieAct(s, monster)
	}

	ai.CheckStandAnimationIsLoaded(s, monster, int8(monster.Direction))
}

// zombieAct is ZombieAi's acting branch (monster.cpp:2081-2097).
func zombieAct(s *ai.State, monster *entities.Monster) {
	dist := ai.DistanceToEnemy(monster)

	if dist < 2 {
		ai.StartAttack(s, monster)

		return
	}

	if dist < 2*int(monster.Intelligence)+4 {
		ai.RandomWalk(s, monster, ai.GetMonsterDirection(monster))

		return
	}

	direction := int8(monster.Direction)
	if s.Rnd(100) < 2*int(monster.Intelligence)+20 {
		direction = int8(s.Rnd(8))
	}

	ai.Walk(s, monster, direction)
}
