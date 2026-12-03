//go:build windowed

package main

// The windowed boot's class combat reader: the committed attributes.tsv row for
// whichever class the session raised, so the melee to-hit is the class's own
// (playerdat.cpp:203) instead of the untagged boot's single-class literal. It is
// the same indirection lanePackSource uses for the starting pack.

// classdatBaseMeleeToHit reads a class's committed baseMeleeToHit.
func classdatBaseMeleeToHit(class int) (int, error) {
	return readBaseMeleeToHit(classDirName(class))
}

// The windowed boot serves the data-built class combat row.
func init() { laneBaseMeleeToHit = classdatBaseMeleeToHit }
