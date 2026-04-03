// Package parser parses the raw item text stored inside a PoB <Item> element
// into a structured ParsedItem.
package parser

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Rarity represents the item rarity.
type Rarity int

const (
	RarityNormal Rarity = iota
	RarityMagic
	RarityRare
	RarityUnique
	RarityRelic
)

func (r Rarity) String() string {
	switch r {
	case RarityNormal:
		return "Normal"
	case RarityMagic:
		return "Magic"
	case RarityRare:
		return "Rare"
	case RarityUnique:
		return "Unique"
	case RarityRelic:
		return "Relic"
	default:
		return "Unknown"
	}
}

// Socket represents one socket on an item.
type Socket struct {
	Color string // R, G, B, W, A
	Group int    // sockets with the same group are linked
}

// Requirements holds the stat requirements for an item.
type Requirements struct {
	Level int
	Str   int
	Dex   int
	Int   int
}

// ParsedItem holds the structured data extracted from a raw PoB item text block.
type ParsedItem struct {
	Name         string
	BaseType     string
	Rarity       Rarity
	Sockets      []Socket
	Requirements Requirements
	ItemLevel    int
	Implicits    []string
	Explicits    []string
	Influences   []string
	Corrupted    bool
	Mirrored     bool
}

// modPrefixRe strips PoB-specific tags like {crafted}, {range:0.5}, {variant:1,2} etc.
var modPrefixRe = regexp.MustCompile(`^\{[^}]*\}`)

// variantTagRe extracts the variant list from a leading {variant:N,M,...} tag.
var variantTagRe = regexp.MustCompile(`^\{variant:([^}]+)\}`)

// isVariantActive reports whether a raw mod line should be shown for the given
// selected variant. Lines with no {variant:...} tag are always active.
// selectedVariant <= 0 means no filtering (show everything).
func isVariantActive(line string, selectedVariant int) bool {
	if selectedVariant <= 0 {
		return true
	}
	m := variantTagRe.FindStringSubmatch(line)
	if m == nil {
		return true
	}
	for _, part := range strings.Split(m[1], ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && n == selectedVariant {
			return true
		}
	}
	return false
}

// cleanMod removes all leading PoB tag prefixes from a mod line.
func cleanMod(line string) string {
	for modPrefixRe.MatchString(line) {
		line = modPrefixRe.ReplaceAllString(line, "")
	}
	return strings.TrimSpace(line)
}

// ParseItem parses the raw item text stored in a PoB <Item> element.
func ParseItem(raw string) (*ParsedItem, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("empty item text")
	}

	// Split into sections divided by "--------"
	sections := strings.Split(raw, "--------")
	for i, s := range sections {
		sections[i] = strings.TrimSpace(s)
	}

	if len(sections) == 0 {
		return nil, fmt.Errorf("no sections found in item text")
	}

	item := &ParsedItem{}

	// --- Section 0: Rarity and Name ---
	headerLines := nonEmpty(strings.Split(sections[0], "\n"))
	if err := parseHeader(item, headerLines); err != nil {
		return nil, fmt.Errorf("parse header: %w", err)
	}

	// --- Remaining sections ---
	implicitCount := -1
	implicitsDone := false
	implicitLinesTotal := 0 // counts all implicit-budget lines including filtered variants
	selectedVariant := 0    // 0 = no filtering

	// Process all sections. Items stored in PoB's flat format have no "--------"
	// separators, so everything lives in sections[0]. Sectioned (clipboard) format
	// items work identically since sections[0] only contains Rarity/Name/BaseType
	// which are either handled by the rarity case or skipped below.
	for _, section := range sections {
		lines := nonEmpty(strings.Split(section, "\n"))
		if len(lines) == 0 {
			continue
		}

		for _, line := range lines {
			lower := strings.ToLower(line)

			switch {
			case strings.HasPrefix(lower, "rarity:"):
				// already handled in header; skip

			case strings.HasPrefix(lower, "sockets:"):
				item.Sockets = parseSockets(strings.TrimSpace(line[len("sockets:"):]))

			case strings.HasPrefix(lower, "levelreq:"):
				item.Requirements.Level, _ = strconv.Atoi(strings.TrimSpace(line[len("levelreq:"):]))

			case strings.HasPrefix(strings.ToLower(line), "requires level"):
				val := strings.TrimSpace(line[len("requires level"):])
				item.Requirements.Level, _ = strconv.Atoi(val)

			case strings.HasPrefix(lower, "str:"):
				item.Requirements.Str, _ = strconv.Atoi(strings.TrimSpace(line[len("str:"):]))

			case strings.HasPrefix(lower, "dex:"):
				item.Requirements.Dex, _ = strconv.Atoi(strings.TrimSpace(line[len("dex:"):]))

			case strings.HasPrefix(lower, "int:"):
				item.Requirements.Int, _ = strconv.Atoi(strings.TrimSpace(line[len("int:"):]))

			case strings.HasPrefix(lower, "item level:"):
				item.ItemLevel, _ = strconv.Atoi(strings.TrimSpace(line[len("item level:"):]))

			case strings.HasPrefix(lower, "implicits:"):
				n, _ := strconv.Atoi(strings.TrimSpace(line[len("implicits:"):]))
				implicitCount = n
				implicitsDone = false
				implicitLinesTotal = 0

			case strings.HasPrefix(lower, "selected variant:"):
				selectedVariant, _ = strconv.Atoi(strings.TrimSpace(line[len("selected variant:"):]))

			case lower == "corrupted":
				item.Corrupted = true

			case lower == "mirrored":
				item.Mirrored = true

			case isInfluenceLine(line):
				item.Influences = append(item.Influences, line)

			default:
				// Skip PoB-only header/meta lines that aren't mods
				if isPoBMeta(line) {
					continue
				}
				// Collect implicit/explicit mods
				active := isVariantActive(line, selectedVariant)
				cleaned := cleanMod(line)
				if cleaned == "" {
					continue
				}
				switch {
				case implicitCount == -1:
					// Implicits: declaration not yet seen; skip — these are header
					// or stat lines that appear before mods in the flat item format.
				case implicitCount > 0 && !implicitsDone:
					// Count every variant line against the implicit budget so that
					// multi-variant implicits (e.g. Implicits: 3 for three variant
					// lines of the same stat) are exhausted correctly.
					implicitLinesTotal++
					if implicitLinesTotal >= implicitCount {
						implicitsDone = true
					}
					if active {
						item.Implicits = append(item.Implicits, cleaned)
					}
				default:
					// implicitCount == 0 or implicitsDone: collect as explicit
					if active {
						item.Explicits = append(item.Explicits, cleaned)
					}
				}
			}
		}
	}

	return item, nil
}

func parseHeader(item *ParsedItem, lines []string) error {
	if len(lines) == 0 {
		return fmt.Errorf("empty header")
	}
	for _, line := range lines {
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "rarity:") {
			rarityStr := strings.TrimSpace(line[len("rarity:"):])
			switch strings.ToUpper(rarityStr) {
			case "NORMAL":
				item.Rarity = RarityNormal
			case "MAGIC":
				item.Rarity = RarityMagic
			case "RARE":
				item.Rarity = RarityRare
			case "UNIQUE":
				item.Rarity = RarityUnique
			case "RELIC":
				item.Rarity = RarityRelic
			}
		}
	}

	// Name lines: for Rare/Unique: line1 = custom name, line2 = base type
	// For Magic/Normal: the name IS the base type
	nameLines := []string{}
	for _, l := range lines {
		if !strings.HasPrefix(strings.ToLower(l), "rarity:") {
			nameLines = append(nameLines, l)
		}
	}

	switch item.Rarity {
	case RarityRare, RarityUnique:
		if len(nameLines) >= 1 {
			item.Name = nameLines[0]
		}
		if len(nameLines) >= 2 {
			item.BaseType = nameLines[1]
		} else {
			item.BaseType = item.Name
		}
	default:
		if len(nameLines) >= 1 {
			item.Name = nameLines[0]
			item.BaseType = nameLines[0]
		}
	}
	return nil
}

// parseSockets converts "R-G-B R" into a slice of Socket.
func parseSockets(s string) []Socket {
	var sockets []Socket
	group := 0
	for _, ch := range s {
		switch ch {
		case 'R', 'G', 'B', 'W', 'A':
			sockets = append(sockets, Socket{Color: string(ch), Group: group})
		case ' ':
			group++
		}
	}
	return sockets
}

var influences = map[string]bool{
	"shaper item": true, "elder item": true,
	"crusader item": true, "hunter item": true,
	"warlord item": true, "redeemer item": true,
}

func isInfluenceLine(line string) bool {
	return influences[strings.ToLower(strings.TrimSpace(line))]
}

// isPoBMeta returns true for lines that are PoB internal metadata or
// item stat lines (quality, armour, evasion, etc.) that are not mods.
var pobMetaPrefixes = []string{
	"quality:", "armour:", "evasion:", "energy shield:", "ward:",
	"chance to block:", "physical damage:", "elemental damage:",
	"critical strike chance:", "attacks per second:", "weapon range:",
	"crafted:", "prefix:", "suffix:", "catalyst:", "catalystquality:",
	"variant:", "selected variant:", "has alt variant:", "selected alt variant:",
	"unreleased:", "cluster jewel skill:", "cluster jewel node count:",
	"talisman tier:", "radius:", "limited to:",
	"league:", "unique id:",
	"split", "fractured item", "synthesised item", "shaper item",
	"elder item", "crusader item", "hunter item", "warlord item", "redeemer item",
}

func isPoBMeta(line string) bool {
	lower := strings.ToLower(strings.TrimSpace(line))
	for _, p := range pobMetaPrefixes {
		if strings.HasPrefix(lower, p) || lower == p {
			return true
		}
	}
	return false
}

func nonEmpty(lines []string) []string {
	var out []string
	for _, l := range lines {
		if t := strings.TrimSpace(l); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// LinkCount returns the maximum number of linked sockets on the item.
func (p *ParsedItem) LinkCount() int {
	if len(p.Sockets) == 0 {
		return 0
	}
	groupCount := map[int]int{}
	for _, s := range p.Sockets {
		groupCount[s.Group]++
	}
	max := 0
	for _, c := range groupCount {
		if c > max {
			max = c
		}
	}
	return max
}

// SocketString returns a human-readable socket/link string like "R-G-B R".
func (p *ParsedItem) SocketString() string {
	if len(p.Sockets) == 0 {
		return ""
	}
	var sb strings.Builder
	prev := p.Sockets[0]
	sb.WriteString(prev.Color)
	for _, s := range p.Sockets[1:] {
		if s.Group == prev.Group {
			sb.WriteString("-")
		} else {
			sb.WriteString(" ")
		}
		sb.WriteString(s.Color)
		prev = s
	}
	return sb.String()
}

// Display returns a short label: "Name (Base Type)" for rare/unique, else just the name.
func (p *ParsedItem) Display() string {
	if p.Rarity == RarityRare || p.Rarity == RarityUnique {
		if p.BaseType != "" && p.BaseType != p.Name {
			return fmt.Sprintf("%s (%s)", p.Name, p.BaseType)
		}
	}
	return p.Name
}

// ReqString returns a compact requirements string, e.g. "Lv65 Str100 Dex50".
func (p *ParsedItem) ReqString() string {
	var parts []string
	if p.Requirements.Level > 0 {
		parts = append(parts, fmt.Sprintf("Lv%d", p.Requirements.Level))
	}
	if p.Requirements.Str > 0 {
		parts = append(parts, fmt.Sprintf("Str%d", p.Requirements.Str))
	}
	if p.Requirements.Dex > 0 {
		parts = append(parts, fmt.Sprintf("Dex%d", p.Requirements.Dex))
	}
	if p.Requirements.Int > 0 {
		parts = append(parts, fmt.Sprintf("Int%d", p.Requirements.Int))
	}
	return strings.Join(parts, " ")
}
