package dungeon

func Survive(hp int, hits []int) (int, int) {
	for i, hit := range hits {
		hp -= hit

		if hp <= 0 {
			return 0, i + 1
		}
	}
	return hp, len(hits)
}
