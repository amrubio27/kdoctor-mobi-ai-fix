package rules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

var (
	objectDeclRegex        = regexp.MustCompile(`\b(?:companion\s+)?object(?:\s+[A-Z]\w*)?\s*\{`)
	staticContextPropRegex = regexp.MustCompile(`\b(?:var|val)\s+\w+\s*:\s*(Context|Activity|View)\b\??`)
)

func init() {
	registerDetector("mem-static-context", func(r types.Rule) Detector { return &MemStaticContextDetector{rule: r} })
	registerDetector("mem-coroutine-job-leak", func(r types.Rule) Detector { return &MemCoroutineJobLeakDetector{rule: r} })
}

// MemStaticContextDetector flags Context/Activity/View stored in object or companion object blocks.
type MemStaticContextDetector struct{ rule types.Rule }

func (d *MemStaticContextDetector) ID() string { return d.rule.ID }
func (d *MemStaticContextDetector) Check(filePath, original, _, stripped string) []types.Finding {
	li := newLineIndex(original)
	var findings []types.Finding
	for _, om := range objectDeclRegex.FindAllStringIndex(stripped, -1) {
		body, end := extractBlockBody(stripped, om[0])
		if end == -1 {
			continue
		}
		bodyStart := om[0] + strings.IndexByte(stripped[om[0]:], '{') + 1
		for _, pm := range staticContextPropRegex.FindAllStringSubmatchIndex(body, -1) {
			line, col := li.pos(bodyStart + pm[0])
			typeName := body[pm[2]:pm[3]]
			findings = append(findings, makeFinding(d.rule, filePath, line, col,
				fmt.Sprintf("mem-static-context: Storing '%s' in a singleton object or companion object leaks the UI component for the entire process lifetime.", typeName)))
		}
	}
	return findings
}

// MemCoroutineJobLeakDetector flags raw CoroutineScope(...) created inside Composable files.
type MemCoroutineJobLeakDetector struct{ rule types.Rule }

func (d *MemCoroutineJobLeakDetector) ID() string { return d.rule.ID }
func (d *MemCoroutineJobLeakDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !composableAnnoRegex.MatchString(stripped) || isViewModelFile(filePath, stripped) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range coroutineScopeRegex.FindAllStringIndex(stripped, -1) {
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"mem-coroutine-job-leak: Avoid creating an unmanaged CoroutineScope inside Compose UI. Use rememberCoroutineScope() or LaunchedEffect so work cancels on leave."))
	}
	return findings
}
