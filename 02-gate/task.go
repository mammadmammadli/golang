package dungeon

func Gate(hp, level int, key bool) string {
	if hp <= 0 {
		return "fallen"
	}

	if key == true || level >= 5 {
		return "open"
	}

	return "locked"
}
