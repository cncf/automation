// Command leadership-generator updates files that list TOC and TAG leaders
// from committees.yaml. By default it only prints a diff; -write saves it.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"projects"
)

// generator updates one kind of file.
type generator struct {
	name, file, help string

	// flags registers the generator's own flags and returns its function.
	flags func(*flag.FlagSet) func(input) ([]byte, []string, error)
}

// input is what every generator works from.
type input struct {
	current    []byte
	committees projects.CommitteesConfig
	names      projects.LeaderNames
}

var generators = []generator{
	{"tags-yaml", "tags.yaml", "TAG chairs, tech leads and TOC liaisons in cncf/toc tags.yaml",
		func(*flag.FlagSet) func(input) ([]byte, []string, error) {
			return func(in input) ([]byte, []string, error) {
				return projects.GenerateTagsYAML(in.current, in.committees, in.names)
			}
		}},
	{"toc-readme", "README.md", "TOC members, alternates and liaisons in cncf/toc README.md",
		withNames(projects.GenerateTOCReadme)},
	{"toc-emeritus", "EMERITUS.md", "former TOC members added to cncf/toc EMERITUS.md",
		withNames(projects.GenerateTOCEmeritus)},
	{"tag-emeritus", "emeritus_leaders.md", "former TAG leaders added to cncf/toc tags/emeritus_leaders.md",
		withNames(projects.GenerateTAGEmeritus)},
	{"toc-members", "toc-members.yaml", "current election cycle in cncf/toc-private reports/toc-members.yaml",
		withNames(projects.GenerateTOCMembers)},
	{"liaison-tables", "reference.md", "liaison tables in the tag-liaison skill reference",
		withNames(projects.GenerateLiaisonTables)},
	{"contribute-page", "index.md", "leadership sections of a cncf/contribute-site page",
		func(fs *flag.FlagSet) func(input) ([]byte, []string, error) {
			page := fs.String("page", "", `Page to update: "toc", "tags" (the TAG overview) or the committee id of a TAG or TCG`)
			return func(in input) ([]byte, []string, error) {
				return projects.GenerateContributePage(in.current, *page, in.committees, in.names)
			}
		}},
	{"people-config", "config.yaml", "members of the TOC and TAG GitHub teams in cncf/people config.yaml",
		func(*flag.FlagSet) func(input) ([]byte, []string, error) {
			return func(in input) ([]byte, []string, error) {
				out, err := projects.GeneratePeopleConfig(in.current, in.committees)
				return out, nil, err
			}
		}},
	{"owners", "OWNERS", "leaders in a Prow OWNERS file",
		func(fs *flag.FlagSet) func(input) ([]byte, []string, error) {
			config := fs.String("people-config", "config.yaml", "Path to cncf/people config.yaml, used to recognize CNCF staff")
			const groups = `"toc-voters", "toc" (with alternates) or "tag:<committee id>"`
			approvers := fs.String("approvers", "", "Leaders who are approvers: "+groups)
			reviewers := fs.String("reviewers", "", "Leaders who are reviewers: "+groups)
			return func(in input) ([]byte, []string, error) {
				people, err := os.ReadFile(*config)
				if err != nil {
					return nil, nil, err
				}
				lists := make(map[string]string)
				for key, group := range map[string]string{"approvers": *approvers, "reviewers": *reviewers} {
					if group != "" {
						lists[key] = group
					}
				}
				out, err := projects.GenerateOwners(in.current, in.committees, people, lists)
				return out, nil, err
			}
		}},
}

// nameless lists the generators that publish no names and need no -names.
var nameless = map[string]bool{"people-config": true, "owners": true}

func withNames(f func([]byte, projects.CommitteesConfig, projects.LeaderNames) ([]byte, error)) func(*flag.FlagSet) func(input) ([]byte, []string, error) {
	return func(*flag.FlagSet) func(input) ([]byte, []string, error) {
		return func(in input) ([]byte, []string, error) {
			out, err := f(in.current, in.committees, in.names)
			return out, nil, err
		}
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, "Usage: leadership-generator <generator> [flags]\n\nGenerators:\n")
	for _, g := range generators {
		fmt.Fprintf(w, "  %-16s %s\n", g.name, g.help)
	}
	fmt.Fprintf(w, "  %-16s %s\n", "snapshot", "print the TOC and TAG part of committees.yaml as JSON")
	fmt.Fprint(w, "\nRun \"leadership-generator <generator> -h\" for its flags.\n")
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		usage(stderr)
		return errors.New("no generator given")
	}
	switch args[0] {
	case "-h", "-help", "--help", "help":
		usage(stdout)
		return nil
	case "snapshot":
		return runSnapshot(args[1:], stdout, stderr)
	}
	for _, g := range generators {
		if g.name == args[0] {
			return g.run(args[1:], stdout, stderr)
		}
	}
	usage(stderr)
	return fmt.Errorf("unknown generator %q", args[0])
}

// parse parses flags and rejects anything left over.
func parse(fs *flag.FlagSet, args []string, stderr io.Writer) error {
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	return nil
}

func runSnapshot(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("snapshot", flag.ContinueOnError)
	committees := fs.String("committees", "committees.yaml", "Path to committees.yaml")
	if err := parse(fs, args, stderr); err != nil {
		return err
	}
	cfg, err := projects.LoadLeadershipCommittees(*committees, time.Now())
	if err != nil {
		return err
	}
	out, err := projects.SnapshotLeadership(cfg)
	if err != nil {
		return err
	}
	_, err = stdout.Write(out)
	return err
}

func (g generator) run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet(g.name, flag.ContinueOnError)
	committees := fs.String("committees", "committees.yaml", "Path to committees.yaml")
	file := fs.String("file", g.file, "Path to the file to update")
	write := fs.Bool("write", false, "Save the result; without it only the diff is printed")
	var names *string
	if !nameless[g.name] {
		names = fs.String("names", "names.json", "Path to a JSON file mapping each GitHub handle to its name and company")
	}
	generate := g.flags(fs)
	if err := parse(fs, args, stderr); err != nil {
		return err
	}

	var in input
	var err error
	if in.committees, err = projects.LoadLeadershipCommittees(*committees, time.Now()); err != nil {
		return err
	}
	if names != nil {
		if in.names, err = projects.LoadLeaderNames(*names); err != nil {
			return err
		}
	}
	if in.current, err = os.ReadFile(*file); err != nil {
		return err
	}
	updated, warnings, err := generate(in)
	if err != nil {
		return fmt.Errorf("%s: %w", *file, err)
	}
	for _, w := range warnings {
		fmt.Fprintln(stderr, "warning:", w)
	}
	return finish(*file, in.current, updated, *write, stdout, stderr)
}

// finish prints the difference between the file and its new content, and saves
// the new content when write is set.
func finish(path string, current, updated []byte, write bool, stdout, stderr io.Writer) error {
	if bytes.Equal(current, updated) {
		fmt.Fprintf(stderr, "%s: no changes\n", path)
		return nil
	}
	diff := exec.Command("diff", "-u", "--label", path+" (current)", "--label", path+" (generated)", path, "-")
	diff.Stdin = bytes.NewReader(updated)
	diff.Stdout, diff.Stderr = stdout, stderr
	// diff exits with 1 when the inputs differ, which is expected here.
	var exit *exec.ExitError
	if err := diff.Run(); err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) {
		return fmt.Errorf("failed to print the diff: %w", err)
	}
	if !write {
		fmt.Fprintf(stderr, "%s: dry run, not saved (use -write)\n", path)
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, updated, info.Mode().Perm()); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "%s: updated\n", path)
	return nil
}
