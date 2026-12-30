package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTagsYAMLCommand(t *testing.T) {
	dir := t.TempDir()
	file := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	committees := file("committees.yaml", `schema_version: "1.0.0"
committees:
  - id: toc
    name: TOC
    type: toc
    teams:
      - name: members
        members:
          - {github: tom, elected_by: GB, start: 2025-01-01}
  - id: tag-one
    name: TAG One
    type: tag
    teams:
      - name: chairs
        members:
          - {github: alice, elected_by: TOC, start: 2025-07-01, end: 2027-06-30}
`)
	names := file("names.json", `{"alice": {"name": "Alice A", "company": "Acme"}}`)
	const before = "tags:\n  - dir: tag-one\n    leadership:\n      chairs: []\n"
	tags := file("tags.yaml", before)
	args := []string{"tags-yaml", "-committees", committees, "-names", names, "-file", tags}
	read := func() string {
		data, err := os.ReadFile(tags)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	var stdout, stderr bytes.Buffer
	if err := run(args, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "+        - github: alice") {
		t.Errorf("diff does not show the new chair:\n%s", stdout.String())
	}
	if read() != before {
		t.Error("dry run changed the file")
	}

	if err := run(append(args, "-write"), &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(), "name: Alice A") {
		t.Errorf("-write did not save the result:\n%s", read())
	}

	stdout.Reset()
	if err := run(args, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if stdout.Len() != 0 {
		t.Errorf("second run still reports a difference:\n%s", stdout.String())
	}
}

func TestRunRejectsBadArguments(t *testing.T) {
	for _, args := range [][]string{nil, {"nope"}, {"tags-yaml", "extra"}, {"tags-yaml", "-nope"}, {"snapshot", "extra"}, {"owners", "-committees", "missing.yaml"}} {
		var out bytes.Buffer
		if err := run(args, &out, &out); err == nil {
			t.Errorf("run(%q) succeeded, want an error", args)
		}
	}
}
