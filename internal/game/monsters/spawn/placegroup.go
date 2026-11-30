package spawn

// PlaceGroup scatters a pack of up to req.Num members inside the profile's anchor
// band, retrying the whole attempt up to profile.Retries times, and returns the
// placement the caller commits (monster.cpp:308-380).
//
// The anchor loop has no iteration bound upstream either: a world that never
// accepts an anchor tile loops forever, exactly as the C++ build does.
func PlaceGroup(world PlacementWorld, rnd Rnd, profile Profile, req GroupRequest) Placement {
	placer := Placer{world: world, rnd: rnd, profile: profile, req: req}

	return placer.Run()
}

// Run is the rewind/attempt loop of monster.cpp:312-377.
func (p *Placer) Run() Placement {
	num := p.req.Num

	for range p.profile.Retries {
		p.rewind()

		xp, yp := p.anchor()
		anchorX, anchorY := xp, yp

		num = p.clamp(num)
		p.scatter(num, tile{x: xp, y: yp}, tile{x: anchorX, y: anchorY})

		if len(p.placed) >= num {
			break
		}
	}

	placement := Placement{Tiles: p.placed, Rolls: p.rolls, Rewinds: p.rewinds}
	if p.req.Leashed && p.req.Leader != nil {
		placement.PackSize = len(p.placed)
	}

	return placement
}

// rewind unplaces the previous attempt's monsters (monster.cpp:313-319).
func (p *Placer) rewind() {
	p.rewinds += len(p.placed)
	p.placed = p.placed[:0]
}

// anchor picks the attempt's anchor tile: one direction step from the leader, or a
// retried roll in the profile's band (monster.cpp:321-331).
func (p *Placer) anchor() (x, y int) {
	if p.req.Leader != nil {
		deltaX, deltaY := displacement(p.roll(DirectionCount))
		leader := p.req.Leader

		return leader.X + deltaX, leader.Y + deltaY
	}

	for {
		xp := p.roll(p.profile.BandSpan) + p.profile.BandOrigin
		yp := p.roll(p.profile.BandSpan) + p.profile.BandOrigin

		if p.world.CanPlaceMonster(xp, yp) && !p.occupied(tile{x: xp, y: yp}) {
			return xp, yp
		}
	}
}

// clamp is the monster budget clamp (monster.cpp:333-335): the pack never overshoots
// totalmonsters - ActiveMonsterCount. The upstream size_t wrap at total < active is
// not reproduced (package doc).
func (p *Placer) clamp(num int) int {
	if num+p.req.Active > p.req.Total {
		return max(p.req.Total-p.req.Active, 0)
	}

	return num
}

// scatter runs one attempt's placement walk (monster.cpp:338-369).
func (p *Placer) scatter(num int, spawn, anchor tile) {
	j, attempts := 0, 0

	for j < num && attempts < p.profile.ScatterIterations {
		if !p.accepts(spawn, anchor) {
			attempts++
			spawn = p.step(spawn)

			continue
		}

		p.place(spawn)
		j++

		// The for-loop increment runs after every body, including the one that
		// completed the pack: its two rolls are part of the call stream.
		spawn = p.step(spawn)
	}
}

// accepts is the placement gate of one candidate tile (monster.cpp:342-347).
func (p *Placer) accepts(spawn, anchor tile) bool {
	if !p.world.CanPlaceMonster(spawn.x, spawn.y) || p.occupied(spawn) {
		return false
	}

	if p.world.TransAt(spawn.x, spawn.y) != p.world.TransAt(anchor.x, anchor.y) {
		return false
	}

	if !p.req.Leashed {
		return true
	}

	return abs(spawn.x-anchor.x) < p.profile.LeashRadius && abs(spawn.y-anchor.y) < p.profile.LeashRadius
}

// step is the for-loop increment expression of monster.cpp:341: two direction
// rolls, the first for the x delta and the second for the y delta. With the vanilla
// bug the second roll's X delta is used on BOTH axes (monster.cpp:341, `deltaX` not
// `deltaY`); a game without the bug takes the second roll's own Y delta.
func (p *Placer) step(spawn tile) tile {
	deltaX, _ := displacement(p.roll(DirectionCount))
	spawn.x += deltaX

	westward, northward := displacement(p.roll(DirectionCount))
	if p.profile.VanillaCrossStep {
		spawn.y += westward // vanilla bug, monster.cpp:341

		return spawn
	}

	spawn.y += northward

	return spawn
}

// place runs PlaceMonster's body plus the leader-minion transform for one tile
// (monster.cpp:292-306, :344-362).
func (p *Placer) place(spawn tile) {
	placed := Placed{
		X:            spawn.x,
		Y:            spawn.y,
		Direction:    p.roll(DirectionCount),
		MaxHitPoints: p.req.Base.MaxHitPoints,
		HitPoints:    p.req.Base.HitPoints,
		Intelligence: p.req.Base.Intelligence,
		StartFrame:   -1,
		Leashed:      false,
	}

	if p.req.Leader != nil {
		placed.MaxHitPoints = p.req.Base.MaxHitPoints * p.profile.MinionHitPointFactor
		placed.HitPoints = placed.MaxHitPoints
		placed.Intelligence = p.req.Leader.Intelligence
		placed.Leashed = p.req.Leashed

		if !p.req.Base.KeepsAnimation {
			placed.StartFrame = p.roll(p.req.Base.Frames - 1)
		}
	}

	p.placed = append(p.placed, placed)
}

// occupied reports whether this call already placed a monster on the tile.
func (p *Placer) occupied(at tile) bool {
	for i := range p.placed {
		if p.placed[i].X == at.x && p.placed[i].Y == at.y {
			return true
		}
	}

	return false
}

// roll draws one value in [0,bound) and counts it.
func (p *Placer) roll(bound int) int {
	p.rolls++

	return int(p.rnd.GenerateRnd(int32(bound)))
}

// displacement is the tile delta of a direction ordinal
// (engine/displacement.hpp:247-276, engine/direction.hpp:11-21).
func displacement(direction int) (deltaX, deltaY int) {
	switch direction {
	case 0: // South
		return 1, 1
	case 1: // SouthWest
		return 0, 1
	case 2: // West
		return -1, 1
	case 3: // NorthWest
		return -1, 0
	case 4: // North
		return -1, -1
	case 5: // NorthEast
		return 0, -1
	case 6: // East
		return 1, -1
	case 7: // SouthEast
		return 1, 0
	default: // NoDirection
		return 0, 0
	}
}

// abs is std::abs for the leash comparison (monster.cpp:344).
func abs(value int) int {
	if value < 0 {
		return -value
	}

	return value
}
