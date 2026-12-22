{{- /*
  Example custom template for helm-repo-html.

  Usage:
    helm repo-html -t examples/index.tpl --repo-name myrepo --repo-url https://example.org/charts
  or copy it to "index.tpl" next to your index.yaml, where it is picked up automatically.

  Available data (see README.md for the full list):
    .Repo.Title .Repo.Description .Repo.Name .Repo.URL   values of the command line flags
    .Entries     map of chart name -> list of chart versions, newest first
    .Generated   time the index was generated
    .APIVersion  API version of the index

  Each chart version has: .Name .Version .AppVersion .Description .Home .Icon
  .Sources .Keywords .Maintainers (.Name .Email .Url) .Deprecated .Created
  .Urls .Digest .KubeVersion

  The file is a Go html/template: values are HTML-escaped automatically.
*/ -}}
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{ .Repo.Title }}</title>
  <style>
    :root { --fg: #1f2328; --muted: #59636e; --bg: #ffffff; --card: #f6f8fa; --border: #d1d9e0; --accent: #0969da; --warn: #9a6700; }
    @media (prefers-color-scheme: dark) {
      :root { --fg: #e6edf3; --muted: #9198a1; --bg: #0d1117; --card: #151b23; --border: #3d444d; --accent: #4493f8; --warn: #d29922; }
    }
    * { box-sizing: border-box; }
    body { margin: 0; font: 16px/1.5 -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif; color: var(--fg); background: var(--bg); }
    main { max-width: 980px; margin: 0 auto; padding: 32px 16px; }
    a { color: var(--accent); text-decoration: none; }
    a:hover { text-decoration: underline; }
    pre { background: var(--card); border: 1px solid var(--border); border-radius: 6px; padding: 12px 16px; overflow-x: auto; }
    code { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 85%; }
    .chart { border: 1px solid var(--border); border-radius: 6px; padding: 16px; margin: 16px 0; }
    .chart header { display: flex; align-items: center; gap: 12px; }
    .chart header img { width: 40px; height: 40px; object-fit: contain; }
    .chart h3 { margin: 0; }
    .muted { color: var(--muted); font-size: 90%; }
    .badge { display: inline-block; padding: 0 8px; border-radius: 12px; font-size: 75%; border: 1px solid var(--border); }
    .badge.deprecated { color: var(--warn); border-color: var(--warn); }
    table { border-collapse: collapse; width: 100%; font-size: 90%; }
    th, td { text-align: left; padding: 4px 8px; border-bottom: 1px solid var(--border); }
    footer { margin-top: 32px; }
  </style>
</head>
<body>
<main>
  <h1>{{ .Repo.Title }}</h1>
  {{- with .Repo.Description }}
  <p>{{ . }}</p>
  {{- end }}

  {{- if .Repo.URL }}
  <h2>Usage</h2>
  <pre><code>helm repo add {{ .Repo.Name }} {{ .Repo.URL }}
helm repo update
helm search repo {{ .Repo.Name }}</code></pre>
  {{- end }}

  <h2>Charts</h2>
  {{- $repo := .Repo }}
  {{- range $name, $versions := .Entries }}
  {{- with $versions }}
  {{- $latest := index . 0 }}
  <section class="chart" id="{{ $name }}">
    <header>
      {{- with $latest.Icon }}
      <img src="{{ . }}" alt="">
      {{- end }}
      <div>
        <h3><a href="#{{ $name }}">{{ $name }}</a>
          {{- if $latest.Deprecated }} <span class="badge deprecated">deprecated</span>{{ end }}</h3>
        <div class="muted">
          Chart {{ $latest.Version }}
          {{- with $latest.AppVersion }} &middot; App {{ . }}{{ end }}
          {{- with $latest.KubeVersion }} &middot; Kubernetes {{ . }}{{ end }}
        </div>
      </div>
    </header>

    {{- with $latest.Description }}
    <p>{{ . }}</p>
    {{- end }}

    {{- if $repo.URL }}
    <pre><code>helm install my-{{ $name }} {{ $repo.Name }}/{{ $name }} --version {{ $latest.Version }}</code></pre>
    {{- end }}

    <p class="muted">
      {{- with $latest.Home }}<a href="{{ . }}">Homepage</a> &middot; {{ end }}
      {{- range $latest.Sources }}<a href="{{ . }}">Source</a> &middot; {{ end }}
      {{- with $latest.Urls }}<a href="{{ index . 0 }}">Download</a>{{ end }}
    </p>

    {{- with $latest.Maintainers }}
    <p class="muted">Maintainers:
      {{- range $i, $m := . }}{{ if $i }},{{ end }}
      {{ if $m.Url }}<a href="{{ $m.Url }}">{{ $m.Name }}</a>{{ else if $m.Email }}<a href="mailto:{{ $m.Email }}">{{ $m.Name }}</a>{{ else }}{{ $m.Name }}{{ end }}
      {{- end }}
    </p>
    {{- end }}

    {{- with $latest.Keywords }}
    <p>{{ range . }}<span class="badge">{{ . }}</span> {{ end }}</p>
    {{- end }}

    <details>
      <summary>All versions ({{ len $versions }})</summary>
      <table>
        <thead><tr><th>Chart</th><th>App</th><th>Created</th><th></th></tr></thead>
        <tbody>
        {{- range $versions }}
          <tr>
            <td>{{ .Version }}{{ if .Deprecated }} <span class="badge deprecated">deprecated</span>{{ end }}</td>
            <td>{{ .AppVersion }}</td>
            <td>{{ if not .Created.IsZero }}{{ .Created.Format "2006-01-02" }}{{ end }}</td>
            <td>{{ with .Urls }}<a href="{{ index . 0 }}">download</a>{{ end }}</td>
          </tr>
        {{- end }}
        </tbody>
      </table>
    </details>
  </section>
  {{- end }}
  {{- else }}
  <p>No charts published yet.</p>
  {{- end }}

  <footer class="muted">
    {{- if not .Generated.IsZero }}
    Index generated <time datetime="{{ .Generated.Format "2006-01-02T15:04:05Z07:00" }}">{{ .Generated.Format "2006-01-02 15:04 MST" }}</time> &middot;
    {{- end }}
    Page generated by <a href="https://github.com/tjungbauer/helm-repo-html">helm-repo-html</a>
  </footer>
</main>
</body>
</html>
