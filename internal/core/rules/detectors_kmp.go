package rules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

var (
	kmpPlatformImportRegex = regexp.MustCompile(`(?m)^\s*import\s+(android\.|java\.io\.|java\.nio\.|java\.net\.|java\.util\.Date\b|javax\.)`)
	kmpExpectMutableRegex  = regexp.MustCompile(`(?m)\bexpect\s+(?:var\b|val\s+[^:\n]+:\s*[^\n=]*Mutable(?:State|StateFlow|SharedFlow)\b)`)
	coroutineScopeRegex    = regexp.MustCompile(`\bCoroutineScope\s*\(`)
)

func init() {
	registerDetector("kmp-platform-api-leak", func(r types.Rule) Detector { return &KmpPlatformAPILeakDetector{rule: r} })
	registerDetector("kmp-expect-actual-mutable-state", func(r types.Rule) Detector { return &KmpExpectActualMutableStateDetector{rule: r} })
	registerDetector("kmp-coroutines-supervisor-in-common", func(r types.Rule) Detector { return &KmpCoroutinesSupervisorDetector{rule: r} })
}

// KmpPlatformAPILeakDetector flags Android/JVM-only imports inside commonMain.
type KmpPlatformAPILeakDetector struct{ rule types.Rule }

func (d *KmpPlatformAPILeakDetector) ID() string { return d.rule.ID }
func (d *KmpPlatformAPILeakDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !isCommonMain(filePath) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range kmpPlatformImportRegex.FindAllStringSubmatchIndex(stripped, -1) {
		line, col := li.pos(m[0])
		pkg := strings.TrimSpace(stripped[m[2]:m[3]])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			fmt.Sprintf("kmp-platform-api-leak: Platform-specific import '%s' inside commonMain breaks KMP targets. Use expect/actual or a multiplatform library.", pkg)))
	}
	return findings
}

// KmpExpectActualMutableStateDetector flags expect declarations exposing mutable state.
type KmpExpectActualMutableStateDetector struct{ rule types.Rule }

func (d *KmpExpectActualMutableStateDetector) ID() string { return d.rule.ID }
func (d *KmpExpectActualMutableStateDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !isCommonMain(filePath) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range kmpExpectMutableRegex.FindAllStringIndex(stripped, -1) {
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"kmp-expect-actual-mutable-state: Avoid exposing mutable state via expect declarations in commonMain. Expose an immutable StateFlow or factory function instead."))
	}
	return findings
}

// KmpCoroutinesSupervisorDetector flags CoroutineScope(...) in commonMain without SupervisorJob.
type KmpCoroutinesSupervisorDetector struct{ rule types.Rule }

func (d *KmpCoroutinesSupervisorDetector) ID() string { return d.rule.ID }
func (d *KmpCoroutinesSupervisorDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !isCommonMain(filePath) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range coroutineScopeRegex.FindAllStringIndex(stripped, -1) {
		args, endIdx := extractArguments(stripped, m[0]+len("CoroutineScope"))
		if endIdx == -1 || containsWord(args, "SupervisorJob") {
			continue
		}
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"kmp-coroutines-supervisor-in-common: CoroutineScope in commonMain should include SupervisorJob() so a single child failure does not cancel sibling coroutines."))
	}
	return findings
}
