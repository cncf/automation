package projects

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// staffTeams are the cncf/people teams whose people may be listed in OWNERS
// files next to the leaders. They are kept, but never added.
var staffTeams = []string{"cncf-projects", "cncf-staff", "cncf-tag-staff", "cncf-tech-docs"}

// Leader groups an OWNERS list can mirror. A TAG's chairs and tech leads are
// "tag:<committee id>".
const (
	ownersVoters    = "toc-voters" // TOC members
	ownersTOC       = "toc"        // TOC members and alternates
	ownersTAGPrefix = "tag:"
)

// GenerateOwners returns a Prow OWNERS file whose lists hold the current
// leaders. groups maps a list (approvers, reviewers) to the leader group it
// mirrors; other lists are left alone. Prow does not support GitHub teams in
// OWNERS, so unlike CODEOWNERS these files name people and go stale: anyone
// who is neither a current leader nor CNCF staff is removed.
func GenerateOwners(current []byte, cfg CommitteesConfig, peopleConfig []byte, groups map[string]string) ([]byte, error) {
	staff, err := staffHandles(peopleConfig)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(current, &doc); err != nil {
		return nil, fmt.Errorf("failed to parse OWNERS: %w", err)
	}
	if len(doc.Content) == 0 {
		return nil, fmt.Errorf("OWNERS is empty")
	}
	if len(groups) == 0 {
		return nil, fmt.Errorf("no OWNERS list to update")
	}

	ed := &lineEditor{lines: strings.SplitAfter(string(current), "\n")}
	for key, group := range groups {
		keyNode, list := mapEntry(doc.Content[0], key)
		if list == nil {
			return nil, fmt.Errorf("OWNERS has no %s list", key)
		}
		want, err := cfg.ownersGroup(group)
		if err != nil {
			return nil, err
		}
		if err := ed.mergeHandles(keyNode, list, want, func(h string) bool { return staff[h] }, false); err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
	}
	return ed.result()
}

// ownersGroup returns the members of a leader group by lower-cased handle.
func (cfg CommitteesConfig) ownersGroup(group string) (map[string]string, error) {
	var committee Committee
	var teams []string
	if id, ok := strings.CutPrefix(group, ownersTAGPrefix); ok {
		c, found := cfg.committee(id)
		if !found || c.Type != committeeTypeTAG {
			return nil, fmt.Errorf("%s is not a TAG in committees.yaml", id)
		}
		committee, teams = c, []string{teamChairs, teamTechLeads}
	} else {
		toc, err := cfg.tocCommittee()
		if err != nil {
			return nil, err
		}
		committee = toc
		switch group {
		case ownersVoters:
			teams = []string{teamMembers}
		case ownersTOC:
			teams = []string{teamMembers, teamAlternates}
		default:
			return nil, fmt.Errorf("unknown leader group %q", group)
		}
	}
	out := make(map[string]string)
	for _, team := range teams {
		for _, m := range committee.currentMembers(team) {
			out[strings.ToLower(m.GitHub)] = m.GitHub
		}
	}
	return out, nil
}

// staffHandles returns the lower-cased handles of everyone in staffTeams,
// including people who are in them through another team.
func staffHandles(peopleConfig []byte) (map[string]bool, error) {
	teams, err := parsePeopleTeams(peopleConfig)
	if err != nil {
		return nil, err
	}
	staff := make(map[string]bool)
	seen := make(map[string]bool)
	var add func(name string)
	add = func(name string) {
		if seen[name] || teams[name] == nil {
			return
		}
		seen[name] = true
		for _, key := range []string{"maintainers", "members"} {
			for _, h := range scalarList(mapValue(teams[name], key)) {
				staff[strings.ToLower(h)] = true
			}
		}
		for _, sub := range scalarList(mapValue(teams[name], "formation")) {
			add(sub)
		}
	}
	for _, name := range staffTeams {
		if teams[name] == nil {
			return nil, fmt.Errorf("staff team %s is not in config.yaml", name)
		}
		add(name)
	}
	return staff, nil
}
