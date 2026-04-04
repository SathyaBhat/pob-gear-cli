// Package pob_test tests the PoB code decoder.
package pob_test

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/sathyabhat/pobb-gear/internal/pob"
)

// minimalXML is a small but valid PoB XML document with two items and one item set.
const minimalXML = `<?xml version="1.0" encoding="UTF-8"?>
<PathOfBuilding>
  <Build level="100" className="Witch" ascendClassName="Elementalist"/>
  <Items activeItemSet="1" useSecondWeaponSet="false">
    <Item id="1">
Rarity: UNIQUE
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
{range:0.5}+(1-4) to Level of Socketed Gems
Socketed Gems are Supported by Level 30 Blasphemy
</Item>
    <Item id="2">
Rarity: RARE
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
{range:0.5}+(20-30) to maximum Energy Shield
--------
+80 to maximum Life
+35% to Cold Resistance
</Item>
    <ItemSet id="1" useSecondWeaponSet="false">
      <Slot name="Body Armour" itemId="1"/>
      <Slot name="Helmet" itemId="2"/>
    </ItemSet>
  </Items>
</PathOfBuilding>`

// encodePoB compresses and base64-encodes an XML string into a PoB share code.
func encodePoB(t *testing.T, xml string) string {
	t.Helper()
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	if _, err := w.Write([]byte(xml)); err != nil {
		t.Fatalf("zlib write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("zlib close: %v", err)
	}
	// URL-safe base64: + -> -, / -> _
	encoded := base64.StdEncoding.EncodeToString(buf.Bytes())
	encoded = strings.ReplaceAll(encoded, "+", "-")
	encoded = strings.ReplaceAll(encoded, "/", "_")
	return encoded
}

func TestDecode_ValidCode(t *testing.T) {
	code := encodePoB(t, minimalXML)
	build, err := pob.Decode(code)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if build.Build.ClassName != "Witch" {
		t.Errorf("ClassName = %q, want %q", build.Build.ClassName, "Witch")
	}
	if build.Build.AscendClassName != "Elementalist" {
		t.Errorf("AscendClassName = %q, want %q", build.Build.AscendClassName, "Elementalist")
	}
}

func TestDecode_ItemCount(t *testing.T) {
	code := encodePoB(t, minimalXML)
	build, err := pob.Decode(code)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if got := len(build.Items.ItemList); got != 2 {
		t.Errorf("ItemList len = %d, want 2", got)
	}
}

func TestDecode_ActiveItemSet(t *testing.T) {
	code := encodePoB(t, minimalXML)
	build, err := pob.Decode(code)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if build.Items.ActiveItemSet != "1" {
		t.Errorf("ActiveItemSet = %q, want %q", build.Items.ActiveItemSet, "1")
	}
	if len(build.Items.ItemSets) != 1 {
		t.Fatalf("ItemSets len = %d, want 1", len(build.Items.ItemSets))
	}
	slots := build.Items.ItemSets[0].Slots
	if len(slots) != 2 {
		t.Fatalf("Slots len = %d, want 2", len(slots))
	}
}

func TestDecode_InvalidBase64(t *testing.T) {
	_, err := pob.Decode("not-valid-base64!!!")
	if err == nil {
		t.Fatal("expected error for invalid base64, got nil")
	}
}

func TestDecode_InvalidZlib(t *testing.T) {
	// Valid base64 but not zlib-compressed data
	garbage := base64.StdEncoding.EncodeToString([]byte("this is not zlib"))
	garbage = strings.ReplaceAll(garbage, "+", "-")
	garbage = strings.ReplaceAll(garbage, "/", "_")
	_, err := pob.Decode(garbage)
	if err == nil {
		t.Fatal("expected error for invalid zlib data, got nil")
	}
}

func TestDecode_EmptyCode(t *testing.T) {
	_, err := pob.Decode("")
	if err == nil {
		t.Fatal("expected error for empty code, got nil")
	}
}

func TestDecodeURL_InvalidURL(t *testing.T) {
	_, err := pob.DecodeURL("invalid-url-without-slash")
	if err == nil {
		t.Fatal("expected error for invalid URL without slash, got nil")
	}
}

func TestDecodeURL_ValidURL(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Use an actual pobb.in URL to verify the HTTP fetch logic
	code, err := pob.DecodeURL("https://pobb.in/a5EbXpgyat0q")
	if err != nil {
		t.Fatalf("DecodeURL() error = %v", err)
	}
	if len(code) == 0 {
		t.Error("DecodeURL() returned empty code")
	}

	// Ensure the returned text is somewhat valid (contains base64/zlib payload or at least some length)
	if !strings.HasPrefix(code, "eN") && len(code) < 50 {
		t.Errorf("DecodeURL() returned unexpectedly short or invalid code: %v", code)
	}
}
