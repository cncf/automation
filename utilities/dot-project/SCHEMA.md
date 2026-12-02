# .project Schema Specification

**Version:** 1.0.0
**Status:** Active

This document defines the schema for CNCF `.project` repository metadata files.

## Repository layouts

A `.project` repository uses one of two layouts.

**Single-project (default).** `project.yaml` and `maintainers.yaml` sit at the
repository root. This is what almost every CNCF project needs, and it remains
the layout produced when nothing indicates otherwise.

```
.project/
├── project.yaml
├── maintainers.yaml
└── .github/workflows/
```

**Multi-project.** A few GitHub organizations host more than one distinct CNCF
project — `spiffe` holds both SPIFFE and SPIRE, and `spinframework` holds both
Spin and SpinKube. These are separately accepted projects with their own
maturity, their own landscape entry, and frequently their own maintainers, so
they cannot share a single `project.yaml`. Such a repository declares an
`org.yaml` index at its root and gives every project its own directory:

```
.project/
├── org.yaml
├── spiffe/
│   ├── project.yaml
│   └── maintainers.yaml
├── spire/
│   ├── project.yaml
│   └── maintainers.yaml
└── .github/workflows/
```

The presence of `org.yaml` is the only thing that selects the multi-project
layout; every tool detects it automatically. The two layouts are mutually
exclusive: when `org.yaml` exists, a root `project.yaml` or `maintainers.yaml`
is an error, because it would be ambiguous which project it described.

Project directories are exactly one level deep. That is what lets workflows use
an unambiguous `*/project.yaml` path filter rather than a recursive glob that
would also match unrelated files.

## org.yaml

`org.yaml` is deliberately *only* an index. It names the projects in the
repository and where they live, and carries no project metadata of its own.

Shared values are not hoisted into it even when several projects genuinely share
them. A value that looks shared today — a security contact, an adopters list —
is routinely project-specific tomorrow (SPIRE maintainers handle their own
security reports while the SPIFFE Steering Committee handles the rest), and
hoisting it would mean no single file fully describes a project. Every
`project.yaml` therefore stands alone, exactly as it does in the single-project
layout.

### Top-Level Fields

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `schema_version` | string | Yes | `org.yaml` schema version | Must be a supported version (currently `"1.0.0"`) |
| `org` | string | Yes | The GitHub organization that owns this repository | Non-empty |
| `projects` | OrgProjectEntry[] | Yes | The CNCF projects in this organization | At least two entries; `id` values must be unique |

`org.yaml` has its own version line, independent of `project.yaml`. The
multi-project layout introduced no change to the `project.yaml` schema, so
`project.yaml` stays at `1.0.0`.

### OrgProjectEntry

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `id` | string | Yes | Project identifier, and by default the directory name | Lowercase alphanumeric and hyphens only, no leading/trailing hyphens; unique within the file |
| `path` | string | No | Directory holding the project, when it differs from `id` | Relative, exactly one level deep, no `.`/`..` segments, not dot-prefixed |

Use `path` only when a directory has to be named something other than the
project id. Omitting it is the norm.

### Example

```yaml
schema_version: "1.0.0"
org: "spiffe"

projects:
  # SPIFFE (graduated)
  - id: "spiffe"
  # SPIRE (graduated)
  - id: "spire"
```

### Validation

When `org.yaml` is present:

- A root `project.yaml` or `maintainers.yaml` is an error.
- Every declared project must have a directory containing both `project.yaml`
  and `maintainers.yaml`.
- A directory that looks like a project directory but is not declared in
  `org.yaml` is an error — silently ignoring it would let a project drop out of
  every automation without anyone noticing.
- Each `project.yaml`'s `slug` and each `maintainers.yaml`'s `project_id` must
  match the directory's project id, so that the routing key is the same
  everywhere.
- A `slug` may not be reused across projects in the repository.

A team name may appear in more than one project. GitHub teams are org-scoped, so
one team that appears twice is one team whose membership is the union of both
definitions. This is legitimate — a shared steering committee, or an
"authentication" team staffed partly from each project — so it is reported as a
warning, never an error, when the member lists differ.

## project.yaml

### Top-Level Fields

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `schema_version` | string | Yes | Schema version | Must be a supported version (currently `"1.0.0"`) |
| `slug` | string | Yes | Unique project identifier | Lowercase alphanumeric and hyphens only, no leading/trailing hyphens |
| `name` | string | Yes | Project display name | Non-empty |
| `description` | string | Yes | One-line project description | Non-empty |
| `type` | string | No | Project type | Free text (e.g., `"project"`, `"platform"`, `"specification"`) |
| `package_managers` | map[string](string\|string[]) | No | Registry identifiers. Each value is a single string or a list of strings (e.g., multiple Docker images) | All values must be non-empty strings |
| `project_lead` | string \| string[] | No | One or more primary contact GitHub handles or teams. Accepts a plain string (single lead, backward-compatible) or a YAML list (multiple leads) | Non-empty if present; `@` prefix is stripped; each entry can be a GitHub handle (e.g., `jdoe`) or a GitHub team (e.g., `org/team-name`) |
| `slack_channels` | SlackChannel[] | No | One or more CNCF Slack channels | Each `name` must start with `#`; at most one entry may set `primary: true` |
| `maturity_log` | MaturityEntry[] | Yes | Maturity phase history | At least one entry; chronological order |
| `repositories` | (string \| RepositoryEntry)[] | Yes | Repository URLs with optional metadata. Each entry can be a plain URL string (backward-compatible) or an object with `url` and optional `tags` | At least one entry; each must have a valid HTTP(S) URL |
| `website` | string | No | Project website | Valid HTTP(S) URL if present |
| `adopters` | PathRef | No | Link to ADOPTERS.md or adopters list | Path must be non-empty if present |
| `artwork` | string | No | Artwork/logo URL | Valid HTTP(S) URL if present |
| `social` | map[string]string | No | Social platform URLs | All values must be valid HTTP(S) URLs |
| `mailing_lists` | string[] | No | Mailing list addresses | |
| `audits` | Audit[] | No | Security/performance audits | |
| `security` | SecurityConfig | No | Security policy references | |
| `governance` | GovernanceConfig | No | Governance document references | |
| `legal` | LegalConfig | No | Legal document references | |
| `documentation` | DocumentationConfig | No | Documentation references | |
| `landscape` | LandscapeConfig | No | CNCF Landscape location | Both fields required if section present |

### MaturityEntry

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `phase` | string | Yes | Maturity phase | One of: `sandbox`, `incubating`, `graduated`, `archived` |
| `date` | datetime | Yes | Date of phase transition | ISO 8601 format |
| `issue` | string | Yes | TOC issue URL | Non-empty |

### RepositoryEntry

Each entry in the `repositories` list can be either a plain URL string or an object:

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `url` | string | Yes | Repository URL | Valid HTTP(S) URL |
| `tags` | string[] | No | Labels/categories for grouping (e.g., `core`, `sig-apps`, `tooling`) | Each tag must be non-empty |
| `primary` | boolean | No | Whether this is the main project repository | At most one entry per project may be `true` |

Example:

```yaml
repositories:
  - url: "https://github.com/helm/helm"
    primary: true
  - url: "https://github.com/helm/chart-testing"
    tags: [tooling]
  - url: "https://github.com/helm/helm-www"
    tags: [docs]
```

### SlackChannel

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `name` | string | Yes | Channel name (e.g., `#kubernetes-dev`) | Must start with `#` |
| `workspace` | string | No | Slack workspace identifier (e.g., `cncf`) | |
| `link` | string | No | Invite or channel URL | Valid HTTP(S) URL if present |
| `primary` | boolean | No | Whether this is the primary channel most end-users should join | At most one entry per project may be `true` |

Example:

```yaml
slack_channels:
  - name: "#kubernetes-users"
    workspace: "cncf"
    link: "https://cloud-native.slack.com/messages/kubernetes-users"
    primary: true
  - name: "#kubernetes-dev"
    workspace: "cncf"
    link: "https://cloud-native.slack.com/messages/kubernetes-dev"
```

### Audit

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `date` | datetime | Yes | Audit date | ISO 8601 format |
| `type` | string | Yes | Audit type | Non-empty (e.g., `"security"`, `"performance"`) |
| `url` | string | Yes | Report URL | Valid HTTP(S) URL |

### SecurityConfig

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `policy` | PathRef | No | Security policy file | Path must be non-empty if present |
| `threat_model` | PathRef | No | Threat model document | Path must be non-empty if present |
| `contact` | SecurityContact | No | Security contact information | At least one of `email` or `advisory_url` required when present |

### SecurityContact

At least one of `email` or `advisory_url` must be provided when the `contact` section is present.

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `email` | string | No* | Security contact email | Valid email address (RFC 5322) if present |
| `advisory_url` | string | No* | GitHub URL for reporting security issues (e.g., the repo's Security Advisory form or a SECURITY.md file) | Must be a `https://github.com/{org}/{repo}/...` URL |

\* At least one of `email` or `advisory_url` is required when the section is present.

### GovernanceConfig

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `contributing` | PathRef | No | Contributing guide | Path must be non-empty if present |
| `codeowners` | PathRef | No | CODEOWNERS file | Path must be non-empty if present |
| `governance_doc` | PathRef | No | Governance document | Path must be non-empty if present |
| `gitvote_config` | PathRef | No | GitVote configuration | Path must be non-empty if present |
| `vendor_neutrality_statement` | PathRef | No | Vendor neutrality statement | Path must be non-empty if present |
| `decision_making_process` | PathRef | No | Decision-making process documentation | Path must be non-empty if present |
| `roles_and_teams` | PathRef | No | Roles and teams documentation | Path must be non-empty if present |
| `code_of_conduct` | PathRef | No | Code of conduct | Path must be non-empty if present |
| `sub_project_list` | PathRef | No | Subproject listing | Path must be non-empty if present |
| `sub_project_docs` | PathRef | No | Subproject documentation | Path must be non-empty if present |
| `contributor_ladder` | PathRef | No | Contributor ladder documentation | Path must be non-empty if present |
| `change_process` | PathRef | No | Change process documentation | Path must be non-empty if present |
| `comms_channels` | PathRef | No | Communication channels listing | Path must be non-empty if present |
| `community_calendar` | PathRef | No | Community calendar | Path must be non-empty if present |
| `contributor_guide` | PathRef | No | Contributor guide | Path must be non-empty if present |
| `maintainer_lifecycle` | MaintainerLifecycle | No | Maintainer lifecycle documentation | |

### MaintainerLifecycle

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `onboarding_doc` | PathRef | No | Maintainer onboarding documentation | Path must be non-empty if present |
| `progression_ladder` | PathRef | No | Maintainer advancement path (committer → maintainer → lead) | Path must be non-empty if present |
| `mentoring_program` | string[] | No | URLs to mentoring/support program documentation | All must be valid HTTP(S) URLs if present |
| `offboarding_policy` | PathRef | No | Emeritus/offboarding policy documentation | Path must be non-empty if present |

### LegalConfig

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `license` | PathRef | No | License file | Path must be non-empty if present |
| `identity_type` | IdentityType | No | Contributor identity agreement | |

### IdentityType

DCO can be used alone, or DCO + CLA together. By default, CLA requires DCO (the baseline requirement). Some projects have an exception to use CLA without DCO; set `cla_only: true` for those.

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `has_dco` | boolean | No | Whether the project uses DCO | Defaults to false |
| `has_cla` | boolean | No | Whether the project uses CLA | Requires `has_dco` to be true unless `cla_only` is true |
| `cla_only` | boolean | No | Exception: allows CLA without DCO | Requires `has_cla` to be true |
| `dco_url` | PathRef | No | Link to DCO document | Path must be non-empty if present |
| `cla_url` | PathRef | No | Link to CLA document | Path must be non-empty if present |

### DocumentationConfig

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `readme` | PathRef | No | README file | Path must be non-empty if present |
| `support` | PathRef | No | Support document | Path must be non-empty if present |
| `architecture` | PathRef | No | Architecture document | Path must be non-empty if present |
| `api` | PathRef | No | API documentation | Path must be non-empty if present |

### LandscapeConfig

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `category` | string | Yes* | Landscape category | Required when section is present |
| `subcategory` | string | Yes* | Landscape subcategory | Required when section is present |

### PathRef

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `path` | string | Yes | File path or URL |

PathRef values should be **full GitHub URLs** (e.g., `https://github.com/org/repo/blob/main/SECURITY.md`). Relative file paths (e.g., `SECURITY.md`) are accepted for backward compatibility but full URLs are the standard for new repos. The bootstrap tool always generates full URLs.

## maintainers.yaml

### Top-Level

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `maintainers` | MaintainerEntry[] | Yes | At least one entry |

### MaintainerEntry

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `project_id` | string | Yes | Project slug | Must match `slug` in project.yaml |
| `org` | string | No | GitHub organization | |
| `teams` | Team[] | Yes | Team definitions | At least one managed team required |

### Team

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `name` | string | Yes | Team name | Any descriptive name (e.g., `maintainers`, `committers`, `reviewers`, `emeritus`). In a multi-project repository the same name may appear in several projects; GitHub teams are org-scoped, so the team's membership is the union of those definitions |
| `members` | string[] | Yes | GitHub handles | At least one managed team must have members; normalized (trimmed, `@` stripped) |
| `managed` | bool | No | Whether team is provisioned to CNCF resources | Defaults to `true` if omitted. Teams with `managed: false` are excluded from handle verification, mailing lists, service desk, and Copilot seat provisioning |

This schema records GitHub handles and team membership only; it has no field
for a maintainer's name, email, or company affiliation. Keep current affiliation
visible in the project's public maintainer or governance documentation, and
keep each maintainer's LFID profile at [openprofile.dev](https://openprofile.dev)
accurate. Changes to one do not update the others.

## Validation Rules

1. **Unknown fields are rejected** -- any field not in this schema causes a validation error
2. **URL validation** -- all URLs must have `http://` or `https://` scheme and a valid domain
3. **Email validation** -- uses RFC 5322 parsing
7. **Slug format** -- lowercase letters, digits, and hyphens; no leading/trailing hyphens
5. **Maturity ordering** -- maturity_log entries must be in chronological order
6. **Handle normalization** -- leading `@` and whitespace are stripped; duplicates are detected case-insensitively
7. **Required managed team** -- every maintainer entry must include at least one team with `managed: true` (or `managed` omitted) that has at least one member
8. **`name` is the landscape key** -- the landscape updater matches a landscape item by `name` *and* repository URL. If `name` does not match the item's name in `cncf/landscape`, the updater finds nothing to update and emits a warning rather than silently succeeding. This matters most in a multi-project repository, where two sibling projects have similar names and it is easy to give one of them the other's landscape name.

### Link resolution (opt-in)

Schema validation checks URL *format* only, and PathRef values only for being
non-empty. With `-check-links` (or `check_links: 'true'` in the actions) the
validator also checks that each URL, PathRef and maintainer handle resolves:

- **Broken (error):** HTTP 404/410, a GitHub handle that is not a user or
  organization, or a value that is not an `http(s)` URL (for example a PathRef
  of `htps://…`). Relative PathRefs are resolved against the primary repository.
- **Warning:** `XXX`/`TODO` placeholders, plain `http://` URLs, and any other
  failure (403, 429, 5xx, timeouts), since those are often transient.

On pull requests and pushes only the links that change adds are checked.

### Multi-project repositories

These rules apply additionally when `org.yaml` is present; see
[Repository layouts](#repository-layouts) for the full list.

9. **No root metadata** -- a root `project.yaml` or `maintainers.yaml` is an error
10. **Declared and present must agree** -- every declared project needs a directory with both files, and every undeclared project-shaped directory is an error
11. **Identity must match the directory** -- `slug` and `project_id` must both equal the project's `id`
12. **Slugs are unique** -- no two projects in the repository may share a slug

## committees.yaml

`committees.yaml` describes an organization's governance bodies (for CNCF: the
TOC, TAGs and their subprojects, the End User TAB, the Governing Board and
staff), the role teams inside each body, and who holds each role and for which
term. It lives in the organization's `.project` repository (for CNCF,
`cncf/.project`) and is independent of `project.yaml`/`maintainers.yaml`.
Nothing in the schema is CNCF-specific, so another organization can adopt it
unchanged. Requirements and design rationale are in
[COMMITTEES.md](COMMITTEES.md); a complete example is
[example/committees.yaml](example/committees.yaml).

Validate with `validator -committees committees.yaml`, or in CI with the
[`validate-committees`](../../.github/actions/validate-committees/action.yml)
action. Both check that every member handle is an existing GitHub account and
every `url` resolves (404/410 fails); pass `-check-links=false` (or
`check_links: 'false'`) to skip this offline. The validator reads the GitHub
token from `GITHUB_TOKEN` or `GH_TOKEN`, then the `-env-file` (default `.env`),
then `gh auth token`; without one, rate-limited lookups are only warnings.

### Top-Level

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `schema_version` | string | Yes | `"1.1.0"` (current) or `"1.0.0"`. `1.0.0` files stay valid but cannot use `liaison_groups` |
| `org` | string | No | GitHub organization that owns the `github_teams` |
| `liaison_groups` | LiaisonGroup[] | No | Groups members may be liaison to whose rosters are not kept in the file. Requires `1.1.0` |
| `committees` | Committee[] | Yes | At least one entry |

### LiaisonGroup

A liaison target that is not a committee, such as a community group with no
formal roster. It declares only an id and a name: no members, teams or
personal data, and no other fields are accepted.

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `id` | string | Yes | Stable identifier used in `liaison` lists | Slug; unique across `liaison_groups` and committee `id`s |
| `name` | string | Yes | Display name | |
| `url` | string | No | Home page | `http(s)` URL |

```yaml
liaison_groups:
  - id: tcg-artificial-intelligence
    name: TCG Artificial Intelligence
```

### Committee

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `id` | string | Yes | Stable identifier | Slug; unique in the file |
| `name` | string | Yes | Display name | |
| `description` | string | No | One-line purpose | |
| `type` | string | No | Free-form category, e.g. `toc`, `tag`, `subproject`, `board`, `staff` | |
| `url` | string | No | Home page or charter | `http(s)` URL |
| `teams` | CommitteeTeam[] | Yes | Roles in the committee | At least one; at least one must be non-emeritus |

### CommitteeTeam

A team is a **role** (members, alternates, tech-leads, ...). The same person
may hold several roles, so may appear in several teams. A position held within
a team, such as chair of the TOC members, is a member's `role` rather than a
separate team, and a member's liaison duties to other committees are its
`liaison` list.

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `name` | string | Yes | Role name | Slug; unique within the committee |
| `github_teams` | string[] | No | GitHub team slugs this role grants | Slugs; no duplicates. A GitHub team's intended membership is the union of the current members of every non-emeritus role that lists it |
| `emeritus` | bool | No | Past role holders, kept for the record | Default `false`; cannot have `github_teams`; every member needs an `end` |
| `members` | CommitteeMember[] | Yes | Role holders | At least one; leave a role out until it is filled |

### CommitteeMember

Members are always mappings; a bare handle string is an error. Members are
identified by GitHub handle only: names and affiliations come from the
member's LFID profile, not from this file.

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `github` | string | Yes | GitHub handle | No leading `@`; valid GitHub login |
| `role` | string | No | Position within the team, e.g. `chair`, `vice-chair` | Slug |
| `liaison` | string[] | No | Committees or liaison groups the member is liaison to, e.g. `[tag-infrastructure, tcg-artificial-intelligence]` | Non-empty list; each entry is the `id` of another committee or of a `liaison_groups` entry in the file, listed once |
| `elected_by` | string | Yes | Body or constituency that elected/appointed the person (e.g. `Governing Board`, `End User TAB`, `TOC`) | Non-empty free text |
| `start` | date | Yes | Term start | `YYYY-MM-DD` |
| `end` | date | No | Term end; omit it when the term has no fixed end (staff, board seats) | `YYYY-MM-DD` after `start`; required in emeritus teams |

No other member fields are accepted (including `name` and `company`), so
emails and other personal data cannot be added by accident.

### committees.yaml validation rules

Errors fail validation:

1. A file with more than one YAML document; unknown fields at any level, duplicate keys, and bare-string members
2. Missing required fields, bad slugs, bad handles, bad dates, `end` not after `start`
3. Duplicate committee or liaison group `id`s (one namespace), duplicate team names in a committee; a `liaison` entry that is repeated, is not a committee or liaison group `id` in the file, or is the member's own committee
4. An unsupported `schema_version`, or `liaison_groups` in a `1.0.0` file
5. A team with no members, or a committee whose teams are all emeritus
6. Emeritus teams that grant GitHub teams, or emeritus members without an `end`
7. A handle repeated within one team with **overlapping** terms (case-insensitive); a missing `end` counts as open. Repeats with disjoint terms record re-elections or separate stints

Warnings never fail validation, so a file does not start failing CI just
because time passed:

- A non-emeritus member whose `end` is in the past (renew the term or move them to the emeritus team)
- An emeritus member whose `end` is in the future