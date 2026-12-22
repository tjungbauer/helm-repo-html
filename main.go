package main

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v2"
)

// Set at build time via -ldflags (see .goreleaser.yaml).
var (
	version = "canary"
	commit  string
	date    string
)

// MaintainerEntry is a list of maintainers for a chart
type MaintainerEntry struct {
	Email string `yaml:"email"`
	Name  string `yaml:"name"`
	Url   string `yaml:"url"`
}

// ChartEntry is an individual chart entry
type ChartEntry struct {
	APIVersion    string            `yaml:"apiVersion"`
	Name          string            `yaml:"name"`
	Version       string            `yaml:"version"`
	KubeVersion   string            `yaml:"kubeVersion"`
	Description   string            `yaml:"description"`
	Keywords      []string          `yaml:"keywords"`
	Home          string            `yaml:"home"`
	Sources       []string          `yaml:"sources"`
	Maintainers   []MaintainerEntry `yaml:"maintainers"`
	Engine        string            `yaml:"engine"`
	Icon          string            `yaml:"icon"`
	AppVersion    string            `yaml:"appVersion"`
	Deprecated    bool              `yaml:"deprecated"`
	TillerVersion string            `yaml:"tillerVersion"`

	Created time.Time `yaml:"created"`
	Digest  string    `yaml:"digest"`
	Urls    []string  `yaml:"urls"`
}

// Charts is a record of all charts and a few metadata
type Charts struct {
	APIVersion string                  `yaml:"apiVersion"`
	Entries    map[string][]ChartEntry `yaml:"entries"`
	Generated  time.Time               `yaml:"generated"`
}

// RepoInfo describes the Helm repository the page is generated for
type RepoInfo struct {
	Name        string
	URL         string
	Title       string
	Description string
}

// TemplateData is the data passed to the template. Charts is embedded so
// existing templates can keep using .Entries, .Generated and .APIVersion.
type TemplateData struct {
	Charts
	Repo RepoInfo
}

// options holds the command line flags.
type options struct {
	input       string
	output      string
	template    string
	repoName    string
	repoURL     string
	title       string
	description string
	debug       bool
}

func main() {
	if err := newRootCmd(os.Stdout, os.Stderr).Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCmd(stdout, stderr io.Writer) *cobra.Command {
	opts := &options{}

	cmd := &cobra.Command{
		Use:   "repo-html [flags]",
		Short: "Generate an index.html page for a Helm chart repository",
		Long: `Generate an index.html page for a Helm chart repository.

Reads the repository index (index.yaml, as created by "helm repo index") and
renders it with the built-in template or a custom Go html/template.`,
		Version:       version,
		Args:          noPositionalArgs,
		SilenceUsage:  true,
		SilenceErrors: false,
		RunE: func(cmd *cobra.Command, _ []string) error {
			log := newLogger(stderr, opts.debug || os.Getenv("HELM_DEBUG") == "true")
			return run(opts, cmd.Flags().Changed("template"), stdout, log)
		},
	}
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetVersionTemplate("helm-repo-html {{ .Version }}\n")

	cmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the helm-repo-html version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			out := cmd.OutOrStdout()
			fmt.Fprintln(out, "version:", version)
			fmt.Fprintln(out, "commit:", commit)
			fmt.Fprintln(out, "date:", date)
		},
	})

	f := cmd.Flags()
	f.StringVarP(&opts.input, "input", "i", "index.yaml", "repository index to read")
	f.StringVarP(&opts.output, "output", "o", "index.html", `file to write, "-" for stdout`)
	f.StringVarP(&opts.template, "template", "t", "index.tpl", "custom template (Go html/template); if not set explicitly and the file does not exist, the built-in template is used")
	f.StringVar(&opts.repoName, "repo-name", "helm-charts", "repository name used in the 'helm repo add' example")
	f.StringVar(&opts.repoURL, "repo-url", "", "public repository URL; the 'helm repo add' example is only shown when set")
	f.StringVar(&opts.title, "title", "Helm Charts", "page title")
	f.StringVar(&opts.description, "description", "", "optional introduction text shown below the title")
	// Helm passes its global --debug flag through to plugins in some cases,
	// so accept it here (HELM_DEBUG=true is honoured as well).
	f.BoolVar(&opts.debug, "debug", false, "enable verbose output")

	return cmd
}

// noPositionalArgs rejects positional arguments with a clearer message than
// cobra's default "unknown command".
func noPositionalArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("unexpected argument(s) %q; all options are flags, see '%s --help'", strings.Join(args, " "), cmd.CommandPath())
	}
	return nil
}

func newLogger(out io.Writer, debug bool) *logrus.Logger {
	log := logrus.New()
	log.SetOutput(out)
	log.SetLevel(logrus.InfoLevel)
	if debug {
		log.SetLevel(logrus.DebugLevel)
	}
	return log
}

func run(opts *options, templateExplicit bool, stdout io.Writer, log *logrus.Logger) error {
	tpl, err := loadTemplate(opts.template, templateExplicit, log)
	if err != nil {
		return err
	}

	log.Debugf("Reading %s", opts.input)
	charts, err := loadIndex(opts.input)
	if err != nil {
		return err
	}

	data := TemplateData{
		Charts: charts,
		Repo: RepoInfo{
			Name:        opts.repoName,
			URL:         opts.repoURL,
			Title:       opts.title,
			Description: opts.description,
		},
	}

	// Render into memory first, so a template error never leaves a
	// half-written file (or partial output on stdout) behind.
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return fmt.Errorf("rendering template: %w", err)
	}

	if opts.output == "-" {
		_, err := stdout.Write(buf.Bytes())
		return err
	}

	if err := writeFileAtomic(opts.output, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", opts.output, err)
	}
	log.Infof("Wrote %s (%d charts)", opts.output, len(charts.Entries))
	return nil
}

// loadTemplate parses the custom template at path. If the file does not exist
// and was not explicitly requested, the built-in template is returned.
func loadTemplate(path string, explicit bool, log *logrus.Logger) (*template.Template, error) {
	_, err := os.Stat(path)
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrNotExist) && !explicit:
		log.Debugf("Template file %s not found, using built-in template", path)
		return defaultHTMLTemplate, nil
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("template file %s not found", path)
	default:
		return nil, fmt.Errorf("reading template file: %w", err)
	}

	log.Debugf("Using template file %s", path)
	tpl, err := template.New(filepath.Base(path)).ParseFiles(path)
	if err != nil {
		return nil, fmt.Errorf("parsing template: %w", err)
	}
	return tpl, nil
}

// loadIndex reads and parses a Helm repository index file.
func loadIndex(path string) (Charts, error) {
	var charts Charts
	data, err := os.ReadFile(path)
	if err != nil {
		return charts, fmt.Errorf("reading repository index: %w", err)
	}
	if err := yaml.Unmarshal(data, &charts); err != nil {
		return charts, fmt.Errorf("parsing repository index %s: %w", path, err)
	}
	if charts.APIVersion == "" {
		return charts, fmt.Errorf("%s has no apiVersion; is it a Helm repository index created by 'helm repo index'?", path)
	}
	return charts, nil
}

// writeFileAtomic writes data to a temporary file in the target directory and
// renames it into place, so readers never see a partially written file.
func writeFileAtomic(path string, data []byte, perm os.FileMode) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()

	if _, err = tmp.Write(data); err != nil {
		return err
	}
	if err = tmp.Chmod(perm); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

var defaultHTMLTemplate = template.Must(template.New("htmlTemplate").Parse(`
<!DOCTYPE html>
<html>
  <head>
    <title>{{ .Repo.Title }}</title>
    <meta http-equiv="Content-Type" content="text/html; charset=UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/github-markdown-css/2.10.0/github-markdown.min.css" />
    <style>
      .markdown-body {
        box-sizing: border-box;
        min-width: 200px;
        max-width: 980px;
        margin: 0 auto;
        padding: 45px;
      }
      @media (max-width: 767px) {
        .markdown-body {
          padding: 15px;
        }
      }
    </style>
  </head>

  <body>

    <section class="markdown-body">
      <h1>{{ .Repo.Title }}</h1>
      {{- if .Repo.Description }}

      <p>{{ .Repo.Description }}</p>
      {{- end }}
      {{- if .Repo.URL }}

      <h2>Usage</h2>
      <pre lang="no-highlight"><code>helm repo add {{ .Repo.Name }} {{ .Repo.URL }}
helm repo update</code></pre>
      {{- end }}

      <h2>Charts</h2>

      <ul>
			{{- range $name, $versions := .Entries }}
			{{- with $versions }}
			{{- $latest := index . 0 }}
				<li>
					<p>
						{{ $latest.Name }}
						{{- if $latest.Urls }}
						(<a href="{{ index $latest.Urls 0 }}" title="{{ index $latest.Urls 0 }}">{{ $latest.Version }} @ {{ $latest.AppVersion }}</a>)
						{{- else }}
						({{ $latest.Version }} @ {{ $latest.AppVersion }})
						{{- end }}
					</p>
					<p>
						{{ $latest.Description }}
					</p>
				</li>
			{{- end }}
			{{- end }}
      </ul>
    </section>
    {{- if not .Generated.IsZero }}
		<time datetime="{{ .Generated.Format "2006-01-02T15:04:05" }}" id="generated">{{ .Generated.Format "Mon Jan 2 2006 03:04:05PM MST-07:00" }}</time>
    {{- end }}
  </body>
</html>
`))
