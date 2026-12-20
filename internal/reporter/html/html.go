// Package html renders the kdoctor report as a self-contained, minimalist HTML5 page.
package html

import (
	"html/template"
	"io"
	"sort"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

const htmlTemplate = `<!DOCTYPE html>
<html lang="en" data-theme="dark">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>kdoctor Report — {{.Report.ProjectType}}</title>
  <style>
    :root {
      --bg: #09090b;
      --surface: #111113;
      --surface-hover: #18181b;
      --border: #27272a;
      --text: #fafafa;
      --text-muted: #a1a1aa;
      --text-dim: #71717a;
      --green: #10b981;
      --green-soft: rgba(16, 185, 129, 0.12);
      --amber: #f59e0b;
      --amber-soft: rgba(245, 158, 11, 0.12);
      --red: #f43f5e;
      --red-soft: rgba(244, 63, 94, 0.12);
      --blue: #38bdf8;
      --blue-soft: rgba(56, 189, 248, 0.12);
      --track: #27272a;
    }
    [data-theme="light"] {
      --bg: #fafafa;
      --surface: #ffffff;
      --surface-hover: #f4f4f5;
      --border: #e4e4e7;
      --text: #09090b;
      --text-muted: #52525b;
      --text-dim: #71717a;
      --track: #e4e4e7;
    }
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
      background: var(--bg);
      color: var(--text);
      line-height: 1.5;
      padding: 2rem 1.25rem 4rem;
      -webkit-font-smoothing: antialiased;
    }
    .container { max-width: 1080px; margin: 0 auto; }
    header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 1rem;
      padding-bottom: 1.25rem;
      margin-bottom: 1.5rem;
      border-bottom: 1px solid var(--border);
    }
    .brand-row { display: flex; align-items: baseline; gap: 0.75rem; }
    .brand { font-size: 1.25rem; font-weight: 700; letter-spacing: -0.02em; }
    .meta { color: var(--text-dim); font-size: 0.8rem; font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; }
    .theme-btn {
      background: var(--surface);
      border: 1px solid var(--border);
      color: var(--text-muted);
      padding: 0.35rem 0.75rem;
      border-radius: 0.5rem;
      font-size: 0.8rem;
      cursor: pointer;
    }
    .theme-btn:hover { background: var(--surface-hover); color: var(--text); }
    .degraded-banner {
      background: var(--amber-soft);
      border: 1px solid var(--amber);
      color: var(--text);
      border-radius: 0.75rem;
      padding: 0.85rem 1rem;
      margin-bottom: 1.5rem;
      font-size: 0.875rem;
    }
    .degraded-banner strong { color: var(--amber); }
    .degraded-reason { color: var(--text-muted); font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 0.78rem; margin-top: 0.25rem; }
    .overview {
      display: grid;
      grid-template-columns: 220px 1fr;
      gap: 1rem;
      margin-bottom: 1.75rem;
    }
    @media (max-width: 720px) { .overview { grid-template-columns: 1fr; } }
    .card {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 0.85rem;
      padding: 1.25rem;
    }
    .score-card { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 0.5rem; }
    .ring-wrap { position: relative; width: 120px; height: 120px; }
    .ring-wrap svg { transform: rotate(-90deg); width: 120px; height: 120px; }
    .ring-num {
      position: absolute;
      inset: 0;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    }
    .ring-num strong { font-size: 2rem; line-height: 1; font-weight: 700; }
    .ring-num span { font-size: 0.7rem; color: var(--text-dim); margin-top: 0.15rem; }
    .score-status { font-size: 0.75rem; font-weight: 600; letter-spacing: 0.04em; text-transform: uppercase; }
    .score-green { color: var(--green); }
    .score-amber { color: var(--amber); }
    .score-red { color: var(--red); }
    .kpi-grid {
      display: grid;
      grid-template-columns: repeat(4, 1fr);
      gap: 0.75rem;
      align-content: center;
    }
    @media (max-width: 600px) { .kpi-grid { grid-template-columns: repeat(2, 1fr); } }
    .kpi-label { font-size: 0.75rem; color: var(--text-dim); text-transform: uppercase; letter-spacing: 0.05em; }
    .kpi-val { font-size: 1.75rem; font-weight: 700; font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; margin-top: 0.25rem; }
    .toolbar {
      display: flex;
      flex-direction: column;
      gap: 0.75rem;
      margin-bottom: 1.25rem;
    }
    .toolbar-top {
      display: flex;
      flex-wrap: wrap;
      justify-content: space-between;
      align-items: center;
      gap: 0.75rem;
    }
    .search {
      background: var(--surface);
      border: 1px solid var(--border);
      color: var(--text);
      padding: 0.45rem 0.75rem;
      border-radius: 0.5rem;
      font-size: 0.85rem;
      min-width: 240px;
      outline: none;
    }
    .search:focus { border-color: var(--text-muted); }
    .filters { display: flex; gap: 0.4rem; flex-wrap: wrap; }
    .filter-btn {
      background: var(--surface);
      border: 1px solid var(--border);
      color: var(--text-muted);
      padding: 0.32rem 0.7rem;
      border-radius: 999px;
      cursor: pointer;
      font-size: 0.78rem;
      font-weight: 500;
      transition: background 0.15s, color 0.15s, border-color 0.15s;
    }
    .filter-btn:hover { color: var(--text); background: var(--surface-hover); }
    .filter-btn.active { background: var(--text); color: var(--bg); border-color: var(--text); }
    .finding-card {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 0.7rem;
      padding: 1rem 1.15rem;
      margin-bottom: 0.65rem;
    }
    .finding-top {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 0.75rem;
      flex-wrap: wrap;
    }
    .finding-id-group { display: flex; align-items: center; gap: 0.5rem; flex-wrap: wrap; }
    .rule-id { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 0.85rem; font-weight: 600; }
    .cluster-tag { font-size: 0.72rem; color: var(--text-dim); border: 1px solid var(--border); border-radius: 0.35rem; padding: 0.1rem 0.45rem; }
    .badge {
      padding: 0.12rem 0.5rem;
      border-radius: 999px;
      font-size: 0.7rem;
      font-weight: 600;
      text-transform: uppercase;
      letter-spacing: 0.04em;
    }
    .badge-error { background: var(--red-soft); color: var(--red); }
    .badge-warning { background: var(--amber-soft); color: var(--amber); }
    .badge-info { background: var(--blue-soft); color: var(--blue); }
    .loc-btn {
      display: inline-block;
      background: transparent;
      border: none;
      padding: 0;
      margin: 0.35rem 0;
      font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
      color: var(--text-dim);
      font-size: 0.78rem;
      cursor: pointer;
      word-break: break-all;
      text-align: left;
    }
    .loc-btn:hover { color: var(--text); text-decoration: underline; }
    .finding-msg { font-size: 0.88rem; color: var(--text-muted); }
    .fix-hint {
      margin-top: 0.6rem;
      padding: 0.5rem 0.75rem;
      border-left: 2px solid var(--green);
      background: var(--green-soft);
      border-radius: 0 0.4rem 0.4rem 0;
      font-size: 0.82rem;
      color: var(--text);
    }
    .empty {
      text-align: center;
      padding: 2.5rem 1rem;
      color: var(--text-dim);
      font-size: 0.9rem;
      border: 1px dashed var(--border);
      border-radius: 0.75rem;
    }
  </style>
</head>
<body>
  <div class="container">
    <header>
      <div class="brand-row">
        <div class="brand">kdoctor</div>
        <div class="meta">{{.Report.ProjectType}}{{if .Report.RulesTotal}} · {{.Report.RulesEvaluated}}/{{.Report.RulesTotal}} rules{{end}} · schema v{{.Report.SchemaVersion}}</div>
      </div>
      <button class="theme-btn" id="theme-toggle" type="button">Light mode</button>
    </header>

    {{if .Report.Degraded}}
    <div class="degraded-banner" role="alert">
      <strong>Partial scan:</strong> {{.Report.RulesEvaluated}} of {{.Report.RulesTotal}} active rules evaluated. Findings may be incomplete.
      {{if .Report.DegradedReason}}<div class="degraded-reason">{{.Report.DegradedReason}}</div>{{end}}
    </div>
    {{end}}

    <section class="overview">
      <div class="card score-card">
        <div class="ring-wrap">
          <svg viewBox="0 0 120 120" aria-hidden="true">
            <circle cx="60" cy="60" r="50" fill="none" stroke="var(--track)" stroke-width="10" />
            <circle cx="60" cy="60" r="50" fill="none" stroke="{{.RingColor}}" stroke-width="10"
              stroke-linecap="round" stroke-dasharray="314.16" stroke-dashoffset="{{.DashOffset}}" />
          </svg>
          <div class="ring-num">
            <strong class="{{.ScoreClass}}">{{.Report.HealthScore}}</strong>
            <span>/ 100</span>
          </div>
        </div>
        <div class="score-status {{.ScoreClass}}">{{.ScoreStatus}}</div>
      </div>

      <div class="card kpi-grid">
        <div>
          <div class="kpi-label">Total</div>
          <div class="kpi-val">{{.Report.Summary.Total}}</div>
        </div>
        <div>
          <div class="kpi-label">Errors</div>
          <div class="kpi-val score-red">{{.Report.Summary.Errors}}</div>
        </div>
        <div>
          <div class="kpi-label">Warnings</div>
          <div class="kpi-val score-amber">{{.Report.Summary.Warnings}}</div>
        </div>
        <div>
          <div class="kpi-label">Info</div>
          <div class="kpi-val" style="color: var(--blue);">{{.Report.Summary.Info}}</div>
        </div>
      </div>
    </section>

    <div class="toolbar">
      <div class="toolbar-top">
        <div class="filters" id="filter-container">
          <button class="filter-btn active" type="button" data-value="all">All ({{.Report.Summary.Total}})</button>
          <button class="filter-btn" type="button" data-value="error">Errors ({{.Report.Summary.Errors}})</button>
          <button class="filter-btn" type="button" data-value="warning">Warnings ({{.Report.Summary.Warnings}})</button>
          <button class="filter-btn" type="button" data-value="info">Info ({{.Report.Summary.Info}})</button>
        </div>
        <input class="search" id="search-input" type="search" placeholder="Filter by rule, file, or message..." aria-label="Filter findings">
      </div>

      {{if .Clusters}}
      <div class="filters" id="cluster-filters">
        <button class="filter-btn active" type="button" data-value="all">All clusters</button>
        {{range .Clusters}}<button class="filter-btn" type="button" data-value="{{.Name}}">{{.Name}} ({{.Count}})</button>{{end}}
      </div>
      {{end}}
    </div>

    <div id="findings-list">
      {{if .Report.Findings}}
      {{range .Report.Findings}}
      <article class="finding-card" data-severity="{{.Severity}}" data-cluster="{{.Cluster}}" data-search="{{.ID}} {{.File}} {{.Cluster}} {{.Message}}">
        <div class="finding-top">
          <div class="finding-id-group">
            <span class="badge badge-{{.Severity}}">{{.Severity}}</span>
            <span class="rule-id">{{.ID}}</span>
            <span class="cluster-tag">{{.Cluster}}</span>
          </div>
        </div>
        <button class="loc-btn" type="button" data-copy="{{.File}}:{{.Line}}" title="Copy location">{{.File}}:{{.Line}}:{{.Column}}</button>
        <div class="finding-msg">{{.Message}}</div>
        {{if .FixHint}}
        <div class="fix-hint">{{.FixHint}}</div>
        {{end}}
      </article>
      {{end}}
      {{else}}
      <div class="empty">{{if .Report.Degraded}}No issues found in {{.Report.RulesEvaluated}} evaluated rules (partial scan).{{else}}No issues found.{{end}}</div>
      {{end}}
    </div>
  </div>

  <script>
    (function () {
      var active = { severity: 'all', cluster: 'all', query: '' };

      function apply() {
        var q = active.query.trim().toLowerCase();
        document.querySelectorAll('.finding-card').forEach(function (card) {
          var sevOk = active.severity === 'all' || card.getAttribute('data-severity') === active.severity;
          var clusterOk = active.cluster === 'all' || card.getAttribute('data-cluster') === active.cluster;
          var text = (card.getAttribute('data-search') || '').toLowerCase();
          var queryOk = !q || text.indexOf(q) !== -1;
          card.style.display = (sevOk && clusterOk && queryOk) ? 'block' : 'none';
        });
      }

      function wire(containerId, key) {
        var container = document.getElementById(containerId);
        if (!container) { return; }
        container.querySelectorAll('.filter-btn').forEach(function (btn) {
          btn.addEventListener('click', function () {
            container.querySelectorAll('.filter-btn').forEach(function (b) {
              b.classList.remove('active');
            });
            btn.classList.add('active');
            active[key] = btn.getAttribute('data-value');
            apply();
          });
        });
      }

      document.addEventListener('DOMContentLoaded', function () {
        wire('filter-container', 'severity');
        wire('cluster-filters', 'cluster');

        var search = document.getElementById('search-input');
        if (search) {
          search.addEventListener('input', function () {
            active.query = search.value;
            apply();
          });
        }

        document.querySelectorAll('.loc-btn').forEach(function (btn) {
          btn.addEventListener('click', function () {
            var val = btn.getAttribute('data-copy');
            if (!val || !navigator.clipboard) { return; }
            var orig = btn.textContent;
            navigator.clipboard.writeText(val).then(function () {
              btn.textContent = 'Copied ' + val;
              setTimeout(function () { btn.textContent = orig; }, 1200);
            });
          });
        });

        var toggle = document.getElementById('theme-toggle');
        if (toggle) {
          toggle.addEventListener('click', function () {
            var root = document.documentElement;
            var next = root.getAttribute('data-theme') === 'light' ? 'dark' : 'light';
            root.setAttribute('data-theme', next);
            toggle.textContent = next === 'light' ? 'Dark mode' : 'Light mode';
          });
        }
      });
    })();
  </script>
</body>
</html>
`

// RenderHTML writes the self-contained interactive HTML report to w.
func RenderHTML(r types.Report, w io.Writer) error {
	tmpl, err := template.New("htmlReport").Parse(htmlTemplate)
	if err != nil {
		return err
	}
	score := r.HealthScore
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	const circumference = 314.16
	dashOffset := circumference * (1.0 - float64(score)/100.0)

	ringColor := "var(--green)"
	scoreClass := "score-green"
	scoreStatus := "Excellent"
	if score < 50 {
		ringColor = "var(--red)"
		scoreClass = "score-red"
		scoreStatus = "Critical"
	} else if score < 80 {
		ringColor = "var(--amber)"
		scoreClass = "score-amber"
		scoreStatus = "Needs work"
	}

	data := struct {
		Report      types.Report
		Clusters    []clusterCount
		RingColor   string
		DashOffset  float64
		ScoreClass  string
		ScoreStatus string
	}{
		Report:      r,
		Clusters:    countClusters(r.Findings),
		RingColor:   ringColor,
		DashOffset:  dashOffset,
		ScoreClass:  scoreClass,
		ScoreStatus: scoreStatus,
	}
	return tmpl.Execute(w, data)
}

type clusterCount struct {
	Name  string
	Count int
}

func countClusters(findings []types.Finding) []clusterCount {
	counts := map[string]int{}
	for _, f := range findings {
		if f.Cluster != "" {
			counts[f.Cluster]++
		}
	}
	out := make([]clusterCount, 0, len(counts))
	for name, n := range counts {
		out = append(out, clusterCount{Name: name, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	return out
}
