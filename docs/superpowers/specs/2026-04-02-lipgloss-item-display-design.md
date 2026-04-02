# Design: lipgloss-powered item display

**Date:** 2026-04-02  
**Status:** Approved

## Overview

Replace the plain-text item card renderer in `internal/formatter/table.go` with one that uses `charmbracelet/lipgloss` for ANSI-coloured, Unicode-bordered output. The goal is to make gear cards more scannable — especially when comparing equipment requirements across Act 1–10, Midgame, and Endgame item sets.

## Library

**`github.com/charmbracelet/lipgloss`**

- One external dependency, no transitive deps
- Automatic colour degradation: honours `NO_COLOR` env var and `TERM=dumb`; falls back to plain text without any code changes
- Handles ANSI escape sequences correctly across macOS, Linux, and Windows Terminal

## Styled Elements

| Element | Style |
|---|---|
| Slot header | Cyan `┏━━━ SLOT NAME ━━━━━━━━━━━━━━━━━━┓` top border; no bottom border |
| Rarity name | PoE colour conventions (see palette below) |
| Item name | Same colour as rarity |
| Socket letters | R=red `#EF5350`, G=green `#66BB6A`, B=blue `#90CAF9`, W=white `#F5F5F5`, A=grey `#78909C` |
| Socket links | `━` character between linked sockets; space between unlinked groups |
| `(implicit)` prefix | Muted purple `#9575CD` |
| Implicit mod text | Dimmed purple `#B39DDB` |
| Everything else | Plain text (requirements, explicit mods, Corrupted, Mirrored flags, dividers) |

### Rarity colour palette

| Rarity | Colour | Hex |
|---|---|---|
| Normal | White | `#CCCCCC` |
| Magic | Blue | `#5882FA` |
| Rare | Yellow | `#FFFF77` |
| Unique | Brown-gold | `#AF6025` |
| Relic | Green | `#82AD6A` |

## Architecture

Only `internal/formatter/table.go` changes. No other package is touched.

- lipgloss `Style` values are declared as **package-level vars** (compiled once at startup, not per-call)
- `WriteTable(w io.Writer, items []gear.EquippedItem)` signature is unchanged
- `slotHeader(slot string) string` is replaced with a lipgloss-rendered string using a top-border style
- `writeCard` applies colour styles when writing rarity, name, sockets, and implicit mods
- The `SocketString()` method on `ParsedItem` stays as-is; the formatter wraps each character with its colour style when rendering

## Testing

Existing tests in `internal/formatter/table_test.go` check for content strings (e.g. `"Shavronne's Wrappings"`, `"Corrupted"`, `"(implicit)"`), not ANSI codes. They continue to pass because:

1. lipgloss strips ANSI codes when the writer is not a TTY — `strings.Builder` is not a TTY, so test output is plain text
2. No test assertions need to change

If lipgloss does not auto-strip in `strings.Builder` context, a `lipgloss.SetColorProfile(termenv.Ascii)` call in `TestMain` provides the safety valve.

## Out of scope

- Requirements highlighting (e.g. red if level too high) — not requested
- Corrupted/Mirrored colour treatment — not requested
- Explicit mod colouring — not requested
- Any changes outside `internal/formatter/`
