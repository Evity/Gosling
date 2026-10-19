package game

import "slices"

func (g *GameAgg) Snapshot() *GameAgg {
	if g == nil {
		return nil
	}

	copy := *g
	copy.genres = slices.Clone(g.genres)
	copy.tags = slices.Clone(g.tags)
	copy.priceHistories = slices.Clone(g.priceHistories)
	copy.events = slices.Clone(g.events)
	return &copy
}
