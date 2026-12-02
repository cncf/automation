package projects

import "time"

// Centralized runtime config defaults for the dot-project tooling.

const (
	// DefaultHTTPTimeout is the timeout applied to all outbound HTTP
	// clients (validator, bootstrap sources, etc.).
	DefaultHTTPTimeout = 30 * time.Second

	// DefaultDCOCommitSampleSize is how many recent commits we fetch when
	// detecting whether a repo uses DCO (Signed-off-by).
	DefaultDCOCommitSampleSize = 20

	// DefaultDCOSignedRatio is the minimum ratio of Signed-off-by commits
	// to total sampled commits before we consider DCO "enabled".
	DefaultDCOSignedRatio = 0.5

	// DefaultFuzzyMatchWeight is the weight applied to partial word-match
	// scores when fuzzy-matching project names against landscape entries.
	DefaultFuzzyMatchWeight = 0.5

	// DefaultFoundationMaintainersCSVURL is the canonical source of truth for
	// CNCF project maintainers, published by the foundation. It is fetched
	// fresh on each run unless the caller overrides it with a local file path.
	DefaultFoundationMaintainersCSVURL = "https://raw.githubusercontent.com/cncf/foundation/main/project-maintainers.csv"

	// DefaultGitHubAPIURL is the base URL for the GitHub REST API.
	DefaultGitHubAPIURL = "https://api.github.com"

	// DefaultGitHubGraphQLURL is the GitHub GraphQL API endpoint.
	DefaultGitHubGraphQLURL = "https://api.github.com/graphql"

	// DefaultLinkCheckConcurrency is how many links are checked in parallel.
	// It stays well below GitHub's secondary rate limit on concurrent requests.
	DefaultLinkCheckConcurrency = 8

	// DefaultLinkCheckRecheckDelay is how long the checker waits before
	// re-fetching a link that returned 404/410, so a momentary outage is not
	// reported as a broken link.
	DefaultLinkCheckRecheckDelay = 10 * time.Second

	// OrgFileName is the org.yaml index found at the root of a .project
	// repository whose GitHub organization hosts multiple CNCF projects.
	OrgFileName = "org.yaml"

	// ProjectFileName is the per-project metadata file. It lives at the
	// repository root in single-project repos, and inside each project
	// directory in multi-project repos.
	ProjectFileName = "project.yaml"

	// MaintainersFileName is the per-project maintainer roster, colocated
	// with its ProjectFileName.
	MaintainersFileName = "maintainers.yaml"

	// CommitteesFileName is the roster of an organization's governance
	// bodies (committees, boards, TAGs, staff), kept at the root of the
	// organization's .project repository.
	CommitteesFileName = "committees.yaml"

	// CommitteesSchemaVersion is the latest committees.yaml schema version.
	// 1.1.0 adds the optional top-level liaison_groups list; 1.0.0 files
	// remain valid unchanged (see SupportedCommitteesSchemaVersions).
	CommitteesSchemaVersion = "1.1.0"

	// committeesSchemaVersionV1 is the original committees.yaml schema,
	// which does not allow liaison_groups.
	committeesSchemaVersionV1 = "1.0.0"

	// CommitteeDateLayout is the format of every start/end date in
	// committees.yaml (ISO 8601 calendar date).
	CommitteeDateLayout = "2006-01-02"
)
