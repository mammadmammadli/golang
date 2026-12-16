package dungeon

func Split(gold, players int) (int, int) {
	if players == 0 || gold == 0 {
		return 0, 0
	}
	return gold / players, gold % players
}
