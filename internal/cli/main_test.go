package cli_test

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/damnedmaker/any-rag/internal/cli"
)

// TestMain cuts every test off from the user's config and login, so none can
// reach the server of whoever runs them.
func TestMain(m *testing.M) {
	// self-update tests run this binary as the new release.
	switch os.Getenv(cli.ChildEnv) {
	case "":
	case "fail":
		os.Exit(3)
	default:
		fmt.Println("child", os.Args[1:])
		os.Exit(0)
	}
	for _, kv := range os.Environ() {
		if n, _, _ := strings.Cut(kv, "="); strings.HasPrefix(n, "ANY_RAG_") && !strings.HasPrefix(n, "ANY_RAG_TEST_") {
			_ = os.Unsetenv(n)
		}
	}
	// the Go directories default under HOME; tests that build the binary keep them
	for _, k := range []string{"GOCACHE", "GOMODCACHE", "GOPATH"} {
		if v, err := exec.Command("go", "env", k).Output(); err == nil {
			_ = os.Setenv(k, strings.TrimSpace(string(v)))
		}
	}
	dir, err := os.MkdirTemp("", "any-rag-cli")
	if err != nil {
		panic(err)
	}
	for _, k := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		_ = os.Setenv(k, dir)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
