# Project Status Audit

This utility generates a canonical list of CNCF project statuses from the LFX PCC API and audits that source of truth against CNCF Landscape, CLOMonitor, the Foundation maintainers CSV, DevStats, and Artwork. A separate workflow reports [LFX Insights](https://insights.linuxfoundation.org/) health tiers.

## What it does

- Fetches PCC projects from LFX and writes `datasources/pcc_projects.yaml` (source of truth)
  - Active CNCF projects grouped by category (`Graduated`, `Incubating`, `Sandbox`)
  - `forming_projects` (status: “Formation - Exploratory”)
  - `archived_projects` (anything not Active or Forming)
- Downloads a reproducible snapshot of public sources into `datasources/`:
  - `landscape.yml`, `clomonitor.yaml`, `project-maintainers-.project.csv`, `devstats.html`, `artwork.md`
- The Insights workflow produces `datasources/lfx_insights_health.yaml` and `audit/project_health.md` together, using the committed PCC project list. Health tiers are word-only; partial tiers retain a `Partial` label.
- The health report flags Graduated, Incubating, and Sandbox projects with Concerning, Critical, missing, unavailable, or unrecognized tiers as anomalies. Archived, forming, and prospect projects remain in their sections but are not flagged as health anomalies.
- Audits and writes:
  - `audit/status_audit.md` — anomalies only; sorted Graduated → Incubating → Sandbox → Forming → Archived, A–Z within each
  - `audit/all_statuses.md` — all projects; anomalies section first, then the same status sections
- Missing values are rendered as “-”. A project is included in **Anomalies** if:
  - Any **lifecycle** source is missing (“-” for Landscape, empty for CLOMonitor / Maintainers / DevStats / Artwork), OR
  - Any of those sources reports a status different from PCC.

## Files

| Path | Role |
|------|------|
| `scripts/fetch_pcc_projects.py` | Calls LFX PCC API; writes `pcc_projects.yaml` (requires `LFX_TOKEN`) |
| `scripts/fetch_lfx_insights_health.py` | Builds a word-only `lfx_insights_health.yaml` from Insights project pages + badge (no token; archived status from page) |
| `scripts/generate_project_health.py` | Builds `audit/project_health.md` from the PCC list and health snapshot |
| `scripts/audit_landscape_status.py` | Compares lifecycle sources and writes the status audit reports |
| `scripts/landscape_source_diff.py` | Compare active PCC projects with Landscape and CLOMonitor, including GitHub organization matches → `audit/landscape_data_integrity_audit/landscape_source_diff.{md,json}` |
| `scripts/repo_url_landscape_healthcheck.py` | Build both PCC-focused and CLOMonitor-focused repo URL anomalies from `landscape_source_diff.json` (`repo_url` findings) using `curl` checks, GitHub org-match alignment, and final destination comparison → `audit/landscape_data_integrity_audit/repo_url_pcc_landscape_anomalies.md`, `audit/landscape_data_integrity_audit/repo_url_landscape_clomonitor_anomalies.md` |
| `.github/workflows/sync-pcc-and-audit-statuses.yml` | Manual workflow: PCC + snapshots + audit → PR |
| `.github/workflows/landscape-data-content-auditor.yml` | Manual workflow: mint a production V1 M2M token, refresh audit inputs, run both Landscape audit scripts, and open a PR for changed inputs and reports |
| `.github/workflows/sync-lfx-insights-health.yml` | Weekly (Sunday UTC) + manual: refresh the Insights snapshot and health report → PR |
| `datasources/pcc_projects.yaml` | Generated PCC data |
| `datasources/landscape_audit_pcc_projects.yaml` | Generated active CNCF PCC project snapshot for the Landscape audit, excluding TAGs |
| `datasources/lfx_insights_health.yaml` | Generated Insights health tiers |
| `datasources/` | Other source snapshots |
| `audit/status_audit.md` | Generated anomalies table |
| `audit/all_statuses.md` | Generated full table |
| `audit/project_health.md` | Generated health tiers and anomalies |
| `audit/landscape_data_integrity_audit/landscape_source_diff.{md,json}` | Generated landscape vs PCC / CLOMonitor diff |
| `audit/landscape_data_integrity_audit/repo_url_pcc_landscape_anomalies.md` | Generated PCC-focused repo URL anomalies from `landscape_source_diff.json` |
| `audit/landscape_data_integrity_audit/repo_url_landscape_clomonitor_anomalies.md` | Generated CLOMonitor-focused repo URL anomalies from `landscape_source_diff.json` |

## Data sources

- **PCC:** LFX `project-service` API (see `fetch_pcc_projects.py`)
- **Landscape:** `https://raw.githubusercontent.com/cncf/landscape/master/landscape.yml`
- **CLOMonitor:** `https://raw.githubusercontent.com/cncf/clomonitor/main/data/cncf.yaml`
- **Maintainers:** `https://raw.githubusercontent.com/cncf/foundation/main/project-maintainers-.project.csv`
- **DevStats:** `https://devstats.cncf.io/`
- **Artwork README:** `https://raw.githubusercontent.com/cncf/artwork/main/README.md`
- **LFX Insights:** Project overview HTML ([insights.linuxfoundation.org](https://insights.linuxfoundation.org/)) plus the public badge; slug candidates follow PCC **name** then **`slug`** when they differ (see Notes).

## GitHub Actions (recommended)

### PCC sync + audit

1. Make the organization secrets **`LFX_PROD_CLIENT_ID`** and **`LFX_PROD_CLIENT_SECRET`** available to the repository. The workflow exchanges them for a short-lived production V1 token.
2. Ensure Actions can write contents and open PRs with `GITHUB_TOKEN`.
3. **Actions → “Sync PCC and Audit CNCF Project Statuses” → Run workflow**
4. Review the PR: `pcc_projects.yaml`, `datasources/**`, `audit/status_audit.md`, `audit/all_statuses.md`

### LFX Insights health snapshot and report (no `LFX_TOKEN`)

1. **Actions → “Sync LFX Insights health scores” → Run workflow** (or wait for the weekly Sunday schedule).
2. Review and merge the PR that updates `datasources/lfx_insights_health.yaml` and `audit/project_health.md` together.

This workflow uses the committed PCC snapshot. Run and merge the PCC sync first to refresh the project list. Transient Insights request failures stop publication instead of replacing the snapshot with missing results.

### Landscape data content auditor

1. Make the organization secrets **`LFX_PROD_CLIENT_ID`** and **`LFX_PROD_CLIENT_SECRET`** available to the repository.
2. **Actions → “Landscape Data Content Auditor” → Run workflow**. The workflow refreshes active PCC projects, Landscape, and CLOMonitor before auditing them.
3. Review the PR containing changed input snapshots and reports under `audit/landscape_data_integrity_audit/`.

The organization comparison checks every GitHub owner listed in CLOMonitor against the PCC owner. Missing or non-GitHub URLs make an otherwise matching comparison incomplete; owner comparison does not follow redirects. When a project has multiple matching Landscape entries, entries marked with a CNCF maturity take precedence over unmarked entries.

## Run locally

Dependencies: Python 3.11+; `pip install -r requirements.txt` (run from this directory)

**PCC YAML** (writes `datasources/pcc_projects.yaml`):

```bash
export LFX_TOKEN=your_lfx_token
cd utilities/audit_project_lifecycle_across_tools
python scripts/fetch_pcc_projects.py
```

**LFX Insights health snapshot and report** (requires `pcc_projects.yaml`):

```bash
cd utilities/audit_project_lifecycle_across_tools
python scripts/fetch_lfx_insights_health.py
python scripts/generate_project_health.py
```

**Landscape vs PCC / CLOMonitor diff** (requires `landscape.yml`, `landscape_audit_pcc_projects.yaml`, `clomonitor.yaml` under `datasources/`):

```bash
cd utilities/audit_project_lifecycle_across_tools
python scripts/fetch_pcc_projects.py --active-only --output datasources/landscape_audit_pcc_projects.yaml
python scripts/landscape_source_diff.py
```

**Repo URL anomaly reports from source diff** (requires `landscape_source_diff.json`; no `LFX_TOKEN`):

```bash
cd utilities/audit_project_lifecycle_across_tools
python scripts/repo_url_landscape_healthcheck.py
```

Generates:
- `audit/landscape_data_integrity_audit/repo_url_pcc_landscape_anomalies.md`
- `audit/landscape_data_integrity_audit/repo_url_landscape_clomonitor_anomalies.md`

**Audit reports:**

```bash
cd utilities/audit_project_lifecycle_across_tools
python scripts/audit_landscape_status.py
```

Outputs: `audit/status_audit.md`, `audit/all_statuses.md`, and any missing `datasources/*` snapshots downloaded on first run.

## Notes and assumptions

- PCC is the source of truth for **lifecycle** labels; external sources are compared to PCC categories (Graduated, Incubating, Sandbox, Archived, Forming, Prospect as applicable). The generated Foundation maintainers CSV also derives lifecycle data from PCC, so this comparison detects publication drift rather than providing an independent assessment.
- Health tiers are not compared to PCC lifecycle statuses. Missing and below-Fair tiers are reported as health anomalies for active projects.
- TAGs are excluded from the PCC categories section in `pcc_projects.yaml`.
- PCC entries with `status: Formation - Disengaged` are excluded from audit outputs.
- PCC entries with `status: Formation - Engaged` are treated as **Forming** in the audit.
- Landscape matching uses aliases (parentheticals, suffix trimming, Unicode normalization, `lfx_slug`, hyphen/space variants) — see `audit_landscape_status.py`.
- In `repo_url_landscape_clomonitor_anomalies.md`, archived projects are intentionally ignored because CLOMonitor removes archived projects quickly.
- DevStats parsing uses page row headings (“Graduated”, “Incubating”, “Sandbox”, “Archived”).
- LFX Insights fetch loads each project’s Insights **page** first. If the page shows the project as **Archived** there, we store **Insights Health** = `Archived` and no score (the public badge alone can still show another label and is not used in that case). URL slugs are tried as: slug derived from PCC **name** (same as the audit “Project” column), then PCC **`slug`** when it differs (e.g. CubeFS → `chubaofs`).
