package gear_test

import (
	"testing"

	"github.com/sathyabhat/pobb-gear/internal/gear"
	"github.com/sathyabhat/pobb-gear/internal/parser"
	"github.com/sathyabhat/pobb-gear/internal/pob"
)

// buildWithItems constructs a minimal pob.Build directly (no encoding needed).
func buildWithItems(activeSet string, itemList []pob.Item, itemSets []pob.ItemSet, legacySlots []pob.Slot) *pob.Build {
	return &pob.Build{
		Items: pob.Items{
			ActiveItemSet: activeSet,
			ItemList:      itemList,
			ItemSets:      itemSets,
			LegacySlots:   legacySlots,
		},
	}
}

var shavronneRaw = `Rarity: UNIQUE
Shavronne's Wrappings
Occultist's Vestment
--------
Sockets: B-B-B-B-B-B
LevelReq: 62
--------
Item Level: 85
--------
Implicits: 0
--------
+(1-4) to Level of Socketed Gems
Socketed Gems are Supported by Level 30 Blasphemy`

var helmetRaw = `Rarity: RARE
Gloom Visor
Bone Circlet
--------
Sockets: B-R G
LevelReq: 30
--------
Str: 25
Dex: 15
--------
Item Level: 72
--------
Implicits: 1
+(20-30) to maximum Energy Shield
--------
+80 to maximum Life
+35% to Cold Resistance`

func TestExtract_ItemSetSlots(t *testing.T) {
	build := buildWithItems("1",
		[]pob.Item{
			{ID: 1, RawText: shavronneRaw},
			{ID: 2, RawText: helmetRaw},
		},
		[]pob.ItemSet{
			{ID: "1", Slots: []pob.Slot{
				{Name: "Body Armour", ItemID: 1},
				{Name: "Helmet", ItemID: 2},
			}},
		},
		nil,
	)

	items, err := gear.Extract(build, "")
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("len = %d, want 2", len(items))
	}
}

func TestExtract_SlotOrder(t *testing.T) {
	// Helmet should come before Body Armour in SlotOrder
	build := buildWithItems("1",
		[]pob.Item{
			{ID: 1, RawText: shavronneRaw},
			{ID: 2, RawText: helmetRaw},
		},
		[]pob.ItemSet{
			{ID: "1", Slots: []pob.Slot{
				{Name: "Body Armour", ItemID: 1},
				{Name: "Helmet", ItemID: 2},
			}},
		},
		nil,
	)

	items, err := gear.Extract(build, "")
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}
	if items[0].Slot != "Helmet" {
		t.Errorf("items[0].Slot = %q, want Helmet", items[0].Slot)
	}
	if items[1].Slot != "Body Armour" {
		t.Errorf("items[1].Slot = %q, want Body Armour", items[1].Slot)
	}
}

func TestExtract_ItemData(t *testing.T) {
	build := buildWithItems("1",
		[]pob.Item{{ID: 1, RawText: shavronneRaw}},
		[]pob.ItemSet{
			{ID: "1", Slots: []pob.Slot{{Name: "Body Armour", ItemID: 1}}},
		},
		nil,
	)

	items, err := gear.Extract(build, "")
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("len = %d, want 1", len(items))
	}
	it := items[0].Item
	if it.Name != "Shavronne's Wrappings" {
		t.Errorf("Name = %q", it.Name)
	}
	if it.Rarity != parser.RarityUnique {
		t.Errorf("Rarity = %v, want Unique", it.Rarity)
	}
	if it.LinkCount() != 6 {
		t.Errorf("LinkCount = %d, want 6", it.LinkCount())
	}
	if it.Requirements.Level != 62 {
		t.Errorf("Level req = %d, want 62", it.Requirements.Level)
	}
}

func TestExtract_EmptySlotSkipped(t *testing.T) {
	build := buildWithItems("1",
		[]pob.Item{{ID: 1, RawText: shavronneRaw}},
		[]pob.ItemSet{
			{ID: "1", Slots: []pob.Slot{
				{Name: "Body Armour", ItemID: 1},
				{Name: "Helmet", ItemID: 0}, // empty
			}},
		},
		nil,
	)

	items, err := gear.Extract(build, "")
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}
	for _, ei := range items {
		if ei.Slot == "Helmet" {
			t.Error("empty Helmet slot should have been skipped")
		}
	}
}

func TestExtract_LegacySlots(t *testing.T) {
	// No ItemSet — falls back to top-level <Slot> elements
	build := buildWithItems("1",
		[]pob.Item{{ID: 1, RawText: shavronneRaw}},
		nil, // no ItemSet
		[]pob.Slot{{Name: "Body Armour", ItemID: 1}},
	)

	items, err := gear.Extract(build, "")
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("len = %d, want 1", len(items))
	}
	if items[0].Slot != "Body Armour" {
		t.Errorf("Slot = %q, want Body Armour", items[0].Slot)
	}
}

func TestExtract_EmptyBuild(t *testing.T) {
	build := buildWithItems("1", nil, nil, nil)
	items, err := gear.Extract(build, "")
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}
	if len(items) != 0 {
		t.Errorf("len = %d, want 0", len(items))
	}
}

func TestExtract_WrongActiveSet(t *testing.T) {
	// activeItemSet points to set "2" but only set "1" exists → falls through
	// to legacy slots (also empty) → 0 items, no error
	build := buildWithItems("2",
		[]pob.Item{{ID: 1, RawText: shavronneRaw}},
		[]pob.ItemSet{
			{ID: "1", Slots: []pob.Slot{{Name: "Body Armour", ItemID: 1}}},
		},
		nil,
	)
	items, err := gear.Extract(build, "")
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}
	if len(items) != 0 {
		t.Errorf("len = %d, want 0", len(items))
	}
}
