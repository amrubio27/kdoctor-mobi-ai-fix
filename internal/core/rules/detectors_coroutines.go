package rules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

var (
	dispatchersRegex = regexp.MustCompile(`\bDispatchers\.(IO|Default|Unconfined)\b`)
	flowBuilderRegex = regexp.MustCompile(`\bflow\s*\{`)
	tryBlockRegex    = regexp.MustCompile(`\btry\s*\{`)
)

func init() {
	registerDetector("coroutine-dispatchers-hardcoded", func(r types.Rule) Detector { return &CoroutineDispatchersHardcodedDetector{rule: r} })
	registerDetector("coroutine-naked-try-catch-in-flow", func(r types.Rule) Detector { return &CoroutineNakedTryCatchInFlowDetector{rule: r} })
}

// CoroutineDispatchersHardcodedDetector flags direct Dispatchers.IO/Default/Unconfined references.
type CoroutineDispatchersHardcodedDetector struct{ rule types.Rule }

func (d *CoroutineDispatchersHardcodedDetector) ID() string { return d.rule.ID }
func (d *CoroutineDispatchersHardcodedDetector) Check(filePath, original, _, stripped string) []types.Finding {
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range dispatchersRegex.FindAllStringIndex(stripped, -1) {
		line, col := li.pos(m[0])
		match := stripped[m[0]:m[1]]
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			fmt.Sprintf("coroutine-dispatchers-hardcoded: Avoid hardcoding %s. Use dependency injection to inject Dispatchers.", match)))
	}
	return findings
}

// CoroutineNakedTryCatchInFlowDetector flags try { emit(...) } inside flow { ... } builders.
type CoroutineNakedTryCatchInFlowDetector struct{ rule types.Rule }

func (d *CoroutineNakedTryCatchInFlowDetector) ID() string { return d.rule.ID }
func (d *CoroutineNakedTryCatchInFlowDetector) Check(filePath, original, _, stripped string) []types.Finding {
	li := newLineIndex(original)
	var findings []types.Finding
	for _, fm := range flowBuilderRegex.FindAllStringIndex(stripped, -1) {
		flowBody, flowEnd := extractBlockBody(stripped, fm[0])
		if flowEnd == -1 {
			continue
		}
		for _, tm := range tryBlockRegex.FindAllStringIndex(flowBody, -1) {
			tryBody, tryEnd := extractBlockBody(flowBody, tm[0])
			if tryEnd == -1 {
				continue
			}
			if strings.Contains(tryBody, "emit(") {
				offset := fm[0] + strings.IndexByte(stripped[fm[0]:], '{') + 1 + tm[0]
				line, col := li.pos(offset)
				findings = append(findings, makeFinding(d.rule, filePath, line, col,
					"coroutine-naked-try-catch-in-flow: Avoid wrapping emit() in try/catch inside flow { }. Use the .catch { ... } operator to preserve exception transparency."))
			}
		}
	}
	return findings
}
