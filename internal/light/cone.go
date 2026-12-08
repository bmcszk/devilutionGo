package light

// This file ports the light-cone write pass: DoLighting and DoUnLight
// (Source/lighting.cpp:104-180). The ports used to live in
// internal/diablo/levels, which meant only the level generator could light a
// tile; the session's per-tick light list needs the same math over ITS dLight
// array, so the pass moved here and both callers inject their grid.

// GridWidth and GridHeight are MAXDUNX/MAXDUNY (levels/gendung_defs.hpp:6-9):
// the world-tile extent of the dungeon a light cone is stamped into.
const (
	GridWidth  = 112
	GridHeight = 112
)

// LightGridArray is the dLight/dPreLight pair layout: one uint8 shade per world
// tile, indexed [x][y] exactly as upstream keeps it
// (levels/dun_tile_data.cpp:54). A lower value is a brighter tile.
type LightGridArray [GridWidth][GridHeight]uint8

// lightCone is the walking state of one DoLighting call: the cone origin, the
// four rotating offsets and the per-quadrant bounds
// (Source/lighting.cpp:122-151).
type lightCone struct {
	position Point
	offset   Offset
	dist     Offset
	lit      Offset
	block    Offset
	minX     int
	maxX     int
	minY     int
	maxY     int
}

// PointInGrid reports whether p is inside the dungeon grid — InDungeonBounds
// (levels/dun_tile_data.hpp:158-161).
func PointInGrid(p Point) bool {
	return p.X >= 0 && p.X < GridWidth && p.Y >= 0 && p.Y < GridHeight
}

// DoLighting lights every tile within 15 world tiles of position down to
// Falloffs[radius][distance], and only ever brightens a tile: a lower dLight
// value means a brighter tile (Source/lighting.cpp:117-180).
//
// position must be inside the dungeon grid, as upstream asserts (:120).
func DoLighting(
	grid *LightGridArray, tables LightTables, levelType LevelType,
	position Point, radius uint8, offset Offset,
) {
	cone := newLightCone(position, offset)
	cone.brightenCentre(grid, tables, levelType, radius)

	for quadrant := range 4 {
		cone.stampQuadrant(grid, tables, radius, quadrant)
		cone.rotate()
	}
}

// DoUnLight restores dPreLight over the (2*radius+3)² square around position —
// DoUnLight (Source/lighting.cpp:104-115). Upstream widens the radius once
// because a light that moved diagonally can have left a few tiles lit outside
// its own footprint.
func DoUnLight(preLight, target *LightGridArray, position Point, radius uint8) {
	radius += 2

	for x := position.X - int(radius); x <= position.X+int(radius); x++ {
		for y := position.Y - int(radius); y <= position.Y+int(radius); y++ {
			tile := Point{X: x, Y: y}
			if PointInGrid(tile) {
				target[tile.X][tile.Y] = preLight[tile.X][tile.Y]
			}
		}
	}
}

// newLightCone resolves DoLighting's cone origin and bounds. A negative offset
// belongs to the previous tile's cone quadrant (Source/lighting.cpp:125-132).
func newLightCone(position Point, offset Offset) *lightCone {
	if offset.DeltaX < 0 {
		offset.DeltaX += 8
		position.X--
	}
	if offset.DeltaY < 0 {
		offset.DeltaY += 8
		position.Y--
	}

	cone := &lightCone{position: position, offset: offset, dist: offset}
	cone.minX, cone.maxX = coneExtent(position.X, GridWidth)
	cone.minY, cone.maxY = coneExtent(position.Y, GridHeight)

	return cone
}

// coneExtent is DoLighting's per-axis cone extent
// (Source/lighting.cpp:136-151): 15 tiles, narrowed at the north and west
// dungeon edges.
func coneExtent(coord, limit int) (low, high int) {
	low, high = 15, 15
	if coord-15 < 0 {
		low = coord + 1
	}
	if coord+15 > limit {
		high = limit - coord
	}

	return low, high
}

// brightenCentre writes the cone origin tile. Crypt and nest allow a dim base
// light instead of full brightness (Source/lighting.cpp:153-159).
func (c *lightCone) brightenCentre(
	grid *LightGridArray, tables LightTables, levelType LevelType, radius uint8,
) {
	if levelType == DTYPE_NEST || levelType == DTYPE_CRYPT {
		c.dimCentre(grid, tables, radius)
		return
	}

	grid[c.position.X][c.position.Y] = 0
}

// dimCentre lowers the origin only as far as the radius-0 falloff.
func (c *lightCone) dimCentre(grid *LightGridArray, tables LightTables, radius uint8) {
	if shade := tables.Falloffs[radius][0]; shade < grid[c.position.X][c.position.Y] {
		grid[c.position.X][c.position.Y] = shade
	}
}

// stampQuadrant writes one quadrant of the light cone
// (Source/lighting.cpp:161-177). The middle two quadrants reach further along y
// than the outer ones (upstream's yBound switch on i).
func (c *lightCone) stampQuadrant(
	grid *LightGridArray, tables LightTables, radius uint8, quadrant int,
) {
	for y := range c.yBound(quadrant) {
		for x := 1; x < c.xBound(quadrant); x++ {
			c.stampTile(grid, tables, radius, quadrant, Point{X: x, Y: y})
		}
	}
}

// yBound is upstream's `i > 0 && i < 3 ? maxY : minY`.
func (c *lightCone) yBound(quadrant int) int {
	if quadrant > 0 && quadrant < 3 {
		return c.maxY
	}

	return c.minY
}

// xBound is upstream's `i < 2 ? maxX : minX`.
func (c *lightCone) xBound(quadrant int) int {
	if quadrant < 2 {
		return c.maxX
	}

	return c.minX
}

// stampTile writes one cone cell if the cone reaches it and it is inside the
// dungeon (Source/lighting.cpp:164-176).
func (c *lightCone) stampTile(
	grid *LightGridArray, tables LightTables, radius uint8, quadrant int, at Point,
) {
	distance := tables.Cone[c.offset.DeltaX][c.offset.DeltaY][at.X+int(c.block.DeltaX)][at.Y+int(c.block.DeltaY)]
	if distance >= 128 {
		return
	}

	target := c.position.Add(at.rotate(-quadrant))
	if !PointInGrid(target) {
		return
	}

	if shade := tables.Falloffs[radius][distance]; shade < grid[target.X][target.Y] {
		grid[target.X][target.Y] = shade
	}
}

// rotate is RotateRadius (Source/lighting.cpp:52-66): it turns the cone a
// quadrant and re-derives the wrapped offset plus its block correction.
func (c *lightCone) rotate() {
	c.dist.DeltaX, c.dist.DeltaY = 7-c.dist.DeltaY, c.dist.DeltaX
	c.lit.DeltaX, c.lit.DeltaY = 7-c.lit.DeltaY, c.lit.DeltaX
	c.offset.DeltaX, c.offset.DeltaY = c.dist.DeltaX-c.lit.DeltaX, c.dist.DeltaY-c.lit.DeltaY

	c.block.DeltaX = 0
	if c.offset.DeltaX < 0 {
		c.offset.DeltaX += 8
		c.block.DeltaX = 1
	}

	c.block.DeltaY = 0
	if c.offset.DeltaY < 0 {
		c.offset.DeltaY += 8
		c.block.DeltaY = 1
	}
}

// Add is `position + offset` (engine/point.hpp:193-197).
func (p Point) Add(q Point) Point { return Point{X: p.X + q.X, Y: p.Y + q.Y} }

// rotate turns p by quadrants quarter-turns, y down and clockwise positive, and
// wraps the quadrant count (engine/displacement.hpp:213-224, Displacement::Rotate).
func (p Point) rotate(quadrants int) Point {
	sines := [4]int{0, 1, 0, -1}
	quadrants = (quadrants%4 + 4) % 4

	sine := sines[quadrants]
	cosine := sines[(quadrants+1)%4]

	return Point{X: p.X*cosine - p.Y*sine, Y: p.X*sine + p.Y*cosine}
}
