# pobb-gear

A CLI tool that decodes a [Path of Building Community](https://github.com/PathOfBuildingCommunity/PathOfBuilding) share code and prints the build's equipped gear in a clean, copy-friendly table.

## Features

- Decodes PoB share codes (URL-safe base64 + zlib-compressed XML)
- Displays equipped items in slot order (Helmet → Body Armour → Gloves → Boots → Weapons → Jewellery → Flasks)
- Shows item name, base type, socket/link layout, stat requirements, and all affixes
- Strips PoB-internal tags (`{crafted}`, `{range:…}`, `{variant:…}`) from mod lines
- Marks implicit mods, corrupted items, and influenced items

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
# or pass the code as a positional argument
pobb-gear <POB_CODE>
```

### Example

```
$ pobb-gear -code <your PoB share code>

----------------------------------------------------------------------------------------------------
SLOT            ITEM                                      SOCKETS        REQUIREMENTS
----------------------------------------------------------------------------------------------------
Helmet          Gloom Visor (Bone Circlet)                B-R G          Lv30 Str25 Dex15
                  (implicit) +(20-30) to maximum Energy Shield
                  +80 to maximum Life
                  +35% to Cold Resistance

Body Armour     Shavronne's Wrappings (Occultist's Vest)  B-B-B-B-B-B    Lv62
                  +(1-4) to Level of Socketed Gems
                  Socketed Gems are Supported by Level 30 Blasphemy
                  Corrupted

----------------------------------------------------------------------------------------------------
```

### Flags

| Flag | Description |
|------|-------------|
| `-code` | Path of Building share code (inline) |
| `-file` | Path to a plain text file containing the share code |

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
