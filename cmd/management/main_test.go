package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestManagementCLI(t *testing.T) {
	if os.Getenv("BD_CLI_TEST_CHILD") == "yes" {
		os.Args = append([]string{"blackdagger"}, os.Args[3:]...)
		os.Exit(run())
	}
	self, _ := os.Executable()
	for _, tc := range []struct {
		args []string
		want string
		code int
	}{
		{[]string{"version"}, "2.6.1-local", 0}, {[]string{"-help"}, "workspace", 0},
		{[]string{"shell"}, "UNSUPPORTED_EXECUTOR", 2},
		{[]string{"validate", filepath.Join("..", "..", "internal", "management", "testdata", "cycle.yaml")}, "CYCLE", 2},
	} {
		c := exec.Command(self, append([]string{"-test.run=^TestManagementCLI$", "--"}, tc.args...)...)
		c.Env = append(os.Environ(), "BD_CLI_TEST_CHILD=yes")
		b, _ := c.CombinedOutput()
		if c.ProcessState.ExitCode() != tc.code || !strings.Contains(string(b), tc.want) {
			t.Fatalf("%s %s", runtime.GOOS, tc.args[0])
		}
	}
}
