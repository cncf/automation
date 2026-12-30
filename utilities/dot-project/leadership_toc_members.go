package projects

import (
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// GenerateTOCMembers returns cncf/toc-private's toc-members.yaml, the registry
// behind the participation tracker, with the latest election cycle brought up
// to date. Each top-level key is the year a cycle started in.
//
// Within a cycle people are added and corrected but never removed, because the
// tracker reports on everyone who served in it. A new cycle starts when two or
// more members begin a term on the same later date in a later year; a single
// later start is a mid-cycle replacement. Earlier cycles never change.
func GenerateTOCMembers(current []byte, cfg CommitteesConfig, names LeaderNames) ([]byte, error) {
	toc, err := cfg.tocCommittee()
	if err != nil {
		return nil, err
	}
	members, alternates := toc.currentMembers(teamMembers), toc.currentMembers(teamAlternates)
	if len(members) == 0 {
		return nil, fmt.Errorf("no current TOC members in committees.yaml")
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(current, &doc); err != nil {
		return nil, fmt.Errorf("failed to parse toc-members.yaml: %w", err)
	}
	if len(doc.Content) == 0 {
		return nil, fmt.Errorf("toc-members.yaml is empty")
	}
	year, cycle := 0, (*yaml.Node)(nil)
	for i := 0; i+1 < len(doc.Content[0].Content); i += 2 {
		if y, err := strconv.Atoi(doc.Content[0].Content[i].Value); err == nil && y > year {
			year, cycle = y, doc.Content[0].Content[i+1]
		}
	}
	cycleStart := mapValue(cycle, "cycle_start")
	if scalarValue(cycleStart) == "" {
		return nil, fmt.Errorf("toc-members.yaml: the latest year has no cycle_start")
	}

	ed := &tocMembersEditor{
		lineEditor: lineEditor{lines: strings.SplitAfter(string(current), "\n")},
		names:      newNameBook(names),
	}
	if start := newCycleStart(members, cycleStart.Value, year); start != "" {
		if err := ed.startCycle(cycle, cycleStart, start, members, alternates); err != nil {
			return nil, err
		}
	} else {
		for _, l := range []struct {
			key  string
			want []CommitteeMember
		}{{"members", members}, {"alternates", alternates}} {
			if err := ed.update(cycle, l.key, l.want); err != nil {
				return nil, fmt.Errorf("%d %s: %w", year, l.key, err)
			}
		}
	}
	if err := ed.names.err(); err != nil {
		return nil, err
	}
	return ed.result()
}

// newCycleStart returns the start of the cycle that follows the one that
// began on cycleStart, or "" when none has begun.
func newCycleStart(members []CommitteeMember, cycleStart string, year int) string {
	starts := make(map[string]int)
	latest := ""
	for _, m := range members {
		starts[m.Start]++
		if y, _ := strconv.Atoi(m.Start[:4]); m.Start > cycleStart && y > year && starts[m.Start] > 1 && m.Start > latest {
			latest = m.Start
		}
	}
	return latest
}

type tocMembersEditor struct {
	lineEditor
	names *nameBook
}

// fields returns what the registry records about a member, in file order.
func (e *tocMembersEditor) fields(m CommitteeMember) ([][2]string, error) {
	appointed, err := m.appointment()
	if err != nil {
		return nil, err
	}
	term := m.Start[:4] + "-"
	if m.End != nil {
		term += (*m.End)[:4]
	}
	role := map[string]string{roleChair: "Chair", roleViceChair: "Vice Chair"}[m.Role]
	return [][2]string{
		{"name", strconv.Quote(e.names.get(m.GitHub).Name)},
		{"github", yamlScalar(m.GitHub)},
		{"term", strconv.Quote(term)},
		{"start_date", strconv.Quote(m.Start)},
		{"appointment", appointed},
		{"role", role},
	}, nil
}

func (e *tocMembersEditor) entry(m CommitteeMember) (string, error) {
	fields, err := e.fields(m)
	if err != nil {
		return "", err
	}
	text := ""
	for i, f := range fields {
		prefix := "      "
		if i == 0 {
			prefix = "    - "
		}
		if f[1] != "" {
			text += prefix + f[0] + ": " + f[1] + "\n"
		}
	}
	return text, nil
}

func (e *tocMembersEditor) entries(members []CommitteeMember) (string, error) {
	var out []string
	for _, m := range members {
		text, err := e.entry(m)
		if err != nil {
			return "", err
		}
		out = append(out, text)
	}
	return strings.Join(out, "\n"), nil
}

// startCycle ends the current cycle and appends a new one.
func (e *tocMembersEditor) startCycle(cycle, cycleStart *yaml.Node, start string, members, alternates []CommitteeMember) error {
	if mapValue(cycle, "cycle_end") == nil {
		day, _ := parseCommitteeDate(start)
		line := e.lines[cycleStart.Line-1]
		e.edit(cycleStart.Line-1, cycleStart.Line, withNewline(line)+
			fmt.Sprintf("  cycle_end: %q\n", day.AddDate(0, 0, -1).Format(CommitteeDateLayout)))
	}
	text := fmt.Sprintf("\n%s:\n  cycle_start: %q\n  members:\n", start[:4], start)
	list, err := e.entries(members)
	if err != nil {
		return err
	}
	text += list
	if len(alternates) > 0 {
		if list, err = e.entries(alternates); err != nil {
			return err
		}
		text += "\n  alternates:\n" + list
	}
	// SplitAfter leaves an empty last element when the file ends in a newline.
	end := len(e.lines)
	e.edit(end-1, end, withNewline(e.lines[end-1])+text)
	return nil
}

// update corrects the people already in a list and appends the missing ones.
func (e *tocMembersEditor) update(cycle *yaml.Node, key string, want []CommitteeMember) error {
	list := mapValue(cycle, key)
	if list == nil || list.Kind != yaml.SequenceNode || len(list.Content) == 0 {
		if len(want) == 0 {
			return nil
		}
		return fmt.Errorf("list is missing or empty; add its first entry by hand")
	}
	existing := make(map[string]*yaml.Node)
	for _, item := range list.Content {
		existing[strings.ToLower(scalarValue(mapValue(item, "github")))] = item
	}
	var missing []CommitteeMember
	for _, m := range want {
		item := existing[strings.ToLower(m.GitHub)]
		if item == nil {
			missing = append(missing, m)
			continue
		}
		if err := e.correct(item, m); err != nil {
			return err
		}
	}
	if len(missing) == 0 {
		return nil
	}
	text, err := e.entries(missing)
	if err != nil {
		return err
	}
	// Recorded as an edit of the line after the list, so that it cannot clash
	// with a correction to the list's last entry.
	at := lastLine(list)
	if at >= len(e.lines) {
		e.lines[at-1] = withNewline(e.lines[at-1])
		e.lines = append(e.lines, "")
	}
	e.edit(at, at+1, "\n"+text+e.lines[at])
	return nil
}

// correct updates the fields an entry has, and adds or removes its role. The
// other fields are optional in the file and are not added.
func (e *tocMembersEditor) correct(item *yaml.Node, m CommitteeMember) error {
	// Fields are edited by line, so sharing one would lose the others.
	if item.Style&yaml.FlowStyle != 0 {
		return fmt.Errorf("line %d: expected an entry with one field per line", item.Line)
	}
	fields, err := e.fields(m)
	if err != nil {
		return err
	}
	for _, f := range fields {
		k, v := mapEntry(item, f[0])
		switch {
		case k == nil && f[0] == "role" && f[1] != "":
			after, appointment := mapEntry(item, "appointment")
			if after == nil {
				return fmt.Errorf("line %d: entry has no appointment", item.Line)
			}
			// appointment may be corrected as well, so both go in one edit.
			e.edits = dropEdit(e.edits, after.Line-1)
			indent := strings.Repeat(" ", after.Column-1)
			prefix := e.lines[after.Line-1][:after.Column-1] // "- " if it is the first field
			e.edit(after.Line-1, after.Line, prefix+"appointment: "+fields[4][1]+lineComment(appointment)+"\n"+indent+"role: "+f[1]+"\n")
		case k == nil:
		case f[1] == "" && lineComment(v) != "":
			return fmt.Errorf("line %d: the comment on %s would be lost; move or remove it first", k.Line, f[0])
		case f[1] == "" && k == item.Content[0]:
			return fmt.Errorf("line %d: cannot remove %s, the first field of the entry; move it down first", k.Line, f[0])
		case f[1] == "":
			e.edit(k.Line-1, k.Line, "")
		default:
			var plain string
			if err := yaml.Unmarshal([]byte(f[1]), &plain); err != nil {
				return err
			}
			if scalarValue(v) != plain {
				line := e.lines[k.Line-1]
				e.edit(k.Line-1, k.Line, line[:k.Column-1]+f[0]+": "+f[1]+lineComment(v)+"\n")
			}
		}
	}
	return nil
}

// lineComment returns the comment after a value, ready to follow a new one.
func lineComment(v *yaml.Node) string {
	if v.LineComment == "" {
		return ""
	}
	return " " + v.LineComment
}

func dropEdit(edits []lineEdit, start int) []lineEdit {
	var out []lineEdit
	for _, ed := range edits {
		if ed.start != start {
			out = append(out, ed)
		}
	}
	return out
}
