# AGENTS.md

## Quick Start

```bash
task build          # Build ucstat binary
task test
task lint           # golangci-lint
task generate       # Refresh Age/Name/Category/Block/Script/Norm tables (fetch UCD caches if missing)
task install        # stripped mkrel native → first writable of ~/.local/bin, ~/bin, /usr/local/bin
task clean          # Remove binary; keep UCD caches and tables.go
make test           # Same as task test
make install        # Same as task install
```

Makefile targets are thin shims that delegate to `task`. Prefer `task`
(Taskfile.dev). Consult https://taskfile.dev/agents when editing
`Taskfile.yaml`. `.taskrc.yml` enables `ENV_PRECEDENCE` so the Taskfile
`HOME` bounce can override a remapped shell `HOME`.

## Build System

- **Task (`Taskfile.yaml`)**: Real build system.
- **Task builtins first**: Prefer Task template builtins (`env`, `absPath`,
  `hasPrefix`, `OS`, special vars, sprig helpers) over `sh:` / host tools
  when editing the Taskfile. Use shell only when a builtin cannot express
  it; do not pull in interpreters (Python, …) the rest of the tree does
  not need. Keeps tasks portable across Task's shell and OSes. See
  https://taskfile.dev/agents and the templating reference.
- **VERSION**: Starts at `0.0.0` (PriorVersion / `post-v` watermark). First
  release bumps to `0.1.0` and tags `v0.1.0`.
- **BRANCH**: `fossil branch current` (overridable).
- **RELEASE_VERSION**: On `release` branch, prefer `v*` tag on current
  checkin, else `VERSION`.
- **LDFLAGS**: `PriorVersion` + `Branch`; on release also `Version` for
  clean `vX.Y.Z (Unicode N.M.P)` from `--version`.
- **Go**: `go 1.24` in `go.mod`. Use a newer Go only if something
  mission-critical requires it.
- **Lint**: `task lint` → `golangci-lint run`.

## Architecture

- Single Go module: `ucstat`
- Single static binary: `cmd/ucstat` (`CGO_ENABLED=0` for releases)
- CLI: `github.com/jessevdk/go-flags` (`--help` from struct tags)
- Logging: `log/slog` + `github.com/Marlliton/slogpretty` on TTY stderr
- Age: generated `internal/age/tables.go` from UCD DerivedAge.txt (neither file is committed)
- Name: generated `internal/name/tables.go` from UCD DerivedName.txt (neither file is committed)
- Category: generated `internal/category/tables.go` from UCD DerivedGeneralCategory.txt (neither file is committed)
- Block: generated `internal/block/tables.go` from UCD Blocks.txt + PropertyValueAliases.txt (none committed)
- Script: generated `internal/script/tables.go` from UCD Scripts.txt + PropertyValueAliases.txt (none committed)
- Norm: generated `internal/norm/tables.go` from UCD DerivedNormalizationProps.txt Quick_Check rows (neither committed)
- EAW: generated `internal/eaw/tables.go` from DerivedEastAsianWidth.txt (neither committed)
- Bidi: generated `internal/bidi/tables.go` from DerivedBidiClass.txt (neither committed)
- Numeric: generated `internal/numeric/tables.go` from DerivedNumericType.txt (neither committed)
- Emoji: generated `internal/emoji/tables.go` from emoji-data.txt (neither committed)
- Binprop: generated `internal/binprop/tables.go` from PropList.txt + DerivedCoreProperties.txt (none committed)

| Package | Purpose |
|---------|---------|
| `cmd/ucstat` | Main binary; detail/aggregate report + tabular/JSON |
| `internal/version` | Link-time SemVer / `BinaryBuildVersion` |
| `internal/scan` | BOM autodetect + UTF-8/16/32 rune streaming |
| `internal/age` | Age lookup + MaxAge + age histogram; codegen |
| `internal/name` | Name lookup; codegen |
| `internal/category` | General_Category lookup + histogram; codegen |
| `internal/block` | Block lookup + histogram; codegen |
| `internal/script` | Script lookup + histogram; codegen |
| `internal/norm` | Normalization Quick_Check + yes/no/maybe; codegen |
| `internal/eaw` | East_Asian_Width lookup + histogram; codegen |
| `internal/bidi` | Bidi_Class lookup + histogram; codegen |
| `internal/numeric` | Numeric_Type lookup + histogram; codegen |
| `internal/emoji` | UTS #51 emoji binary props; codegen |
| `internal/binprop` | Curated PropList / DerivedCoreProperties; codegen |
| `tools/` | `mkrel` |

## UCD data cache

- Paths (never commit):
  - `internal/age/DerivedAge.txt`, `internal/age/tables.go`
  - `internal/name/DerivedName.txt`, `internal/name/tables.go`
  - `internal/category/DerivedGeneralCategory.txt`, `internal/category/tables.go`
  - `internal/block/Blocks.txt`, `internal/block/PropertyValueAliases.txt`, `internal/block/tables.go`
  - `internal/script/Scripts.txt`, `internal/script/PropertyValueAliases.txt`, `internal/script/tables.go`
  - `internal/norm/DerivedNormalizationProps.txt`, `internal/norm/tables.go`
  - `internal/eaw/DerivedEastAsianWidth.txt`, `internal/eaw/tables.go`
  - `internal/bidi/DerivedBidiClass.txt`, `internal/bidi/tables.go`
  - `internal/numeric/DerivedNumericType.txt`, `internal/numeric/tables.go`
  - `internal/emoji/emoji-data.txt`, `internal/emoji/tables.go`
  - `internal/binprop/PropList.txt`, `internal/binprop/DerivedCoreProperties.txt`, `internal/binprop/tables.go`
- Covered by `.fossil-settings/ignore-glob` and `clean-glob` via `internal/*/tables.go` and `internal/*/*.txt`
- Fetch each UCD file only if missing:
  - DerivedAge → `https://www.unicode.org/Public/UNIDATA/DerivedAge.txt`
  - DerivedName → `https://www.unicode.org/Public/UCD/latest/ucd/extracted/DerivedName.txt`
  - DerivedGeneralCategory → `https://www.unicode.org/Public/UCD/latest/ucd/extracted/DerivedGeneralCategory.txt`
  - Blocks → `https://www.unicode.org/Public/UCD/latest/ucd/Blocks.txt`
  - Scripts → `https://www.unicode.org/Public/UCD/latest/ucd/Scripts.txt`
  - PropertyValueAliases (Block/Script short↔long) → `https://www.unicode.org/Public/UCD/latest/ucd/PropertyValueAliases.txt`
  - DerivedNormalizationProps → `https://www.unicode.org/Public/UCD/latest/ucd/DerivedNormalizationProps.txt`
  - DerivedEastAsianWidth → `https://www.unicode.org/Public/UCD/latest/ucd/extracted/DerivedEastAsianWidth.txt`
  - DerivedBidiClass → `https://www.unicode.org/Public/UCD/latest/ucd/extracted/DerivedBidiClass.txt`
  - DerivedNumericType → `https://www.unicode.org/Public/UCD/latest/ucd/extracted/DerivedNumericType.txt`
  - emoji-data → `https://www.unicode.org/Public/UCD/latest/ucd/emoji/emoji-data.txt`
  - PropList → `https://www.unicode.org/Public/UCD/latest/ucd/PropList.txt`
  - DerivedCoreProperties → `https://www.unicode.org/Public/UCD/latest/ucd/DerivedCoreProperties.txt`
- Codegen writes each package's `tables.go`
- `task clean` does **not** delete caches or tables; `fossil clean` removes them
- Build/test/lint auto-generate missing `tables.go` files

## Version control

- **Fossil** only for this repository. Do not create a `.git` directory.
- Do **not** `fossil commit` unless the user explicitly asks.
- Dual checkouts: day-to-day in `trunk/`; sibling `../release` on Fossil
  branch `release`. Never `fossil update release` inside the trunk tree
  (or the reverse).
- Release tags are bare `vX.Y.Z`.
- `ucstat --version` on release builds is `vX.Y.Z (Unicode N.M.P)`
  (UCD edition from `age.UnicodeVersion`). On trunk it is
  `trunk branch post-v… (Unicode N.M.P)`. Mixed package `UnicodeVersion`
  values fail tests. `mkrel` always strips (`-s -w`) and embeds
  `Version` only when the Fossil branch is `release` (`OMIT_VERSION=1`
  forces omit).

## Release / Podman

- `Containerfile`: single-stage **`FROM scratch`**; `ADD` unpacks
  `dist/ucstat-linux-${TARGETARCH}.tar.xz` (host-built, no in-image compile)
- Image: `quay.io/tangent/ucstat` (multi-arch linux/amd64 + linux/arm64)
- `task release` farms 6 host archives into Fossil `/uv`, builds/pushes the
  multi-arch image from the Linux tars (set `PUSH=0` / `UV=0` to skip), then
  tags `vX.Y.Z`
- Cross-compiles with `CGO_ENABLED=0` (no remote CGO farm); container arches
  use `podman build --platform`
- `task login` → `podman login quay.io`; `task container` pushes a pre-release
  tag; `task install` = host `mkrel native` + PATH copy

## Important Constraints

- MIT license (`LICENSE.md`)
- Prefer `AGENTS.md` over Cursor-specific rule files unless a feature
  requires the latter
- Do not abuse the Unicode.org URL: cache UCD files and tables.go locally
- Do not remap `HOME` into the checkout when running `go`. Taskfile and
  `tools/mkrel` bounce a checkout-scoped `HOME` back to the account home so
  Go telemetry stays out of the tree (`GOTELEMETRY` is non-settable). Prefer
  `task` / `mkrel` over bare `go` in sandboxes.
