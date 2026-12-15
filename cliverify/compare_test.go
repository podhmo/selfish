// Verification-only CLI oracle: compares generated candidate behavior with the fixed Go baseline.
package cliverify

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

type fileSpec struct {
	Name    string
	Content []byte
	Arg     bool
}

type cliCase struct {
	Name      string
	Args      []string
	Files     []fileSpec
	History   string
	Env       map[string]string
	NoConfig  bool
	GitScript string
}

type observation struct {
	ExitCode int
	Stdout   string
	Stderr   string
	GitLog   string
	Files    map[string]string
}

func TestCompareCLI(t *testing.T) {
	baseline := os.Getenv("SELFISH_COMPARE_BASELINE")
	candidate := os.Getenv("SELFISH_COMPARE_CANDIDATE")
	if baseline == "" || candidate == "" {
		t.Skip("set SELFISH_COMPARE_BASELINE and SELFISH_COMPARE_CANDIDATE")
	}

	large := bytes.Repeat([]byte{'x'}, 5*(1024*1024)+1)
	exactLimit := bytes.Repeat([]byte{'x'}, 5*(1024*1024))
	cases := []cliCase{
		{
			Name: "create text files with skipped inputs",
			Args: []string{"--client", "fake", "--silent"},
			Files: []fileSpec{
				{Name: "file1.txt", Content: []byte("hello\n"), Arg: true},
				{Name: "space name.txt", Content: []byte("white space\n"), Arg: true},
				{Name: "日本語.txt", Content: []byte("こんにちは\n"), Arg: true},
				{Name: "README.md", Content: []byte("# Readme\n\nbody\n"), Arg: true},
				{Name: "empty.txt", Content: nil, Arg: true},
				{Name: "missing.txt", Arg: true},
			},
		},
		{
			Name: "no arguments still creates",
			Args: []string{"--client", "fake", "--silent"},
		},
		{
			Name:    "alias with history updates",
			Args:    []string{"--client", "fake", "--silent", "--alias", "demo"},
			History: "abc,demo,2025-01-01T00:00:00Z,create\n",
			Files: []fileSpec{
				{Name: "file1.txt", Content: []byte("updated\n"), Arg: true},
			},
		},
		{
			Name:    "alias with history and no text skips",
			Args:    []string{"--client", "fake", "--silent", "--alias", "demo"},
			History: "abc,demo,2025-01-01T00:00:00Z,create\n",
		},
		{
			Name:    "delete registered alias",
			Args:    []string{"--client", "fake", "--silent", "--alias", "demo", "--delete"},
			History: "abc,demo,2025-01-01T00:00:00Z,create\n",
		},
		{
			Name: "delete missing alias",
			Args: []string{"--client", "fake", "--silent", "--alias", "demo", "--delete"},
		},
		{
			Name: "binary and text files",
			Args: []string{"--client", "fake", "--silent"},
			Files: []fileSpec{
				{Name: "image.bin", Content: []byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x01}, Arg: true},
				{Name: "large.bin", Content: large, Arg: true},
				{Name: "file1.txt", Content: []byte("hello\n"), Arg: true},
			},
		},
		{
			Name: "exactly five mib is not rejected by size",
			Args: []string{"--client", "fake", "--silent"},
			Files: []fileSpec{
				{Name: "exact.txt", Content: exactLimit, Arg: true},
			},
		},
		{
			Name: "binary git clone failure warns and continues",
			Args: []string{"--client", "fake", "--silent"},
			Files: []fileSpec{
				{Name: "image.bin", Content: []byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x01}, Arg: true},
			},
			GitScript: "#!/bin/sh\nprintf 'cwd=%s args=%s\n' \"$PWD\" \"$*\" >> \"$GIT_LOG\"\ncase \"$*\" in clone*) exit 1;; esac\nexit 0\n",
		},
		{
			Name: "binary git reset failure is ignored",
			Args: []string{"--client", "fake", "--silent"},
			Files: []fileSpec{
				{Name: "image.bin", Content: []byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x01}, Arg: true},
			},
			GitScript: "#!/bin/sh\nprintf 'cwd=%s args=%s\n' \"$PWD\" \"$*\" >> \"$GIT_LOG\"\ncase \"$*\" in reset*) exit 1;; esac\nexit 0\n",
		},
		{
			Name: "binary git add failure warns and continues",
			Args: []string{"--client", "fake", "--silent"},
			Files: []fileSpec{
				{Name: "image.bin", Content: []byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x01}, Arg: true},
			},
			GitScript: "#!/bin/sh\nprintf 'cwd=%s args=%s\n' \"$PWD\" \"$*\" >> \"$GIT_LOG\"\ncase \"$*\" in add*) exit 1;; esac\nexit 0\n",
		},
		{
			Name: "binary git commit failure warns and continues",
			Args: []string{"--client", "fake", "--silent"},
			Files: []fileSpec{
				{Name: "image.bin", Content: []byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x01}, Arg: true},
			},
			GitScript: "#!/bin/sh\nprintf 'cwd=%s args=%s\n' \"$PWD\" \"$*\" >> \"$GIT_LOG\"\ncase \"$*\" in commit*) exit 1;; esac\nexit 0\n",
		},
		{
			Name: "binary git push failure warns and continues",
			Args: []string{"--client", "fake", "--silent"},
			Files: []fileSpec{
				{Name: "image.bin", Content: []byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x01}, Arg: true},
			},
			GitScript: "#!/bin/sh\nprintf 'cwd=%s args=%s\n' \"$PWD\" \"$*\" >> \"$GIT_LOG\"\ncase \"$*\" in push*) exit 1;; esac\nexit 0\n",
		},
		{
			Name:    "malformed csv row is an error",
			Args:    []string{"--client", "fake", "--silent", "--alias", "demo"},
			History: "abc,other,2025-01-01T00:00:00Z,create\nmalformed\n",
		},
		{
			Name:    "duplicate alias uses first entry",
			Args:    []string{"--client", "fake", "--silent", "--alias", "demo"},
			History: "abc,demo,2025-01-01T00:00:00Z,create\ndef,demo,2025-01-02T00:00:00Z,create\n",
			Files: []fileSpec{
				{Name: "file1.txt", Content: []byte("updated\n"), Arg: true},
			},
		},
		{
			Name: "environment flags",
			Env:  map[string]string{"CLIENT": "fake", "SILENT": "true", "ALIAS": "demo"},
			Files: []fileSpec{
				{Name: "file1.txt", Content: []byte("hello\n"), Arg: true},
			},
		},
		{
			Name: "explicit flag wins over environment",
			Args: []string{"--client", "fake", "--silent"},
			Env:  map[string]string{"CLIENT": "invalid"},
			Files: []fileSpec{
				{Name: "file1.txt", Content: []byte("hello\n"), Arg: true},
			},
		},
		{
			Name: "env prefix selects prefixed variables",
			Env:  map[string]string{"ENV_PREFIX": "SELFISH_", "SELFISH_CLIENT": "fake", "SELFISH_SILENT": "true", "CLIENT": "invalid"},
			Files: []fileSpec{
				{Name: "file1.txt", Content: []byte("hello\n"), Arg: true},
			},
		},
		{
			Name:     "missing config explains access token setup",
			Args:     []string{"--client", "fake", "--silent"},
			NoConfig: true,
		},
		{
			Name: "debug and secret flags",
			Args: []string{"--client", "fake", "--silent", "--debug", "--secret"},
			Files: []fileSpec{
				{Name: "file1.txt", Content: []byte("hello\n"), Arg: true},
			},
		},
		{
			Name: "browser opens when not silent",
			Args: []string{"--client", "fake"},
			Files: []fileSpec{
				{Name: "file1.txt", Content: []byte("hello\n"), Arg: true},
			},
		},
		{
			Name: "invalid client",
			Args: []string{"--client", "invalid", "--silent"},
		},
		{
			Name: "help",
			Args: []string{"--help"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			got := runCase(t, candidate, tc)
			want := runCase(t, baseline, tc)
			if diff := compareObservations(want, got); diff != "" {
				t.Errorf("candidate differs from baseline:\n%s\n--- baseline ---\n%s\n--- candidate ---\n%s", diff, formatObservation(want), formatObservation(got))
			}
		})
	}
}

func TestCandidateMalformedShortCSVRow(t *testing.T) {
	candidate := os.Getenv("SELFISH_COMPARE_CANDIDATE")
	if candidate == "" {
		t.Skip("set SELFISH_COMPARE_CANDIDATE")
	}

	got := runCase(t, candidate, cliCase{
		Name:    "malformed short csv row is an error",
		Args:    []string{"--client", "fake", "--silent", "--alias", "demo"},
		History: "malformed\n",
	})
	if got.ExitCode != 1 {
		t.Fatalf("exit code: want 1, got %d\n%s", got.ExitCode, formatObservation(got))
	}
	if !strings.Contains(got.Stderr, "too few") {
		t.Fatalf("stderr does not contain malformed row error:\n%s", got.Stderr)
	}
	if strings.Contains(got.Stderr, "panic") {
		t.Fatalf("stderr contains panic:\n%s", got.Stderr)
	}
}

func TestComparatorDetectsIntentionalDifference(t *testing.T) {
	base := observation{ExitCode: 0, Stdout: "same", Stderr: "same", Files: map[string]string{"a": "aa"}}
	mutated := base
	mutated.Stderr = "different"
	if diff := compareObservations(base, mutated); diff == "" {
		t.Fatal("comparator did not detect an intentional difference")
	}
}

func runCase(t *testing.T, exe string, tc cliCase) observation {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	work := filepath.Join(root, "work")
	bin := filepath.Join(root, "bin")
	for _, dir := range []string{home, work, bin} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	configDir := filepath.Join(home, ".config", "selfish")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	if !tc.NoConfig {
		if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte("{\"access_token\":\"fixture\"}\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if tc.History != "" {
		if err := os.WriteFile(filepath.Join(configDir, "selfish.history"), []byte(tc.History), 0600); err != nil {
			t.Fatal(err)
		}
	}

	args := append([]string(nil), tc.Args...)
	for _, file := range tc.Files {
		if file.Content != nil {
			name := filepath.Join(work, file.Name)
			if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(name, file.Content, 0644); err != nil {
				t.Fatal(err)
			}
		}
		if file.Arg {
			args = append(args, file.Name)
		}
	}

	gitLog := filepath.Join(root, "git.log")
	gitStub := tc.GitScript
	if gitStub == "" {
		gitStub = fmt.Sprintf("#!/bin/sh\nprintf 'cwd=%%s args=%%s\\n' \"$PWD\" \"$*\" >> %q\nexit 0\n", gitLog)
	}
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(gitStub), 0755); err != nil {
		t.Fatal(err)
	}
	browserStub := "#!/bin/sh\nprintf 'browser cwd=%s args=%s\\n' \"$PWD\" \"$*\" >> \"" + gitLog + "\"\nexit 0\n"
	for _, name := range []string{"xdg-open", "open", "python", "python3"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(browserStub), 0755); err != nil {
			t.Fatal(err)
		}
	}

	cmd := exec.Command(exe, args...)
	cmd.Dir = work
	env := replaceEnv(os.Environ(), map[string]string{
		"HOME":    home,
		"PATH":    bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"GIT_LOG": gitLog,
	})
	for k, v := range tc.Env {
		env = replaceEnv(env, map[string]string{k: v})
	}
	cmd.Env = env

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("run %s: %v", exe, err)
		}
	}

	gitBytes, readErr := os.ReadFile(gitLog)
	if readErr != nil && !os.IsNotExist(readErr) {
		t.Fatal(readErr)
	}

	return observation{
		ExitCode: exitCode,
		Stdout:   normalizeOutput(stdout.String(), root, exe),
		Stderr:   normalizeOutput(stderr.String(), root, exe),
		GitLog:   normalizeOutput(string(gitBytes), root, exe),
		Files:    collectFiles(t, root),
	}
}

func replaceEnv(env []string, overrides map[string]string) []string {
	for key, value := range overrides {
		prefix := key + "="
		found := false
		for i, item := range env {
			if strings.HasPrefix(item, prefix) {
				env[i] = prefix + value
				found = true
			}
		}
		if !found {
			env = append(env, prefix+value)
		}
	}
	return env
}

var (
	logTimePattern   = regexp.MustCompile(`(?m)^\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2} `)
	frameFilePattern = regexp.MustCompile(`^\s+\S+\.(?:go|gom):\d+(?:\s+\+0x[0-9a-f]+)?\s*$`)
	frameFuncPattern = regexp.MustCompile(`^[A-Za-z0-9_./*%()-]+\.[A-Za-z0-9_.$%()-]+$`)
)

func normalizeOutput(s, root, exe string) string {
	s = strings.ReplaceAll(s, root, "<ROOT>")
	s = strings.ReplaceAll(s, exe, "<EXE>")
	s = logTimePattern.ReplaceAllString(s, "<TIME> ")
	s = stripStackFrames(s)
	s = canonicalizeJSONLines(s)
	return s
}

func stripStackFrames(s string) string {
	lines := strings.SplitAfter(s, "\n")
	out := make([]string, 0, len(lines))
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSuffix(lines[i], "\n")
		if i+1 < len(lines) && frameFuncPattern.MatchString(line) && frameFilePattern.MatchString(strings.TrimSuffix(lines[i+1], "\n")) {
			i++
			continue
		}
		if frameFilePattern.MatchString(line) {
			continue
		}
		out = append(out, lines[i])
	}
	return strings.Join(out, "")
}

func canonicalizeJSONLines(s string) string {
	lines := strings.SplitAfter(s, "\n")
	for i, line := range lines {
		end := ""
		body := strings.TrimSuffix(line, "\n")
		if strings.HasSuffix(line, "\n") {
			end = "\n"
		}
		body = strings.TrimSuffix(body, "\r")
		if len(body) == 0 || (body[0] != '{' && body[0] != '[') || !json.Valid([]byte(body)) {
			continue
		}
		var v any
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			continue
		}
		canonical, err := json.Marshal(v)
		if err != nil {
			continue
		}
		lines[i] = string(canonical) + end
	}
	return strings.Join(lines, "")
}

func collectFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	for _, base := range []string{filepath.Join(root, "work"), filepath.Join(root, "home")} {
		err := filepath.WalkDir(base, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			files[filepath.ToSlash(rel)] = hex.EncodeToString(b)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

func compareObservations(want, got observation) string {
	var diffs []string
	if want.ExitCode != got.ExitCode {
		diffs = append(diffs, fmt.Sprintf("exit code: want %d, got %d", want.ExitCode, got.ExitCode))
	}
	if want.Stdout != got.Stdout {
		diffs = append(diffs, "stdout differs")
	}
	if want.Stderr != got.Stderr {
		diffs = append(diffs, "stderr differs")
	}
	if want.GitLog != got.GitLog {
		diffs = append(diffs, "git invocations differ")
	}
	if fmt.Sprint(sortedFiles(want.Files)) != fmt.Sprint(sortedFiles(got.Files)) {
		diffs = append(diffs, "file state differs")
	}
	return strings.Join(diffs, "; ")
}

func sortedFiles(files map[string]string) []string {
	keys := make([]string, 0, len(files))
	for key := range files {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	rows := make([]string, 0, len(keys))
	for _, key := range keys {
		rows = append(rows, key+"="+files[key])
	}
	return rows
}

func formatObservation(ob observation) string {
	return fmt.Sprintf("exit=%d\nstdout:\n%s\nstderr:\n%s\ngit:\n%s\nfiles:\n%s", ob.ExitCode, ob.Stdout, ob.Stderr, ob.GitLog, strings.Join(sortedFiles(ob.Files), "\n"))
}
