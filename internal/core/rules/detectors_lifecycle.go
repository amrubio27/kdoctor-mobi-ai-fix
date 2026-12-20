package rules

import (
	"fmt"
	"regexp"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

var (
	collectAsStateRegex = regexp.MustCompile(`\.collectAsState\s*\(`)
	vmContextPropRegex  = regexp.MustCompile(`\b(?:val|var)\s+\w+\s*:\s*(Context|Activity|FragmentActivity|ComponentActivity|View)\b\??`)
)

func init() {
	registerDetector("lifecycle-collect-as-state-missing", func(r types.Rule) Detector { return &LifecycleCollectAsStateMissingDetector{rule: r} })
	registerDetector("lifecycle-context-leak", func(r types.Rule) Detector { return &LifecycleContextLeakDetector{rule: r} })
}

// LifecycleCollectAsStateMissingDetector flags collectAsState() in Compose code.
// The regex requires the opening '(' right after collectAsState, so
// collectAsStateWithLifecycle() never matches.
type LifecycleCollectAsStateMissingDetector struct{ rule types.Rule }

func (d *LifecycleCollectAsStateMissingDetector) ID() string { return d.rule.ID }
func (d *LifecycleCollectAsStateMissingDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !composableAnnoRegex.MatchString(stripped) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range collectAsStateRegex.FindAllStringIndex(stripped, -1) {
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"lifecycle-collect-as-state-missing: Prefer collectAsStateWithLifecycle() over collectAsState() to stop collecting Flow emissions when the UI is in the background."))
	}
	return findings
}

// LifecycleContextLeakDetector flags Context/Activity/View properties held inside ViewModels.
type LifecycleContextLeakDetector struct{ rule types.Rule }

func (d *LifecycleContextLeakDetector) ID() string { return d.rule.ID }
func (d *LifecycleContextLeakDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !isViewModelFile(filePath, stripped) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range vmContextPropRegex.FindAllStringSubmatchIndex(stripped, -1) {
		line, col := li.pos(m[0])
		typeName := stripped[m[2]:m[3]]
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			fmt.Sprintf("lifecycle-context-leak: ViewModel holds a reference to '%s', which outlives the UI and leaks memory. Use Application context or abstract via a repository.", typeName)))
	}
	return findings
}
