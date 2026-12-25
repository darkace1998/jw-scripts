# jwb-books Reference

This page documents the command-line arguments and usage for the `jwb-books` command.

## Overview

`jwb-books` is a command-line tool for downloading JW.org publications in multiple languages and formats. It supports downloading Bibles, Daily Texts, Yearbooks, Convention Materials, Magazines, and more.

## Usage

```bash
# Show help
jwb-books --help

# List all supported languages
jwb-books --list-languages

# List all supported formats
jwb-books --list-formats

# List available categories
jwb-books --list-categories

# Download the Daily Text in English (PDF)
jwb-books --category daily-text --language E --format pdf

# Download the Bible in Spanish (EPUB)
jwb-books --category bible --language S --format epub

# Download a specific Watchtower/Awake! issue (default: the latest one)
jwb-books --category magazines --issue 202601 --format epub

# Search for publications
jwb-books --search "daily" --language F
```

## Flags

| Flag | Default | Description |
|---|---|---|
| `--category` | `""` | Category to download (use `--list-categories` to see options) |
| `--format` | `pdf` | Format to download (use `--list-formats` to see options) |
| `--help` | `false` | Show help information |
| `--issue` | `""` | Magazine issue to download (`YYYYMM`); default: the latest issue of the last 12 months |
| `--language` | `E` | Language code (use `--list-languages` to see options) |
| `--list-categories` | `false` | List all available categories |
| `--list-formats` | `false` | List all supported formats |
| `--list-languages` | `false` | List all supported languages |
| `--limit-rate` | `0` | Maximum download rate in megabytes/s (`0` = unlimited) |
| `--metadata` | `false` | Write an `.nfo` metadata file next to each download, see [Metadata files](WIKI.md#metadata-files) |
| `--output` | `downloads` | Output directory for downloads |
| `--quiet` | `0` | Less output: `1` hides progress, `2` shows only errors |
| `--search` | `""` | Search for publications |
| `--version` | `false` | Show the version |

## Categories

The following publication categories are available:

| Category Key | Name | Description | Publications |
|---|---|---|---|
| `bible` | Bible | New World Translation of the Holy Scriptures | `nwt`, else `nwtsty` (Study Edition) in languages without it |
| `daily-text` | Daily Text | Examining the Scriptures Daily | `es` + current year (e.g. es26), else last year's |
| `yearbooks` | Yearbooks | Watch Tower Publications Index and Yearbooks | newest `dx` edition of the last 3 years |
| `circuit-assembly` | Circuit Assembly Programs | Circuit Assembly Programs | `ca-brpgm` for the current service year |
| `convention` | Convention Materials | Convention invitations and programs | `co-inv` + current year, else last year's |
| `magazines` | Magazines | Watchtower and Awake! magazines | w, g (latest issue, or `--issue`) |

Yearly publication codes are computed from the current date, so the categories stay current without updates to the tool. `--list-categories` shows the codes that will be tried first.

Files are downloaded to a `.part` file and only kept when the size and MD5 checksum reported by the API match. Files that are already complete are skipped. The command exits with a non-zero status if a publication could not be found or downloaded.

The complete Bible (`nwt`) comes as follows, where the language has the format:

- `pdf` and `epub`: one file each.
- `mp3`: one file per chapter, about 1,200 files (2.7 GB in English).
- `rtf` and `brl`: one file per Bible book in two variants (with and without footnotes), plus a ZIP file of each variant.
- `mp4` is not available.

With `--metadata`, files that differ only in their extension (such as a PDF and an EPUB) get `<filename>.nfo` instead of sharing one NFO file.

To see all available categories for a specific language:

```bash
jwb-books --list-categories --language S
```

## Formats

The following download formats are supported:

| Format | Description |
|---|---|
| `pdf` | Portable Document Format |
| `epub` | Electronic Publication (e-readers) |
| `mp3` | Audio (MP3) |
| `mp4` | Video (MP4) |
| `rtf` | Rich Text Format |
| `brl` | Braille |

Not all publications are available in all formats. Use `--list-formats` to see the complete list.

## Languages

Common language codes:

| Code | Language |
|---|---|
| `E` | English |
| `S` | español (Spanish) |
| `F` | Français (French) |
| `T` | Português (Brazilian Portuguese) |
| `X` | Deutsch (German) |
| `P` | polski (Polish) |
| `Z` | Svenska (Swedish) |
| `J` | 日本語 (Japanese) |
| `K` | українська (Ukrainian) |
| `I` | Italiano (Italian) |
| `U` | русский (Russian) |
| `A` | العربية (Arabic) - RTL |
| `Q` | עברית (Hebrew) - RTL |
| `B` | čeština (Czech) |
| `C` | hrvatski (Croatian) |
| `D` | Dansk (Danish) |
| `G` | Ελληνική (Greek) |
| `H` | magyar (Hungarian) |
| `L` | lietuvių (Lithuanian) |
| `M` | Română (Romanian) |
| `N` | Norsk (Norwegian) |
| `O` | Nederlands (Dutch) |
| `V` | slovenčina (Slovak) |
| `W` | Cymraeg (Welsh) |

For a complete list of supported languages, run:

```bash
jwb-books --list-languages
```

## Examples

### Download the Bible in PDF format (English)
```bash
jwb-books --category bible --language E --format pdf
```

### Download the Bible in EPUB format (Spanish)
```bash
jwb-books --category bible --language S --format epub
```

### Download Daily Text in German
```bash
jwb-books --category daily-text --language X
```

### Download to a specific directory
```bash
jwb-books --category daily-text --output /path/to/downloads
```

### Search for publications containing "daily"
```bash
jwb-books --search "daily" --language E
```

### Download convention materials in French
```bash
jwb-books --category convention --language F --format pdf
```

### Download yearbooks in Portuguese
```bash
jwb-books --category yearbooks --language T
```

### List categories available in Japanese
```bash
jwb-books --list-categories --language J
```
