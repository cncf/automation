package projects

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
)

// LeadershipSnapshot is the part of committees.yaml that the leadership
// generators act on. Two files with equal snapshots generate the same output,
// so it tells whether a change to committees.yaml matters here.
type LeadershipSnapshot struct {
	Committees []Committee `json:"committees"`

	// FormerLeaders are the handles whose names the emeritus generators may
	// need, although they are no longer in any current team.
	FormerLeaders []string `json:"former_leaders"`
}

// SnapshotLeadership returns the TOC and TAG committees in full and the TCGs
// by name only, because just their name is published.
func SnapshotLeadership(cfg CommitteesConfig) ([]byte, error) {
	if _, err := cfg.tocCommittee(); err != nil {
		return nil, err
	}
	s := LeadershipSnapshot{FormerLeaders: cfg.formerLeaders()}
	for _, c := range cfg.Committees {
		kept := Committee{ID: c.ID, Name: c.Name, Type: c.Type}
		switch c.Type {
		case committeeTypeTOC, committeeTypeTAG:
			kept.Teams = c.Teams
		case committeeTypeTCG:
			kept.Teams = []CommitteeTeam{}
		default:
			continue
		}
		s.Committees = append(s.Committees, kept)
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// formerLeaders returns the sorted, lower-cased handles of everyone the
// emeritus generators publish.
func (cfg CommitteesConfig) formerLeaders() []string {
	handles := []string{}
	for _, c := range cfg.Committees {
		for _, m := range c.emeritusMembers("") {
			if c.Type == committeeTypeTAG || (c.Type == committeeTypeTOC && newlyEmeritusTOC(m)) {
				handles = append(handles, strings.ToLower(m.GitHub))
			}
		}
	}
	slices.Sort(handles)
	return slices.Compact(handles)
}
