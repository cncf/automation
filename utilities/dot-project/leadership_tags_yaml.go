package projects

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// tagsPerson is one entry of a leadership or toc_liaison list in tags.yaml.
type tagsPerson struct {
	github, name string

	// Leadership lists only; empty for liaisons.
	company, start, end string

	// Not owned by the generator, carried over from the current file.
	lfxID, email string
}

// tagsList identifies one generated list and how its entries are written.
type tagsList struct {
	key     string
	liaison bool // entries hold only github and name
}

// GenerateTagsYAML returns cncf/toc's tags.yaml with the leadership of every
// TAG taken from committees.yaml. It replaces only the entries of
// leadership.chairs, leadership.tech_leads and contact.toc_liaison that
// changed; every other byte, including comments, is left as it was.
//
// People who stay keep their position and newcomers are added after them, so a
// diff shows only real changes. The returned warnings do not stop generation.
func GenerateTagsYAML(current []byte, cfg CommitteesConfig, names LeaderNames) ([]byte, []string, error) {
	tags, err := parseTagEntries(current)
	if err != nil {
		return nil, nil, err
	}
	toc, err := cfg.tocCommittee()
	if err != nil {
		return nil, nil, err
	}

	ed := &tagsEditor{
		lineEditor: lineEditor{lines: strings.SplitAfter(string(current), "\n")},
		names:      newNameBook(names),
	}
	var warnings []string
	managed := 0
	for _, c := range cfg.Committees {
		if c.Type != committeeTypeTAG {
			continue
		}
		for _, t := range c.Teams {
			// An unknown team is more likely a misspelling than a new role, and
			// ignoring it would remove its members from tags.yaml.
			if t.Emeritus && t.Name != teamEmeritusChairs && t.Name != teamEmeritusTechLeads {
				return nil, nil, fmt.Errorf("%s: emeritus team %q is not supported (expected %s or %s)", c.ID, t.Name, teamEmeritusChairs, teamEmeritusTechLeads)
			}
			if !t.Emeritus && t.Name != teamChairs && t.Name != teamTechLeads {
				return nil, nil, fmt.Errorf("%s: team %q is not supported in tags.yaml (expected %s or %s)", c.ID, t.Name, teamChairs, teamTechLeads)
			}
		}
		chairs := c.currentMembers(teamChairs)
		if len(chairs) == 0 {
			return nil, nil, fmt.Errorf("%s: no current chairs in committees.yaml", c.ID)
		}
		tag, ok := tags[c.ID]
		if !ok {
			warnings = append(warnings, fmt.Sprintf("%s is in committees.yaml but has no entry in tags.yaml; add the entry by hand", c.ID))
			continue
		}
		managed++

		leadership, contact := mapValue(tag, "leadership"), mapValue(tag, "contact")
		for _, l := range []struct {
			parent *yaml.Node
			list   tagsList
			want   []CommitteeMember
		}{
			{leadership, tagsList{key: "chairs"}, chairs},
			{leadership, tagsList{key: "tech_leads"}, c.currentMembers(teamTechLeads)},
			{contact, tagsList{key: "toc_liaison", liaison: true}, toc.liaisonsTo(c.ID)},
		} {
			if err := ed.replace(l.parent, l.list, l.want); err != nil {
				return nil, nil, fmt.Errorf("%s: %s: %w", c.ID, l.list.key, err)
			}
		}
	}
	if err := ed.names.err(); err != nil {
		return nil, nil, err
	}
	if managed == 0 {
		return nil, nil, fmt.Errorf("no TAG in committees.yaml matches an entry in tags.yaml")
	}

	out, err := ed.result()
	if err != nil {
		return nil, nil, err
	}
	return out, warnings, nil
}

// parseTagEntries indexes the entries of the top-level tags list by dir.
func parseTagEntries(data []byte) (map[string]*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("failed to parse tags.yaml: %w", err)
	}
	if len(doc.Content) == 0 {
		return nil, fmt.Errorf("tags.yaml is empty")
	}
	list := mapValue(doc.Content[0], "tags")
	if list == nil || list.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("tags.yaml has no tags list")
	}
	tags := make(map[string]*yaml.Node)
	for _, entry := range list.Content {
		dir := scalarValue(mapValue(entry, "dir"))
		if dir == "" {
			return nil, fmt.Errorf("tags.yaml line %d: entry has no dir", entry.Line)
		}
		if tags[dir] != nil {
			return nil, fmt.Errorf("tags.yaml line %d: dir %q is used more than once", entry.Line, dir)
		}
		tags[dir] = entry
	}
	return tags, nil
}

// tagsEditor edits the leadership lists of tags.yaml.
type tagsEditor struct {
	lineEditor
	names *nameBook
}

// replace makes the list under parent hold exactly the wanted members.
func (e *tagsEditor) replace(parent *yaml.Node, list tagsList, members []CommitteeMember) error {
	want := make([]tagsPerson, 0, len(members))
	for _, m := range members {
		n := e.names.get(m.GitHub)
		p := tagsPerson{github: m.GitHub, name: n.Name}
		if !list.liaison {
			p.company, p.start = n.Company, m.Start
			if m.End != nil {
				p.end = *m.End
			}
		}
		want = append(want, p)
	}

	key, value := mapEntry(parent, list.key)
	if key == nil {
		if len(want) == 0 {
			return nil
		}
		return fmt.Errorf("list is missing from tags.yaml; add an empty one (%s: []) first", list.key)
	}
	empty := value.ShortTag() == "!!null" || (value.Kind == yaml.SequenceNode && len(value.Content) == 0)
	if empty {
		if len(want) == 0 {
			return nil
		}
		if hasLineComment(key) || hasLineComment(value) {
			return fmt.Errorf("line %d: the comment on this list would be lost; move or remove it first", key.Line)
		}
		indent := strings.Repeat(" ", key.Column-1)
		text := indent + list.key + ":\n"
		for _, p := range want {
			text += p.render(indent+"  ", list)
		}
		e.edit(key.Line-1, key.Line, text)
		return nil
	}
	if value.Kind != yaml.SequenceNode || value.Style&yaml.FlowStyle != 0 {
		return fmt.Errorf("line %d: expected a list with one entry per line", value.Line)
	}

	first, last := value.Content[0].Line-1, lastLine(value)
	if len(want) == 0 {
		if hasLineComment(key) || hasLineComment(value) || hasCommentLine(e.lines[key.Line-1:last]) {
			return fmt.Errorf("line %d: a comment in this list would be lost; move or remove it first", key.Line)
		}
		e.edit(key.Line-1, last, strings.Repeat(" ", key.Column-1)+list.key+": []\n")
		return nil
	}

	// Only the file's very last line can lack a line ending.
	e.lines[last-1] = withNewline(e.lines[last-1])

	pending := make(map[string]tagsPerson, len(want))
	for _, p := range want {
		pending[strings.ToLower(p.github)] = p
	}
	indent := strings.Repeat(" ", value.Column-1)
	var b strings.Builder
	for i, item := range value.Content {
		start, end := item.Line-1, last
		if i+1 < len(value.Content) {
			end = value.Content[i+1].Line - 1
		}
		text := strings.Join(e.lines[start:end], "")
		have, err := parseTagsPerson(item, list)
		if err != nil {
			return err
		}
		id := strings.ToLower(have.github)
		p, stays := pending[id]
		delete(pending, id)
		if stays {
			p.lfxID, p.email = have.lfxID, have.email
			if p == have {
				b.WriteString(text)
				continue
			}
		}
		if hasLineComment(item) || hasCommentLine(e.lines[start:end]) {
			return fmt.Errorf("line %d: %s has a comment that would be lost; move or remove it first", item.Line, have.github)
		}
		if stays {
			b.WriteString(p.render(indent, list))
		}
	}
	for _, p := range want {
		if _, isNew := pending[strings.ToLower(p.github)]; isNew {
			b.WriteString(p.render(indent, list))
		}
	}
	e.edit(first, last, b.String())
	return nil
}

// render writes the entry the way tags.yaml is laid out.
func (p tagsPerson) render(indent string, list tagsList) string {
	var b strings.Builder
	line := func(prefix, key, value string) {
		b.WriteString(strings.TrimRight(indent+prefix+key+": "+value, " ") + "\n")
	}
	line("- ", "github", yamlScalar(p.github))
	if list.liaison {
		line("  ", "name", yamlScalar(p.name))
		return b.String()
	}
	line("  ", "lfx_id", yamlScalar(p.lfxID))
	line("  ", "name", yamlScalar(p.name))
	line("  ", "company", yamlScalar(p.company))
	line("  ", "email", yamlScalar(p.email))
	line("  ", "term", "")
	line("    ", "start", quotedDate(p.start))
	line("    ", "end", quotedDate(p.end))
	return b.String()
}

// parseTagsPerson reads an existing entry. An unknown field is an error rather
// than something to drop silently.
func parseTagsPerson(item *yaml.Node, list tagsList) (tagsPerson, error) {
	var p tagsPerson
	if item.Kind != yaml.MappingNode {
		return p, fmt.Errorf("line %d: entry must be a mapping", item.Line)
	}
	fields := map[string]*string{"github": &p.github, "name": &p.name}
	if !list.liaison {
		fields["lfx_id"], fields["company"], fields["email"] = &p.lfxID, &p.company, &p.email
	}
	for i := 0; i+1 < len(item.Content); i += 2 {
		k, v := item.Content[i], item.Content[i+1]
		if k.Value == "term" && !list.liaison {
			for j := 0; j+1 < len(v.Content); j += 2 {
				switch v.Content[j].Value {
				case "start":
					p.start = scalarValue(v.Content[j+1])
				case "end":
					p.end = scalarValue(v.Content[j+1])
				default:
					return p, fmt.Errorf("line %d: unknown term field %q", v.Content[j].Line, v.Content[j].Value)
				}
			}
			continue
		}
		dst := fields[k.Value]
		if dst == nil {
			return p, fmt.Errorf("line %d: unknown field %q", k.Line, k.Value)
		}
		*dst = scalarValue(v)
	}
	if p.github == "" {
		return p, fmt.Errorf("line %d: entry has no github handle", item.Line)
	}
	return p, nil
}

// mapEntry returns the key and value nodes of a mapping field, or nils.
func mapEntry(m *yaml.Node, key string) (*yaml.Node, *yaml.Node) {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil, nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i], m.Content[i+1]
		}
	}
	return nil, nil
}

func mapValue(m *yaml.Node, key string) *yaml.Node {
	_, v := mapEntry(m, key)
	return v
}

// scalarValue returns the text of a scalar, treating null and nil as empty.
func scalarValue(n *yaml.Node) string {
	if n == nil || n.Kind != yaml.ScalarNode || n.ShortTag() == "!!null" {
		return ""
	}
	return n.Value
}

// lastLine returns the last line (1-based) that holds part of the node.
func lastLine(n *yaml.Node) int {
	last := n.Line
	for _, c := range n.Content {
		last = max(last, lastLine(c))
	}
	return last
}

// hasLineComment reports a comment at the end of one of the node's lines.
// Head and foot comments are not used: the parser attaches a comment that
// follows a list to the list's last entry, although it belongs to neither.
func hasLineComment(n *yaml.Node) bool {
	if n.LineComment != "" {
		return true
	}
	for _, c := range n.Content {
		if hasLineComment(c) {
			return true
		}
	}
	return false
}

// hasCommentLine reports a line that holds only a comment.
func hasCommentLine(lines []string) bool {
	for _, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			return true
		}
	}
	return false
}

// yamlScalar writes s as a YAML value, quoted only when it has to be.
func yamlScalar(s string) string {
	if s == "" {
		return ""
	}
	out, err := yaml.Marshal(s)
	if err != nil { // a string always marshals
		panic(err)
	}
	return strings.TrimSuffix(string(out), "\n")
}

func quotedDate(s string) string {
	if s == "" {
		return ""
	}
	return `"` + s + `"`
}

func withNewline(s string) string {
	if s == "" || strings.HasSuffix(s, "\n") {
		return s
	}
	return s + "\n"
}
