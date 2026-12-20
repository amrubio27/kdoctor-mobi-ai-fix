package rules

import (
	"regexp"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

var (
	piiRegex         = regexp.MustCompile(`(?i)(password|email|token|secret|phone|ssn|credential|pin|creditcard|@)`)
	webViewRegex     = regexp.MustCompile(`\bjavaScriptEnabled\s*=\s*true\b`)
	logKeywordsRegex = regexp.MustCompile(`\b(Log|Timber)\.[diwewtfv]\b|\bprint(ln)?\b`)
)

func init() {
	registerDetector("sec-log-pii", func(r types.Rule) Detector { return &SecLogPiiDetector{rule: r} })
	registerDetector("sec-webview-javascript-enabled", func(r types.Rule) Detector { return &SecWebViewJavascriptEnabledDetector{rule: r} })
}

// SecLogPiiDetector flags logging calls whose arguments reference PII terms.
type SecLogPiiDetector struct{ rule types.Rule }

func (d *SecLogPiiDetector) ID() string { return d.rule.ID }
func (d *SecLogPiiDetector) Check(filePath, original, commentStripped, _ string) []types.Finding {
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range logKeywordsRegex.FindAllStringIndex(commentStripped, -1) {
		keyword := commentStripped[m[0]:m[1]]
		args, endIdx := extractArguments(commentStripped, m[0]+len(keyword))
		if endIdx == -1 || !piiRegex.MatchString(args) {
			continue
		}
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"sec-log-pii: Do not log PII (Personal Identifiable Information) such as emails, passwords, tokens, or phone numbers."))
	}
	return findings
}

// SecWebViewJavascriptEnabledDetector flags javaScriptEnabled = true assignments.
type SecWebViewJavascriptEnabledDetector struct{ rule types.Rule }

func (d *SecWebViewJavascriptEnabledDetector) ID() string { return d.rule.ID }
func (d *SecWebViewJavascriptEnabledDetector) Check(filePath, original, _, stripped string) []types.Finding {
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range webViewRegex.FindAllStringIndex(stripped, -1) {
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"sec-webview-javascript-enabled: WebView JavaScript execution should not be enabled unless necessary and properly sanitised."))
	}
	return findings
}
