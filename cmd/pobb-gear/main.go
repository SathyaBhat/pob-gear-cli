package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/sathyabhat/pobb-gear/internal/formatter"
	"github.com/sathyabhat/pobb-gear/internal/gear"
	"github.com/sathyabhat/pobb-gear/internal/pob"
)

const usage = `pobb-gear – display Path of Building gear in a copy-friendly table.

Usage:
  pobb-gear -code <POB_CODE>
  pobb-gear -file <path/to/code.txt>
  pobb-gear -url <pobb.in URL>
  pobb-gear <POB_CODE>

Flags:
`

func main() {
	var code string
	var file string
	var url string
	var setFlag int
	flag.StringVar(&code, "code", "", "Path of Building share code")
	flag.StringVar(&file, "file", "", "Path to a file containing the PoB share code")
	flag.StringVar(&url, "url", "", "URL to a pobb.in build")
	flag.IntVar(&setFlag, "set", 0, "Item set number to display (1-based); prompts if omitted and multiple sets exist)")
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, usage)
		flag.PrintDefaults()
	}
	flag.Parse()

	// Read code from file if -file was given
	if file != "" {
		raw, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading file %q: %v\n", file, err)
			os.Exit(1)
		}
		code = strings.TrimSpace(string(raw))
	}

	// Read code from URL if -url was given
	if url != "" {
		var err error
		code, err = pob.DecodeURL(url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error decoding URL %q: %v\n", url, err)
			os.Exit(1)
		}
	}

	// Allow the code as a positional argument too
	if code == "" && flag.NArg() > 0 {
		code = flag.Arg(0)
	}

	if code == "" {
		fmt.Fprintln(os.Stderr, "error: no PoB code provided")
		flag.Usage()
		os.Exit(1)
	}

	build, err := pob.Decode(code)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error decoding PoB code: %v\n", err)
		os.Exit(1)
	}

	itemSetID := chooseItemSet(build, setFlag)

	items, err := gear.Extract(build, itemSetID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error extracting gear: %v\n", err)
		os.Exit(1)
	}

	if len(items) == 0 {
		fmt.Fprintln(os.Stderr, "no equipped items found in build")
		os.Exit(0)
	}

	formatter.WriteTable(os.Stdout, items)
}

// chooseItemSet returns the item set ID to use. If setFlag > 0 it is used
// directly (1-based index into build.Items.ItemSets). If there is more than
// one item set and setFlag is 0, the user is prompted interactively. Otherwise
// the build's active item set is returned.
func chooseItemSet(build *pob.Build, setFlag int) string {
	sets := build.Items.ItemSets
	if len(sets) == 0 {
		return ""
	}
	if len(sets) == 1 {
		return sets[0].ID
	}

	// Resolve a flag-supplied index without prompting.
	if setFlag > 0 {
		if setFlag > len(sets) {
			fmt.Fprintf(os.Stderr, "warning: -set %d out of range (%d sets); using active set\n", setFlag, len(sets))
			return build.Items.ActiveItemSet
		}
		return sets[setFlag-1].ID
	}

	// Multiple sets: prompt the user.
	activeID := build.Items.ActiveItemSet
	fmt.Fprintln(os.Stderr, "Multiple item sets found:")
	defaultIdx := 1
	for i, s := range sets {
		title := s.Title
		if title == "" {
			title = fmt.Sprintf("Set %s", s.ID)
		}
		marker := "  "
		if s.ID == activeID {
			marker = "* "
			defaultIdx = i + 1
		}
		fmt.Fprintf(os.Stderr, "  %s%d. %s\n", marker, i+1, title)
	}
	fmt.Fprintf(os.Stderr, "Select item set [%d]: ", defaultIdx)

	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return sets[defaultIdx-1].ID
	}
	n, err := strconv.Atoi(line)
	if err != nil || n < 1 || n > len(sets) {
		fmt.Fprintln(os.Stderr, "invalid selection; using active set")
		return activeID
	}
	return sets[n-1].ID
}
