package projects

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Committee types and team names the leadership generators act on. Every other
// committee in committees.yaml is ignored by them.
const (
	committeeTypeTOC = "toc"
	committeeTypeTAG = "tag"
	committeeTypeTCG = "tcg"

	teamMembers    = "members"
	teamAlternates = "alternates"
	teamChairs     = "chairs"
	teamTechLeads  = "tech-leads"

	teamEmeritusChairs    = "emeritus-chairs"
	teamEmeritusTechLeads = "emeritus-tech-leads"

	roleChair     = "chair"
	roleViceChair = "vice-chair"

	// companyIndividual is what LFX profiles hold for people without an
	// employer. Published files leave the company blank instead.
	companyIndividual = "Individual"
)

// LeaderName is the display name and company of one person. committees.yaml
// deliberately holds neither, so the generators receive them separately.
type LeaderName struct {
	Name    string `json:"name"`
	Company string `json:"company"`
}

// LeaderNames maps a lower-cased GitHub handle to its display data.
type LeaderNames map[string]LeaderName

// LoadLeaderNames reads a names.json file: {"handle": {"name", "company"}}.
// Any other field is rejected, so that contact details cannot reach a public
// file by accident.
func LoadLeaderNames(path string) (LeaderNames, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read names file: %w", err)
	}
	var raw map[string]LeaderName
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to parse names file %s: %w", path, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("names file %s must contain a single JSON object", path)
	}

	names := make(LeaderNames, len(raw))
	for handle, n := range raw {
		n.Name, n.Company = strings.TrimSpace(n.Name), strings.TrimSpace(n.Company)
		if strings.ContainsFunc(n.Name+n.Company, unicode.IsControl) {
			return nil, fmt.Errorf("names file %s: %s: name and company must be single-line text", path, handle)
		}
		if strings.EqualFold(n.Company, companyIndividual) {
			n.Company = ""
		}
		key := strings.ToLower(handle)
		if _, dup := names[key]; dup {
			return nil, fmt.Errorf("names file %s: %s is listed more than once", path, handle)
		}
		names[key] = n
	}
	return names, nil
}

// LoadLeadershipCommittees loads committees.yaml and refuses an invalid file,
// so a generator never works from a partial roster. Warnings, such as an
// expired term, are not errors: whoever is listed is current.
func LoadLeadershipCommittees(path string, now time.Time) (CommitteesConfig, error) {
	cfg, err := LoadCommitteesFromFile(path)
	if err != nil {
		return CommitteesConfig{}, err
	}
	if res := ValidateCommittees(cfg, now); !res.Valid {
		return CommitteesConfig{}, fmt.Errorf("%s is not valid:\n  %s", path, strings.Join(res.Errors, "\n  "))
	}
	return cfg, nil
}

// currentMembers returns the members of the named non-emeritus team in file
// order. A handle listed twice for separate terms is returned once, with the
// entry that starts last.
func (c Committee) currentMembers(team string) []CommitteeMember {
	var out []CommitteeMember
	index := make(map[string]int)
	for _, t := range c.Teams {
		if t.Name != team || t.Emeritus {
			continue
		}
		for _, m := range t.Members {
			key := strings.ToLower(m.GitHub)
			i, seen := index[key]
			switch {
			case !seen:
				index[key] = len(out)
				out = append(out, m)
			case m.Start > out[i].Start: // YYYY-MM-DD sorts as text
				out[i] = m
			}
		}
	}
	return out
}

// committee returns the committee with the given id.
func (cfg CommitteesConfig) committee(id string) (Committee, bool) {
	for _, c := range cfg.Committees {
		if c.ID == id {
			return c, true
		}
	}
	return Committee{}, false
}

// tocCommittee returns the single committee of type "toc".
func (cfg CommitteesConfig) tocCommittee() (Committee, error) {
	var found []Committee
	for _, c := range cfg.Committees {
		if c.Type == committeeTypeTOC {
			found = append(found, c)
		}
	}
	if len(found) != 1 {
		return Committee{}, fmt.Errorf("expected exactly one committee of type %q, found %d", committeeTypeTOC, len(found))
	}
	return found[0], nil
}

// liaisonsTo returns the current members of c, in file order, whose liaison
// list names the committee id.
func (c Committee) liaisonsTo(id string) []CommitteeMember {
	var out []CommitteeMember
	seen := make(map[string]bool)
	for _, t := range c.Teams {
		if t.Emeritus {
			continue
		}
		for _, m := range c.currentMembers(t.Name) {
			key := strings.ToLower(m.GitHub)
			for _, l := range m.Liaison {
				if l == id && !seen[key] {
					seen[key] = true
					out = append(out, m)
				}
			}
		}
	}
	return out
}

// nameBook looks up display names and remembers the ones it could not find.
type nameBook struct {
	names   LeaderNames
	missing map[string]bool
}

func newNameBook(names LeaderNames) *nameBook {
	return &nameBook{names: names, missing: make(map[string]bool)}
}

func (b *nameBook) get(handle string) LeaderName {
	n := b.names[strings.ToLower(handle)]
	if n.Name == "" {
		b.missing[handle] = true
	}
	return n
}

// err reports every handle without a display name at once, so they can all be
// fixed in one go. It returns nil when none is missing.
func (b *nameBook) err() error { return missingNamesError(b.missing) }

func missingNamesError(missing map[string]bool) error {
	if len(missing) == 0 {
		return nil
	}
	handles := make([]string, 0, len(missing))
	for h := range missing {
		handles = append(handles, h)
	}
	sort.Strings(handles)
	return fmt.Errorf("no name found for: %s", strings.Join(handles, ", "))
}
