package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sirupsen/logrus"
)

const fixture = "testdata/index.yaml"

// runCmd executes the root command with args and returns stdout, stderr and the error.
func runCmd(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := newRootCmd(&stdout, &stderr)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return stdout.String(), stderr.String(), err
}

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func assertContains(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("output does not contain %q\n--- output ---\n%s", w, got)
		}
	}
}

func assertNotContains(t *testing.T, got string, unwanted ...string) {
	t.Helper()
	for _, u := range unwanted {
		if strings.Contains(got, u) {
			t.Errorf("output unexpectedly contains %q\n--- output ---\n%s", u, got)
		}
	}
}

func assertNoFile(t *testing.T, p string) {
	t.Helper()
	if _, err := os.Stat(p); err == nil {
		t.Errorf("file %s should not exist", p)
	}
}

// assertNoTempFiles checks that no temporary files from writeFileAtomic are left behind.
func assertNoTempFiles(t *testing.T, dir string) {
	t.Helper()
	matches, _ := filepath.Glob(filepath.Join(dir, ".*.tmp-*"))
	if len(matches) > 0 {
		t.Errorf("temporary files left behind: %v", matches)
	}
}

// Index with edge cases: a chart without urls, a chart without versions, no generated field.
const edgeCaseIndex = `apiVersion: v1
entries:
  nourl:
  - name: nourl
    version: 1.0.0
    description: chart without urls
  empty: []
  ok:
  - name: ok
    version: 2.0.0
    urls:
    - https://example.org/ok-2.0.0.tgz
`

func TestDefaultTemplate(t *testing.T) {
	out := filepath.Join(t.TempDir(), "index.html")
	_, stderr, err := runCmd(t, "-i", fixture, "-o", out,
		"--title", "My <Charts>", "--description", "Hello & welcome",
		"--repo-name", "ex", "--repo-url", "https://example.org/charts")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	html := readFile(t, out)
	assertContains(t, html,
		"<title>My &lt;Charts&gt;</title>",
		"<p>Hello &amp; welcome</p>",
		"helm repo add ex https://example.org/charts",
		"https://example.org/charts/alpha-1.1.0.tgz", // newest version is shown
		"Alpha chart with &lt;b&gt;tags&lt;/b&gt;",   // HTML is escaped
		"https://example.org/charts/beta-0.1.0.tgz",
		`id="generated"`,
	)
	assertNotContains(t, html, "alpha-1.0.0.tgz", "halkeye")
	assertContains(t, stderr, "Wrote "+out+" (2 charts)")

	info, err := os.Stat(out)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o644 {
		t.Errorf("output file permissions = %o, want 644", perm)
	}
	assertNoTempFiles(t, filepath.Dir(out))
}

func TestDefaultTemplateWithoutRepoURL(t *testing.T) {
	stdout, _, err := runCmd(t, "-i", fixture, "-o", "-")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertContains(t, stdout, "<h1>Helm Charts</h1>")
	assertNotContains(t, stdout, "helm repo add", "<h2>Usage</h2>")
}

func TestDefaultTemplateEdgeCases(t *testing.T) {
	dir := t.TempDir()
	in := writeFile(t, dir, "index.yaml", edgeCaseIndex)
	out := filepath.Join(dir, "index.html")
	if _, _, err := runCmd(t, "-i", in, "-o", out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	html := readFile(t, out)
	assertContains(t, html, "nourl", "(1.0.0 @ )", "https://example.org/ok-2.0.0.tgz")
	assertNotContains(t, html, `id="generated"`, "0001")
}

func TestStdoutOutput(t *testing.T) {
	dir := t.TempDir()
	stdout, stderr, err := runCmd(t, "-i", fixture, "-o", "-")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertContains(t, stdout, "<!DOCTYPE html>", "alpha")
	assertNotContains(t, stderr, "Wrote")
	assertNoFile(t, filepath.Join(dir, "-"))
}

func TestCustomTemplateBackwardCompatible(t *testing.T) {
	dir := t.TempDir()
	tpl := writeFile(t, dir, "custom.tpl",
		`{{ range $name, $v := .Entries }}{{ $name }}={{ (index $v 0).Version }} {{ end }}{{ .APIVersion }} {{ .Generated.Year }} {{ .Repo.Title }}`)
	stdout, _, err := runCmd(t, "-i", fixture, "-t", tpl, "-o", "-")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "alpha=1.1.0 beta=0.1.0 v1 2026 Helm Charts"; stdout != want {
		t.Errorf("got %q, want %q", stdout, want)
	}
}

func TestTemplateParseErrorIsReported(t *testing.T) {
	dir := t.TempDir()
	tpl := writeFile(t, dir, "bad.tpl", "{{ .Foo ")
	out := filepath.Join(dir, "index.html")
	_, stderr, err := runCmd(t, "-i", fixture, "-t", tpl, "-o", out)
	if err == nil {
		t.Fatal("expected an error")
	}
	assertContains(t, err.Error(), "parsing template")
	assertContains(t, stderr, "Error: parsing template")
	assertNotContains(t, stderr, "Usage:")
	assertNoFile(t, out)
}

func TestTemplateExecErrorKeepsExistingOutput(t *testing.T) {
	dir := t.TempDir()
	tpl := writeFile(t, dir, "bad.tpl", "start {{ index .Entries.alpha 99 }}")
	out := writeFile(t, dir, "index.html", "previous content")
	_, _, err := runCmd(t, "-i", fixture, "-t", tpl, "-o", out)
	if err == nil {
		t.Fatal("expected an error")
	}
	assertContains(t, err.Error(), "rendering template")
	if got := readFile(t, out); got != "previous content" {
		t.Errorf("existing output was modified: %q", got)
	}
	assertNoTempFiles(t, dir)
}

func TestTemplateExecErrorWritesNothingToStdout(t *testing.T) {
	dir := t.TempDir()
	tpl := writeFile(t, dir, "bad.tpl", "start {{ index .Entries.alpha 99 }}")
	stdout, _, err := runCmd(t, "-i", fixture, "-t", tpl, "-o", "-")
	if err == nil {
		t.Fatal("expected an error")
	}
	if stdout != "" {
		t.Errorf("partial output written to stdout: %q", stdout)
	}
}

func TestExplicitMissingTemplateFails(t *testing.T) {
	_, _, err := runCmd(t, "-i", fixture, "-t", filepath.Join(t.TempDir(), "typo.tpl"), "-o", "-")
	if err == nil {
		t.Fatal("expected an error")
	}
	assertContains(t, err.Error(), "typo.tpl not found")
}

func TestImplicitMissingTemplateUsesDefault(t *testing.T) {
	log := logrus.New()
	log.SetOutput(io.Discard)
	tpl, err := loadTemplate(filepath.Join(t.TempDir(), "index.tpl"), false, log)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tpl != defaultHTMLTemplate {
		t.Error("expected the built-in template")
	}
}

func TestInputErrors(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"values file instead of index", "image:\n  tag: latest\n", "has no apiVersion"},
		{"invalid yaml", "apiVersion: v1\nentries: [unclosed\n", "parsing repository index"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := writeFile(t, dir, "input.yaml", tc.content)
			_, _, err := runCmd(t, "-i", in, "-o", "-")
			if err == nil {
				t.Fatal("expected an error")
			}
			assertContains(t, err.Error(), tc.want)
		})
	}

	t.Run("missing file", func(t *testing.T) {
		_, _, err := runCmd(t, "-i", filepath.Join(dir, "nope.yaml"), "-o", "-")
		if err == nil {
			t.Fatal("expected an error")
		}
		assertContains(t, err.Error(), "reading repository index")
	})
}

func TestUnwritableOutput(t *testing.T) {
	out := filepath.Join(t.TempDir(), "missing-dir", "index.html")
	_, _, err := runCmd(t, "-i", fixture, "-o", out)
	if err == nil {
		t.Fatal("expected an error")
	}
	assertContains(t, err.Error(), "writing "+out)
}

func TestUnexpectedArguments(t *testing.T) {
	_, _, err := runCmd(t, "foo", "-i", fixture)
	if err == nil {
		t.Fatal("expected an error")
	}
	assertContains(t, err.Error(), `unexpected argument(s) "foo"`)
}

func TestVersion(t *testing.T) {
	stdout, _, err := runCmd(t, "version")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// The release workflow relies on this line.
	assertContains(t, stdout, "version: canary\n")

	stdout, _, err = runCmd(t, "--version")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stdout != "helm-repo-html canary\n" {
		t.Errorf("--version output = %q", stdout)
	}
}

func TestDebugOutput(t *testing.T) {
	t.Run("--debug flag", func(t *testing.T) {
		_, stderr, err := runCmd(t, "--debug", "-i", fixture, "-o", "-")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertContains(t, stderr, "level=debug")
	})

	t.Run("HELM_DEBUG env", func(t *testing.T) {
		t.Setenv("HELM_DEBUG", "true")
		_, stderr, err := runCmd(t, "-i", fixture, "-o", "-")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertContains(t, stderr, "level=debug")
	})

	t.Run("quiet by default", func(t *testing.T) {
		t.Setenv("HELM_DEBUG", "false")
		_, stderr, err := runCmd(t, "-i", fixture, "-o", "-")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if stderr != "" {
			t.Errorf("unexpected log output: %q", stderr)
		}
	})
}

func TestExampleTemplate(t *testing.T) {
	stdout, _, err := runCmd(t, "-i", fixture, "-t", "examples/index.tpl", "-o", "-",
		"--repo-name", "ex", "--repo-url", "https://example.org/charts")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertContains(t, stdout,
		"helm repo add ex https://example.org/charts",
		"helm install my-alpha ex/alpha --version 1.1.0",
		"All versions (2)",
		"https://example.org/charts/alpha-1.0.0.tgz",
		`<span class="badge deprecated">deprecated</span>`,
		`<a href="https://example.org/jane">Jane Doe</a>`,
		"Alpha chart with &lt;b&gt;tags&lt;/b&gt;",
	)
}

func TestExampleTemplateEdgeCases(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name  string
		index string
		want  []string
	}{
		{"missing urls, empty versions, no generated", edgeCaseIndex, []string{"nourl", "ok-2.0.0.tgz"}},
		{"no charts", "apiVersion: v1\nentries: {}\n", []string{"No charts published yet."}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := writeFile(t, dir, "index.yaml", tc.index)
			stdout, _, err := runCmd(t, "-i", in, "-t", "examples/index.tpl", "-o", "-")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertContains(t, stdout, tc.want...)
			assertNotContains(t, stdout, "Index generated")
		})
	}
}
