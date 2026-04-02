// Package formatter renders equipped gear as a plain-text table.
package formatter

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/sathyabhat/pobb-gear/internal/gear"
	"github.com/sathyabhat/pobb-gear/internal/parser"
)

const displayWidth = 80

// --- lipgloss styles (compiled once at package init) ---

var (
	// Slot header border — cyan
	styleHeader = lipgloss.NewStyle().Foreground(lipgloss.Color("#4DD0E1"))

	// Rarity colours matching PoE conventions
	styleNormal = lipgloss.NewStyle().Foreground(lipgloss.Color("#CCCCCC"))
	styleMagic  = lipgloss.NewStyle().Foreground(lipgloss.Color("#5882FA"))
	styleRare   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFF77"))
	styleUnique = lipgloss.NewStyle().Foreground(lipgloss.Color("#AF6025"))
	styleRelic  = lipgloss.NewStyle().Foreground(lipgloss.Color("#82AD6A"))

	// Socket colours
	styleSocketR       = lipgloss.NewStyle().Foreground(lipgloss.Color("#EF5350"))
	styleSocketG       = lipgloss.NewStyle().Foreground(lipgloss.Color("#66BB6A"))
	styleSocketB       = lipgloss.NewStyle().Foreground(lipgloss.Color("#90CAF9"))
	styleSocketW       = lipgloss.NewStyle().Foreground(lipgloss.Color("#F5F5F5"))
	styleSocketA       = lipgloss.NewStyle().Foreground(lipgloss.Color("#78909C"))
	styleSocketDefault = lipgloss.NewStyle()

	// Implicit mods
	styleImplicitLabel = lipgloss.NewStyle().Foreground(lipgloss.Color("#9575CD"))
	styleImplicitMod   = lipgloss.NewStyle().Foreground(lipgloss.Color("#B39DDB"))
)

// WriteTable writes a human-readable gear listing to w.
func WriteTable(w io.Writer, items []gear.EquippedItem) {
	for _, ei := range items {
		writeCard(w, ei)
	}
	fmt.Fprintln(w, styleHeader.Render(strings.Repeat("━", displayWidth)))
}

func writeCard(w io.Writer, ei gear.EquippedItem) {
	fmt.Fprintln(w, slotHeader(ei.Slot))

	it := ei.Item

	fmt.Fprintf(w, "  %s\n", rarityStyle(it.Rarity).Render(it.Display()))
	fmt.Fprintf(w, "  %s\n", metaLine(it))

	for _, m := range it.Implicits {
		fmt.Fprintf(w, "  %s %s\n",
			styleImplicitLabel.Render("(implicit)"),
			styleImplicitMod.Render(m),
		)
	}

	if len(it.Implicits) > 0 && (len(it.Explicits) > 0 || it.Corrupted || it.Mirrored) {
		fmt.Fprintf(w, "  %s\n", strings.Repeat("-", displayWidth-4))
	}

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
	// "┏━━━ SLOT NAME ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓"
	prefix := "┏━━━ " + strings.ToUpper(slot) + " "
	// Use rune count: ━ is a single terminal column
	padLen := displayWidth - len([]rune(prefix)) - 1
	if padLen < 1 {
		padLen = 1
	}
	return styleHeader.Render(prefix + strings.Repeat("━", padLen) + "┓")
}

// rarityStyle returns the lipgloss style for a given rarity.
func rarityStyle(r parser.Rarity) lipgloss.Style {
	switch r {
	case parser.RarityMagic:
		return styleMagic
	case parser.RarityRare:
		return styleRare
	case parser.RarityUnique:
		return styleUnique
	case parser.RarityRelic:
		return styleRelic
	default:
		return styleNormal
	}
}

// colouredSocketString renders sockets with per-colour ANSI styles.
// Linked sockets are joined with ━; unlinked groups are separated by a space.
func colouredSocketString(sockets []parser.Socket) string {
	if len(sockets) == 0 {
		return ""
	}
	var sb strings.Builder
	prev := sockets[0]
	sb.WriteString(socketStyle(prev.Color).Render(prev.Color))
	for _, s := range sockets[1:] {
		if s.Group == prev.Group {
			sb.WriteString("━")
		} else {
			sb.WriteString(" ")
		}
		sb.WriteString(socketStyle(s.Color).Render(s.Color))
		prev = s
	}
	return sb.String()
}

// socketStyle returns the lipgloss style for a socket colour letter.
func socketStyle(color string) lipgloss.Style {
	switch color {
	case "R":
		return styleSocketR
	case "G":
		return styleSocketG
	case "B":
		return styleSocketB
	case "W":
		return styleSocketW
	case "A":
		return styleSocketA
	default:
		return styleSocketDefault
	}
}

func metaLine(it *parser.ParsedItem) string {
	var parts []string
	parts = append(parts, rarityStyle(it.Rarity).Render(it.Rarity.String()))
	if it.ItemLevel > 0 {
		parts = append(parts, fmt.Sprintf("iLv%d", it.ItemLevel))
	}
	if len(it.Sockets) > 0 {
		parts = append(parts, colouredSocketString(it.Sockets))
	}
	if r := it.ReqString(); r != "" {
		parts = append(parts, r)
	}
	return strings.Join(parts, " · ")
}
