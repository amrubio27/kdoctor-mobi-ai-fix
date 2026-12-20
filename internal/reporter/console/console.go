// Package console renders a minimalist, high-signal kdoctor report to a writer.
// When hasTty is false, zero ANSI escape sequences are emitted.
package console

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

const (
	ansiReset   = "\033[0m"
	ansiBold    = "\033[1m"
	ansiDim     = "\033[2m"
	ansiRed     = "\033[31m"
	ansiBoldRed = "\033[31;1m"
	ansiYellow  = "\033[33m"
	ansiCyan    = "\033[36m"
	ansiGreen   = "\033[32m"
)

// RenderReport prints the full report to w.
func RenderReport(r types.Report, w io.Writer, hasTty bool) {
	renderReport(r, w, hasTty, false)
}

// RenderSummary prints only the score header, optional degraded notice, and top clusters.
func RenderSummary(r types.Report, w io.Writer, hasTty bool) {
	renderReport(r, w, hasTty, true)
}

func renderReport(r types.Report, w io.Writer, hasTty bool, summaryOnly bool) {
	c := func(color, s string) string {
		if !hasTty {
			return s
		}
		return color + s + ansiReset
	}

	scoreColor := pickColor(r.HealthScore, hasTty)
	bar := renderBar(r.HealthScore)
	label := scoreLabel(r.HealthScore)

	fmt.Fprintf(w, "%s %s%d/100%s  %s%s%s  %s\n",
		c(ansiBold, "Health Score:"),
		scoreColor,
		r.HealthScore,
		reset(hasTty),
		scoreColor,
		bar,
		reset(hasTty),
		c(ansiDim, label),
	)

	var meta []string
	if r.ProjectType != "" {
		meta = append(meta, r.ProjectType)
	}
	if r.RulesTotal > 0 {
		meta = append(meta, fmt.Sprintf("%d/%d rules", r.RulesEvaluated, r.RulesTotal))
	}
	if len(meta) > 0 {
		fmt.Fprintf(w, "%s\n", c(ansiDim, strings.Join(meta, " · ")))
	}

	fmt.Fprintf(w, "%d errors  ·  %d warnings  ·  %d info  ·  %d total\n",
		r.Summary.Errors, r.Summary.Warnings, r.Summary.Info, r.Summary.Total)

	if r.Degraded {
		skipped := r.RulesTotal - r.RulesEvaluated
		header := fmt.Sprintf("! Partial scan (%d/%d rules evaluated, %d skipped)", r.RulesEvaluated, r.RulesTotal, skipped)
		if r.RulesTotal == 0 {
			header = "! Partial scan"
		}
		fmt.Fprintf(w, "\n%s\n", c(ansiYellow, header))
		if r.DegradedReason != "" {
			fmt.Fprintf(w, "  %s\n", c(ansiDim, firstLine(r.DegradedReason)))
		}
	}

	if len(r.Findings) == 0 {
		if r.Degraded {
			skipped := r.RulesTotal - r.RulesEvaluated
			fmt.Fprintf(w, "\n%s\n", c(ansiYellow,
				fmt.Sprintf("! No issues found in %d evaluated rules (%d skipped — partial scan).", r.RulesEvaluated, skipped)))
			return
		}
		fmt.Fprintln(w, c(ansiGreen, "✓ No issues found."))
		return
	}

	byCluster := map[string][]types.Finding{}
	for _, f := range r.Findings {
		byCluster[f.Cluster] = append(byCluster[f.Cluster], f)
	}
	clusters := sortClustersByPriority(byCluster)

	if summaryOnly {
		renderTopClusters(w, byCluster, clusters, c)
		return
	}

	for _, cl := range clusters {
		items := sortFindingsBySeverity(byCluster[cl])
		fmt.Fprintf(w, "\n%s %s\n", c(ansiBold, "["+cl+"]"), c(ansiDim, fmt.Sprintf("%d issues", len(items))))
		for _, f := range items {
			sev := pickSev(f.Severity, hasTty)
			loc := fmt.Sprintf("%s:%d:%d", f.File, f.Line, f.Column)
			fmt.Fprintf(w, "  %s %s  %s\n", sev, f.ID, c(ansiDim, loc))
			fmt.Fprintf(w, "       %s\n", stripIDPrefix(f.Message, f.ID))
			if f.FixHint != "" {
				fmt.Fprintf(w, "       %s\n", c(ansiCyan, "→ "+f.FixHint))
			}
		}
	}

	fmt.Fprintln(w, "")
	fmt.Fprintln(w, c(ansiDim, "Tip: --html (interactive report) · --md (Markdown) · --diff main (changed lines only)"))
}

func renderTopClusters(w io.Writer, byCluster map[string][]types.Finding, clusters []string, c func(color, s string) string) {
	if len(clusters) == 0 {
		return
	}
	fmt.Fprintln(w, "\nTop clusters:")
	limit := 5
	if len(clusters) < limit {
		limit = len(clusters)
	}
	for i := 0; i < limit; i++ {
		cl := clusters[i]
		errs := 0
		for _, f := range byCluster[cl] {
			if f.Severity == types.SeverityError {
				errs++
			}
		}
		extra := ""
		if errs > 0 {
			extra = " " + c(ansiRed, fmt.Sprintf("(%d errors)", errs))
		}
		fmt.Fprintf(w, "  %d. [%s] %d issues%s\n", i+1, cl, len(byCluster[cl]), extra)
	}
}

func sortClustersByPriority(byCluster map[string][]types.Finding) []string {
	clusters := make([]string, 0, len(byCluster))
	for cl := range byCluster {
		clusters = append(clusters, cl)
	}
	clusterScore := func(cl string) int {
		weight := 0
		for _, f := range byCluster[cl] {
			switch f.Severity {
			case types.SeverityError:
				weight += 100
			case types.SeverityWarning:
				weight += 10
			default:
				weight++
			}
		}
		return weight
	}
	sort.SliceStable(clusters, func(i, j int) bool {
		si, sj := clusterScore(clusters[i]), clusterScore(clusters[j])
		if si != sj {
			return si > sj
		}
		if len(byCluster[clusters[i]]) != len(byCluster[clusters[j]]) {
			return len(byCluster[clusters[i]]) > len(byCluster[clusters[j]])
		}
		return clusters[i] < clusters[j]
	})
	return clusters
}

func sortFindingsBySeverity(in []types.Finding) []types.Finding {
	out := make([]types.Finding, len(in))
	copy(out, in)
	rank := func(s types.Severity) int {
		switch s {
		case types.SeverityError:
			return 0
		case types.SeverityWarning:
			return 1
		case types.SeverityInfo:
			return 2
		default:
			return 3
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := rank(out[i].Severity), rank(out[j].Severity)
		if ri != rj {
			return ri < rj
		}
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Line < out[j].Line
	})
	return out
}

func renderBar(score int) string {
	const width = 10
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	filled := (score + 5) / 10
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func scoreLabel(score int) string {
	switch {
	case score >= 90:
		return "Excellent"
	case score >= 75:
		return "Good"
	case score >= 50:
		return "Needs work"
	default:
		return "Critical"
	}
}

func pickColor(score int, hasTty bool) string {
	if !hasTty {
		return ""
	}
	switch {
	case score >= 90:
		return ansiGreen
	case score >= 75:
		return ansiCyan
	case score >= 50:
		return ansiYellow
	case score >= 25:
		return ansiRed
	}
	return ansiBoldRed
}

func pickSev(s types.Severity, hasTty bool) string {
	if !hasTty {
		return string(s)
	}
	switch s {
	case types.SeverityError:
		return ansiRed + "err " + ansiReset
	case types.SeverityWarning:
		return ansiYellow + "warn" + ansiReset
	case types.SeverityInfo:
		return ansiCyan + "info" + ansiReset
	}
	return string(s)
}

func reset(hasTty bool) string {
	if !hasTty {
		return ""
	}
	return ansiReset
}

func stripIDPrefix(message, id string) string {
	if id == "" {
		return message
	}
	return strings.TrimPrefix(message, id+": ")
}

func firstLine(s string) string {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}
