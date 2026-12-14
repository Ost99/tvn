# Changelog

## [0.1.22] - 2026-12-14

### Changed
- Ran `gofmt` on `config.go`, `parser.go`, `parser_test.go`, `tvdb.go` and `tvnamer.go` (whitespace/alignment only, no functional change).

## [0.1.21] - 2026-12-14

### Changed
- A successful move now prints `  -> moved to: <destination>`; previously moves completed silently.
- README: clarified `--dry-run` and `move_files_only` descriptions.

## [0.1.20] - 2026-12-14

### Fixed
- Files that are already correctly named are now still moved when `move_files_enable` is set; previously they were reported as "already correct" and skipped entirely. The rename step is skipped and the move (with its usual confirmation prompt) proceeds.

## [0.1.19] - 2026-12-14

### Fixed
- `--dry-run` now shows where each file would end up: with `move_files_enable`, the rename line is followed by the planned move destination (previously dry-run stopped after the rename line, so the move preview was never shown). In move-only mode the line names the file: `file -> move to: dest`.

## [0.1.18] - 2026-12-14

### Fixed
- `move_files_only` no longer shows a rename prompt (or a dry-run rename line) for a rename that is never performed; previously answering "n" to that bogus prompt also skipped the move. Files whose generated name already matches are no longer skipped as "already correct" in move-only mode, so they are still moved. In move-only mode the move prompt is now the only confirmation, and `--dry-run` shows the planned move destination.

## [0.1.17] - 2026-12-04

### Fixed
- Episode fetching failed for long-running series (e.g. The Simpsons, >500 episodes) with `json: cannot unmarshal string into Go struct field .links.next of type int`. TVDB v4 returns `links.next` as a URL string, not a page number; it is now decoded as a string and pagination advances by page index. Added a pagination unit test.

## [0.1.15] - 2026-03-07

### Fixed
- Strip year-in-parens (e.g. `(2025)`) from parsed series name before TVDB search, preventing garbage matches when filenames include the year
- Always prompt for series selection unless `--select-first` or `--batch` is set; previously a single TVDB result was silently auto-selected, which could pick the wrong show without any user confirmation

## [0.1.12] - 2026-03-07

### Changed
- Updated `DefaultConfig()` to match user-preferred defaults: episode separator `"E"`, normalize unicode filenames enabled, `replace_invalid_characters_with` empty string, default `output_filename_replacements` (spaces→dots, strip special chars, `&`→`and`), and dot-separated filename templates (`SeriesName.S01E01.EpisodeName`)
- Overhauled README.md: corrected install command module path, updated example output format to reflect new defaults, documented all CLI flags (including `--not-*` variants), added full configuration reference table, documented template variables, move file options, episode formatting, and `TVN_TEST_MODE` environment variable

## [0.1.9] - 2026-03-07

### Fixed
- "Always rename" (selecting 'a') is now scoped per-series; it no longer carries over to files from a different series

## [0.1.8] - 2026-03-07

### Changed
- TVDB search results header now shows the source filename in parens for context

## [0.1.7] - 2026-03-07

### Changed
- Print "<filename> is already correct" when no rename is needed (previously only shown with --verbose)

## [0.1.6] - 2026-03-07

### Changed
- All interactive prompts now accept Enter as a default: series selection defaults to item 1, rename and move prompts default to yes (`[Y/n/...]`)

## [0.1.5] - 2026-03-07

### Fixed
- Filename templates from tvnamer-style configs using Python `%(key)s` placeholders now render correctly. The formatter converts them to Go template syntax before execution, so existing tvnamer config files work without modification.

## [0.1.4] - 2026-03-07

### Changed
- Cap series selection list to 10 items when TVDB returns more results

## [0.1.3] - 2026-03-06

### Changed
- Bumped patch version

## [0.1.2] - 2026-03-06

### Changed
- Bumped patch version

## [0.1.1] - 2026-03-06

### Changed
- Renamed project to 'tvn'
- Refactored version management into version.go

## [0.1.0] - 2026-03-06

### Added
- Initial release
- TVDB series search and episode renaming
- Default TVDB API key for easier setup
