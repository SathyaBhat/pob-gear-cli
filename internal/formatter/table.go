// Package formatter renders equipped gear as a plain-text table.
package formatter

import (
	"fmt"
	"io"
	"strings"

	"github.com/sathyabhat/pobb-gear/internal/gear"
	"github.com/sathyabhat/pobb-gear/internal/parser"
)

const displayWidth = 80

// WriteTable writes a human-readable gear listing to w.
// Each item is rendered as a card: a slot-header line, a name line, a meta
// line (rarity · sockets · requirements), then implicits and explicits
// separated by a divider.
func WriteTable(w io.Writer, items []gear.EquippedItem) {
	for _, ei := range items {
		writeCard(w, ei)
	}
	fmt.Fprintln(w, strings.Repeat("-", displayWidth))
}

func writeCard(w io.Writer, ei gear.EquippedItem) {
	// Slot header: "--- Slot Name ---...---"
	fmt.Fprintln(w, slotHeader(ei.Slot))

	it := ei.Item

	// Item name
	fmt.Fprintf(w, "  %s\n", it.Display())

	// Meta line: rarity · sockets · requirements
	fmt.Fprintf(w, "  %s\n", metaLine(it))

	// Implicits
	for _, m := range it.Implicits {
		fmt.Fprintf(w, "  (implicit) %s\n", m)
	}

	// Divider between implicits and explicits (only when both are present)
	if len(it.Implicits) > 0 && (len(it.Explicits) > 0 || it.Corrupted || it.Mirrored) {
		fmt.Fprintf(w, "  %s\n", strings.Repeat("-", displayWidth-4))
	}

	// Explicits
	for _, m := range it.Explicits {
		fmt.Fprintf(w, "  %s\n", m)
	}

	if it.Corrupted {
		fmt.Fprintf(w, "  Corrupted\n")
	}
	if it.Mirrored {
		fmt.Fprintf(w, "  Mirrored\n")
	}
}

func slotHeader(slot string) string {
	prefix := "--- " + slot + " "
	pad := displayWidth - len(prefix)
	if pad < 0 {
		pad = 0
	}
	return prefix + strings.Repeat("-", pad)
}

func metaLine(it *parser.ParsedItem) string {
	var parts []string
	parts = append(parts, it.Rarity.String())
	if it.ItemLevel > 0 {
		parts = append(parts, fmt.Sprintf("iLv%d", it.ItemLevel))
	}
	if s := it.SocketString(); s != "" {
		parts = append(parts, s)
	}
	if r := it.ReqString(); r != "" {
		parts = append(parts, r)
	}
	return strings.Join(parts, " · ")
}
