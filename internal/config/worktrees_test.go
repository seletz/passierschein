package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestUnlistedWorktrees(t *testing.T) {
	// T94: loading finds a directory <path>__worktrees next to a path of
	// the project that belongs to no project. It never adds the directory.
	tests := []struct {
		name string
		// make lists the directories below the base directory.
		make []string
		// files lists the files below the base directory.
		files []string
		// paths and other are the paths of the two projects.
		paths, other []string
		want         []string
	}{
		{"not listed", []string{"repo", "repo__worktrees"}, nil, []string{"repo"}, nil, []string{"repo__worktrees"}},
		{"repository missing", []string{"repo__worktrees"}, nil, []string{"repo"}, nil, []string{"repo__worktrees"}},
		{"listed", []string{"repo", "repo__worktrees"}, nil, []string{"repo", "repo__worktrees"}, nil, nil},
		{"below a path", []string{"repo", "repo__worktrees"}, nil, []string{".", "repo"}, nil, nil},
		{"path of another project", []string{"repo", "repo__worktrees"}, nil, []string{"repo"}, []string{"repo__worktrees"}, nil},
		{"does not exist", []string{"repo"}, nil, []string{"repo"}, nil, nil},
		{"is a file", []string{"repo"}, []string{"repo__worktrees"}, []string{"repo"}, nil, nil},
		{"git file of a worktree does not count", []string{"repo", "repo-feature"}, []string{"repo-feature/.git"}, []string{"repo"}, nil, nil},
		{"two paths", []string{"a__worktrees", "b__worktrees"}, nil, []string{"a", "b"}, nil, []string{"a__worktrees", "b__worktrees"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := t.TempDir()
			for _, d := range tt.make {
				if err := os.MkdirAll(filepath.Join(base, d), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			for _, f := range tt.files {
				if err := os.WriteFile(filepath.Join(base, f), nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			abs := func(rel []string) []string {
				var out []string
				for _, r := range rel {
					out = append(out, filepath.Join(base, r))
				}
				return out
			}
			src := "version: 1\nprojects:\n"
			for name, paths := range map[string][]string{"beispielprojekt": tt.paths, "anderes-projekt": tt.other} {
				if len(paths) > 0 {
					src += fmt.Sprintf("  - {name: %s, paths: [%s]}\n", name, strings.Join(abs(paths), ", "))
				}
			}
			cfg, err := Parse([]byte(src))
			if err != nil {
				t.Fatal(err)
			}
			p, _ := cfg.Project("beispielprojekt")
			if want := abs(tt.want); !slices.Equal(p.UnlistedWorktrees, want) {
				t.Errorf("UnlistedWorktrees = %q, want %q", p.UnlistedWorktrees, want)
			}
			if len(p.Paths) != len(tt.paths) {
				t.Errorf("Paths = %q: loading added a path", p.Paths)
			}
		})
	}
}

func TestLocationCommand(t *testing.T) {
	// T93, T94: a command for the human is ready to use: it has --config
	// if the file comes from the flag, and it is quoted for the shell.
	tests := []struct {
		name  string
		loc   Location
		words []string
		want  string
	}{
		{"default", Location{Path: "/x/config.yaml", Source: SourceHome}, []string{"config", "validate"}, "a38 config validate"},
		{"variable", Location{Path: "/x/config.yaml", Source: SourceEnv}, []string{"doctor"}, "a38 doctor"},
		{"flag", Location{Path: "/x/config.yaml", Source: SourceFlag}, []string{"doctor"}, "a38 doctor --config /x/config.yaml"},
		{"space", Location{Path: "/x y/config.yaml", Source: SourceFlag}, []string{"doctor", "--path", "~/a b"}, "a38 doctor --path '~/a b' --config '/x y/config.yaml'"},
		{"tilde", Location{Source: SourceHome}, []string{"~/develop/beispielprojekt__worktrees"}, "a38 ~/develop/beispielprojekt__worktrees"},
		{"quote", Location{Source: SourceHome}, []string{"it's", "$(x)", ""}, `a38 'it'\''s' '$(x)' ''`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.loc.Command(tt.words...); got != tt.want {
				t.Errorf("Command() = %s, want %s", got, tt.want)
			}
		})
	}
}
