# .project - CNCF Project Metadata

Every CNCF project maintains a `.project` repository in their GitHub organization containing standardized metadata about the project. This enables maintainers to own their own data while CNCF automation can act on it for landscape updates, and more.

## Quick Start

For CNCF projects adopting `.project`:

1. Copy the `example/` directory contents into your `.project` repo
2. Replace the example values in `project.yaml` and `maintainers.yaml` with your project's details
3. The included GitHub Actions workflows (`.github/workflows/`) will validate on every PR and sync changes to the CNCF Landscape
4. Keep maintainer information current in both places: `maintainers.yaml` lists GitHub handles and teams, while each maintainer's name, primary email, and affiliation come from their LFID profile at [openprofile.dev](https://openprofile.dev). Also ensure current affiliations are shown in your project's public maintainer or governance documentation; updating one record does not update the others.

## Repository Layouts

A `.project` repository uses one of two layouts, and every tool here detects
which one it is looking at.

**Single-project** is the default and what almost every project needs:
`project.yaml` and `maintainers.yaml` at the repository root.

**Multi-project** is for the few GitHub organizations that host more than one
distinct CNCF project — `spiffe` holds both SPIFFE and SPIRE, `spinframework`
holds both Spin and SpinKube. These are separately accepted projects with their
own maturity and their own landscape entry, so they each need their own
metadata. Such a repository declares an `org.yaml` index at its root and gives
every project a directory:

```
.project/
├── org.yaml            # index: which projects live here
├── spiffe/
│   ├── project.yaml
│   └── maintainers.yaml
├── spire/
│   ├── project.yaml
│   └── maintainers.yaml
└── .github/workflows/
```

`org.yaml` is the only marker; its presence switches the repository to the
multi-project layout. When it exists, a root `project.yaml` or
`maintainers.yaml` is an error, since it would be ambiguous which project it
described. Project directories are exactly one level deep.

The same workflows and the same actions serve both layouts — there is no
multi-project variant to adopt. See [SCHEMA.md](SCHEMA.md) for the `org.yaml`
fields and the full validation rules.

## Schema (v1.0.0)

### Required Fields

| Field | Type | Description |
|-------|------|-------------|
| `schema_version` | string | Must be `"1.0.0"` |
| `slug` | string | Unique project identifier (lowercase, alphanumeric + hyphens) |
| `name` | string | Display name |
| `description` | string | One-line description |
| `maturity_log` | array | At least one entry with phase, date, issue URL |
| `repositories` | array | At least one valid HTTP(S) URL |

### Optional Fields

| Field | Type | Description |
|-------|------|-------------|
| `type` | string | Project type (e.g., "project", "platform", "specification") |
| `project_lead` | string | GitHub handle of primary contact |
| `slack_channels` | SlackChannel[] | One or more CNCF Slack channels; mark the main one with `primary: true` |
| `website` | string | Project website URL |
| `adopters` | PathRef | Link to ADOPTERS.md or adopters list |
| `artwork` | string | Artwork/logo URL |
| `social` | map | Platform-name to URL mapping |
| `mailing_lists` | array | Email addresses |
| `audits` | array | Security/performance audit entries |
| `package_managers` | map | Registry-name to identifier mapping |
| `security` | object | Security policy, threat model, contact email |
| `governance` | object | Contributing, codeowners, governance doc, governance DD items, maintainer lifecycle paths |
| `legal` | object | License path, identity type (DCO/CLA) |
| `documentation` | object | Readme, support, architecture, API doc paths |
| `landscape` | object | CNCF Landscape category and subcategory |

### Maturity Phases

Valid values for `maturity_log[].phase`: `sandbox`, `incubating`, `graduated`, `archived`

Entries must be in chronological order.

### Example: Minimal `project.yaml`

```yaml
schema_version: "1.0.0"
slug: "my-project"
name: "My Project"
description: "A brief description of my project"
maturity_log:
  - phase: "sandbox"
    date: "2024-01-15T00:00:00Z"
    issue: "https://github.com/cncf/toc/issues/XXX"
repositories:
  - "https://github.com/my-org/my-project"
```

### Example: Full `project.yaml`

See `example/project.yaml` for a complete filled-in example to copy and adapt.

## Tools

### Validator

Validates `project.yaml` and `maintainers.yaml` files, or an organization's
`committees.yaml` with `-committees` (see [COMMITTEES.md](COMMITTEES.md)).

```bash
# Build
make build

# Validate with defaults
./bin/validator

# Validate a .project repository, whichever layout it uses
./bin/validator -repo-root .

# Validate specific files
./bin/validator -config testdata/projectlist.yaml -maintainers testdata/maintainers.yaml

# Output as JSON
./bin/validator -output json

# Skip maintainer validation
./bin/validator -maintainers ""

# Enable LFX handle verification
./bin/validator -verify-maintainers

# Validate an organization's committees.yaml (see COMMITTEES.md)
./bin/validator -committees committees.yaml
```

#### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-repo-root` | | Path to a `.project` repository. Detects the layout and validates every project it contains, plus the repository structure itself. Mutually exclusive with `-config`/`-maintainers` |
| `-committees` | | Validate an org-level `committees.yaml` instead of projects (see [COMMITTEES.md](COMMITTEES.md)). Checks every handle and URL by default (`-check-links=false` to skip); honours `-output`, `-links-base`, `-links-report` and `-env-file`; ignores the project flags |
| `-config` | `testdata/projectlist.yaml` | Path to project list configuration |
| `-maintainers` | `testdata/maintainers.yaml` | Path to maintainers file (empty to skip) |
| `-base-maintainers` | | Base maintainers file or directory, for diff validation |
| `-cache` | `.cache` | Cache directory |
| `-output` | `text` | Output format: `text`, `json`, `yaml` |
| `-verify-maintainers` | `false` | Verify handles via LFX API |
| `-check-links` | `false` (`true` with `-committees`) | Check that every URL and maintainer handle resolves (see [Link Checking](#link-checking)) |
| `-links-base` | | Base checkout of the repository; only links not already present there are checked |
| `-links-report` | | Write a Markdown report of broken links to this file (empty when none are broken) |
| `-env-file` | `.env` | Env file read for `GITHUB_TOKEN` when checking links (real env vars win) |

`-repo-root` is what the GitHub Actions use. It reports the detected layout,
checks the repository structure (see [SCHEMA.md](SCHEMA.md#validation)), then
validates each project found. Pass `-config=/dev/null` alongside it to validate
maintainers only, or `-maintainers=` to validate projects only.

#### Link Checking

`-check-links` resolves every URL in the project files and every maintainer
handle. Relative paths are resolved against the primary repository. GitHub
links go through the GitHub API; everything else gets a `HEAD` request,
falling back to `GET`. A 404 is retried once before it counts.

The GitHub token comes from `GITHUB_TOKEN` or `GH_TOKEN`, then the `-env-file`
(default `.env`), then `gh auth token`. Without a token the validator prints a
notice: unauthenticated requests are rate-limited, and rate-limited links are
reported as warnings, so a local run without a token proves little.

| Result | Examples | Effect |
|--------|----------|--------|
| Broken | 404/410, not an `http(s)` URL (`htps://…`), unknown GitHub handle | Exit code 1 |
| Warning | `XXX`/`TODO` placeholders, plain `http://`, 403/429/5xx, timeouts | Reported only |

```bash
GITHUB_TOKEN=ghp_xxx ./bin/validator -repo-root ../my-org/.project -check-links
```

### Landscape Updater

The `landscape-updater` tool automates the process of updating the CNCF Landscape YAML based on changes in project metadata.

```bash
# Dry run to see what would change
./bin/landscape-updater --project ./project.yaml --landscape ./landscape.yml --dry-run

# Apply changes and create a PR
./bin/landscape-updater --project ./project.yaml --landscape ./landscape.yml --create-pr

# Update every project in a .project repository, whichever layout it uses
./bin/landscape-updater --repo-root . --landscape ./landscape.yml --create-pr
```

#### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--project` | | Path to the project's `project.yaml` file (required unless `--repo-root` is given) |
| `--repo-root` | | Path to a `.project` repository; processes every project it contains, one branch and one PR per project |
| `--landscape` | | Path to the `landscape.yml` file (required) |
| `--landscape-repo` | `cncf/landscape` | Target repository for the PR |
| `--create-pr` | `false` | Create a Pull Request with the changes |
| `--dry-run` | `false` | Print diff and PR details without executing |

A project whose `name` matches no landscape item produces a warning annotation
rather than a silent no-op, and does not stop the remaining projects from being
processed.

### Bootstrap

The `bootstrap` tool auto-generates a complete `.project` scaffold by fetching data from CLOMonitor, GitHub, and the CNCF landscape. It discovers maintainer handles from CODEOWNERS, OWNERS, and MAINTAINERS files.

**Generated files (8 total):**

| File | Description |
|------|-------------|
| `project.yaml` | Core project metadata |
| `maintainers.yaml` | Maintainer roster |
| `README.md` | .project directory documentation |
| `SECURITY.md` | Security reporting policy |
| `CODEOWNERS` | PR review requirements |
| `.gitignore` | Build/OS artifact exclusions |
| `.github/workflows/validate.yaml` | CI validation workflow |
| `.github/workflows/update-landscape.yml` | Landscape sync workflow |
| `.github/workflows/check-links.yml` | Scheduled link check, every other Saturday |

All generated files use:
- **Full GitHub URLs** for all path references (not relative paths)
- **SHA-pinned action refs** for deterministic CI
- **`LANDSCAPE_REPO_TOKEN`** as the standardized secret name

**Multi-project organizations.** Before generating anything, bootstrap scans the
CNCF landscape for every active project in the given organization. If it finds
more than one, it runs the whole pipeline once per project and writes the
[multi-project layout](#repository-layouts) instead: an `org.yaml` index, a
directory per project, and one shared set of repository-level files. Generated
team names are always prefixed with the project slug (`spire-maintainers`, not
`maintainers`), because GitHub teams are org-scoped and two projects that both
scaffolded a team called `maintainers` would silently share it.

The landscape is the only reliable signal here — nothing in a GitHub
organization itself says "these two repositories are separately accepted CNCF
projects". Use `-layout` to override the detection: `-layout single` forces the
flat layout, and `-layout multi` forces the directory layout for an
organization whose split the CNCF has not recorded in the landscape yet, leaving
the remaining projects to be added to `org.yaml` by hand.

```bash
# Dry run: preview generated YAML on stdout
./bin/bootstrap -name "My Project" -github-org my-org -dry-run

# Generate scaffold files in current directory
./bin/bootstrap -name "My Project" -github-org my-org -github-repo my-repo

# Generate into a specific directory
./bin/bootstrap -name "Envoy" -github-org envoyproxy -github-repo envoy -output-dir ./envoy/.project

# A multi-project org: detected from the landscape, no extra flags needed
./bin/bootstrap -github-org spiffe -output-dir ./spiffe/.project

# Skip external API lookups (GitHub-only)
./bin/bootstrap -github-org my-org -skip-clomonitor

# Use a GitHub token for higher rate limits
GITHUB_TOKEN=ghp_xxx ./bin/bootstrap -name "My Project" -github-org my-org

# Or put the token in a .env file (auto-loaded; never overrides real env vars)
echo 'GITHUB_TOKEN=ghp_xxx' > .env
./bin/bootstrap -name "My Project" -github-org my-org
```

> **Tip:** A token is recommended — unauthenticated GitHub API requests are
> rate-limited (HTTP 403 once the limit is exceeded). The token is read from
> (in priority order): `-github-token` flag → `GITHUB_TOKEN` env → the env file
> specified by `-env-file` (default: `.env`).

#### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-name` | | Project display name to search for |
| `-github-org` | | GitHub organization |
| `-github-repo` | | Primary repository name (defaults to org name) |
| `-github-token` | | GitHub token (or set `GITHUB_TOKEN` env, or a `.env` file) |
| `-env-file` | `.env` | Path to a `.env` file to load (real env vars take precedence) |
| `-output-dir` | `.` | Directory to write scaffold output |
| `-layout` | `auto` | Repository layout: `auto` (detect from the landscape), `single`, or `multi` |
| `-skip-landscape` | `false` | Skip CNCF landscape YAML lookup |
| `-skip-clomonitor` | `false` | Skip CLOMonitor API lookup |
| `-skip-github` | `false` | Skip GitHub API lookup |
| `-maintainers-csv` | | Optional path to a local `project-maintainers.csv` (default: fetch fresh from `cncf/foundation`) |
| `-skip-link-check` | `false` | Skip checking generated links and handles before writing files |
| `-dry-run` | `false` | Print generated YAML without writing files |

Before writing anything, bootstrap checks every link it generated and every
maintainer handle it found. Links that return 404 are commented out under a
`# TODO` instead of failing the run (a broken repository URL is kept, flagged
with a `# TODO`, because `repositories` is required), handles that are not GitHub accounts are
moved to commented `# TODO` lines in `maintainers.yaml`, and the
`SECURITY.md` template drops its link to a policy file that does not exist.
Search the output for `TODO` before opening the pull request.

#### Data Sources and Priority

The bootstrap tool fetches data from multiple sources and merges them with this priority order:

1. **CNCF Landscape** (highest priority) - fetches `landscape.yml` from `cncf/landscape` repo for project name, description, website, repo URL, logo, twitter, maturity, category/subcategory
2. **CLOMonitor** - project metadata, scores, repository list
3. **GitHub API** (fallback) - repo description, org info, community health profile

Maintainer discovery uses the CNCF foundation maintainers CSV
([`cncf/foundation/project-maintainers.csv`](https://github.com/cncf/foundation/blob/main/project-maintainers.csv))
as the source of truth. The project being bootstrapped is matched against the
CSV's project labels case-insensitively, trying several name variants (landscape
name, project name, GitHub org, repo, and CLOMonitor name) and gathering any
per-project sub-groups (e.g. `Kubernetes steering` + `Kubernetes maintainers`).
Pass `-maintainers-csv` to read a local copy instead of fetching it. If no match
is found, the maintainer roster is left empty with a TODO.

### Leadership Generator

The `leadership-generator` tool updates files that list TOC and TAG leaders from an organization's `committees.yaml` (see [COMMITTEES.md](COMMITTEES.md)). It prints a diff by default and saves only with `-write`.

```bash
./bin/leadership-generator tags-yaml -committees ./committees.yaml -names ./names.json -file ./tags.yaml
./bin/leadership-generator owners -committees ./committees.yaml -people-config ./config.yaml \
  -approvers toc-voters -reviewers toc -file ./OWNERS
```

| Generator | Updates |
|-----------|---------|
| `tags-yaml` | TAG chairs, tech leads and TOC liaisons in `cncf/toc` `tags.yaml` |
| `toc-readme` | TOC members, alternates and liaisons in `cncf/toc` `README.md` |
| `toc-emeritus` | Adds former TOC members to `cncf/toc` `EMERITUS.md` |
| `tag-emeritus` | Adds former TAG leaders to `cncf/toc` `tags/emeritus_leaders.md` |
| `owners` | Leaders in a Prow `OWNERS` file. `-approvers` and `-reviewers` take `toc-voters`, `toc` (with alternates) or `tag:<committee id>`. CNCF staff, recognized from `-people-config`, are kept |
| `contribute-page` | Leadership sections of a `cncf/contribute-site` page. `-page` is `toc`, `tags` or the id of a TAG or TCG |
| `people-config` | Members of the TOC and TAG GitHub teams in `cncf/people` `config.yaml` |
| `toc-members` | Current election cycle in `cncf/toc-private` `reports/toc-members.yaml` |
| `liaison-tables` | TAG and TCG rows in the tag-liaison skill reference |
| `snapshot` | Changes nothing: prints the TOC and TAG part of `committees.yaml` as JSON, to detect changes that matter |

`names.json` supplies what `committees.yaml` deliberately leaves out, and accepts no other fields:

```json
{"octocat": {"name": "Mona Lisa", "company": "GitHub"}}
```

- `people-config`, `owners` and `snapshot` publish no names and do not take `-names`.
- Only leadership entries that differ are rewritten; the rest of the file, including comments, is left as it is.
- Markdown sections are found by their heading. A missing or restructured section stops the run instead of being guessed at.
- Emeritus lists are only appended to. To retire a TOC member, move them to the committee's emeritus team; to retire a TAG lead, move them to a team named `emeritus-chairs` or `emeritus-tech-leads` with `emeritus: true`.
- Whoever is listed in a non-emeritus team is current. An expired term does not remove anyone.
- When a TAG role is removed because nobody holds it, `people-config` empties its GitHub team. The TOC teams are never emptied: that stops the run.
- In the liaison tables, a TOC chair or vice-chair role that nobody holds is shown as `vacant`.
- A company of `Individual` is left blank.
- An invalid `committees.yaml` or a leader without a name stops the run, and nothing is written.

### Provisioning

The `provision.sh` script automates the end-to-end process of creating a `.project` repo for a CNCF project: repo creation, bootstrap, push, secrets, and branch protection.

```bash
# Single project (dry run)
./scripts/provision.sh --org project-copacetic --name Copacetic --dry-run

# Single project (live)
LANDSCAPE_REPO_TOKEN=ghp_xxx ./scripts/provision.sh --org project-copacetic --name Copacetic

# Batch mode
LANDSCAPE_REPO_TOKEN=ghp_xxx ./scripts/provision.sh --batch scripts/example-batch.txt

# Via Makefile
make provision ORG=project-copacetic NAME=Copacetic DRY_RUN=1
```

#### Required Environment Variables

| Variable | Description |
|----------|-------------|
| `LANDSCAPE_REPO_TOKEN` | Token with write access to `cncf/landscape` for PR creation |
| `LFX_AUTH_TOKEN` | (Optional) Token for LFX maintainer handle verification |

#### Options

| Flag | Description |
|------|-------------|
| `--org <org>` | GitHub organization |
| `--name <name>` | Project display name |
| `--repo <repo>` | Primary repo name (defaults to org) |
| `--batch <file>` | Pipe-delimited file: `org\|name\|repo` |
| `--dry-run` | Print actions without executing |
| `--skip-secrets` | Skip setting repo secrets |
| `--skip-protection` | Skip branch protection setup |
| `--bootstrap-bin <path>` | Path to bootstrap binary |

#### Batch File Format

```
# Comments start with #
# Format: org|name|repo
project-copacetic|Copacetic|copacetic
grpc|gRPC|grpc
```

#### Required Secrets (per .project repo)

| Secret | Purpose |
|--------|---------|
| `LANDSCAPE_REPO_TOKEN` | Token for `update-landscape.yml` to open PRs against `cncf/landscape` |
| `LFX_AUTH_TOKEN` | Token for `validate.yaml` to verify maintainer handles via LFX |

## GitHub Actions

All action references should be **SHA-pinned** for reproducibility.

Each action's file inputs are optional. Leave them unset and the action
discovers the repository layout for itself, validating a root `project.yaml` or
every project directory as appropriate. Setting them pins the action to one
file, which in a multi-project repository would silently skip the other
projects — so the actions emit a warning and fall back to discovery if a file
input is set in a repository that has an `org.yaml`.

### Using the Validate Project Action

```yaml
- uses: cncf/automation/.github/actions/validate-project@85e0bcd298817a6e26e286d6b22615f8c81b4e4b
  with:
    check_links: 'true'
```

### Using the Validate Maintainers Action

```yaml
- uses: cncf/automation/.github/actions/validate-maintainers@85e0bcd298817a6e26e286d6b22615f8c81b4e4b
  with:
    # Disabled until the LFX LLT issue is resolved. Validation is done manually for now.
    verify_maintainers: 'false'
    check_links: 'true'
  env:
    LFX_AUTH_TOKEN: ${{ secrets.LFX_AUTH_TOKEN }}
```

Both actions accept `check_links` (default `'false'`) and `token` (default
`github.token`). On a pull request or push, only links and handles that change
adds are checked, so an unrelated dead link never blocks a contributor or turns
`main` red (the scheduled scan reports those); the checkout needs
`fetch-depth: 0` for the base commit to be available.

### Using the Validate Committees Action

For an organization's `.project` repository that keeps a
[`committees.yaml`](COMMITTEES.md) at its root:

```yaml
- uses: cncf/automation/.github/actions/validate-committees@<sha> # pin to a commit
  with:
    committees_file: 'committees.yaml' # default
```

Unlike the project actions, `check_links` defaults to `'true'`: every new
member handle must be an existing GitHub account. As above, a pull request or
push only checks the entries it adds (with `fetch-depth: 0`). See
[COMMITTEES.md](COMMITTEES.md#adopting-it-in-an-organizations-project-repository)
for a complete workflow.

### Check Links Action

```yaml
- uses: cncf/automation/.github/actions/check-links@85e0bcd298817a6e26e286d6b22615f8c81b4e4b
  with:
    label: 'broken-links'
```

Checks every link in the repository and keeps a single issue labeled `label`
up to date: it opens one when links are broken (or reopens the most recent
closed one, so the history stays in one place), rewrites its body with the
latest results on each run, and closes it once everything resolves. Set
`fail_on_broken: 'true'` to also fail the job; a failed issue update always
fails it. The job needs `issues: write`. The scaffolded `check-links.yml`
runs it on Saturdays at 11:23 UTC (still Saturday from UTC-11 to UTC+12, and
off the top of the hour) and skips every other week, since cron cannot express
a two-week interval. GitHub disables scheduled workflows in repositories with
no activity for 60 days; re-enable it from the Actions tab if that happens.

### Landscape Update Action

```yaml
name: Update Landscape
on:
  push:
    branches: [main]
    paths:
      - 'org.yaml'
      - 'project.yaml'
      - '*/project.yaml'
  workflow_dispatch:

permissions:
  contents: read

jobs:
  update:
    runs-on: ubuntu-latest
    permissions:
      contents: write
      pull-requests: write
    steps:
      - name: Checkout
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          fetch-depth: 0

      - name: Update Landscape
        uses: cncf/automation/.github/actions/landscape-update@85e0bcd298817a6e26e286d6b22615f8c81b4e4b
        with:
          token: ${{ secrets.LANDSCAPE_REPO_TOKEN }}
```

The `*/project.yaml` filter covers the multi-project layout; it is harmless in a
single-project repository and costs nothing to keep. In a multi-project
repository the action opens one pull request per changed project.

## Maintainer Verification

When `-verify-maintainers` is enabled, handles are verified against the Linux Foundation's LFX platform. Set `LFX_AUTH_TOKEN` for production use.

Environment variables:

| Variable | Description |
|----------|-------------|
| `LFX_AUTH_TOKEN` | Bearer token for LFX API |
| `MAINTAINER_API_ENDPOINT` | Alternative verification endpoint |
| `MAINTAINER_API_STUB` | Set to `fail` to simulate verification failure |
| `REPO_ROOT` | Repository root for resolving relative config paths |

## Development

```bash
make build          # Build all binaries to bin/
make docker-build   # Build Docker image
make test           # Run tests
make test-coverage  # Run tests with coverage report
make provision      # Provision a .project repo (prints usage)
make fmt            # Format code
make lint           # Run linter (requires golangci-lint)
make security       # Run security checks (requires gosec)
make clean          # Clean build artifacts
```

### Docker

```bash
docker build -t dot-project-validator .

# Run validator
docker run --rm -v $(pwd)/testdata:/app/testdata dot-project-validator -config /app/testdata/projectlist.yaml

# Run landscape-updater
docker run --rm --entrypoint landscape-updater dot-project-validator --help
```

## Implementation Guide for CNCF Projects

### Quick Start for Projects

1. **Create a `project.yaml` file** in your repository root with your project metadata (see Schema section above).

2. **Create a `MAINTAINERS.yaml` file** (optional but recommended):

```yaml
maintainers:
  - project_id: "your-project"
    teams:
      - name: "your-project-maintainers"
        members:
          - githubuser1
          - githubuser2
```

Each maintainer entry must contain at least one team with `managed: true` (the default when `managed` is omitted) that has at least one member. Team names are free-form (e.g. `maintainers`, `committers`, `reviewers`, `emeritus`); set `managed: false` on teams that should be tracked but excluded from CNCF resource provisioning (handle verification, mailing lists, service desk, Copilot seats). Handles are normalized (trimmed and stripped of leading `@`) before verification.

Prefixing the team name with the project slug is what the bootstrap tool
generates. GitHub teams are org-scoped, so in an organization that hosts (or one
day may host) more than one CNCF project, an unprefixed `maintainers` team would
collide.

#### Service desk team

CNCF Jira Service Desk seats are limited. By default **every** maintainer of a qualifying project gets a seat, so a project with more maintainers than it needs seats for can narrow access by adding a `servicedesk` team that lists the subset of maintainers who should have it:

```yaml
maintainers:
  - project_id: "your-project"
    org: "your-org"
    teams:
      - name: "your-project-maintainers"
        members:
          - githubuser1
          - githubuser2
          - githubuser3
      - name: "servicedesk"
        members:
          - githubuser1
          - githubuser3
```

How [cncf/maintainer-manager](https://github.com/cncf/maintainer-manager) resolves this:

| In `maintainers.yaml` | Result |
|------------------------|--------|
| No `servicedesk` team | Every maintainer gets service desk access (`service_desk_source: all_maintainers`) |
| `servicedesk` team with members | Only those members get access (`service_desk_source: servicedesk_team`) |
| `servicedesk` team that is empty, or lists nobody who is a maintainer | Warning only; existing access is left unchanged so a data error never revokes seats |

Notes:

- A handle must appear in **both** the maintainers team and the `servicedesk` team. Handles listed only under `servicedesk` are warned about and ignored. Duplicate handles are only rejected within a single team, so the same handle can safely appear in both.
- `servicedesk`, `service-desk`, and `service_desk` are all recognized as the team name.

3. **Add GitHub Actions** to automatically validate changes (see GitHub Actions section above).

### Benefits for Projects

- **Automated validation**: Catch metadata errors before they propagate
- **Landscape sync**: Automatically update CNCF Landscape when your metadata changes
- **Maintainer verification**: Optional validation of maintainer GitHub handles
- **Change detection**: SHA256-based caching detects only meaningful changes

### Required Files

| File | Required | Purpose |
|------|----------|---------|
| `project.yaml` | Yes | Core project metadata and references |
| `MAINTAINERS.yaml` | Recommended | Maintainer roster for verification |
| `SECURITY.md` | Recommended | Security policy (referenced in project.yaml) |
| `CONTRIBUTING.md` | Recommended | Contribution guidelines |
| `GOVERNANCE.md` | Recommended | Project governance document |

In a [multi-project repository](#repository-layouts), `project.yaml` and
`maintainers.yaml` live in each project's directory rather than at the root, and
an `org.yaml` index at the root is required.

An organization's `.project` repository may also keep an org-level
`committees.yaml` at its root for its governance bodies; it is optional and
validated separately (see [COMMITTEES.md](COMMITTEES.md)).

## Schema Versioning

The `schema_version` field is required and validated. Currently supported: `1.0.0`.

`org.yaml` carries its own independent `schema_version`, also currently `1.0.0`.
The multi-project layout introduced no change to the `project.yaml` schema, so
existing files did not need a version bump.

New schema versions will be added as the format evolves. The validator supports multiple versions simultaneously to allow gradual migration.

## Support

For questions or issues with the validation tools:
- Open an issue in [cncf/automation](https://github.com/cncf/automation)
- Check existing examples in `utilities/dot-project/example/`
