package projects

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const leadersCommitteesFixture = `schema_version: "1.0.0"
org: example
committees:
  - id: toc
    name: TOC
    type: toc
    teams:
      - name: members
        github_teams: [toc, toc-voters]
        members:
          - {github: zoe, role: chair, liaison: [tcg-ai, tag-one], elected_by: Governing Board, start: 2025-03-04, end: 2027-03-04}
          - {github: adam, role: vice-chair, elected_by: End User TAB, start: 2026-05-12, end: 2028-05-12}
          - {github: Mia, liaison: [tag-one], elected_by: Non-sandbox project maintainers, start: 2026-09-10, end: 2028-05-12}
      - name: alternates
        github_teams: [toc]
        members:
          - {github: alt, elected_by: TOC, start: 2026-05-12, end: 2027-05-12}
      - name: emeritus
        emeritus: true
        members:
          - {github: old, elected_by: unknown, start: 2019-01-29, end: 2020-01-29}
          - {github: gone, elected_by: TOC, start: 2025-03-04, end: 2026-12-01}
  - id: tag-one
    name: TAG One
    type: tag
    teams:
      - name: chairs
        github_teams: [tag-one-chairs, tag-one-leads]
        members:
          - {github: carl, elected_by: TOC, start: 2025-07-01, end: 2027-06-30}
      - name: tech-leads
        github_teams: [tag-one-tech-leads, tag-one-leads]
        members:
          - {github: tess, elected_by: TOC, start: 2025-07-02}
      - name: emeritus-chairs
        emeritus: true
        members:
          - {github: past, elected_by: TOC, start: 2023-07-01, end: 2025-06-30}
  - id: tcg-ai
    name: TCG AI
    type: tcg
    teams:
      - name: organizers
        members:
          - {github: orga, elected_by: TOC, start: 2025-07-02}
  - id: staff
    name: Staff
    type: staff
    teams:
      - name: staff
        members:
          - {github: sam, elected_by: CNCF, start: 2020-01-01}
`

func leadersNamesFixture() LeaderNames {
	return LeaderNames{
		"zoe": {"Zoe Z", "Zed"}, "adam": {"Adam A", ""}, "mia": {"Mia_M", "M|M"}, "alt": {"Al T", ""},
		"gone": {"Gone G", ""}, "carl": {"Carl C", "Cee"}, "tess": {"Tess T", ""}, "past": {"Past P", ""}, "new": {"New N", ""},
	}
}

type fixtureEdit = [2]string // old, new

// editLeaders loads the committees fixture with the given edits.
func editLeaders(t *testing.T, edits ...fixtureEdit) CommitteesConfig {
	t.Helper()
	s := leadersCommitteesFixture
	for _, e := range edits {
		s = swap(t, s, e[0], e[1])
	}
	return loadCommitteesFixture(t, s)
}

// checkGenerated compares a generator's output with want and runs it again on
// that output, which must change nothing.
func checkGenerated(t *testing.T, current, want string, generate func([]byte) ([]byte, error)) {
	t.Helper()
	got, err := generate([]byte(current))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	again, err := generate(got)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if string(again) != string(got) {
		t.Errorf("second run changed the file:\n%s", again)
	}
}

func wantError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error = %v, want it to contain %q", err, want)
	}
}

const (
	miaMember = "          - {github: Mia, liaison: [tag-one], elected_by: Non-sandbox project maintainers, start: 2026-09-10, end: 2028-05-12}\n"
	altMember = "          - {github: alt, elected_by: TOC, start: 2026-05-12, end: 2027-05-12}\n"
)

const peopleConfigFixture = `organization: example
teams:
  - name: staff-team # not ours
    members:
      - zoe
  - name: toc
    maintainers:
      - boss
    members:
      - Adam
      - former
      - zoe # chair
    secret: false
  - name: toc-voters
    members:
      - adam
      - mia
      - zoe
  - name: tag-one-leads
    formation:
      - tag-one-chairs
  - name: tag-one-chairs
    members:
      - carl
  - name: tag-one-tech-leads
    members:
      - tess
  - name: cncf-projects
    maintainers: [boss]
  - name: cncf-staff
    members: [sam]
  - name: cncf-tag-staff
    formation: [helpers]
  - name: helpers
    members: [Helper]
  - name: cncf-tech-docs
    members: [writer]
`

func TestGeneratePeopleConfig(t *testing.T) {
	want := swap(t, peopleConfigFixture, "      - Adam\n      - former\n", "      - Adam\n      - alt\n      - Mia\n")
	cfg := editLeaders(t)
	checkGenerated(t, peopleConfigFixture, want, func(b []byte) ([]byte, error) { return GeneratePeopleConfig(b, cfg) })

	// A leader who already maintains the team is not also added as a member.
	boss := editLeaders(t, fixtureEdit{altMember, strings.Replace(altMember, "alt", "boss", 1)})
	got, err := GeneratePeopleConfig([]byte(peopleConfigFixture), boss)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(got), "- boss\n"); n != 1 {
		t.Errorf("boss is listed %d times, want only as maintainer:\n%s", n, got)
	}

	_, err = GeneratePeopleConfig([]byte(swap(t, peopleConfigFixture, "- name: toc-voters", "- name: renamed")), cfg)
	wantError(t, err, "team toc-voters is not in config.yaml")
}

// When a TAG's last tech lead leaves, the role is removed from committees.yaml.
// The team must be emptied, and filled again when someone takes the role.
func TestGeneratePeopleConfigEmptyTeam(t *testing.T) {
	const teams = `teams:
  - name: tag-one-chairs
    members:
      - carl
  - name: tag-one-tech-leads
    members: # leads
      - former
      - tess
    secret: false
  - name: tag-one-leads
    formation:
      - tag-one-tech-leads
`
	const tocTeams = `  - name: toc
    members: [zoe, adam, Mia, alt]
  - name: toc-voters
    members: [zoe, adam, Mia]
`
	current := strings.Replace(teams+tocTeams, "[zoe, adam, Mia, alt]", "\n      - adam\n      - alt\n      - Mia\n      - zoe", 1)
	current = strings.Replace(current, "[zoe, adam, Mia]", "\n      - adam\n      - Mia\n      - zoe", 1)
	generate := func(cfg CommitteesConfig) func([]byte) ([]byte, error) {
		return func(b []byte) ([]byte, error) { return GeneratePeopleConfig(b, cfg) }
	}
	const techLeads = `      - name: tech-leads
        github_teams: [tag-one-tech-leads, tag-one-leads]
        members:
          - {github: tess, elected_by: TOC, start: 2025-07-02}
`
	empty := swap(t, current, "    members: # leads\n      - former\n      - tess\n", "    members: [] # leads\n")
	checkGenerated(t, current, empty, generate(editLeaders(t, fixtureEdit{techLeads, ""})))
	filled := swap(t, current, "      - former\n      - tess\n", "      - tess\n")
	checkGenerated(t, empty, filled, generate(editLeaders(t)))

	// The only leader already maintains the team.
	maintained := swap(t, current, "    members: # leads\n", "    maintainers: [Tess]\n    members: # leads\n")
	checkGenerated(t, maintained, swap(t, empty, "    members: [] # leads\n", "    maintainers: [Tess]\n    members: [] # leads\n"), generate(editLeaders(t)))

	// A comment on someone who leaves is not dropped silently.
	_, err := GeneratePeopleConfig([]byte(swap(t, current, "- former\n", "- former # note\n")), editLeaders(t))
	wantError(t, err, "the comment on former would be lost")

	// The TOC teams are never emptied.
	_, err = GeneratePeopleConfig([]byte(current+"  - name: cncf-toc\n    members:\n      - zoe\n"), editLeaders(t))
	wantError(t, err, "no TOC role in committees.yaml lists team cncf-toc")
}

func TestGenerateOwners(t *testing.T) {
	const owners = `# header
approvers:
  - adam
  - boss
  - former
  - zoe

reviewers:
  - helper
  - stranger
labels:
  - tag/one
`
	const want = `# header
approvers:
  - adam
  - boss
  - Mia
  - zoe

reviewers:
  - carl
  - helper
  - tess
labels:
  - tag/one
`
	cfg := editLeaders(t)
	generate := func(groups map[string]string) func([]byte) ([]byte, error) {
		return func(b []byte) ([]byte, error) {
			return GenerateOwners(b, cfg, []byte(peopleConfigFixture), groups)
		}
	}
	checkGenerated(t, owners, want, generate(map[string]string{"approvers": "toc-voters", "reviewers": "tag:tag-one"}))

	for _, tt := range []struct{ key, group, want string }{
		{"approvers", "tag:tcg-ai", "not a TAG"},
		{"approvers", "everyone", "unknown leader group"},
		{"nope", "toc", "no nope list"},
	} {
		_, err := generate(map[string]string{tt.key: tt.group})([]byte(owners))
		wantError(t, err, tt.want)
	}
	_, err := GenerateOwners([]byte(owners), cfg, []byte(strings.Replace(peopleConfigFixture, "cncf-staff", "x", 1)), map[string]string{"approvers": "toc"})
	wantError(t, err, "staff team cncf-staff is not in config.yaml")
}

const readmeFixture = `# TOC

## TOC Members

* **Old** (x)
* **List** (y)

## TOC Alternates

* **Old** (x)

Note: alternates do not vote

## TAG / TCG Liaisons

* **Old** (x)

## Other

* keep
`

func TestGenerateTOCReadme(t *testing.T) {
	want := `# TOC

## TOC Members

* **Adam A** (term: 2 years - start date: 5/12/2026 - 5/12/2028) [EndUser-appointed][TOC Vice-Chair]
* **Mia\_M** (term: 20 months - start date: 9/10/2026 - 5/12/2028) [Maintainer-appointed]
* **Zoe Z** (term: 2 years - start date: 3/4/2025 - 3/4/2027) [GB-appointed][TOC Chair]

## TOC Alternates

* **Al T** (term: 1 year - start date: 5/12/2026 - 5/12/2027) [TOC-appointed][alternate]

Note: alternates do not vote

## TAG / TCG Liaisons

* **Mia\_M** ([@Mia](https://github.com/Mia)) — TAG One
* **Zoe Z** ([@zoe](https://github.com/zoe)) — TAG One, TCG AI

## Other

* keep
`
	generate := func(cfg CommitteesConfig) func([]byte) ([]byte, error) {
		return func(b []byte) ([]byte, error) { return GenerateTOCReadme(b, cfg, leadersNamesFixture()) }
	}
	checkGenerated(t, readmeFixture, want, generate(editLeaders(t)))

	// Nobody left in a list, and then somebody again.
	empty, err := generate(editLeaders(t, fixtureEdit{"      - name: alternates\n        github_teams: [toc]\n        members:\n" + altMember, ""}))([]byte(want))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(empty), "## TOC Alternates\n\n"+noneListed+"\n\nNote") {
		t.Errorf("empty list is not marked:\n%s", empty)
	}
	checkGenerated(t, string(empty), want, generate(editLeaders(t)))

	for _, tt := range []struct {
		name, old, new, want string
	}{
		{"heading gone", "## TOC Alternates", "## Alternates", "not found"},
		{"heading twice", "## Other", "## TOC Members", "more than once"},
		{"two lists", "Note: alternates", "* extra\n\nNote: alternates", "found 2"},
		{"no list", "* **Old** (x)\n\nNote", "Note", "found 0"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := generate(editLeaders(t))([]byte(swap(t, readmeFixture, tt.old, tt.new)))
			wantError(t, err, tt.want)
		})
	}
	_, err = generate(editLeaders(t, fixtureEdit{"elected_by: End User TAB", "elected_by: unknown"}))([]byte(readmeFixture))
	wantError(t, err, "no published form")
}

func TestGenerateTOCEmeritus(t *testing.T) {
	const current = "Thanks to:\n\n* Someone Old (1/29/2019 - 1/29/2020)\n* Gone G (1/1/2020 - 1/1/2022) \n\nWe thank them.\n"
	want := swap(t, current, "1/1/2022) \n", "1/1/2022) \n* Gone G (3/4/2025 - 12/1/2026) <!-- gone 2025-03-04 -->\n")
	cfg := editLeaders(t)
	checkGenerated(t, current, want, func(b []byte) ([]byte, error) { return GenerateTOCEmeritus(b, cfg, leadersNamesFixture()) })

	// A later name change does not touch or repeat the line.
	names := leadersNamesFixture()
	names["gone"] = LeaderName{Name: "Renamed"}
	got, err := GenerateTOCEmeritus([]byte(want), cfg, names)
	if err != nil || string(got) != want {
		t.Errorf("err = %v, got:\n%s", err, got)
	}
	delete(names, "gone")
	_, err = GenerateTOCEmeritus([]byte(current), cfg, names)
	wantError(t, err, "no name found for: gone")
}

func TestGenerateTAGEmeritus(t *testing.T) {
	const current = `## Emeritus Chairs

| TAG       | Emeritus Chair                      |
| --------- | ----------------------------------- |
| TAG Other | [Past P](https://github.com/past)   |

## Emeritus Tech Leads

| TAG       | Emeritus Tech Lead |
| --------- | ------------------ |
| TAG Other | [X](https://github.com/x) |
`
	want := swap(t, current, "(https://github.com/past)   |\n", "(https://github.com/past)   |\n| TAG One   | [Past P](https://github.com/past)   |\n")
	cfg := editLeaders(t)
	checkGenerated(t, current, want, func(b []byte) ([]byte, error) { return GenerateTAGEmeritus(b, cfg, leadersNamesFixture()) })

	// A pipe in a name is escaped, and the row can be read back.
	names := leadersNamesFixture()
	names["past"] = LeaderName{Name: "Past|P"}
	want = swap(t, current, "(https://github.com/past)   |\n", "(https://github.com/past)   |\n| TAG One   | [Past\\|P](https://github.com/past)  |\n")
	checkGenerated(t, current, want, func(b []byte) ([]byte, error) { return GenerateTAGEmeritus(b, cfg, names) })
}

func TestGenerateContributePage(t *testing.T) {
	const (
		members    = "| Name | GitHub | Term | Appointment Type | Role |\n|---|\n| Old |\n"
		alternates = "| Name | GitHub | Term | Appointment Type |\n|---|\n| Old |\n"
		leaders    = "| Name | GitHub | Organization | Term |\n|---|\n| Old |\n"
	)
	tests := []struct{ page, current, want string }{
		{"toc", "## Current TOC Members\n\n" + members + "\n### TOC Alternates\n\n" + alternates + "\nText\n",
			`## Current TOC Members

| Name | GitHub | Term | Appointment Type | Role |
|------|--------|------|------------------|------|
| **Zoe Z** | [@zoe](https://github.com/zoe) | 2025-03-04 to 2027-03-04 | GB-appointed | **TOC Chair** |
| **Adam A** | [@adam](https://github.com/adam) | 2026-05-12 to 2028-05-12 | EndUser-appointed | **TOC Vice-Chair** |
| Mia\_M | [@Mia](https://github.com/Mia) | 2026-09-10 to 2028-05-12 | Maintainer-appointed | Member |

### TOC Alternates

| Name | GitHub | Term | Appointment Type |
|------|--------|------|------------------|
| Al T | [@alt](https://github.com/alt) | 2026-05-12 to 2027-05-12 | TOC-appointed |

Text
`},
		{"tags", "### TAG One\n\n**Focus**: x\n\n**Leadership**: ?\n**TOC Liaisons**: ?\n\n### Other\n",
			"### TAG One\n\n**Focus**: x\n\n**Leadership**: 1 Chair, 1 Tech Lead  \n**TOC Liaisons**: Mia\\_M ([@Mia](https://github.com/Mia)), Zoe Z ([@zoe](https://github.com/zoe))\n\n### Other\n"},
		{"tag-one", "### Chairs\n\n" + leaders + "\n### Tech Leads\n\n" + leaders + "\n### TOC Liaisons\n\n- Old\n",
			`### Chairs

| Name | GitHub | Organization | Term |
|------|--------|--------------|------|
| Carl C | [@carl](https://github.com/carl) | Cee | 2025-07-01 to 2027-06-30 |

### Tech Leads

| Name | GitHub | Organization | Term |
|------|--------|--------------|------|
| Tess T | [@tess](https://github.com/tess) | - | since 2025-07-02 |

### TOC Liaisons

- Mia\_M ([@Mia](https://github.com/Mia))
- Zoe Z ([@zoe](https://github.com/zoe))
`},
		{"tcg-ai", "### TOC Liaisons\n\n- Old\n", "### TOC Liaisons\n\n- Zoe Z ([@zoe](https://github.com/zoe))\n"},
	}
	cfg := editLeaders(t)
	for _, tt := range tests {
		t.Run(tt.page, func(t *testing.T) {
			checkGenerated(t, tt.current, tt.want, func(b []byte) ([]byte, error) {
				out, warnings, err := GenerateContributePage(b, tt.page, cfg, leadersNamesFixture())
				if len(warnings) > 0 {
					t.Errorf("unexpected warnings: %v", warnings)
				}
				return out, err
			})
		})
	}

	out, warnings, err := GenerateContributePage([]byte("# AI\n"), "tcg-ai", cfg, leadersNamesFixture())
	if err != nil || string(out) != "# AI\n" || len(warnings) != 1 {
		t.Errorf("TCG page without the section: out %q, warnings %v, err %v", out, warnings, err)
	}
	_, _, err = GenerateContributePage(nil, "staff", cfg, leadersNamesFixture())
	wantError(t, err, "not a TAG or TCG")
}

func TestGenerateLiaisonTables(t *testing.T) {
	const current = "### TAGs\n\n| Group | Slug | L | H |\n| :--- | :--- | :--- | :--- |\n| TAG One | `custom` | Old | `@old` |\n" +
		"\n### TCGs\n\n| Group | Slug | L | H |\n| :--- | :--- | :--- | :--- |\n| By hand | x | y | z |\n" +
		"\nAsk the TOC Chair (`@old`) and Vice Chair (`@old`), or TOC Chair for routing.\n"
	const want = "### TAGs\n\n| Group | Slug | L | H |\n| :--- | :--- | :--- | :--- |\n| TAG One | `custom` | Mia\\_M, Zoe Z | `@Mia`, `@zoe` |\n" +
		"\n### TCGs\n\n| Group | Slug | L | H |\n| :--- | :--- | :--- | :--- |\n| By hand | x | y | z |\n| TCG AI | `tcg-ai` | Zoe Z | `@zoe` |\n" +
		"\nAsk the TOC Chair (`@zoe`) and Vice Chair (`@adam`), or TOC Chair for routing.\n"
	cfg := editLeaders(t)
	checkGenerated(t, current, want, func(b []byte) ([]byte, error) { return GenerateLiaisonTables(b, cfg, leadersNamesFixture()) })

	// A renamed TCG keeps its row, which is found by the slug.
	renamed := editLeaders(t, fixtureEdit{"name: TCG AI", "name: TCG Intelligence"})
	checkGenerated(t, want, swap(t, want, "| TCG AI |", "| TCG Intelligence |"),
		func(b []byte) ([]byte, error) { return GenerateLiaisonTables(b, renamed, leadersNamesFixture()) })
	_, err := GenerateLiaisonTables([]byte(swap(t, want, "| By hand | x |", "| By hand | `tcg-ai` |")), cfg, leadersNamesFixture())
	wantError(t, err, "are both for tcg-ai")

	// A role nobody holds is shown as vacant, and is filled in again later.
	vacant := swap(t, want, "Vice Chair (`@adam`)", "Vice Chair (vacant)")
	noViceChair := editLeaders(t, fixtureEdit{"github: adam, role: vice-chair,", "github: adam,"})
	checkGenerated(t, want, vacant, func(b []byte) ([]byte, error) { return GenerateLiaisonTables(b, noViceChair, leadersNamesFixture()) })
	checkGenerated(t, vacant, want, func(b []byte) ([]byte, error) { return GenerateLiaisonTables(b, cfg, leadersNamesFixture()) })
}

const tocMembersFixture = `# registry
2025:
  cycle_start: "2025-03-04"
  cycle_end: "2026-05-11"
  members:
    - name: "Untouched"
      github: zoe
      appointment: wrong
2026:
  cycle_start: "2026-05-12"
  members:
    # first group
    - name: "Zoe Z"
      github: zoe
      term: "2025-2027"
      start_date: "2025-03-04"
      appointment: GB-appointed
      role: Chair

    - name: "Left L"
      github: left
      appointment: GB-appointed

    - name: "Adam A"
      github: adam
      term: "2026-2028"
      start_date: "2026-05-12"
      appointment: GB-appointed

  alternates:
    - name: "Al T"
      github: alt
      appointment: TOC-appointed
`

func TestGenerateTOCMembers(t *testing.T) {
	generate := func(cfg CommitteesConfig) func([]byte) ([]byte, error) {
		return func(b []byte) ([]byte, error) { return GenerateTOCMembers(b, cfg, leadersNamesFixture()) }
	}

	// Within a cycle: Adam's appointment and role are corrected, Mia, who
	// joined later, is added, and Left, who is gone, is kept.
	want := swap(t, tocMembersFixture, "      start_date: \"2026-05-12\"\n      appointment: GB-appointed\n",
		`      start_date: "2026-05-12"
      appointment: EndUser-appointed
      role: Vice Chair

    - name: "Mia_M"
      github: Mia
      term: "2026-2028"
      start_date: "2026-09-10"
      appointment: Maintainer-appointed
`)
	checkGenerated(t, tocMembersFixture, want, generate(editLeaders(t)))

	// Keys may be quoted.
	quoted := swap(t, tocMembersFixture, `    - name: "Zoe Z"`, `    - "name": "Old Name"`)
	checkGenerated(t, quoted, want, generate(editLeaders(t)))

	// Comments after a value stay when it changes, and stop the run when the
	// field goes away.
	commented := swap(t, tocMembersFixture, `    - name: "Zoe Z"`, `    - name: "Old Name" # note`)
	commented = swap(t, commented, "      start_date: \"2026-05-12\"\n      appointment: GB-appointed\n", "      start_date: \"2026-05-12\"\n      appointment: GB-appointed # seat\n")
	wantCommented := swap(t, want, `    - name: "Zoe Z"`, `    - name: "Zoe Z" # note`)
	wantCommented = swap(t, wantCommented, "      appointment: EndUser-appointed\n", "      appointment: EndUser-appointed # seat\n")
	checkGenerated(t, commented, wantCommented, generate(editLeaders(t)))
	_, err := generate(editLeaders(t, fixtureEdit{"github: zoe, role: chair,", "github: zoe,"}))(
		[]byte(swap(t, tocMembersFixture, "      role: Chair\n", "      role: Chair # note\n")))
	wantError(t, err, "the comment on role would be lost")

	// The first field of an entry carries its list marker.
	const adam, adamFirst = "    - name: \"Adam A\"\n      github: adam\n      term: \"2026-2028\"\n      start_date: \"2026-05-12\"\n      appointment: GB-appointed\n",
		"    - appointment: GB-appointed\n      name: \"Adam A\"\n      github: adam\n"
	got, err := generate(editLeaders(t))([]byte(swap(t, tocMembersFixture, adam, adamFirst)))
	if err != nil || !strings.Contains(string(got), "    - appointment: EndUser-appointed\n      role: Vice Chair\n      name: \"Adam A\"\n") {
		t.Errorf("err = %v, got:\n%s", err, got)
	}
	_, err = generate(editLeaders(t, fixtureEdit{"github: zoe, role: chair,", "github: zoe,"}))([]byte(
		swap(t, swap(t, tocMembersFixture, "      role: Chair\n", ""), "    - name: \"Zoe Z\"\n", "    - role: Chair\n      name: \"Zoe Z\"\n")))
	wantError(t, err, "cannot remove role")

	_, err = generate(editLeaders(t))([]byte(swap(t, tocMembersFixture, "    - name: \"Al T\"\n      github: alt\n      appointment: TOC-appointed\n",
		"    - {name: Al T, github: alt, appointment: TOC-appointed, role: Chair}\n")))
	wantError(t, err, "one field per line")

	// An election: two members start a new term on the same day in a new year.
	elected := editLeaders(t,
		fixtureEdit{"start: 2025-03-04, end: 2027-03-04}", "start: 2027-03-04, end: 2029-03-04}"},
		fixtureEdit{miaMember, "          - {github: new, elected_by: TOC, start: 2027-03-04, end: 2029-03-04}\n"})
	wantCycle := swap(t, tocMembersFixture, "  cycle_start: \"2026-05-12\"\n", "  cycle_start: \"2026-05-12\"\n  cycle_end: \"2027-03-03\"\n") + `
2027:
  cycle_start: "2027-03-04"
  members:
    - name: "Zoe Z"
      github: zoe
      term: "2027-2029"
      start_date: "2027-03-04"
      appointment: GB-appointed
      role: Chair

    - name: "Adam A"
      github: adam
      term: "2026-2028"
      start_date: "2026-05-12"
      appointment: EndUser-appointed
      role: Vice Chair

    - name: "New N"
      github: new
      term: "2027-2029"
      start_date: "2027-03-04"
      appointment: TOC-appointed

  alternates:
    - name: "Al T"
      github: alt
      term: "2026-2027"
      start_date: "2026-05-12"
      appointment: TOC-appointed
`
	checkGenerated(t, tocMembersFixture, wantCycle, generate(elected))

	// One later start is a replacement, not an election.
	replaced := editLeaders(t, fixtureEdit{"start: 2026-09-10", "start: 2027-01-10"})
	got, err = generate(replaced)([]byte(tocMembersFixture))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), "2027:\n") || !strings.Contains(string(got), `start_date: "2027-01-10"`) {
		t.Errorf("a replacement must join the current cycle:\n%s", got)
	}
}

func TestSnapshotLeadership(t *testing.T) {
	snapshot := func(edits ...fixtureEdit) string {
		b, err := SnapshotLeadership(editLeaders(t, edits...))
		if err != nil {
			t.Fatal(err)
		}
		if !json.Valid(b) {
			t.Fatalf("not JSON: %s", b)
		}
		return string(b)
	}
	base := snapshot()
	for _, tt := range []struct {
		name    string
		edit    fixtureEdit
		matters bool
	}{
		{"staff", fixtureEdit{"github: sam", "github: pam"}, false},
		{"TCG organizer", fixtureEdit{"github: orga", "github: orgb"}, false},
		{"term", fixtureEdit{"start: 2025-07-01, end: 2027-06-30", "start: 2025-07-01, end: 2027-07-30"}, true},
		{"liaison", fixtureEdit{"liaison: [tcg-ai, tag-one]", "liaison: [tag-one]"}, true},
		{"TCG name", fixtureEdit{"name: TCG AI", "name: TCG Artificial"}, true},
	} {
		if changed := snapshot(tt.edit) != base; changed != tt.matters {
			t.Errorf("%s: snapshot changed = %v, want %v", tt.name, changed, tt.matters)
		}
	}
}

func TestSnapshotFormerLeaders(t *testing.T) {
	date := func(s string) *string { return &s }
	cfg := editLeaders(t)
	for i := range cfg.Committees {
		c := &cfg.Committees[i]
		switch c.Type {
		case committeeTypeTOC, committeeTypeTAG, committeeTypeTCG:
			c.Teams = append(c.Teams, CommitteeTeam{Name: teamEmeritusChairs, Emeritus: true, Members: []CommitteeMember{
				{GitHub: "Old-" + c.Type, Start: "2020-01-01", End: date("2022-01-01")},
				{GitHub: "New-" + c.Type, Start: "2025-01-01", End: date("2027-01-01")},
			}})
		}
	}
	got := strings.Join(cfg.formerLeaders(), " ")
	// Former TOC members before the cut-off are already in EMERITUS.md. The
	// fixture itself has gone (TOC) and past (TAG).
	if want := "gone new-tag new-toc old-tag past"; got != want {
		t.Errorf("former leaders = %q, want %q", got, want)
	}
}

// Comments and columns that people added are never dropped silently.
func TestMarkdownAdditionsAreKept(t *testing.T) {
	const liaisons = "### TAGs\n\n| Group | Slug | L | H |\n| :--- | :--- | :--- | :--- |\n| TAG One | `custom` | Old | `@old` |\n" +
		"\n### TCGs\n\n| Group | Slug | L | H |\n| :--- | :--- | :--- | :--- |\n| By hand | x | y | z |\n"
	const tags = "### TAG One\n\n**Leadership**: 9 Chairs, 1 Tech Lead  \n**TOC Liaisons**: x\n"
	const tag = "### Chairs\n\n| Name | GitHub | Organization | Term |\n|------|--------|--------------|------|\n| Old | x | y | z |\n" +
		"\n### Tech Leads\n\n" + noneListed + "\n\n### TOC Liaisons\n\n- Old\n"
	cfg, names := editLeaders(t), leadersNamesFixture()
	readme := func(b []byte) error { _, err := GenerateTOCReadme(b, cfg, names); return err }
	tables := func(b []byte) error { _, err := GenerateLiaisonTables(b, cfg, names); return err }
	page := func(name string) func([]byte) error {
		return func(b []byte) error { _, _, err := GenerateContributePage(b, name, cfg, names); return err }
	}
	for _, tt := range []struct {
		generate          func([]byte) error
		current, old, new string
		want              string
	}{
		{readme, readmeFixture, "* **List** (y)", "* **List** (y) <!-- note -->", "a comment would be lost"},
		{tables, liaisons, "| Old | `@old` |", "| Old <!-- note --> | `@old` |", "a comment would be lost"},
		{tables, liaisons, "| Old | `@old` |", "| Old | `@old` | extra |", "four columns"},
		{page("tags"), tags, "**TOC Liaisons**: x", "**TOC Liaisons**: x <!-- note -->", "a comment would be lost"},
		{page("tag-one"), tag, "| Old | x | y | z |", "| Old <!-- note --> | x | y | z |", "a comment would be lost"},
		{page("tag-one"), tag, "| Organization | Term |", "| Organization | Term | Pronouns |", "expected a table with the columns"},
	} {
		if err := tt.generate([]byte(tt.current)); err != nil {
			t.Errorf("without %q: %v", tt.new, err)
		}
		wantError(t, tt.generate([]byte(swap(t, tt.current, tt.old, tt.new))), tt.want)
	}
}

func TestTagsListCommentIsKept(t *testing.T) {
	member := []CommitteeMember{{GitHub: "carl", Start: "2025-07-01"}}
	for _, tt := range []struct {
		text string
		want []CommitteeMember
	}{
		{"chairs: [] # note\n", member},
		{"chairs: # note\n", member},
		{"chairs: # note\n  - github: carl\n    name: Carl C\n", nil},
	} {
		var doc yaml.Node
		if err := yaml.Unmarshal([]byte(tt.text), &doc); err != nil {
			t.Fatal(err)
		}
		ed := &tagsEditor{lineEditor{lines: strings.SplitAfter(tt.text, "\n")}, newNameBook(leadersNamesFixture())}
		err := ed.replace(doc.Content[0], tagsList{key: "chairs"}, tt.want)
		wantError(t, err, "would be lost")
	}
}
