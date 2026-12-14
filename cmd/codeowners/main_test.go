package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDefaultTraversalSkipsGitMetadata(t *testing.T) {
	const runCLI = "CODEOWNERS_TEST_RUN_CLI"
	if os.Getenv(runCLI) == "1" {
		os.Args = []string{os.Args[0], "-f", "CODEOWNERS"}
		main()
		os.Exit(0)
	}

	for _, test := range []struct {
		name       string
		gitFile    string
		gitContent string
	}{
		{"git file", ".git", "gitdir: ../metadata\n"},
		{"git directory", ".git/metadata.go", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, contents := range map[string]string{
				"CODEOWNERS":    "*.go @team\n",
				".editorconfig": "",
				"src/app.go":    "",
				"z.txt":         "",
				test.gitFile:    test.gitContent,
			} {
				file := filepath.Join(dir, name)
				require.NoError(t, os.MkdirAll(filepath.Dir(file), 0755))
				require.NoError(t, os.WriteFile(file, []byte(contents), 0644))
			}

			binary, err := os.Executable()
			require.NoError(t, err)
			cmd := exec.Command(binary, "-test.run=^TestDefaultTraversalSkipsGitMetadata$")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), runCLI+"=1")
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", output)
			require.Equal(t, []string{
				".editorconfig", "(unowned)",
				"CODEOWNERS", "(unowned)",
				filepath.Join("src", "app.go"), "@team",
				"z.txt", "(unowned)",
			}, strings.Fields(string(output)))
		})
	}
}
