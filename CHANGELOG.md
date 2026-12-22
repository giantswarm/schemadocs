# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- Support overridden annotations next to `$ref`, such as a different `description` value
- Resolve the readme path in a loop, as `gosec` reports the recursive slice access (G602).

### Changed

- Release binaries now include darwin/amd64, darwin/arm64, windows/amd64, and windows/arm64 alongside the existing linux targets. Windows binaries are named `schemadocs-windows-<arch>.exe`.

## [0.4.0] - 2026-03-03

### Fixed

- Fix markdownlint violations (MD036, MD026, MD019, MD024) in linear layout output

## [0.3.2] - 2026-01-23

### Fixed

- Ensure stable output ordering

## [0.3.1] - 2025-12-02

### Fixed

- Fix panic for number-typed values

## [0.3.0] - 2025-11-28

### Added

- Support `allOf`, `oneOf`, `const` and `enum`
- Fix rendering type as `[string]` when it's actually `string` (same for all types)

## [0.2.0] - 2025-09-05

### Changed

- Upgrade `github.com/santhosh-tekuri/jsonschema` to v6
- Error handling now uses the internal `errors` package, not `github.com/giantswarm/microerror`
- Change exported error variable names to start with `Err`.

## [0.1.0] - 2024-06-03

### Added

- Add [pre-commit](https://pre-commit.com/) hooks
- Add support for loading external schema from URL.

## [0.0.7] - 2024-04-02

### Changed

- Change linear output to avoid HTML, use Markdown formatting only.
- Improve `pkg/generate` unit tests to support updating golden files via `go test ./pkg/generate -update`.

## [0.0.6] - 2024-03-06

### Changed

- Make sure HTML is escaped in linear output.

## [0.0.5] - 2024-02-27

### Added

- New flag layout to allow multiple rendering options

## [0.0.4] - 2023-12-06

### Fixed

- Sort sections by title-then-path to fix unstable order

## [0.0.3] - 2023-11-17

### Fixed

- Fixed rendering of global properties

## [0.0.2] - 2023-11-16

### Fixed

- Fixed root command name in the help text
- Added CI pipeline & adjusted the code to pass the checks
- Render separate sections for global properties like for top-level properties

## [0.0.1] - 2023-04-28

- Initial release

[Unreleased]: https://github.com/giantswarm/schemadocs/compare/v0.4.0...HEAD
[0.4.0]: https://github.com/giantswarm/schemadocs/compare/v0.3.2...v0.4.0
[0.3.2]: https://github.com/giantswarm/schemadocs/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/giantswarm/schemadocs/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/giantswarm/schemadocs/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/giantswarm/schemadocs/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/giantswarm/schemadocs/compare/v0.0.7...v0.1.0
[0.0.7]: https://github.com/giantswarm/schemadocs/compare/v0.0.6...v0.0.7
[0.0.6]: https://github.com/giantswarm/schemadocs/compare/v0.0.5...v0.0.6
[0.0.5]: https://github.com/giantswarm/schemadocs/compare/v0.0.4...v0.0.5
[0.0.4]: https://github.com/giantswarm/schemadocs/compare/v0.0.3...v0.0.4
[0.0.3]: https://github.com/giantswarm/schemadocs/compare/v0.0.2...v0.0.3
[0.0.2]: https://github.com/giantswarm/schemadocs/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/giantswarm/schemadocs/releases/tag/v0.0.1
