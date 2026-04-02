# lipgloss Item Display Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the plain-text item card renderer with one that uses `charmbracelet/lipgloss` for coloured, Unicode-bordered terminal output.

**Architecture:** All changes are confined to `internal/formatter/table.go`. Package-level `lipgloss.Style` vars are compiled once at startup and applied per-card. `WriteTable`'s `io.Writer` signature is unchanged; socket rendering moves from calling `it.SocketString()` (dashes) to a new formatter-local `colouredSocketString` helper (coloured letters, `━` links).

**Tech Stack:** `github.com/charmbracelet/lipgloss` (one external dep, no transitive deps; respects `NO_COLOR` env var automatically).

---

## File Map

| File | Change |
|---|---|
| `go.mod` / `go.sum` | Add lipgloss dependency |
| `internal/formatter/table.go` | All styling changes — styles, slot header, rarity colour, socket colour, implicit colour |
| `internal/formatter/table_test.go` | Add `TestMain` to disable colours; update two assertions that break due to design changes |

---

### Task 1: Add the lipgloss dependency

**Files:**
- Modify: `go.mod`, `go.sum` (auto-generated)

- [ ] **Step 1: Fetch lipgloss**

```bash
cd /home/sathyabhat/code/pobb-gear
go get github.com/charmbracelet/lipgloss@latest
```

Expected: `go.mod` gains a `require github.com/charmbracelet/lipgloss vX.Y.Z` line; `go.sum` gains matching entries. No compilation errors.

- [ ] **Step 2: Verify the project still builds**

```bash
make build
```

Expected: `./bin/pobb-gear` produced with exit code 0.

- [ ] **Step 3: Verify tests still pass**

```bash
make test
```

Expected: All packages OK.

- [ ] **Step 4: Commit**

```bash
git add go.mod go.sum
git commit -m "chore: add charmbracelet/lipgloss dependency"
```

---

### Task 2: Disable colours in tests and fix the two breaking assertions

The design changes two things that existing tests assert on:
1. Slot headers move to uppercase (`"BODY ARMOUR"` not `"Body Armour"`)
2. Socket links change from `-` to `━`

We also need `NO_COLOR=1` in `TestMain` so lipgloss strips ANSI codes in test output — otherwise `strings.Contains` checks won't find plain text inside escape sequences.

**Files:**
- Modify: `internal/formatter/table_test.go`

- [ ] **Step 1: Add `TestMain` and fix the two assertions**

Replace the top of `internal/formatter/table_test.go` (the import block and first few lines) with the version below. The rest of the file is unchanged.

```go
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
```

Then update the two broken assertions in the same file:

**`TestWriteTable_ContainsSockets`** — change `"B-B-B-B-B-B"` to `"B━B━B━B━B━B"` (Unicode heavy horizontal `━`, U+2501):

```go
if !strings.Contains(out, "B━B━B━B━B━B") {
    t.Errorf("output missing socket string: %s", out)
}
```

**`TestWriteTable_ContainsSlotName`** — slot headers are now uppercase:

```go
if !strings.Contains(out, "BODY ARMOUR") {
    t.Errorf("output missing slot name: %s", out)
}
```

**`TestWriteTable_MultipleItems`** — both slot checks go uppercase:

```go
if !strings.Contains(out, "HELMET") {
    t.Error("missing Helmet slot")
}
if !strings.Contains(out, "BODY ARMOUR") {
    t.Error("missing Body Armour slot")
}
```

- [ ] **Step 2: Run the tests — they should FAIL (implementation not written yet)**

```bash
go test ./internal/formatter/ -v
```

Expected: failures on `TestWriteTable_ContainsSockets`, `TestWriteTable_ContainsSlotName`, `TestWriteTable_MultipleItems` because the formatter hasn't changed yet. All other tests should still pass.

- [ ] **Step 3: Commit the test changes**

```bash
git add internal/formatter/table_test.go
git commit -m "test(formatter): update assertions for lipgloss design changes"
```

---

### Task 3: Define package-level styles and rewrite `slotHeader`

**Files:**
- Modify: `internal/formatter/table.go`

- [ ] **Step 1: Replace `table.go` with the version below**

This adds the `lipgloss` import, all package-level style vars, and rewrites `slotHeader`. Nothing else changes yet.

```go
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
	styleSocketR = lipgloss.NewStyle().Foreground(lipgloss.Color("#EF5350"))
	styleSocketG = lipgloss.NewStyle().Foreground(lipgloss.Color("#66BB6A"))
	styleSocketB = lipgloss.NewStyle().Foreground(lipgloss.Color("#90CAF9"))
	styleSocketW = lipgloss.NewStyle().Foreground(lipgloss.Color("#F5F5F5"))
	styleSocketA = lipgloss.NewStyle().Foreground(lipgloss.Color("#78909C"))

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
		return lipgloss.NewStyle()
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
```

- [ ] **Step 2: Run the formatter tests**

```bash
go test ./internal/formatter/ -v
```

Expected: all tests pass, including the three that were failing after Task 2.

- [ ] **Step 3: Run all tests**

```bash
make test
```

Expected: all packages OK.

- [ ] **Step 4: Build and do a quick smoke test**

```bash
make build
./bin/pobb-gear -file build.txt 2>/dev/null | head -30
```

Expected: coloured output with `┏━━━ HELMET ━━━...┓` headers, yellow Rare names, coloured socket letters. (Requires `build.txt` with a valid PoB code.)

- [ ] **Step 5: Run vet and fmt**

```bash
make vet
make fmt
```

Expected: no issues.

- [ ] **Step 6: Commit**

```bash
git add internal/formatter/table.go
git commit -m "feat(formatter): lipgloss colours — rarity, sockets, implicits, slot headers"
```

---

## Post-Implementation Checklist

- [ ] `make test` passes
- [ ] `make vet` passes
- [ ] `make fmt` produces no diffs
- [ ] Live output shows coloured slot headers, rarity names, socket letters, and implicit mods
- [ ] Output degrades to plain text when `NO_COLOR=1` is set
