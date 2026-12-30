package projects

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const tagsYAMLFixture = `tags: # Technical Advisory Groups
  - dir: tag-one # first
    name: TAG One
    mission_statement: >
      Things, "quoted" and: odd.
    leadership:
      chairs:
        - github: alice
          lfx_id: alice-lf
          name: Alice A
          company: Acme
          email:
          term:
            start: "2025-07-01"
            end: "2027-06-30"    
        - github: bob
          lfx_id:
          name: Bob B
          company:
          email:
          term:
            start: "2025-07-01"
            end: "2027-06-30"
      tech_leads:
        - github: carol
          lfx_id:
          name: Carol C
          company: Initech
          email:
          term:
            start: "2025-07-02"
            end: "2027-06-30"
    contact:
      slack: C1 # keep me
      toc_liaison:
        - github: tina
          name: Tina T
        - github: tom
          name: Tom T
    # tag_subprojects:
    #   - dir: sub-foo
    tag_initiatives: https://example.com/one
  - dir: tag-unmanaged
    name: TAG Unmanaged
    leadership:
      chairs:
        - github: zed
          name: Zed
toc_subprojects:
  - dir: sub
    leadership:
      chairs:
        - github: alice
          name: Untouched
`

const tagsCommitteesFixture = `schema_version: "1.0.0"
org: example
committees:
  - id: toc
    name: TOC
    type: toc
    teams:
      - name: members
        members:
          - {github: tom, liaison: [tag-one], elected_by: GB, start: 2025-01-01, end: 2027-01-01}
          - {github: tina, liaison: [tag-one], elected_by: GB, start: 2025-01-01, end: 2027-01-01}
  - id: tag-one
    name: TAG One
    type: tag
    teams:
      - name: chairs
        members:
          - {github: alice, elected_by: TOC, start: 2025-07-01, end: 2027-06-30}
          - {github: bob, elected_by: TOC, start: 2025-07-01, end: 2027-06-30}
      - name: tech-leads
        members:
          - {github: carol, elected_by: TOC, start: 2025-07-02, end: 2027-06-30}
  - id: tag-one-sub
    name: Sub
    type: subproject
    teams:
      - name: leads
        members:
          - {github: ignored, elected_by: TOC, start: 2025-07-02}
`

func tagsNamesFixture() LeaderNames {
	return LeaderNames{
		"alice": {"Alice A", "Acme"},
		"bob":   {"Bob B", ""},
		"carol": {"Carol C", "Initech"},
		"dave":  {"Dave: D", "D # Co"},
		"tina":  {"Tina T", "T Inc"},
		"tom":   {"Tom T", ""},
	}
}

func loadCommitteesFixture(t *testing.T, content string) CommitteesConfig {
	t.Helper()
	path := filepath.Join(t.TempDir(), "committees.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadLeadershipCommittees(path, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// swap replaces old, which must occur exactly once.
func swap(t *testing.T, s, old, new string) string {
	t.Helper()
	if n := strings.Count(s, old); n != 1 {
		t.Fatalf("fixture has %d occurrences of %q, want 1", n, old)
	}
	return strings.Replace(s, old, new, 1)
}

const (
	bobCommittee   = "          - {github: bob, elected_by: TOC, start: 2025-07-01, end: 2027-06-30}\n"
	carolCommittee = "          - {github: carol, elected_by: TOC, start: 2025-07-02, end: 2027-06-30}\n"
	tomCommittee   = "{github: tom, liaison: [tag-one], elected_by: GB, start: 2025-01-01, end: 2027-01-01}"
	bobTags        = `        - github: bob
          lfx_id:
          name: Bob B
          company:
          email:
          term:
            start: "2025-07-01"
            end: "2027-06-30"
`
	carolTags = `        - github: carol
          lfx_id:
          name: Carol C
          company: Initech
          email:
          term:
            start: "2025-07-02"
            end: "2027-06-30"
`
	tinaTags = "        - github: tina\n          name: Tina T\n"
	tomTags  = "        - github: tom\n          name: Tom T\n"
)

func TestGenerateTagsYAML(t *testing.T) {
	type edit = [2]string // old, new
	tests := []struct {
		name       string
		committees []edit
		names      map[string]LeaderName
		current    []edit // applied to the input file
		want       []edit // applied to the input file to get the expected output
	}{
		{name: "no change leaves every byte alone"},
		{
			name:       "new chair is added after those who stay",
			committees: []edit{{bobCommittee, "          - {github: Dave, elected_by: TOC, start: 2026-01-01, end: 2028-01-01}\n" + bobCommittee}},
			want: []edit{{bobTags, bobTags + `        - github: Dave
          lfx_id:
          name: 'Dave: D'
          company: 'D # Co'
          email:
          term:
            start: "2026-01-01"
            end: "2028-01-01"
`}},
		},
		{
			name:       "departed chair is removed",
			committees: []edit{{bobCommittee, ""}},
			want:       []edit{{bobTags, ""}},
		},
		{
			name: "chair moved to an emeritus team is removed",
			committees: []edit{{bobCommittee, ""}, {"      - name: tech-leads\n",
				"      - name: emeritus-chairs\n        emeritus: true\n        members:\n" + bobCommittee + "      - name: tech-leads\n"}},
			want: []edit{{bobTags, ""}},
		},
		{
			name:       "last tech lead leaves",
			committees: []edit{{"      - name: tech-leads\n        members:\n" + carolCommittee, ""}},
			want:       []edit{{"      tech_leads:\n" + carolTags, "      tech_leads: []\n"}},
		},
		{
			name:    "empty list is filled",
			current: []edit{{"      tech_leads:\n" + carolTags, "      tech_leads: []\n"}},
			want:    []edit{{"      tech_leads: []\n", "      tech_leads:\n" + carolTags}},
		},
		{
			name:       "term change keeps lfx_id",
			committees: []edit{{"alice, elected_by: TOC, start: 2025-07-01, end: 2027-06-30", "alice, elected_by: TOC, start: 2027-07-01, end: 2029-06-30"}},
			want: []edit{{"          email:\n          term:\n            start: \"2025-07-01\"\n            end: \"2027-06-30\"    \n",
				"          email:\n          term:\n            start: \"2027-07-01\"\n            end: \"2029-06-30\"\n"}},
		},
		{
			name:       "expired term is not removed",
			committees: []edit{{"carol, elected_by: TOC, start: 2025-07-02, end: 2027-06-30", "carol, elected_by: TOC, start: 2023-07-02, end: 2025-06-30"}},
			want:       []edit{{carolTags, strings.NewReplacer("2025-07-02", "2023-07-02", "2027-06-30", "2025-06-30").Replace(carolTags)}},
		},
		{
			name:       "last liaison leaves although a comment follows the list",
			committees: []edit{{tomCommittee, "{github: tom, elected_by: GB, start: 2025-01-01, end: 2027-01-01}"}},
			want:       []edit{{tomTags, ""}},
		},
		{
			name:  "name and company come from the names file",
			names: map[string]LeaderName{"carol": {"Carolina C", ""}},
			want:  []edit{{"          name: Carol C\n          company: Initech\n", "          name: Carolina C\n          company:\n"}},
		},
		{
			name:    "comment on an unchanged entry is kept",
			current: []edit{{"          name: Bob B\n", "          name: Bob B # founder\n"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			committees, current := tagsCommitteesFixture, tagsYAMLFixture
			for _, e := range tt.committees {
				committees = swap(t, committees, e[0], e[1])
			}
			for _, e := range tt.current {
				current = swap(t, current, e[0], e[1])
			}
			want := current
			for _, e := range tt.want {
				want = swap(t, want, e[0], e[1])
			}
			names := tagsNamesFixture()
			for h, n := range tt.names {
				names[h] = n
			}
			cfg := loadCommitteesFixture(t, committees)

			got, warnings, err := GenerateTagsYAML([]byte(current), cfg, names)
			if err != nil {
				t.Fatal(err)
			}
			if len(warnings) > 0 {
				t.Errorf("unexpected warnings: %v", warnings)
			}
			if string(got) != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
			again, _, err := GenerateTagsYAML(got, cfg, names)
			if err != nil {
				t.Fatalf("second run: %v", err)
			}
			if string(again) != string(got) {
				t.Errorf("second run changed the file:\n%s", again)
			}
		})
	}
}

func TestGenerateTagsYAMLErrors(t *testing.T) {
	type edit = [2]string
	tests := []struct {
		name       string
		committees []edit
		current    []edit
		noName     []string
		want       string
	}{
		{name: "every missing name is reported", noName: []string{"carol", "tom"}, want: "no name found for: carol, tom"},
		{name: "misspelled team", committees: []edit{{"name: tech-leads", "name: tech-lead"}}, want: `team "tech-lead" is not supported`},
		{name: "no chairs", committees: []edit{{"name: chairs", "name: tech-leads"}, {"      - name: tech-leads\n        members:\n" + carolCommittee, ""}}, want: "no current chairs"},
		{name: "comment would be lost", committees: []edit{{bobCommittee, ""}}, current: []edit{{"name: Bob B\n", "name: Bob B # founder\n"}}, want: "bob has a comment that would be lost"},
		{name: "unknown field", current: []edit{{"          name: Bob B\n", "          name: Bob B\n          pronouns: they\n"}}, want: `unknown field "pronouns"`},
		{name: "list missing", current: []edit{{"      tech_leads:\n" + carolTags, ""}}, want: "list is missing from tags.yaml"},
		{name: "duplicate dir", current: []edit{{"dir: tag-unmanaged", "dir: tag-one"}}, want: "used more than once"},
		{name: "nothing matches", current: []edit{{"dir: tag-one", "dir: tag-1"}}, want: "no TAG in committees.yaml matches"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			committees, current := tagsCommitteesFixture, tagsYAMLFixture
			for _, e := range tt.committees {
				committees = swap(t, committees, e[0], e[1])
			}
			for _, e := range tt.current {
				current = swap(t, current, e[0], e[1])
			}
			names := tagsNamesFixture()
			for _, h := range tt.noName {
				delete(names, h)
			}
			out, _, err := GenerateTagsYAML([]byte(current), loadCommitteesFixture(t, committees), names)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.want)
			}
			if out != nil {
				t.Error("returned output along with an error")
			}
		})
	}
	if _, _, err := GenerateTagsYAML(nil, loadCommitteesFixture(t, tagsCommitteesFixture), tagsNamesFixture()); err == nil {
		t.Error("an empty tags.yaml must be an error")
	}
}

func TestGenerateTagsYAMLWarnsAboutNewTAG(t *testing.T) {
	cfg := loadCommitteesFixture(t, tagsCommitteesFixture+`  - id: tag-new
    name: TAG New
    type: tag
    teams:
      - name: chairs
        members:
          - {github: dave, elected_by: TOC, start: 2026-01-01}
`)
	got, warnings, err := GenerateTagsYAML([]byte(tagsYAMLFixture), cfg, tagsNamesFixture())
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != tagsYAMLFixture {
		t.Error("file changed")
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "tag-new") {
		t.Errorf("warnings = %v, want one about tag-new", warnings)
	}
}

func TestLoadLeadershipCommitteesRejectsInvalidFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "committees.yaml")
	if err := os.WriteFile(path, []byte(strings.Replace(tagsCommitteesFixture, "github: bob, ", "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadLeadershipCommittees(path, time.Now()); err == nil || !strings.Contains(err.Error(), "github is required") {
		t.Errorf("error = %v, want the validation error", err)
	}
}

func TestLoadLeaderNames(t *testing.T) {
	tests := []struct{ name, content, wantErr string }{
		{"valid", `{"Alice": {"name": " Alice A ", "company": "Acme"}, "bob": {"name": "Bob", "company": "Individual"}}`, ""},
		{"email is rejected", `{"alice": {"name": "Alice", "email": "a@example.com"}}`, "unknown field"},
		{"same handle twice", `{"alice": {"name": "A"}, "Alice": {"name": "B"}}`, "more than once"},
		{"line break in name", `{"alice": {"name": "Alice\nA"}}`, "single-line"},
		{"trailing data", `{} {}`, "single JSON object"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "names.json")
			if err := os.WriteFile(path, []byte(tt.content), 0o644); err != nil {
				t.Fatal(err)
			}
			names, err := LoadLeaderNames(path)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if names["alice"].Name != "Alice A" {
				t.Errorf("names = %v", names)
			}
			if names["bob"].Company != "" {
				t.Errorf("company = %q, want Individual to be left blank", names["bob"].Company)
			}
		})
	}
}
