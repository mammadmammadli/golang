package dungeon

type Shop interface{ Price(item string) (int, bool) }

func Total(shop Shop, items []string) (int, bool) { return 0, false }
