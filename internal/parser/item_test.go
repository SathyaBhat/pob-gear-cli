package parser_test

import (
	"testing"

	"github.com/sathyabhat/pobb-gear/internal/parser"
)

// ---------- helpers ----------

func requireParse(t *testing.T, raw string) *parser.ParsedItem {
	t.Helper()
	item, err := parser.ParseItem(raw)
	if err != nil {
		t.Fatalf("ParseItem() error = %v", err)
	}
	return item
}

// ---------- rarity & name ----------

func TestParseItem_Unique_NameAndBase(t *testing.T) {
	raw := `Rarity: UNIQUE
Shavronne's Wrappings
Occultist's Vestment
--------
Item Level: 85
--------
Implicits: 0`
	item := requireParse(t, raw)

	if item.Rarity != parser.RarityUnique {
		t.Errorf("Rarity = %v, want Unique", item.Rarity)
	}
	if item.Name != "Shavronne's Wrappings" {
		t.Errorf("Name = %q, want Shavronne's Wrappings", item.Name)
	}
	if item.BaseType != "Occultist's Vestment" {
		t.Errorf("BaseType = %q, want Occultist's Vestment", item.BaseType)
	}
}

func TestParseItem_Rare_NameAndBase(t *testing.T) {
	raw := `Rarity: RARE
Gloom Visor
Bone Circlet
--------
Item Level: 72
--------
Implicits: 0`
	item := requireParse(t, raw)

	if item.Rarity != parser.RarityRare {
		t.Errorf("Rarity = %v, want Rare", item.Rarity)
	}
	if item.Name != "Gloom Visor" {
		t.Errorf("Name = %q, want Gloom Visor", item.Name)
	}
	if item.BaseType != "Bone Circlet" {
		t.Errorf("BaseType = %q, want Bone Circlet", item.BaseType)
	}
}

func TestParseItem_Normal_NameEqualsBase(t *testing.T) {
	raw := `Rarity: NORMAL
Iron Ring
--------
Item Level: 10
--------
Implicits: 0`
	item := requireParse(t, raw)

	if item.Name != "Iron Ring" {
		t.Errorf("Name = %q, want Iron Ring", item.Name)
	}
	if item.BaseType != item.Name {
		t.Errorf("BaseType %q != Name %q for Normal item", item.BaseType, item.Name)
	}
}

func TestParseItem_Magic_NameEqualsBase(t *testing.T) {
	raw := `Rarity: MAGIC
Glittering Steel Ring of the Leech
--------
Implicits: 0`
	item := requireParse(t, raw)

	if item.Rarity != parser.RarityMagic {
		t.Errorf("Rarity = %v, want Magic", item.Rarity)
	}
	if item.Name != "Glittering Steel Ring of the Leech" {
		t.Errorf("Name = %q", item.Name)
	}
}

// ---------- sockets ----------

func TestParseItem_Sockets_SixLink(t *testing.T) {
	raw := `Rarity: UNIQUE
Shavronne's Wrappings
Occultist's Vestment
--------
Sockets: B-B-B-B-B-B
--------
Implicits: 0`
	item := requireParse(t, raw)

	if len(item.Sockets) != 6 {
		t.Fatalf("Sockets len = %d, want 6", len(item.Sockets))
	}
	if item.LinkCount() != 6 {
		t.Errorf("LinkCount = %d, want 6", item.LinkCount())
	}
	if item.SocketString() != "B-B-B-B-B-B" {
		t.Errorf("SocketString = %q, want B-B-B-B-B-B", item.SocketString())
	}
}

func TestParseItem_Sockets_Mixed(t *testing.T) {
	raw := `Rarity: RARE
Gloom Visor
Bone Circlet
--------
Sockets: B-R G
--------
Implicits: 0`
	item := requireParse(t, raw)

	if len(item.Sockets) != 3 {
		t.Fatalf("Sockets len = %d, want 3", len(item.Sockets))
	}
	if item.LinkCount() != 2 {
		t.Errorf("LinkCount = %d, want 2", item.LinkCount())
	}
	if item.SocketString() != "B-R G" {
		t.Errorf("SocketString = %q, want \"B-R G\"", item.SocketString())
	}
}

func TestParseItem_Sockets_Empty(t *testing.T) {
	raw := `Rarity: UNIQUE
Onyx Amulet
--------
Implicits: 0`
	item := requireParse(t, raw)

	if len(item.Sockets) != 0 {
		t.Errorf("Sockets len = %d, want 0", len(item.Sockets))
	}
	if item.SocketString() != "" {
		t.Errorf("SocketString = %q, want empty", item.SocketString())
	}
}

// ---------- requirements ----------

func TestParseItem_Requirements_LevelReqLine(t *testing.T) {
	raw := `Rarity: UNIQUE
Shavronne's Wrappings
Occultist's Vestment
--------
LevelReq: 62
--------
Str: 100
Dex: 50
Int: 30
--------
Implicits: 0`
	item := requireParse(t, raw)

	if item.Requirements.Level != 62 {
		t.Errorf("Level = %d, want 62", item.Requirements.Level)
	}
	if item.Requirements.Str != 100 {
		t.Errorf("Str = %d, want 100", item.Requirements.Str)
	}
	if item.Requirements.Dex != 50 {
		t.Errorf("Dex = %d, want 50", item.Requirements.Dex)
	}
	if item.Requirements.Int != 30 {
		t.Errorf("Int = %d, want 30", item.Requirements.Int)
	}
}

func TestParseItem_Requirements_RequiresLevelLine(t *testing.T) {
	raw := `Rarity: RARE
Some Helm
Bone Circlet
--------
Requires Level 68
--------
Implicits: 0`
	item := requireParse(t, raw)

	if item.Requirements.Level != 68 {
		t.Errorf("Level = %d, want 68", item.Requirements.Level)
	}
}

func TestParseItem_ReqString(t *testing.T) {
	raw := `Rarity: RARE
Some Helm
Bone Circlet
--------
LevelReq: 65
Str: 80
Dex: 60
--------
Implicits: 0`
	item := requireParse(t, raw)
	got := item.ReqString()
	want := "Lv65 Str80 Dex60"
	if got != want {
		t.Errorf("ReqString = %q, want %q", got, want)
	}
}

// ---------- item level ----------

func TestParseItem_ItemLevel(t *testing.T) {
	raw := `Rarity: RARE
Some Helm
Bone Circlet
--------
Item Level: 83
--------
Implicits: 0`
	item := requireParse(t, raw)
	if item.ItemLevel != 83 {
		t.Errorf("ItemLevel = %d, want 83", item.ItemLevel)
	}
}

// ---------- mods / affixes ----------

func TestParseItem_Implicits(t *testing.T) {
	raw := `Rarity: RARE
Gloom Visor
Bone Circlet
--------
Item Level: 72
--------
Implicits: 1
{range:0.5}+(20-30) to maximum Energy Shield
--------
+80 to maximum Life
+35% to Cold Resistance`
	item := requireParse(t, raw)

	if len(item.Implicits) != 1 {
		t.Fatalf("Implicits len = %d, want 1", len(item.Implicits))
	}
	if item.Implicits[0] != "+(20-30) to maximum Energy Shield" {
		t.Errorf("Implicit[0] = %q", item.Implicits[0])
	}
}

func TestParseItem_Explicits(t *testing.T) {
	raw := `Rarity: RARE
Gloom Visor
Bone Circlet
--------
Item Level: 72
--------
Implicits: 1
+(20-30) to maximum Energy Shield
--------
+80 to maximum Life
+35% to Cold Resistance`
	item := requireParse(t, raw)

	if len(item.Explicits) != 2 {
		t.Fatalf("Explicits len = %d, want 2", len(item.Explicits))
	}
	if item.Explicits[0] != "+80 to maximum Life" {
		t.Errorf("Explicit[0] = %q", item.Explicits[0])
	}
	if item.Explicits[1] != "+35% to Cold Resistance" {
		t.Errorf("Explicit[1] = %q", item.Explicits[1])
	}
}

func TestParseItem_ZeroImplicits(t *testing.T) {
	raw := `Rarity: UNIQUE
Shavronne's Wrappings
Occultist's Vestment
--------
Item Level: 85
--------
Implicits: 0
--------
+(1-4) to Level of Socketed Gems
Socketed Gems are Supported by Level 30 Blasphemy`
	item := requireParse(t, raw)

	if len(item.Implicits) != 0 {
		t.Errorf("Implicits len = %d, want 0", len(item.Implicits))
	}
	if len(item.Explicits) != 2 {
		t.Errorf("Explicits len = %d, want 2 (got %v)", len(item.Explicits), item.Explicits)
	}
}

func TestParseItem_PoBTagsStripped(t *testing.T) {
	raw := `Rarity: RARE
Some Helm
Bone Circlet
--------
Implicits: 0
--------
{crafted}+50 to maximum Life
{range:0.5}{crafted}+30% Fire Resistance`
	item := requireParse(t, raw)

	if len(item.Explicits) != 2 {
		t.Fatalf("Explicits len = %d, want 2", len(item.Explicits))
	}
	if item.Explicits[0] != "+50 to maximum Life" {
		t.Errorf("Explicit[0] = %q", item.Explicits[0])
	}
	if item.Explicits[1] != "+30% Fire Resistance" {
		t.Errorf("Explicit[1] = %q", item.Explicits[1])
	}
}

// ---------- flags ----------

func TestParseItem_Corrupted(t *testing.T) {
	raw := `Rarity: UNIQUE
Shavronne's Wrappings
Occultist's Vestment
--------
Implicits: 0
--------
Corrupted`
	item := requireParse(t, raw)
	if !item.Corrupted {
		t.Error("Corrupted = false, want true")
	}
}

func TestParseItem_Mirrored(t *testing.T) {
	raw := `Rarity: RARE
Some Helmet
Bone Circlet
--------
Implicits: 0
--------
Mirrored`
	item := requireParse(t, raw)
	if !item.Mirrored {
		t.Error("Mirrored = false, want true")
	}
}

func TestParseItem_Influences(t *testing.T) {
	raw := `Rarity: RARE
Shaper Helmet
Bone Circlet
--------
Implicits: 0
--------
Shaper Item`
	item := requireParse(t, raw)
	if len(item.Influences) != 1 || item.Influences[0] != "Shaper Item" {
		t.Errorf("Influences = %v, want [Shaper Item]", item.Influences)
	}
}

// ---------- display ----------

func TestParseItem_Display_Unique(t *testing.T) {
	raw := `Rarity: UNIQUE
Shavronne's Wrappings
Occultist's Vestment
--------
Implicits: 0`
	item := requireParse(t, raw)
	want := "Shavronne's Wrappings (Occultist's Vestment)"
	if got := item.Display(); got != want {
		t.Errorf("Display() = %q, want %q", got, want)
	}
}

func TestParseItem_Display_Normal(t *testing.T) {
	raw := `Rarity: NORMAL
Iron Ring
--------
Implicits: 0`
	item := requireParse(t, raw)
	if got := item.Display(); got != "Iron Ring" {
		t.Errorf("Display() = %q, want Iron Ring", got)
	}
}

// ---------- edge cases ----------

func TestParseItem_Empty(t *testing.T) {
	_, err := parser.ParseItem("")
	if err == nil {
		t.Fatal("expected error for empty input, got nil")
	}
}

func TestParseItem_NoSections(t *testing.T) {
	// Single section, no "--------" divider — should still parse the header
	raw := `Rarity: NORMAL
Iron Ring`
	item := requireParse(t, raw)
	if item.Name != "Iron Ring" {
		t.Errorf("Name = %q, want Iron Ring", item.Name)
	}
}
