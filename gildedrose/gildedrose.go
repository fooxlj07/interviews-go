package gildedrose

type Item struct {
	Name            string
	SellIn, Quality int
}

type Updater interface {
	Update()
}

func (i *Item) Update() {
	if i.Quality > 0 {
		i.Quality--
	}
	i.SellIn--
	if i.SellIn < 0 && i.Quality > 0 {
		i.Quality--
	}
}

type AgedBrie struct {
	*Item
}

func (a *AgedBrie) Update() {
	if a.Quality < 50 {
		a.Quality++
	}
	a.SellIn--
	if a.SellIn < 0 {
		if a.Quality < 50 {
			a.Quality++
		}
	}
}

type Backstage struct {
	*Item
}

func (b *Backstage) Update() {
	if b.Quality < 50 {
		b.Quality++
		if b.SellIn < 11 && b.Quality < 50 {
			b.Quality++
		}
		if b.SellIn < 6 && b.Quality < 50 {
			b.Quality++
		}
	}

	b.SellIn--
	if b.SellIn < 0 {
		b.Quality -= b.Quality
	}
}

type Sulfuras struct {
	*Item
}

func (s *Sulfuras) Update() {}

type Conjured struct {
	*Item
}

func (c *Conjured) Update() {
	if c.Quality > 0 {
		c.Quality--
	}
	if c.Quality > 0 {
		c.Quality--
	}
	c.SellIn--
	if c.SellIn < 0 {
		if c.Quality > 0 {
			c.Quality--
		}
		if c.Quality > 0 {
			c.Quality--
		}
	}
}

func NewUpdater(item *Item) Updater {
	switch item.Name {
	case "Aged Brie":
		return &AgedBrie{item}
	case "Backstage passes to a TAFKAL80ETC concert":
		return &Backstage{item}
	case "Sulfuras, Hand of Ragnaros":
		return &Sulfuras{item}
	case "Conjured Mana Cake":
		return &Conjured{item}
	}
	return item
}

func UpdateQuality(items []*Item) {
	for i := range items {
		updater := NewUpdater(items[i])
		updater.Update()
	}
}

func oldUpdateQuality(items []*Item) {
	for i := 0; i < len(items); i++ {
		if items[i].Name != "Aged Brie" && items[i].Name != "Backstage passes to a TAFKAL80ETC concert" {
			if items[i].Quality > 0 {
				if items[i].Name != "Sulfuras, Hand of Ragnaros" {
					items[i].Quality--
					if items[i].Name == "Conjured Mana Cake" && items[i].Quality > 0 {
						items[i].Quality--
					}
				}
			}
		} else {
			if items[i].Quality < 50 {
				items[i].Quality++
				if items[i].Name == "Backstage passes to a TAFKAL80ETC concert" {
					if items[i].SellIn < 11 {
						if items[i].Quality < 50 {
							items[i].Quality++
						}
					}
					if items[i].SellIn < 6 {
						if items[i].Quality < 50 {
							items[i].Quality++
						}
					}
				}
			}
		}
		if items[i].Name != "Sulfuras, Hand of Ragnaros" {
			items[i].SellIn--
		}
		if items[i].SellIn < 0 {
			if items[i].Name != "Aged Brie" {
				if items[i].Name != "Backstage passes to a TAFKAL80ETC concert" {
					if items[i].Quality > 0 {
						if items[i].Name != "Sulfuras, Hand of Ragnaros" {
							items[i].Quality--
							if items[i].Name == "Conjured Mana Cake" && items[i].Quality > 0 {
								items[i].Quality--
							}
						}
					}
				} else {
					items[i].Quality -= items[i].Quality
				}
			} else {
				if items[i].Quality < 50 {
					items[i].Quality++
				}
			}
		}
	}
}
