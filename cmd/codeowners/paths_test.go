package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepositoryPaths(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "codeowners.exe")
	out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput()
	require.NoError(t, err, "%s", out)

	t.Run("plain", func(t *testing.T) {
		testRepositoryPaths(t, binary, t.TempDir())
	})
	if runtime.GOOS != "windows" {
		t.Run("newline", func(t *testing.T) {
			testRepositoryPaths(t, binary, filepath.Join(t.TempDir(), "tree\nname"))
		})
	}
}

func testRepositoryPaths(t *testing.T, binary, root string) {
	t.Setenv("GIT_DIR", filepath.Join(root, ".git"))
	t.Setenv("GIT_WORK_TREE", root)
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, "%s", out)

	src := filepath.Join(root, "src")
	file := filepath.Join(src, "file.go")
	require.NoError(t, os.Mkdir(src, 0o755))
	require.NoError(t, os.WriteFile(file, nil, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "file.go"), nil, 0o644))
	rules := []byte("/file.go @root\n/src/file.go @src\n")
	require.NoError(t, os.WriteFile(filepath.Join(root, "CODEOWNERS"), rules, 0o644))

	for _, test := range []struct {
		name  string
		dir   string
		args  []string
		path  string
		owner string
	}{
		{"root", root, []string{"file.go"}, "file.go", "@root"},
		{"relative", src, []string{"file.go"}, "file.go", "@src"},
		{"absolute", src, []string{file}, file, "@src"},
		{"parent", src, []string{"../file.go"}, "../file.go", "@root"},
		{"walk", src, nil, "file.go", "@src"},
	} {
		t.Run(test.name, func(t *testing.T) {
			cmd := exec.Command(binary, test.args...)
			cmd.Dir = test.dir
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", out)
			assert.Equal(t, fmt.Sprintf("%-70s  %s\n", test.path, test.owner), string(out))
		})
	}
}
