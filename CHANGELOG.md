# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-12-30

### Changed

- Require [solidcraft-go](https://github.com/paulvollmer/solidcraft-go) `v0.2.0`. The document revision is `solidcraftgowasher.Version` (`v0.2.0`).

## [0.1.0] - 2026-12-30

### Added

- Plain washers for [solidcraft-go](https://github.com/paulvollmer/solidcraft-go). Each catalog size is one function that returns a `*design.Design`: a disc with a clearance hole, centred on the origin, axis Z. Sizes are millimetres.
- `din125` covers DIN 125-1:1990 Form A and Form B from M1.6 through M90, 48 sizes each. Form A is sharp. Form B adds a 45 degree chamfer of `0.3 × h`, rounded to two decimal places, on the outer edge of the +Z face.
- `iso7090` covers ISO 7090:2000 from M5 through M64, 23 sizes, preferred and non-preferred, with the same chamfer.
- `iso7093` covers the large series from M3 through M16, 9 sizes, with no chamfer. Those dimensions are the ones computed by the [Orinovate plain-washer generator](https://quote.orinovate.com/library/en/3d/washer) for the series it labels ISO 7093-1.
- `washer.WasherGeneric` builds a size that is not in the catalog from a `Spec` (`Description`, `InsideDiameter`, `OutsideDiameter`, `Thickness`, `Chamfer`). A `Chamfer` of zero leaves the outer edge sharp.
- `Spec<name>` returns the catalog dimensions for that variant as a copy. `Washer<name>` builds from that spec.
- Nominals are the standard's hole minimum, outside-diameter maximum, and thickness nominal. The body uses `metals.Steel1045`. The document revision is `solidcraftgowasher.Version` (`v0.1.0`).
- `make gen` (`go run ./internal/gen`) reads `internal/gen/specs.yaml` and rewrites one constructor and one test per catalog entry. `make clear` removes the generator binary and those generated files. `make test` runs `go test -count=1 ./...` and needs `solidcraft-cli` on `PATH`.
- Require [solidcraft-go](https://github.com/paulvollmer/solidcraft-go) `v0.0.0-20261221123718-6093089393a3` and [solidcraft-go-materials](https://github.com/paulvollmer/solidcraft-go-materials) `v0.0.0-20261217184128-bb937a92b2fa`.
- Dual license: [MIT](LICENSE-MIT) or [Apache 2.0](LICENSE-APACHE).

[Unreleased]: https://github.com/paulvollmer/solidcraft-go-washer/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/paulvollmer/solidcraft-go-washer/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/paulvollmer/solidcraft-go-washer/releases/tag/v0.1.0
