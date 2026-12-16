package dungeon

func Inventory(items []string) map[string]int {
	inventory := make(map[string]int)

	for _, item := range items {
		if item == "" {
			continue
		}

		_, exists := inventory[item]

		if exists {
			inventory[item]++
		} else {
			inventory[item] = 1
		}
	}

	return inventory
}
