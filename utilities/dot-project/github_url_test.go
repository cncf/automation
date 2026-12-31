package projects

import "testing"

func TestParseGitHubURL(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		wantOrg   string
		wantRepo  string
		wantError bool
	}{
		{name: "plain org", value: "kubernetes", wantOrg: "kubernetes"},
		{name: "org URL", value: "https://github.com/kubernetes", wantOrg: "kubernetes"},
		{name: "org and repo URL", value: "https://github.com/kubernetes/kubernetes", wantOrg: "kubernetes", wantRepo: "kubernetes"},
		{name: "repo URL with git suffix", value: "https://github.com/cncf/automation.git", wantOrg: "cncf", wantRepo: "automation"},
		{name: "repo URL with git suffix and trailing slash", value: "https://github.com/cncf/automation.git/", wantOrg: "cncf", wantRepo: "automation"},
		{name: "invalid GitHub host", value: "https://gitlab.com/cncf/automation", wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			org, repo, err := ParseGitHubURL(tt.value)
			if tt.wantError {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if org != tt.wantOrg {
				t.Errorf("org = %q, want %q", org, tt.wantOrg)
			}
			if repo != tt.wantRepo {
				t.Errorf("repo = %q, want %q", repo, tt.wantRepo)
			}
		})
	}
}
