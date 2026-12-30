package projects

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// tocTeam and tagTeam match the teams in cncf/people that hold only TOC or TAG
// leaders. They are managed even when no role lists them any more.
var (
	tocTeam = regexp.MustCompile(`^cncf-toc(-voters)?$`)
	tagTeam = regexp.MustCompile(`^tag-.+-(chairs|tech-leads)$`)
)

// GeneratePeopleConfig returns cncf/people's config.yaml with the members of
// the TOC and TAG GitHub teams taken from committees.yaml. A team's members
// are the current holders of every role that lists it. A role without members
// is removed from committees.yaml, so a TAG team that no role lists is emptied:
// its former members would otherwise keep their access. Teams assembled from
// other teams (formation, without members) follow on their own and are left
// alone, as are maintainers and every other team and setting.
func GeneratePeopleConfig(current []byte, cfg CommitteesConfig) ([]byte, error) {
	want := make(map[string]map[string]string) // team -> lower-cased handle -> handle
	for _, c := range cfg.Committees {
		if c.Type != committeeTypeTOC && c.Type != committeeTypeTAG {
			continue
		}
		for _, t := range c.Teams {
			if t.Emeritus {
				continue
			}
			for _, gt := range t.GitHubTeams {
				if want[gt] == nil {
					want[gt] = make(map[string]string)
				}
				for _, m := range t.Members {
					want[gt][strings.ToLower(m.GitHub)] = m.GitHub
				}
			}
		}
	}
	if len(want) == 0 {
		return nil, fmt.Errorf("no TOC or TAG role in committees.yaml lists a GitHub team")
	}

	teams, err := parsePeopleTeams(current)
	if err != nil {
		return nil, err
	}
	for name, team := range teams {
		if want[name] != nil || mapValue(team, "members") == nil {
			continue
		}
		if tocTeam.MatchString(name) {
			return nil, fmt.Errorf("no TOC role in committees.yaml lists team %s", name)
		}
		if tagTeam.MatchString(name) {
			want[name] = make(map[string]string)
		}
	}
	names := make([]string, 0, len(want))
	for name := range want {
		names = append(names, name)
	}
	sort.Strings(names)

	ed := &lineEditor{lines: strings.SplitAfter(string(current), "\n")}
	for _, name := range names {
		team := teams[name]
		if team == nil {
			return nil, fmt.Errorf("team %s is not in config.yaml", name)
		}
		key, members := mapEntry(team, "members")
		if members == nil {
			if mapValue(team, "formation") != nil {
				continue
			}
			return nil, fmt.Errorf("team %s has neither members nor formation", name)
		}
		// GitHub allows one role per team, so a leader who already maintains
		// the team is not listed as a member as well.
		for _, h := range scalarList(mapValue(team, "maintainers")) {
			delete(want[name], strings.ToLower(h))
		}
		if err := ed.mergeHandles(key, members, want[name], nil, true); err != nil {
			return nil, fmt.Errorf("team %s: %w", name, err)
		}
	}
	return ed.result()
}

// parsePeopleTeams indexes the teams of a cncf/people config.yaml by name.
func parsePeopleTeams(data []byte) (map[string]*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("failed to parse config.yaml: %w", err)
	}
	if len(doc.Content) == 0 {
		return nil, fmt.Errorf("config.yaml is empty")
	}
	list := mapValue(doc.Content[0], "teams")
	if list == nil || list.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("config.yaml has no teams list")
	}
	teams := make(map[string]*yaml.Node, len(list.Content))
	for _, t := range list.Content {
		name := scalarValue(mapValue(t, "name"))
		if name == "" {
			return nil, fmt.Errorf("config.yaml line %d: team has no name", t.Line)
		}
		if teams[name] != nil {
			return nil, fmt.Errorf("config.yaml line %d: team %s is defined more than once", t.Line, name)
		}
		teams[name] = t
	}
	return teams, nil
}

// scalarList returns the values of a list of scalars.
func scalarList(n *yaml.Node) []string {
	if n == nil {
		return nil
	}
	var out []string
	for _, c := range n.Content {
		if v := scalarValue(c); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// lineEditor changes parts of a YAML file by line and leaves the rest as is.
type lineEditor struct {
	lines []string // each with its line ending
	edits []lineEdit
}

// lineEdit replaces lines[start:end] with text.
type lineEdit struct {
	start, end int
	text       string
}

// edit records a replacement, unless it would change nothing.
func (e *lineEditor) edit(start, end int, text string) {
	if strings.Join(e.lines[start:end], "") != text {
		e.edits = append(e.edits, lineEdit{start, end, text})
	}
}

// result returns the file with every edit made, after checking that it still
// parses. Edits never overlap and refer to original line numbers.
func (e *lineEditor) result() ([]byte, error) {
	byStart := make(map[int]lineEdit, len(e.edits))
	for _, ed := range e.edits {
		byStart[ed.start] = ed
	}
	var b strings.Builder
	for i := 0; i < len(e.lines); {
		if ed, ok := byStart[i]; ok && ed.end > i {
			b.WriteString(ed.text)
			i = ed.end
			continue
		}
		b.WriteString(e.lines[i])
		i++
	}
	out := []byte(b.String())
	if err := yaml.Unmarshal(out, new(yaml.Node)); err != nil {
		return nil, fmt.Errorf("generated file does not parse: %w", err)
	}
	return out, nil
}

// mergeHandles makes a list of GitHub handles hold exactly the wanted ones,
// plus any that keep accepts. Existing lines stay as they are and new handles
// are inserted alphabetically. Unless allowEmpty is set, a list may not lose
// every leader.
func (e *lineEditor) mergeHandles(key, list *yaml.Node, want map[string]string, keep func(string) bool, allowEmpty bool) error {
	if allowEmpty && list.Kind == yaml.SequenceNode && len(list.Content) == 0 {
		return e.fillEmptyList(key, list, want)
	}
	if list.Kind != yaml.SequenceNode || len(list.Content) == 0 || list.Style&yaml.FlowStyle != 0 {
		return fmt.Errorf("line %d: expected a list with one handle per line", list.Line)
	}
	if len(want) == 0 && !allowEmpty {
		return fmt.Errorf("line %d: the list would lose every leader", list.Line)
	}
	type entry struct{ key, text string }
	var out []entry
	have := make(map[string]bool)
	first, last := list.Content[0].Line-1, lastLine(list)
	e.lines[last-1] = withNewline(e.lines[last-1])
	for i, item := range list.Content {
		start, end := item.Line-1, last
		if i+1 < len(list.Content) {
			end = list.Content[i+1].Line - 1
		}
		handle := strings.ToLower(scalarValue(item))
		if handle == "" {
			return fmt.Errorf("line %d: expected a GitHub handle", item.Line)
		}
		if have[handle] {
			return fmt.Errorf("line %d: %s is listed more than once", item.Line, scalarValue(item))
		}
		have[handle] = true
		if _, ok := want[handle]; !ok && (keep == nil || !keep(handle)) {
			if hasLineComment(item) || hasCommentLine(e.lines[start:end]) {
				return fmt.Errorf("line %d: the comment on %s would be lost; move or remove it first", item.Line, scalarValue(item))
			}
			continue
		}
		out = append(out, entry{handle, strings.Join(e.lines[start:end], "")})
	}
	var added []string
	for handle := range want {
		if !have[handle] {
			added = append(added, handle)
		}
	}
	sort.Strings(added)
	indent := strings.Repeat(" ", list.Column-1)
	for _, handle := range added {
		at := len(out)
		for i, o := range out {
			if o.key > handle {
				at = i
				break
			}
		}
		out = append(out[:at], append([]entry{{handle, indent + "- " + yamlScalar(want[handle]) + "\n"}}, out[at:]...)...)
	}
	if len(out) == 0 {
		line, colon := e.lines[key.Line-1], key.Column-1+len(key.Value)
		if first != key.Line || colon >= len(line) || line[colon] != ':' {
			return fmt.Errorf("line %d: cannot empty the list; set it to [] by hand", key.Line)
		}
		e.edit(key.Line-1, last, line[:colon+1]+" []"+line[colon+1:])
		return nil
	}
	var b strings.Builder
	for _, o := range out {
		b.WriteString(o.text)
	}
	e.edit(first, last, b.String())
	return nil
}

// fillEmptyList replaces the [] of an empty list with the wanted handles.
func (e *lineEditor) fillEmptyList(key, list *yaml.Node, want map[string]string) error {
	if len(want) == 0 {
		return nil
	}
	before, after, ok := strings.Cut(e.lines[key.Line-1], "[]")
	if !ok || list.Line != key.Line {
		return fmt.Errorf("line %d: expected the empty list to be written as []", key.Line)
	}
	handles := make([]string, 0, len(want))
	for h := range want {
		handles = append(handles, h)
	}
	sort.Strings(handles)
	text := withNewline(strings.TrimRight(before, " ") + after)
	for _, h := range handles {
		text += strings.Repeat(" ", key.Column+1) + "- " + yamlScalar(want[h]) + "\n"
	}
	e.edit(key.Line-1, key.Line, text)
	return nil
}
