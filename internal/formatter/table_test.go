package formatter_test

import (
	"os"
	"strings"
	"testing"

	"github.com/sathyabhat/pobb-gear/internal/formatter"
	"github.com/sathyabhat/pobb-gear/internal/gear"
	"github.com/sathyabhat/pobb-gear/internal/parser"
)

// TestMain disables lipgloss colours so string assertions work without
// stripping ANSI escape sequences.
func TestMain(m *testing.M) {
	os.Setenv("NO_COLOR", "1")
	os.Exit(m.Run())
}

func makeItem(name, base string, rarity parser.Rarity, sockets, levelReq int, explicits ...string) *parser.ParsedItem {
	var s []parser.Socket
	for i := range sockets {
		s = append(s, parser.Socket{Color: "R", Group: i})
	}
	return &parser.ParsedItem{
		Name:         name,
		BaseType:     base,
		Rarity:       rarity,
		Sockets:      s,
		Requirements: parser.Requirements{Level: levelReq},
		Explicits:    explicits,
	}
}

func TestWriteTable_NonEmpty(t *testing.T) {
	var sb strings.Builder
	formatter.WriteTable(&sb, []gear.EquippedItem{})
	if sb.Len() == 0 {
		t.Error("output should not be empty even with no items")
	}
}

func TestWriteTable_ContainsSeparator(t *testing.T) {
	var sb strings.Builder
	formatter.WriteTable(&sb, []gear.EquippedItem{})
	if !strings.Contains(sb.String(), "━━━") {
		t.Errorf("output missing separator: %s", sb.String())
	}
}

func TestWriteTable_ContainsSlotName(t *testing.T) {
	items := []gear.EquippedItem{
		{Slot: "Body Armour", Item: makeItem("Shavronne's Wrappings", "Occultist's Vestment", parser.RarityUnique, 0, 62)},
	}
	var sb strings.Builder
	formatter.WriteTable(&sb, items)
	out := sb.String()

	if !strings.Contains(out, "BODY ARMOUR") {
		t.Errorf("output missing slot name: %s", out)
	}
}

func TestWriteTable_ContainsItemName(t *testing.T) {
	items := []gear.EquippedItem{
		{Slot: "Body Armour", Item: makeItem("Shavronne's Wrappings", "Occultist's Vestment", parser.RarityUnique, 0, 62)},
	}
	var sb strings.Builder
	formatter.WriteTable(&sb, items)
	out := sb.String()

	if !strings.Contains(out, "Shavronne's Wrappings") {
		t.Errorf("output missing item name: %s", out)
	}
}

func TestWriteTable_ContainsRequirements(t *testing.T) {
	items := []gear.EquippedItem{
		{Slot: "Helmet", Item: makeItem("Gloom Visor", "Bone Circlet", parser.RarityRare, 3, 65)},
	}
	var sb strings.Builder
	formatter.WriteTable(&sb, items)
	out := sb.String()

	if !strings.Contains(out, "Lv65") {
		t.Errorf("output missing requirement Lv65: %s", out)
	}
}

func TestWriteTable_ContainsSockets(t *testing.T) {
	it := &parser.ParsedItem{
		Name:     "Some Chest",
		BaseType: "Occultist's Vestment",
		Rarity:   parser.RarityRare,
		Sockets: []parser.Socket{
			{Color: "B", Group: 0},
			{Color: "B", Group: 0},
			{Color: "B", Group: 0},
			{Color: "B", Group: 0},
			{Color: "B", Group: 0},
			{Color: "B", Group: 0},
		},
	}
	var sb strings.Builder
	formatter.WriteTable(&sb, []gear.EquippedItem{{Slot: "Body Armour", Item: it}})
	out := sb.String()

	if !strings.Contains(out, "B━B━B━B━B━B") {
		t.Errorf("output missing socket string: %s", out)
	}
}

func TestWriteTable_ContainsExplicitMods(t *testing.T) {
	it := makeItem("Test Helm", "Bone Circlet", parser.RarityRare, 0, 0, "+80 to maximum Life", "+35% to Cold Resistance")
	var sb strings.Builder
	formatter.WriteTable(&sb, []gear.EquippedItem{{Slot: "Helmet", Item: it}})
	out := sb.String()

	if !strings.Contains(out, "+80 to maximum Life") {
		t.Errorf("output missing explicit mod: %s", out)
	}
	if !strings.Contains(out, "+35% to Cold Resistance") {
		t.Errorf("output missing explicit mod: %s", out)
	}
}

func TestWriteTable_ImplicitPrefixed(t *testing.T) {
	it := &parser.ParsedItem{
		Name:      "Test Ring",
		BaseType:  "Amethyst Ring",
		Rarity:    parser.RarityRare,
		Implicits: []string{"+25% to Chaos Resistance"},
	}
	var sb strings.Builder
	formatter.WriteTable(&sb, []gear.EquippedItem{{Slot: "Ring 1", Item: it}})
	out := sb.String()

	if !strings.Contains(out, "(implicit)") {
		t.Errorf("implicit mods should be prefixed with (implicit): %s", out)
	}
}

func TestWriteTable_CorruptedFlag(t *testing.T) {
	it := &parser.ParsedItem{
		Name:      "Shavronne's Wrappings",
		BaseType:  "Occultist's Vestment",
		Rarity:    parser.RarityUnique,
		Corrupted: true,
	}
	var sb strings.Builder
	formatter.WriteTable(&sb, []gear.EquippedItem{{Slot: "Body Armour", Item: it}})
	out := sb.String()

	if !strings.Contains(out, "Corrupted") {
		t.Errorf("output missing Corrupted flag: %s", out)
	}
}

func TestWriteTable_MultipleItems(t *testing.T) {
	items := []gear.EquippedItem{
		{Slot: "Helmet", Item: makeItem("Gloom Visor", "Bone Circlet", parser.RarityRare, 0, 30)},
		{Slot: "Body Armour", Item: makeItem("Shavronne's Wrappings", "Occultist's Vestment", parser.RarityUnique, 0, 62)},
	}
	var sb strings.Builder
	formatter.WriteTable(&sb, items)
	out := sb.String()

	if !strings.Contains(out, "HELMET") {
		t.Error("missing Helmet slot")
	}
	if !strings.Contains(out, "BODY ARMOUR") {
		t.Error("missing Body Armour slot")
	}
}

func TestWriteTable_LongName(t *testing.T) {
	// Very long names should not panic and should produce output
	longName := strings.Repeat("A", 100)
	it := makeItem(longName, longName, parser.RarityNormal, 0, 0)
	var sb strings.Builder
	formatter.WriteTable(&sb, []gear.EquippedItem{{Slot: "Helmet", Item: it}})
	out := sb.String()
	if !strings.Contains(out, longName) {
		t.Errorf("long name should appear in output: %s", out)
	}
}

func TestWriteTable_ImplicitExplicitDivider(t *testing.T) {
	it := &parser.ParsedItem{
		Name:      "Test Ring",
		BaseType:  "Amethyst Ring",
		Rarity:    parser.RarityRare,
		Implicits: []string{"+25% to Chaos Resistance"},
		Explicits: []string{"+80 to maximum Life"},
	}
	var sb strings.Builder
	formatter.WriteTable(&sb, []gear.EquippedItem{{Slot: "Ring 1", Item: it}})
	out := sb.String()

	// The implicit/explicit divider is indented; search for the indented form.
	implicitIdx := strings.Index(out, "(implicit)")
	dividerIdx := strings.Index(out, "  ----")
	explicitIdx := strings.Index(out, "+80 to maximum Life")
	if implicitIdx < 0 || dividerIdx < 0 || explicitIdx < 0 {
		t.Fatalf("missing expected content: %s", out)
	}
	if !(implicitIdx < dividerIdx && dividerIdx < explicitIdx) {
		t.Errorf("order should be: implicit → divider → explicit, got indices %d %d %d", implicitIdx, dividerIdx, explicitIdx)
	}
}

func TestWriteTable_EmptyItems(t *testing.T) {
	var sb strings.Builder
	formatter.WriteTable(&sb, []gear.EquippedItem{})
	out := sb.String()
	if out == "" {
		t.Error("output should not be empty even with no items")
	}
}
