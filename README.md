# pobb-gear

A CLI tool that decodes a [Path of Building Community](https://github.com/PathOfBuildingCommunity/PathOfBuilding) share code or Path of Building Bin (pobb.in) links and prints the build's equipped gear in a clean, copy-friendly table.

## Features

- Decodes PoB share codes (URL-safe base64 + zlib-compressed XML)
- Displays equipped items in slot order (Helmet → Body Armour → Gloves → Boots → Weapons → Jewellery → Flasks)
- Shows item name, base type, rarity, item level, socket/link layout, stat requirements, and all affixes
- Strips PoB-internal tags (`{crafted}`, `{range:…}`, `{variant:…}`) from mod lines
- Filters mods by the item's selected variant (e.g. PoE 1 vs PoE 2 stats)
- Marks implicit mods with `(implicit)`, separates them from explicit mods with a divider
- Marks corrupted and mirrored items
- Prompts interactively when a build has multiple item sets (e.g. Act 1-10, Midgame, Endgame)

<img width="1502" height="1832" alt="image" src="https://github.com/user-attachments/assets/6a69b8fb-adf1-4099-b481-463724162193" />


## Requirements

- Go 1.21 or later

## Installation

### From source

```bash
git clone https://github.com/sathyabhat/pobb-gear
cd pobb-gear
make install
```

The binary is installed to `$(go env GOPATH)/bin/pobb-gear`.

### Build locally

```bash
make build
# binary placed at ./bin/pobb-gear
```

## Usage

```
pobb-gear -code <POB_CODE>
pobb-gear -file <path/to/code.txt>
pobb-gear -url <pobb.in URL>
# or pass the code as a positional argument
pobb-gear <POB_CODE>
```

### Item set selection

When a build has multiple item sets, `pobb-gear` prompts you to choose one before displaying gear. The active set is marked with `*` and selected by default:

```
Multiple item sets found:
    1. Act 1-10
    2. Midgame
  * 3. Endgame
Select item set [3]:
```

Use `-set N` to skip the prompt and select by 1-based index directly.

### Flags

| Flag | Description |
|------|-------------|
| `-code` | Path of Building share code (inline) |
| `-file` | Path to a plain text file containing the share code |
| `-url` | URL to a pobb.in build |
| `-set N` | Select item set by 1-based index without prompting |

## Project structure

```
.
├── cmd/
│   └── pobb-gear/       # CLI entry point
│       └── main.go
├── internal/
│   ├── pob/             # PoB code decoder + XML types
│   ├── parser/          # Item text parser
│   ├── gear/            # Gear extractor (slot → ParsedItem)
│   └── formatter/       # Plain-text table renderer
├── Makefile
└── go.mod
```

## Development

```bash
make test          # run all tests
make test-verbose  # run tests with verbose output
make test-cover    # generate HTML coverage report
make vet           # run go vet
make fmt           # format source files
make lint          # run golangci-lint (requires separate install)
make clean         # remove build artefacts
make help          # list all targets
```

## How it works

A PoB share code is produced by:

1. Serialising the build to XML
2. Compressing with zlib/deflate
3. Encoding with URL-safe base64 (`+` → `-`, `/` → `_`)

`pobb-gear` reverses those steps, walks the `<Items>` section of the XML, and parses each item's raw tooltip text into structured data.

## License

MIT
