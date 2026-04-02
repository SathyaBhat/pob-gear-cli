// Package gear extracts equipped items from a parsed PoB Build.
package gear

import (
	"fmt"
	"strings"

	"github.com/sathyabhat/pobb-gear/internal/parser"
	"github.com/sathyabhat/pobb-gear/internal/pob"
)

// SlotOrder defines the display order for gear slots.
var SlotOrder = []string{
	"Helmet",
	"Body Armour",
	"Gloves",
	"Boots",
	"Weapon 1",
	"Weapon 2",
	"Amulet",
	"Ring 1",
	"Ring 2",
	"Belt",
	"Flask 1",
	"Flask 2",
	"Flask 3",
	"Flask 4",
	"Flask 5",
}

// EquippedItem pairs a slot name with its parsed item.
type EquippedItem struct {
	Slot string
	Item *parser.ParsedItem
}

// Extract returns all equipped items from the specified item set in slot order.
// If itemSetID is empty, the build's active item set is used.
// Slots that are empty are omitted.
func Extract(build *pob.Build, itemSetID string) ([]EquippedItem, error) {
	items := build.Items

	// Build id -> raw text map
	itemMap := make(map[int]string, len(items.ItemList))
	for _, it := range items.ItemList {
		itemMap[it.ID] = strings.TrimSpace(it.RawText)
	}

	// Resolve item set slots
	slotMap, err := resolveSlots(&items, itemSetID)
	if err != nil {
		return nil, err
	}

	var out []EquippedItem
	for _, slotName := range SlotOrder {
		itemID, ok := slotMap[slotName]
		if !ok || itemID == 0 {
			continue
		}
		raw, ok := itemMap[itemID]
		if !ok || raw == "" {
			continue
		}
		parsed, err := parser.ParseItem(raw)
		if err != nil {
			return nil, fmt.Errorf("slot %q item %d: %w", slotName, itemID, err)
		}
		out = append(out, EquippedItem{Slot: slotName, Item: parsed})
	}
	return out, nil
}

// resolveSlots returns a map of slot name -> itemId for the given item set ID.
// If activeID is empty, the build's ActiveItemSet attribute is used.
// Falls back to legacy top-level <Slot> elements if no matching ItemSet exists.
func resolveSlots(items *pob.Items, activeID string) (map[string]int, error) {
	if activeID == "" {
		activeID = items.ActiveItemSet
		if activeID == "" {
			activeID = "1"
		}
	}

	// Try to find the matching ItemSet
	for _, set := range items.ItemSets {
		if set.ID == activeID {
			return slotsFromList(set.Slots), nil
		}
	}

	// Fall back to legacy top-level slots
	if len(items.LegacySlots) > 0 {
		return slotsFromList(items.LegacySlots), nil
	}

	// No slots at all – not an error, just an empty build
	return map[string]int{}, nil
}

func slotsFromList(slots []pob.Slot) map[string]int {
	m := make(map[string]int, len(slots))
	for _, s := range slots {
		m[s.Name] = s.ItemID
	}
	return m
}
