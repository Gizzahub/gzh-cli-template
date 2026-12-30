package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/spf13/cobra"
)

// The test binary also serves as the CLI subprocess, including its exit status.
func TestMain(m *testing.M) {
	if os.Getenv("GZH_TEMPLATE_TEST_PROCESS") == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestOutputContract(t *testing.T) {
	root := newRootCommand()
	if err := cli.ValidateOutputTree(root); err != nil {
		t.Fatal(err)
	}

	// Simulate an accidentally omitted policy on a hidden, aliased command.
	child := &cobra.Command{
		Use:     "missing",
		Aliases: []string{"alternate"},
		Hidden:  true,
		Run:     func(*cobra.Command, []string) {},
	}
	root.AddCommand(child)
	if err := cli.ValidateOutputTree(root); err == nil {
		t.Fatal("accepted a hidden command without an output policy")
	}
	cli.DeclareTextOutput(child)
	child.Flags().StringP("destination", "o", "", "Output path")
	if err := cli.ValidateOutputTree(root); err == nil {
		t.Fatal("accepted an application flag using the reserved -o shorthand")
	}
}

func runCLI(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), exe, args...)
	cmd.Env = append(os.Environ(), "GZH_TEMPLATE_TEST_PROCESS=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil && cmd.ProcessState == nil {
		t.Fatalf("start CLI: %v", err)
	}
	return stdout.String(), stderr.String(), cmd.ProcessState.ExitCode()
}

func TestJSONOutput(t *testing.T) {
	for _, name := range []string{"hello", "version"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("AI_AGENT", "codex")
			t.Setenv("GZH_OUTPUT", "text")
			expected := map[string]string{"message": "Hello, World!"}
			if name == "version" {
				expected = map[string]string{"Version": Version, "GitCommit": GitCommit, "BuildDate": BuildDate}
			}
			for _, tc := range []struct {
				options string
				compact bool
			}{
				{"--json", false},
				{"-o json", false},
				{"-f json", false},
				{"--json --compact", true},
				{"--json --summary", false},
				{"--json --summary --compact", true},
				{"--compact", true},
				{"--summary", false},
				{"--llm", true},
				{"--llm --full", true},
				{"--llm --pretty", false},
				{"--json --llm", false},
				{"--llm --json", false},
			} {
				args := append([]string{name}, strings.Fields(tc.options)...)
				stdout, stderr, code := runCLI(t, args...)
				if code != 0 || stderr != "" {
					t.Fatalf("%v: exit %d, stderr %q", args, code, stderr)
				}
				var value map[string]string
				if err := json.Unmarshal([]byte(stdout), &value); err != nil {
					t.Fatalf("%v: expected one JSON document, got %q: %v", args, stdout, err)
				}
				if strings.Contains(strings.TrimSpace(stdout), "\n") == tc.compact {
					t.Fatalf("%v: unexpected layout %q", args, stdout)
				}
				if !reflect.DeepEqual(value, expected) {
					t.Fatalf("%v: got %v, expected %v", args, value, expected)
				}
			}
		})
	}
}

func TestOutputConflicts(t *testing.T) {
	for _, options := range []string{
		"--json --output text", "--output text --json",
		"--json -f yaml", "-o text --format json",
		"-o json --output yaml", "--output yaml -o json",
		"--summary --full", "--compact --pretty",
		"--quiet --debug", "--verbose -q",
		"--output unknown", "--output file.txt", "--max-rows 0",
		"--summary --max-rows 1", "--output text --compact",
	} {
		args := append([]string{"hello"}, strings.Fields(options)...)
		stdout, stderr, code := runCLI(t, args...)
		if code != 1 || stdout != "" || stderr == "" {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
	}
}

func TestOutputDefaultsAndArguments(t *testing.T) {
	for _, key := range []string{"AI_AGENT", "CODEX_THREAD_ID", "CLAUDECODE"} {
		t.Setenv(key, "")
	}
	t.Setenv("GZH_OUTPUT", "text")
	stdout, stderr, code := runCLI(t, "hello", "--", "--summary")
	if code != 0 || stdout != "Hello, --summary!\n" || stderr != "" {
		t.Fatalf("literal argument: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	t.Setenv("AI_AGENT", "codex")
	if err := os.Unsetenv("GZH_OUTPUT"); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code = runCLI(t, "hello", "A  B")
	if code != 0 || stdout != `{"message":"Hello, A  B!"}`+"\n" || stderr != "" {
		t.Fatalf("agent default: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	t.Setenv("GZH_OUTPUT", "text")
	stdout, stderr, code = runCLI(t, "hello")
	if code != 0 || stdout != "Hello, World!\n" || stderr != "" {
		t.Fatalf("environment override: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}
