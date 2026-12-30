package projects

import (
	"cmp"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"
)

// noneListed stands in for a list or table that has nobody in it, so the
// section can be found and filled again later.
const noneListed = "_None at this time._"

// leader is one person as the Markdown generators present them.
type leader struct {
	CommitteeMember
	LeaderName
}

func (l leader) profile() string {
	return fmt.Sprintf("[@%s](https://github.com/%s)", l.GitHub, l.GitHub)
}

// leaders resolves names and sorts by them.
func (b *nameBook) leaders(members []CommitteeMember) []leader {
	out := make([]leader, 0, len(members))
	for _, m := range members {
		n := b.get(m.GitHub)
		n.Name, n.Company = mdLiteral(n.Name), mdLiteral(n.Company)
		out = append(out, leader{m, n})
	}
	slices.SortStableFunc(out, func(x, y leader) int {
		return cmp.Or(
			strings.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name)),
			strings.Compare(strings.ToLower(x.GitHub), strings.ToLower(y.GitHub)))
	})
	return out
}

var mdSpecial = strings.NewReplacer(`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`,
	"<", `&lt;`, ">", `&gt;`, "|", `\|`, "{", `\{`, "}", `\}`)

// mdLiteral neutralizes Markdown, HTML and MDX syntax. Names and companies are
// whatever people typed into their own profile.
func mdLiteral(s string) string { return mdSpecial.Replace(s) }

// markdown is a Markdown file edited by section.
type markdown struct{ lines []string } // without line endings

func parseMarkdown(data []byte) *markdown {
	return &markdown{strings.Split(string(data), "\n")}
}

func (d *markdown) bytes() []byte { return []byte(strings.Join(d.lines, "\n")) }

var mdHeading = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)

// section returns the lines between a heading and the next heading of any
// level. The heading must occur exactly once. found is false if it is absent.
func (d *markdown) section(heading string) (start, end int, found bool, err error) {
	start, end = -1, len(d.lines)
	fenced := false
	for i, l := range d.lines {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fenced = !fenced
		}
		if fenced || !mdHeading.MatchString(l) {
			continue
		}
		if start >= 0 && end == len(d.lines) {
			end = i
		}
		if strings.TrimSpace(l) == heading {
			if start >= 0 {
				return 0, 0, true, fmt.Errorf("heading %q occurs more than once", heading)
			}
			start = i + 1
		}
	}
	return start, end, start >= 0, nil
}

// replaceBlock replaces the list (prefix "*" or "-") or table (prefix "|")
// in a section. The section must hold exactly one, so text that people added
// around it is never overwritten by mistake.
func (d *markdown) replaceBlock(heading, prefix string, block []string) error {
	start, end, found, err := d.section(heading)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("heading %q not found", heading)
	}
	isBlock := func(l string) bool { return strings.HasPrefix(l, prefix) || l == noneListed }
	first, last, blocks := -1, -1, 0
	for i := start; i < end; i++ {
		if !isBlock(d.lines[i]) {
			continue
		}
		if i == start || !isBlock(d.lines[i-1]) {
			blocks++
			first = i
		}
		last = i + 1
	}
	if blocks != 1 {
		return fmt.Errorf("section %q: expected one list or table starting with %q, found %d", heading, prefix, blocks)
	}
	for i := first; i < last; i++ {
		if !slices.Contains(block, d.lines[i]) {
			if err := d.noComment(i); err != nil {
				return err
			}
		}
	}
	if old := d.lines[first]; strings.HasPrefix(old, "|") && strings.HasPrefix(block[0], "|") && !sameCells(old, block[0]) {
		return fmt.Errorf("line %d: expected a table with the columns %s", first+1, block[0])
	}
	d.lines = slices.Replace(d.lines, first, last, block...)
	return nil
}

// noComment returns an error if a line that is about to change has a comment.
func (d *markdown) noComment(i int) error {
	if strings.Contains(d.lines[i], "<!--") {
		return fmt.Errorf("line %d: a comment would be lost; move or remove it first", i+1)
	}
	return nil
}

// setLine changes one line.
func (d *markdown) setLine(i int, line string) error {
	if d.lines[i] == line {
		return nil
	}
	if err := d.noComment(i); err != nil {
		return err
	}
	d.lines[i] = line
	return nil
}

func sameCells(x, y string) bool {
	return slices.EqualFunc(tableCells(x), tableCells(y), func(a, b string) bool {
		return strings.TrimSpace(a) == strings.TrimSpace(b)
	})
}

func bullets(lines []string) []string {
	if len(lines) == 0 {
		return []string{noneListed}
	}
	return lines
}

func table(header []string, rows [][]string) []string {
	if len(rows) == 0 {
		return []string{noneListed}
	}
	out := []string{"| " + strings.Join(header, " | ") + " |", "|"}
	for _, h := range header {
		out[1] += strings.Repeat("-", len(h)+2) + "|"
	}
	for _, r := range rows {
		out = append(out, "| "+strings.Join(r, " | ")+" |")
	}
	return out
}

// appointments maps elected_by to the short form the TOC publishes.
var appointments = map[string]string{
	"Governing Board":                 "GB-appointed",
	"End User TAB":                    "EndUser-appointed",
	"TOC":                             "TOC-appointed",
	"Non-sandbox project maintainers": "Maintainer-appointed",
}

func (m CommitteeMember) appointment() (string, error) {
	if a := appointments[m.ElectedBy]; a != "" {
		return a, nil
	}
	return "", fmt.Errorf("%s: elected_by %q has no published form", m.GitHub, m.ElectedBy)
}

func usDate(s string) string {
	t, ok := parseCommitteeDate(s)
	if !ok {
		return s
	}
	return t.Format("1/2/2006")
}

// termLength describes a term in years, or in months when it is not close to
// a whole number of years.
func termLength(start, end time.Time) string {
	months := int(math.Round(end.Sub(start).Hours() / 24 / 365.25 * 12))
	n, unit := months, "month"
	if months >= 12 && months%12 == 0 {
		n, unit = months/12, "year"
	}
	if n != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s", n, unit)
}

// termRange is the term as "start to end".
func (m CommitteeMember) termRange() string {
	if m.End == nil {
		return "since " + m.Start
	}
	return m.Start + " to " + *m.End
}

// liaisonTargets returns the names of the committees the member is liaison
// to, TAGs before TCGs and otherwise in file order.
func (cfg CommitteesConfig) liaisonTargets(m CommitteeMember) []string {
	var out []string
	for _, typ := range []string{committeeTypeTAG, committeeTypeTCG} {
		for _, c := range cfg.Committees {
			if c.Type == typ && slices.Contains(m.Liaison, c.ID) {
				out = append(out, c.Name)
			}
		}
	}
	return out
}

// GenerateTOCReadme returns cncf/toc's README.md with the TOC members,
// alternates and liaisons taken from committees.yaml.
func GenerateTOCReadme(current []byte, cfg CommitteesConfig, names LeaderNames) ([]byte, error) {
	toc, err := cfg.tocCommittee()
	if err != nil {
		return nil, err
	}
	book := newNameBook(names)
	members, alternates := book.leaders(toc.currentMembers(teamMembers)), book.leaders(toc.currentMembers(teamAlternates))
	if err := book.err(); err != nil {
		return nil, err
	}
	if len(members) == 0 {
		return nil, fmt.Errorf("no current TOC members in committees.yaml")
	}

	entry := func(l leader, extra string) (string, error) {
		appointed, err := l.appointment()
		if err != nil {
			return "", err
		}
		term := "start date: " + usDate(l.Start)
		if l.End != nil {
			start, _ := parseCommitteeDate(l.Start)
			end, _ := parseCommitteeDate(*l.End)
			term = fmt.Sprintf("term: %s - %s - %s", termLength(start, end), term, usDate(*l.End))
		}
		return fmt.Sprintf("* **%s** (%s) [%s]%s", l.Name, term, appointed, extra), nil
	}
	var memberLines, alternateLines, liaisonLines []string
	for _, l := range members {
		role := map[string]string{roleChair: "[TOC Chair]", roleViceChair: "[TOC Vice-Chair]"}[l.Role]
		line, err := entry(l, role)
		if err != nil {
			return nil, err
		}
		memberLines = append(memberLines, line)
	}
	for _, l := range alternates {
		line, err := entry(l, "[alternate]")
		if err != nil {
			return nil, err
		}
		alternateLines = append(alternateLines, line)
	}
	for _, l := range slices.Concat(members, alternates) {
		if targets := cfg.liaisonTargets(l.CommitteeMember); len(targets) > 0 {
			liaisonLines = append(liaisonLines, fmt.Sprintf("* **%s** (%s) — %s", l.Name, l.profile(), strings.Join(targets, ", ")))
		}
	}

	doc := parseMarkdown(current)
	for _, s := range []struct {
		heading string
		lines   []string
	}{
		{"## TOC Members", memberLines},
		{"## TOC Alternates", alternateLines},
		{"## TAG / TCG Liaisons", liaisonLines},
	} {
		if err := doc.replaceBlock(s.heading, "* ", bullets(s.lines)); err != nil {
			return nil, err
		}
	}
	return doc.bytes(), nil
}

// tocEmeritusListedThrough is the last term end in the hand-written part of
// cncf/toc's EMERITUS.md. That list is complete and stays as it is, so only
// terms that ended later are added.
const tocEmeritusListedThrough = "2026-09-09"

// newlyEmeritusTOC tells whether a former TOC member's term ended after the
// hand-written list was completed.
func newlyEmeritusTOC(m CommitteeMember) bool { return *m.End > tocEmeritusListedThrough }

// GenerateTOCEmeritus returns cncf/toc's EMERITUS.md with a line added for
// every former TOC member it does not have yet. Existing lines never change.
func GenerateTOCEmeritus(current []byte, cfg CommitteesConfig, names LeaderNames) ([]byte, error) {
	toc, err := cfg.tocCommittee()
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(current), "\n")
	last := -1
	for i, l := range lines {
		if strings.HasPrefix(l, "* ") {
			last = i
		}
	}
	if last < 0 {
		return nil, fmt.Errorf("EMERITUS.md has no list of members")
	}
	book := newNameBook(names)
	var added []string
	for _, m := range toc.emeritusMembers("") {
		// The marker identifies the entry even if the name changes later.
		marker := fmt.Sprintf("<!-- %s %s -->", strings.ToLower(m.GitHub), m.Start)
		if !newlyEmeritusTOC(m) || strings.Contains(string(current), marker) {
			continue
		}
		added = append(added, fmt.Sprintf("* %s (%s - %s) %s", mdLiteral(book.get(m.GitHub).Name), usDate(m.Start), usDate(*m.End), marker))
	}
	if err := book.err(); err != nil {
		return nil, err
	}
	return []byte(strings.Join(slices.Insert(lines, last+1, added...), "\n")), nil
}

// emeritusMembers returns the members of the committee's emeritus teams, or
// of the named one, ordered by the end of their term.
func (c Committee) emeritusMembers(team string) []CommitteeMember {
	var out []CommitteeMember
	for _, t := range c.Teams {
		if t.Emeritus && (team == "" || t.Name == team) {
			out = append(out, t.Members...)
		}
	}
	slices.SortStableFunc(out, func(x, y CommitteeMember) int { return strings.Compare(*x.End, *y.End) })
	return out
}

// tableCells returns the cells of a Markdown table row. A pipe that belongs to
// a cell is escaped with a backslash, as mdLiteral does.
func tableCells(row string) []string {
	row = strings.TrimPrefix(strings.TrimSpace(row), "|")
	var cells []string
	start := 0
	for i := 0; i < len(row); i++ {
		switch row[i] {
		case '\\':
			i++
		case '|':
			cells = append(cells, row[start:i])
			start = i + 1
		}
	}
	if start < len(row) || len(cells) == 0 {
		cells = append(cells, row[start:])
	}
	return cells
}

// GenerateTAGEmeritus returns cncf/toc's tags/emeritus_leaders.md with a row
// added for every former TAG chair and tech lead it does not have yet.
// Existing rows never change.
func GenerateTAGEmeritus(current []byte, cfg CommitteesConfig, names LeaderNames) ([]byte, error) {
	doc := parseMarkdown(current)
	book := newNameBook(names)
	for _, s := range []struct{ team, heading string }{
		{teamEmeritusChairs, "## Emeritus Chairs"},
		{teamEmeritusTechLeads, "## Emeritus Tech Leads"},
	} {
		start, end, found, err := doc.section(s.heading)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, fmt.Errorf("heading %q not found", s.heading)
		}
		last := -1
		var widths []int
		listed := make(map[string]bool)
		for i := start; i < end; i++ {
			if !strings.HasPrefix(doc.lines[i], "|") {
				continue
			}
			last = i
			cells := tableCells(doc.lines[i])
			if len(cells) != 2 {
				return nil, fmt.Errorf("section %q: line %d does not have two columns", s.heading, i+1)
			}
			if widths == nil {
				widths = []int{len(cells[0]) - 2, len(cells[1]) - 2}
			}
			if _, url, ok := strings.Cut(cells[1], "](https://github.com/"); ok {
				handle, _, _ := strings.Cut(url, ")")
				listed[strings.ToLower(strings.TrimSpace(cells[0])+"/"+handle)] = true
			}
		}
		if last < 0 {
			return nil, fmt.Errorf("section %q has no table", s.heading)
		}
		var rows []string
		for _, c := range cfg.Committees {
			if c.Type != committeeTypeTAG {
				continue
			}
			for _, m := range c.emeritusMembers(s.team) {
				key := strings.ToLower(c.Name + "/" + m.GitHub)
				if listed[key] {
					continue
				}
				listed[key] = true
				rows = append(rows, fmt.Sprintf("| %-*s | %-*s |", widths[0], c.Name, widths[1],
					fmt.Sprintf("[%s](https://github.com/%s)", mdLiteral(book.get(m.GitHub).Name), m.GitHub)))
			}
		}
		doc.lines = slices.Insert(doc.lines, last+1, rows...)
	}
	if err := book.err(); err != nil {
		return nil, err
	}
	return doc.bytes(), nil
}

// Pages of cncf/contribute-site that GenerateContributePage updates, besides
// the page of a single TAG or TCG, which is named by its committee id.
const (
	contributePageTOC  = "toc"
	contributePageTAGs = "tags"
)

// GenerateContributePage returns a contribute.cncf.io page with its
// leadership sections taken from committees.yaml.
func GenerateContributePage(current []byte, page string, cfg CommitteesConfig, names LeaderNames) ([]byte, []string, error) {
	toc, err := cfg.tocCommittee()
	if err != nil {
		return nil, nil, err
	}
	doc, book := parseMarkdown(current), newNameBook(names)
	var warnings []string
	switch page {
	case contributePageTOC:
		err = doc.contributeTOC(toc, book)
	case contributePageTAGs:
		err = doc.contributeTAGs(cfg, toc, book)
	default:
		c, ok := cfg.committee(page)
		if !ok || (c.Type != committeeTypeTAG && c.Type != committeeTypeTCG) {
			return nil, nil, fmt.Errorf("%s is not a TAG or TCG in committees.yaml", page)
		}
		if c.Type == committeeTypeTAG {
			for _, s := range []struct{ team, heading string }{{teamChairs, "### Chairs"}, {teamTechLeads, "### Tech Leads"}} {
				var rows [][]string
				for _, l := range book.leaders(c.currentMembers(s.team)) {
					rows = append(rows, []string{l.Name, l.profile(), cmp.Or(l.Company, "-"), l.termRange()})
				}
				if s.team == teamChairs && len(rows) == 0 {
					return nil, nil, fmt.Errorf("%s: no current chairs in committees.yaml", c.ID)
				}
				if err := doc.replaceBlock(s.heading, "|", table([]string{"Name", "GitHub", "Organization", "Term"}, rows)); err != nil {
					return nil, nil, err
				}
			}
		}
		var lines []string
		for _, l := range book.leaders(toc.liaisonsTo(c.ID)) {
			lines = append(lines, fmt.Sprintf("- %s (%s)", l.Name, l.profile()))
		}
		_, _, found, _ := doc.section("### TOC Liaisons")
		if !found && c.Type == committeeTypeTCG {
			if len(lines) > 0 {
				warnings = append(warnings, fmt.Sprintf("the %s page has no \"### TOC Liaisons\" section, so its liaisons are not shown", c.Name))
			}
			break
		}
		err = doc.replaceBlock("### TOC Liaisons", "- ", bullets(lines))
	}
	if err == nil {
		err = book.err()
	}
	if err != nil {
		return nil, nil, err
	}
	return doc.bytes(), warnings, nil
}

func (d *markdown) contributeTOC(toc Committee, book *nameBook) error {
	members := book.leaders(toc.currentMembers(teamMembers))
	if len(members) == 0 {
		return fmt.Errorf("no current TOC members in committees.yaml")
	}
	rank := func(l leader) int {
		return map[string]int{roleChair: -2, roleViceChair: -1}[l.Role]
	}
	slices.SortStableFunc(members, func(x, y leader) int { return rank(x) - rank(y) })
	var rows [][]string
	for _, l := range members {
		appointed, err := l.appointment()
		if err != nil {
			return err
		}
		name, role := l.Name, "Member"
		switch l.Role {
		case roleChair:
			name, role = "**"+name+"**", "**TOC Chair**"
		case roleViceChair:
			name, role = "**"+name+"**", "**TOC Vice-Chair**"
		}
		rows = append(rows, []string{name, l.profile(), l.termRange(), appointed, role})
	}
	if err := d.replaceBlock("## Current TOC Members", "|", table([]string{"Name", "GitHub", "Term", "Appointment Type", "Role"}, rows)); err != nil {
		return err
	}
	rows = nil
	for _, l := range book.leaders(toc.currentMembers(teamAlternates)) {
		appointed, err := l.appointment()
		if err != nil {
			return err
		}
		rows = append(rows, []string{l.Name, l.profile(), l.termRange(), appointed})
	}
	return d.replaceBlock("### TOC Alternates", "|", table([]string{"Name", "GitHub", "Term", "Appointment Type"}, rows))
}

func (d *markdown) contributeTAGs(cfg CommitteesConfig, toc Committee, book *nameBook) error {
	count := func(n int, what string) string {
		if n != 1 {
			what += "s"
		}
		return fmt.Sprintf("%d %s", n, what)
	}
	for _, c := range cfg.Committees {
		if c.Type != committeeTypeTAG {
			continue
		}
		heading := "### " + c.Name
		start, end, found, err := d.section(heading)
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("heading %q not found", heading)
		}
		var liaisons []string
		for _, l := range book.leaders(toc.liaisonsTo(c.ID)) {
			liaisons = append(liaisons, fmt.Sprintf("%s (%s)", l.Name, l.profile()))
		}
		for prefix, value := range map[string]string{
			// Two spaces at the end of a line are a Markdown line break.
			"**Leadership**: ": count(len(c.currentMembers(teamChairs)), "Chair") + ", " +
				count(len(c.currentMembers(teamTechLeads)), "Tech Lead") + "  ",
			"**TOC Liaisons**: ": cmp.Or(strings.Join(liaisons, ", "), "None at this time"),
		} {
			at := -1
			for i := start; i < end; i++ {
				if strings.HasPrefix(d.lines[i], prefix) {
					if at >= 0 {
						return fmt.Errorf("section %q has more than one line starting with %q", heading, prefix)
					}
					at = i
				}
			}
			if at < 0 {
				return fmt.Errorf("section %q has no line starting with %q", heading, prefix)
			}
			if err := d.setLine(at, prefix+value); err != nil {
				return err
			}
		}
	}
	return nil
}

var (
	chairMention     = regexp.MustCompile("TOC Chair \\((?:`@[A-Za-z0-9-]+`|vacant)\\)")
	viceChairMention = regexp.MustCompile("Vice Chair \\((?:`@[A-Za-z0-9-]+`|vacant)\\)")
)

// GenerateLiaisonTables returns a due-diligence skill reference with the TOC
// liaisons of every TAG and TCG, and the TOC chair and vice-chair, taken from
// committees.yaml. Rows for anything else, and the slug column, are kept.
func GenerateLiaisonTables(current []byte, cfg CommitteesConfig, names LeaderNames) ([]byte, error) {
	toc, err := cfg.tocCommittee()
	if err != nil {
		return nil, err
	}
	doc, book := parseMarkdown(current), newNameBook(names)
	for _, s := range []struct{ typ, heading string }{{committeeTypeTAG, "### TAGs"}, {committeeTypeTCG, "### TCGs"}} {
		start, end, found, err := doc.section(s.heading)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, fmt.Errorf("heading %q not found", s.heading)
		}
		row, bySlug, last := make(map[string]int), make(map[string][]int), -1
		for i := start; i < end; i++ {
			if strings.HasPrefix(doc.lines[i], "|") {
				last = i
				cells := tableCells(doc.lines[i])
				row[strings.TrimSpace(cells[0])] = i
				if len(cells) > 1 {
					s := strings.TrimSpace(cells[1])
					bySlug[s] = append(bySlug[s], i)
				}
			}
		}
		if last < 0 {
			return nil, fmt.Errorf("section %q has no table", s.heading)
		}
		var added []string
		for _, c := range cfg.Committees {
			if c.Type != s.typ {
				continue
			}
			var people, handles []string
			for _, l := range book.leaders(toc.liaisonsTo(c.ID)) {
				people, handles = append(people, l.Name), append(handles, "`@"+l.GitHub+"`")
			}
			slug := "`" + c.ID + "`" // TCGs have no label in cncf/toc
			if s.typ == committeeTypeTAG {
				slug = "`tag/" + strings.TrimPrefix(c.ID, "tag-") + "`"
			}
			// A renamed committee is found by its slug, which stays the same.
			i, ok := row[c.Name]
			for _, j := range bySlug[slug] {
				if ok && i != j {
					return nil, fmt.Errorf("lines %d and %d are both for %s; remove one", i+1, j+1, c.ID)
				}
				i, ok = j, true
			}
			if ok {
				cells := tableCells(doc.lines[i])
				if len(cells) != 4 {
					return nil, fmt.Errorf("line %d: expected a row with four columns", i+1)
				}
				slug = strings.TrimSpace(cells[1])
			}
			line := fmt.Sprintf("| %s | %s | %s | %s |", c.Name, slug,
				cmp.Or(strings.Join(people, ", "), "(no TOC liaison listed)"), cmp.Or(strings.Join(handles, ", "), "—"))
			if ok {
				if err := doc.setLine(i, line); err != nil {
					return nil, err
				}
			} else {
				added = append(added, line)
			}
		}
		doc.lines = slices.Insert(doc.lines, last+1, added...)
	}
	if err := book.err(); err != nil {
		return nil, err
	}
	// An empty role is marked, so that a former holder is not shown as current
	// and a successor can be filled in later.
	chair, viceChair := "vacant", "vacant"
	for _, m := range toc.currentMembers(teamMembers) {
		switch m.Role {
		case roleChair:
			chair = "`@" + m.GitHub + "`"
		case roleViceChair:
			viceChair = "`@" + m.GitHub + "`"
		}
	}
	out := chairMention.ReplaceAllString(string(doc.bytes()), "TOC Chair ("+chair+")")
	out = viceChairMention.ReplaceAllString(out, "Vice Chair ("+viceChair+")")
	return []byte(out), nil
}
