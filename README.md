<p align="center">
  <strong>Gitmetry</strong><br/>
  <em>Repository Intelligence CLI</em>
</p>

<p align="center">
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white"></a>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-yellow.svg"></a>
  <img alt="Platform" src="https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-blue">
  <img alt="Status" src="https://img.shields.io/badge/status-MVP-success">
</p>

<p align="center">
  <b>Measure repositories. Understand contributions. Generate insights.</b>
</p>

---

**Gitmetry** is a standalone **Repository Intelligence CLI** written entirely in **Go**. It automatically collects, analyzes, validates, and exports repository metrics from GitHub — producing reliable, reproducible, and structured data in **CSV** and **JSON**.

It is designed for researchers, engineering teams, and organizations that need consistent repository metrics without manual data collection.

## 📚 Table of Contents

- [Why Gitmetry](#-why-gitmetry)
- [Features](#-features)
- [Metrics](#-metrics)
- [Requirements](#-requirements)
- [Installation](#-installation)
- [Quick Start](#-quick-start)
- [Interactive Menu](#-interactive-menu)
- [CLI Reference](#-cli-reference)
- [Authentication](#-authentication)
- [Output](#-output)
- [Configuration](#-configuration)
- [Architecture](#-architecture)
- [Methodology](#-methodology)
- [Analysis Status](#-analysis-status)
- [Testing](#-testing)
- [Building for Distribution](#-building-for-distribution)
- [Troubleshooting](#-troubleshooting)
- [Contributing](#-contributing)
- [License](#-license)

## 💡 Why Gitmetry

- **Reproducible** — full Git history is required; incomplete (shallow) clones are rejected rather than silently miscounted.
- **Transparent** — every metric has an explicit collection status. Failed metrics are never turned into fake zeros.
- **Reproducible output** — consistent date formats and numeric representations across CSV and JSON.
- **Fast** — concurrent repository processing through a configurable worker pool.
- **Portable** — a single static binary for Windows, Linux, and macOS.
- **Open source** — MIT licensed and easy to extend.

## ✨ Features

- **Six core metrics** per repository (see [Metrics](#-metrics)).
- **Interactive menu** with a `GITMETRY` banner and **arrow-key navigation** (↑/↓ + Enter) powered by the open-source [promptui](https://github.com/manifoldco/promptui) library:
  - Enter your GitHub token once (or auto-load it from `.env`)
  - Scan a single repository by URL or `owner/repo`
  - Scan many repositories from a list file
  - **Scan a GitHub profile** — auto-detects your own account from the token and analyzes all public repositories, or lets you choose another user; the profile submenu also offers **Scan my private repositories** (kept separate from public scans)
  - Export results to CSV / JSON
  - View a summary report
- **Concurrent** repository processing via a configurable worker pool.
- **Robust error handling** — each repository ends with a clear `success` / `partial` / `failed` status.
- **GitHub API handling** — pagination, rate-limit awareness, retries, request timeouts, and context cancellation.
- **Minimal dependencies** — Go standard library plus `promptui` and `golang.org/x/term` for the TUI.

## 📊 Metrics

| # | Metric | Source | Notes |
| - | ------ | ------ | ----- |
| 1 | **Repository name** | GitHub API | Full name, e.g. `facebook/react` |
| 2 | **Total commits** | Local Git | `git rev-list --count HEAD`; merge commits included; full history required |
| 3 | **Number of contributors** | Local Git | Unique normalized `name <email>` identities |
| 4 | **Eligible source LOC** | Local analysis | Non-blank, non-comment code lines in supported source files |
| 5 | **Total merged pull requests** | GitHub API | PRs with a non-null `merged_at` (GitHub reports them as `closed`); all pages |
| 6 | **Activity span** | Local Git | Inclusive calendar days from first to last commit |

## 🔧 Requirements

- **Go 1.26+**
- **Git** available on your `PATH`
- A **GitHub Personal Access Token** (read-only/fine-grained scopes are sufficient)

## 🚀 Installation

### From source

```bash
git clone https://github.com/<your-username>/gitmetry.git
cd gitmetry
go build -o gitmetry ./cmd/gitmetry
```

On Windows this produces `gitmetry.exe`.

### Verify the build

```bash
./gitmetry version
```

## ⚡ Quick Start

1. Create a `.env` file (or set an environment variable) with your token:

   ```powershell
   Copy-Item .env.example .env
   # then edit .env and set GITHUB_TOKEN
   ```

2. Launch the interactive menu:

   ```bash
   ./gitmetry
   ```

3. Or run directly:

   ```bash
   ./gitmetry scan https://github.com/owner/repository
   ```

Results are written to `out/repository_metrics.csv` by default.

## 🖥️ Interactive Menu

Run `gitmetry` with no arguments:

```text
  ██████╗ ██╗████████╗███╗   ███╗███████╗████████╗██████╗ ██╗   ██╗
 ██╔════╝ ██║╚══██╔══╝████╗ ████║██╔════╝╚══██╔══╝██╔══██╗╚██╗ ██╔╝
 ██║  ███╗██║   ██║   ██╔████╔██║█████╗     ██║   ██████╔╝ ╚████╔╝
 ██║   ██║██║   ██║   ██║╚██╔╝██║██╔══╝     ██║   ██╔══██╗  ╚██╔╝
 ╚██████╔╝██║   ██║   ██║ ╚═╝ ██║███████╗   ██║   ██║  ██║   ██║
  ╚═════╝ ╚═╝   ╚═╝   ╚═╝     ╚═╝╚══════╝   ╚═╝   ╚═╝  ╚═╝   ╚═╝

  Repository Intelligence CLI — Measure repositories · Understand contributions · Generate insights

  🕹️  Use the arrow keys ▲▼ to navigate and Enter to select.

  Select Gitmetry Menu
  ▸ 🔍  Scan a Single Repository
    📦  Scan Multiple Repositories (from a list)
    👤  Scan a GitHub Profile (your account / another)
    📤  Export Results (CSV / JSON)
    📊  Last Analysis Summary
    🔑  Change GitHub Token
    ℹ️  Information & Help
    🚪  Exit
```

When selecting **Scan a GitHub Profile**, Gitmetry detects the token owner automatically and offers:

```text
  ✔ Detected account: your-username

  ▸ 👤  Scan my account (your-username)
    🔒  Scan my private repositories
    ✍️  Scan another account (type a username)
```

> On non-interactive input (pipes/CI), the menu falls back to a simple numbered prompt.

## ⌨️ CLI Reference

| Command | Description |
| ------- | ----------- |
| `gitmetry` | Open the interactive menu |
| `gitmetry scan <URL\|owner/repo>` | Analyze a single repository |
| `gitmetry scan --input <file>` | Analyze many repositories from a list |
| `gitmetry profile <username>` | Analyze all public repositories of a user |
| `gitmetry export --format csv\|json` | Export the last results |
| `gitmetry report` | Show a summary of the last run |
| `gitmetry version` | Print the version |
| `gitmetry help` | Print usage |

### Examples

```bash
# Single repository
gitmetry scan https://github.com/facebook/react

# Many repositories (one per line; '#' comments ignored)
gitmetry scan --input repositories.txt

# Only JSON output, custom directory, 4 workers
gitmetry scan --input repositories.txt --format json --output reports --workers 4

# Count additional source types and skip extra directories
gitmetry scan --input repositories.txt --ext .go,.html,.css,.ino --exclude-dir tmp

# Use a custom configuration file
gitmetry scan --input repositories.txt --config configs/custom.json

# Analyze a whole public profile
gitmetry profile octocat

# Export with an explicit format
gitmetry export --format json --output reports
```

### `scan` flags

| Flag | Description | Default |
| ---- | ----------- | ------- |
| `--input <file>` | File listing repositories (one per line) | — |
| `--output <dir>` | Output directory | `out` |
| `--format <f>` | `csv` or `json` | `csv` |
| `--workers <n>` | Number of concurrent workers | CPU count |
| `--ext <list>` | Comma-separated source extensions to count (e.g. `.go,.html`) | See [Methodology](#-methodology) |
| `--exclude-dir <list>` | Comma-separated directory names to skip | See [Methodology](#-methodology) |
| `--config <file>` | Load settings from a `gitmetry.json` file | auto-discovered |
| `--verbose` | Verbose logging | `false` |

## 🔑 Authentication

Gitmetry requires a GitHub token for API access. Provide it in one of these ways (highest priority first):

1. **Environment variable** `GITHUB_TOKEN`
2. **`.env` file** in the working directory (or `configs/.env`, or next to the executable)

```powershell
# PowerShell
$env:GITHUB_TOKEN="ghp_xxxxxxxxxxxxxxxxxxxx"
```

```bash
# Bash
export GITHUB_TOKEN="ghp_xxxxxxxxxxxxxxxxxxxx"
```

`.env` example:

```dotenv
GITHUB_TOKEN=ghp_xxxxxxxxxxxxxxxxxxxx
GITMETRY_OUTPUT_DIR=out
```

> 🔒 The token is kept in memory only. It is **never** written to logs or exported reports. `.env` is git-ignored.

The same token is used to authenticate **cloning** of private repositories. The token is embedded in the clone URL using the `x-access-token` username **only for the duration of the clone**, and the stored remote URL is immediately stripped back to the clean `https://github.com/...` form, so the token never persists on disk. Authentication is fully automatic — no browser or credential prompt is needed.

## 📄 Output

### CSV — `out/repository_metrics.csv`

```csv
repository_name,repository_url,total_commits,number_of_contributors,eligible_source_loc,total_merged_prs,first_commit_date,last_commit_date,activity_span_days,analysis_timestamp,analysis_status
owner/repository,https://github.com/owner/repository,450,8,25000,120,2024-01-01,2026-01-01,731,2026-12-11T10:00:00Z,success
```

### JSON — `out/repository_metrics.json`

```json
{
  "generated_at": "2026-12-11T10:00:05Z",
  "count": 1,
  "repositories": [
    {
      "repository_name": "owner/repository",
      "repository_url": "https://github.com/owner/repository",
      "total_commits": 450,
      "number_of_contributors": 8,
      "eligible_source_loc": 25000,
      "total_merged_prs": 120,
      "first_commit_date": "2024-01-01",
      "last_commit_date": "2026-01-01",
      "activity_span_days": 731,
      "analysis_timestamp": "2026-12-11T10:00:00Z",
      "analysis_status": "success",
      "metric_status_commits": "ok",
      "metric_status_contributors": "ok",
      "metric_status_loc": "ok",
      "metric_status_merged_prs": "ok",
      "metric_status_activity": "ok",
      "analysis_message": "all metrics collected"
    }
  ]
}
```

## ⚙️ Configuration

### Environment variables

| Variable | Description | Default |
| -------- | ----------- | ------- |
| `GITHUB_TOKEN` | GitHub Personal Access Token | — |
| `GITMETRY_OUTPUT_DIR` | Directory for exported reports | `out` |

### Config file — `gitmetry.json`

Gitmetry looks for `gitmetry.json` in the working directory, in `configs/`, and
next to the executable. You can also point to a file explicitly with
`--config <file>`. A complete example is available at
[`configs/gitmetry.example.json`](configs/gitmetry.example.json).

```json
{
  "extensions": [".go", ".js", ".ts", ".html", ".css", ".sql", ".ino"],
  "excluded_dirs": ["node_modules", "vendor", "dist", "build"],
  "output_dir": "out",
  "workers": 4
}
```

| Key | Description |
| --- | ----------- |
| `extensions` | Source extensions counted for eligible LOC |
| `excluded_dirs` | Directory names skipped during source analysis |
| `output_dir` | Directory for exported reports |
| `workers` | Number of concurrent repository workers |

> Precedence: command-line flags > environment variables (including values
> loaded from `.env`) > `gitmetry.json` > built-in defaults.

## 🧱 Architecture

```text
gitmetry/
├── cmd/gitmetry/          CLI entry point, command dispatch, interactive menu
├── internal/
│   ├── config/            Token, output & analysis configuration (.env, gitmetry.json)
│   ├── github/            GitHub REST client (net/http, pagination, retries)
│   ├── git/               Clone, history, and activity analysis (git CLI)
│   ├── analyzer/          Source LOC, extensions, exclusions
│   ├── metrics/           Collector, aggregator, models
│   ├── exporter/          CSV and JSON writers
│   └── ui/                Interactive menu (promptui), prompts, banner
├── configs/               Example repository list and gitmetry.json
├── .env.example           Environment template
├── CONTRIBUTING.md        Contribution guide
├── SECURITY.md            Security policy
├── LICENSE                MIT License
└── README.md
```

## 📏 Methodology

### Total commits

Counted on a **full clone** with `git rev-list --count HEAD`. Merge commits are
included. Shallow clones are rejected because they would produce incomplete
counts.

### Contributors

Unique author identities derived from commit metadata (`name <email>`), trimmed
and compared case-insensitively. Multiple emails for the same person may still be
counted separately; identity normalization is intentionally conservative.

### Eligible source LOC

Recursively scans source files matching the configured extensions. Lines are
classified as **blank**, **comment-only**, or **code**; only code lines count as
eligible source LOC. Inline trailing comments on a code line count as code.

**Default extensions:**

- Backend / general-purpose: `.go` `.js` `.mjs` `.cjs` `.jsx` `.ts` `.tsx` `.py`
  `.java` `.php` `.rs` `.cpp` `.cc` `.c` `.h` `.hpp` `.cs` `.rb` `.swift` `.kt`
  `.kts` `.scala` `.dart` `.lua` `.r`
- Web / frontend: `.vue` `.svelte` `.html` `.htm` `.css` `.scss` `.sass` `.less`
- Shell / scripting: `.sh` `.bash` `.zsh` `.fish` `.ps1` `.bat` `.cmd` `.pl`
- Data / query / schema: `.sql` `.graphql` `.gql` `.proto`
- Functional: `.ex` `.exs` `.erl` `.hs` `.clj` `.cljs`
- Systems / mobile / hardware: `.m` `.mm` `.asm` `.s` `.sol` `.ino` `.v` `.sv`

**Default excluded directories:**
`node_modules` `vendor` `dist` `build` `.git` `coverage` `.next` `.nuxt` `target`
`bin` `obj` `.venv` `venv` `__pycache__` `.gradle` `.idea` `.vscode` `Pods` `.cache`

Both lists can be replaced with `--ext` / `--exclude-dir`, or in
`gitmetry.json`.

> A repository can legitimately report **0 eligible source LOC** — for example
> when it only contains Markdown, images, or other files outside the supported
> extensions. Use `--ext` or `gitmetry.json` to include additional file types.

### Total merged pull requests

Queried through the GitHub API (`state=closed`) and counted only when the pull
request has a non-null `merged_at` timestamp. GitHub never returns the literal
state `merged` for list responses — merged PRs keep `state: "closed"` — so
checking `merged_at` is required for a correct count. All pages are traversed;
a page with no merged PRs does not stop pagination.

### Activity span

Computed from the **calendar dates** of the first and last commit in the full
history, using a single consistent definition:

```text
activity_span_days = last_commit_date - first_commit_date + 1
```

Both endpoints are included. A history whose commits all happened on one day
therefore spans **1 day**, and `2024-11-04 → 2024-11-09` spans **6 days**
(Nov 4, 5, 6, 7, 8, 9). Times of day and timezone offsets do not affect the
result; only the local calendar date of each commit is used. Repository
creation or last-accessed dates are never used as substitutes.

## 🚦 Analysis Status

| Status | Meaning |
| ------ | ------- |
| `success` | All six metrics collected successfully |
| `partial` | Some metrics collected; others failed (see per-metric status and `analysis_message`) |
| `failed` | Analysis could not complete (e.g. clone failed or history unavailable) |

Per-metric statuses are `ok`, `failed`, or `skipped`. A failed metric is reported
explicitly and is **never** silently converted to `0`.

## ✅ Testing

```bash
go test ./...
```

Coverage includes URL validation, commit counting, contributor deduplication,
LOC classification and directory exclusion, activity spans, merged-PR pagination,
rate-limit and server-error retries, CSV/JSON serialization, configuration loading,
and menu input handling.

## 📦 Building for Distribution

**PowerShell (Windows):**

```powershell
$env:GOOS="windows"; $env:GOARCH="amd64"; go build -o dist/gitmetry.exe ./cmd/gitmetry
$env:GOOS="linux";   $env:GOARCH="amd64"; go build -o dist/gitmetry-linux ./cmd/gitmetry
$env:GOOS="darwin";  $env:GOARCH="arm64"; go build -o dist/gitmetry-macos ./cmd/gitmetry
```

**Bash (Linux/macOS):**

```bash
GOOS=windows GOARCH=amd64 go build -o dist/gitmetry.exe ./cmd/gitmetry
GOOS=linux   GOARCH=amd64 go build -o dist/gitmetry-linux ./cmd/gitmetry
GOOS=darwin  GOARCH=arm64 go build -o dist/gitmetry-macos ./cmd/gitmetry
```

## 🩺 Troubleshooting

| Problem | Solution |
| ------- | -------- |
| `GITHUB_TOKEN is not set` | Set `GITHUB_TOKEN` or create a `.env` file |
| `Bad credentials` | Token is invalid or expired; generate a new one |
| `API rate limit exceeded` | Wait for reset or use an authenticated token |
| `repository is a shallow clone` | Gitmetry requires full history; re-clone without `--depth` |
| Menu looks garbled | Use a modern terminal (Windows Terminal recommended) |
| `git clone failed` | Check network, URL, and repository access |
| `Not Found` for a private repo | You are not authenticated (token missing) or the token lacks access to that repo; use **Scan My Private Repositories** for your own repos |

## 🤝 Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) before
opening a pull request, and report security issues privately as described in
[SECURITY.md](SECURITY.md).

## 🗺️ Roadmap

Not part of the MVP, but designed for extension:

- Repository language distribution
- Commit frequency and contributor activity analysis
- Branch and code-churn analysis
- Repository health and technical-debt indicators
- Security and dependency analysis
- Historical comparisons and HTML report generation

## 🙏 Acknowledgements

- [Go](https://go.dev) — the language and standard library
- [promptui](https://github.com/manifoldco/promptui) — interactive terminal menus
- [golang.org/x/term](https://pkg.go.dev/golang.org/x/term) — terminal detection
- GitHub REST API and the Git CLI

## 📜 License

Released under the [MIT License](LICENSE).

---

<p align="center"><sub>Built with ❤️ in Go — Gitmetry</sub></p>
