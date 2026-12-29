package items

// itemCAnimTbl maps item_cursor_graphic to its drop animation row.
var itemCAnimTbl = [...]int8{
	20, 16, 16, 16, 4, 4, 4, 12, 12, 12,
	12, 12, 12, 12, 12, 21, 21, 25, 12, 28,
	28, 28, 38, 38, 38, 32, 38, 38, 38, 24,
	24, 26, 2, 25, 22, 23, 24, 21, 27, 27,
	29, 0, 0, 0, 12, 12, 12, 12, 12, 0,
	8, 8, 0, 8, 8, 8, 8, 8, 8, 6,
	8, 8, 8, 6, 8, 8, 6, 8, 8, 6,
	6, 6, 8, 8, 8, 5, 9, 13, 13, 13,
	5, 5, 5, 15, 5, 5, 18, 18, 18, 30,
	5, 5, 14, 5, 14, 13, 16, 18, 5, 5,
	7, 1, 3, 17, 1, 15, 10, 14, 3, 11,
	8, 0, 1, 7, 0, 7, 15, 7, 3, 3,
	3, 6, 6, 11, 11, 11, 31, 14, 14, 14,
	6, 6, 7, 3, 8, 14, 0, 14, 14, 0,
	33, 1, 1, 1, 1, 1, 7, 7, 7, 14,
	14, 17, 17, 17, 0, 34, 1, 0, 3, 17,
	8, 8, 6, 1, 3, 3, 11, 3, 12, 12,
	12, 12, 12, 12, 12, 12, 12, 12, 12, 12,
	12, 12, 12, 12, 12, 12, 12, 35, 39, 36,
	36, 36, 37, 38, 38, 38, 38, 38, 41, 42,
	8, 8, 8, 17, 0, 6, 8, 11, 11, 3,
	3, 1, 6, 6, 6, 1, 8, 6, 11, 3,
	6, 8, 1, 6, 6, 17, 40, 0, 0,
}

// itemAnimLs is the drop animation length per animation row.
var itemAnimLs = [...]int8{
	15, 13, 16, 13, 10, 13, 13, 13, 13, 20,
	13, 13, 13, 13, 13, 13, 13, 13, 13, 1,
	16, 16, 16, 16, 16, 16, 16, 16, 13, 12,
	12, 13, 13, 13, 8, 10, 16, 16, 10, 10,
	15, 15, 15,
}

// dropFrames returns the drop animation length for a cursor graphic.
func dropFrames(curs uint8) int {
	if int(curs) >= len(itemCAnimTbl) {
		return 1
	}
	row := int(itemCAnimTbl[curs])
	if row < 0 || row >= len(itemAnimLs) {
		return 1
	}

	return int(itemAnimLs[row])
}
