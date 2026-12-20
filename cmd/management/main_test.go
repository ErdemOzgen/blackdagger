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
		{[]string{"version"}, "3.0.0-local", 0},
		{[]string{"-help"}, "workspace", 0},
		{[]string{"help"}, "start-all", 0},
		{[]string{"shell"}, "UNSUPPORTED_EXECUTOR", 2},
		{[]string{"validate", filepath.Join("..", "..", "internal", "management", "testdata", "cycle.yaml")}, "CYCLE", 2},
	} {
		c := exec.Command(self, append([]string{"-test.run=^TestManagementCLI$", "--"}, tc.args...)...)
		c.Env = append(os.Environ(), "BD_CLI_TEST_CHILD=yes")
		b, _ := c.CombinedOutput()
		if c.ProcessState.ExitCode() != tc.code || !strings.Contains(string(b), tc.want) {
			t.Fatalf("%s %s: code=%d out=%s", runtime.GOOS, tc.args[0], c.ProcessState.ExitCode(), string(b))
		}
	}

	// Verify `init` and `config` work with flags after subcommand on all OSes.
	tmp := t.TempDir()
	initCmd := exec.Command(self, "-test.run=^TestManagementCLI$", "--", "init", "--data", tmp, "--port", "9091", "--base", "/bd/")
	initCmd.Env = append(os.Environ(), "BD_CLI_TEST_CHILD=yes")
	initOut, err := initCmd.CombinedOutput()
	if err != nil || !strings.Contains(string(initOut), `"INITIALIZED"`) {
		t.Fatalf("init failed: %v %s", err, string(initOut))
	}
	cfgCmd := exec.Command(self, "-test.run=^TestManagementCLI$", "--", "config", "--data", tmp)
	cfgCmd.Env = append(os.Environ(), "BD_CLI_TEST_CHILD=yes")
	cfgOut, err := cfgCmd.CombinedOutput()
	if err != nil || !strings.Contains(string(cfgOut), `"port":9091`) || !strings.Contains(string(cfgOut), `"/bd/"`) {
		t.Fatalf("config failed: %v %s", err, string(cfgOut))
	}
}
