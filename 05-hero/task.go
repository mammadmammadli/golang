package dungeon

type Hero struct{ HP, Max int }

func (h *Hero) Heal(amount int) int {
	if amount <= 0 || h.HP == h.Max {
		return 0
	}

	remaining := h.Max - h.HP
	if amount > remaining {
		amount = remaining
	}

	h.HP += amount
	return amount
}
