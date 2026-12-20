package rules

import (
	"fmt"
	"regexp"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

var imageOrIconCallRegex = regexp.MustCompile(`\b(Image|Icon)\s*\(`)

func init() {
	registerDetector("a11y-content-description", func(r types.Rule) Detector { return &A11yContentDescriptionDetector{rule: r} })
}

// A11yContentDescriptionDetector flags Compose Image()/Icon() calls missing contentDescription.
type A11yContentDescriptionDetector struct{ rule types.Rule }

func (d *A11yContentDescriptionDetector) ID() string { return d.rule.ID }
func (d *A11yContentDescriptionDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !composableAnnoRegex.MatchString(stripped) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range imageOrIconCallRegex.FindAllStringSubmatchIndex(stripped, -1) {
		name := stripped[m[2]:m[3]]
		args, endIdx := extractArguments(stripped, m[0]+len(name))
		if endIdx == -1 || containsWord(args, "contentDescription") {
			continue
		}
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			fmt.Sprintf("a11y-content-description: %s() is missing an explicit contentDescription parameter (use a localized string, or null if purely decorative).", name)))
	}
	return findings
}
