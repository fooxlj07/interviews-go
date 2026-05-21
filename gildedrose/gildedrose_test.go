package gildedrose

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUpdateQuality(t *testing.T) {
	tests := []struct {
		name  string
		input *Item
		days  int
		want  Item
	}{
		{"normal degrades by 1", &Item{"+5 Dexterity Vest", 10, 20}, 1, Item{"+5 Dexterity Vest", 9, 19}},
		{"normal degrades twice after sell date", &Item{"Elixir", 0, 7}, 1, Item{"Elixir", -1, 5}},
		{"normal quality never negative", &Item{"Elixir", 0, 0}, 1, Item{"Elixir", -1, 0}},

		{"aged brie increases quality", &Item{"Aged Brie", 2, 0}, 1, Item{"Aged Brie", 1, 1}},
		{"aged brie increases twice after sell date", &Item{"Aged Brie", 0, 0}, 1, Item{"Aged Brie", -1, 2}},
		{"aged brie quality capped at 50", &Item{"Aged Brie", 5, 50}, 1, Item{"Aged Brie", 4, 50}},

		{"sulfuras never changes", &Item{"Sulfuras, Hand of Ragnaros", 0, 80}, 1, Item{"Sulfuras, Hand of Ragnaros", 0, 80}},
		{"sulfuras never changes negative sellin", &Item{"Sulfuras, Hand of Ragnaros", -1, 80}, 1, Item{"Sulfuras, Hand of Ragnaros", -1, 80}},

		{"backstage +1 before 11 days", &Item{"Backstage passes to a TAFKAL80ETC concert", 15, 20}, 1, Item{"Backstage passes to a TAFKAL80ETC concert", 14, 21}},
		{"backstage +2 at 10 days", &Item{"Backstage passes to a TAFKAL80ETC concert", 10, 20}, 1, Item{"Backstage passes to a TAFKAL80ETC concert", 9, 22}},
		{"backstage +3 at 5 days", &Item{"Backstage passes to a TAFKAL80ETC concert", 5, 20}, 1, Item{"Backstage passes to a TAFKAL80ETC concert", 4, 23}},
		{"backstage quality 0 after concert", &Item{"Backstage passes to a TAFKAL80ETC concert", 0, 20}, 1, Item{"Backstage passes to a TAFKAL80ETC concert", -1, 0}},
		{"backstage quality capped at 50", &Item{"Backstage passes to a TAFKAL80ETC concert", 10, 49}, 1, Item{"Backstage passes to a TAFKAL80ETC concert", 9, 50}},

		{"conjured degrades by 2", &Item{"Conjured Mana Cake", 3, 6}, 1, Item{"Conjured Mana Cake", 2, 4}},
		{"conjured degrades twice after sell date", &Item{"Conjured Mana Cake", 0, 6}, 1, Item{"Conjured Mana Cake", -1, 2}},
		{"conjured quality never negative", &Item{"Conjured Mana Cake", 3, 1}, 1, Item{"Conjured Mana Cake", 2, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := []*Item{tt.input}
			for i := 0; i < tt.days; i++ {
				UpdateQuality(items)
			}
			assert.Equal(t, tt.want, *items[0])
		})
	}
}
