package rules

import (
	"regexp"
	"sort"
	"strings"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

// Detector defines a native rule checker.
type Detector interface {
	ID() string
	Check(filePath string, originalContent string, commentStripped string, commentAndStringStripped string) []types.Finding
}

// DetectorFactory constructs a Detector bound to its catalog Rule metadata.
type DetectorFactory func(types.Rule) Detector

var detectorRegistry = map[string]DetectorFactory{}

func registerDetector(id string, factory DetectorFactory) {
	detectorRegistry[id] = factory
}

// RegisteredIDs returns all registered native detector rule IDs, sorted.
// Used by catalog tests so native rule lists cannot drift.
func RegisteredIDs() []string {
	ids := make([]string, 0, len(detectorRegistry))
	for id := range detectorRegistry {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// makeFinding constructs a types.Finding populated from rule metadata.
func makeFinding(rule types.Rule, file string, line, col int, message string) types.Finding {
	return types.Finding{
		ID:       rule.ID,
		Cluster:  rule.Cluster,
		Rule:     rule.ID,
		Severity: rule.Severity,
		File:     file,
		Line:     line,
		Column:   col,
		Message:  message,
		FixHint:  rule.FixHint,
		DocURL:   rule.DocURL,
	}
}

// testDirRegex matches test source sets across Android and KMP layouts.
var testDirRegex = regexp.MustCompile(`(?i)(^|/)(test|androidTest|androidHostTest|androidUnitTest|commonTest|iosTest|jvmTest|jsTest|nativeTest)/`)

// testFileRegex matches Kotlin test file names (case-sensitive to avoid Latest.kt).
var testFileRegex = regexp.MustCompile(`(^|/)[A-Za-z0-9_]*(Test|Tests|Spec)\.kt$`)

// commonMainRegex matches KMP commonMain source set paths.
var commonMainRegex = regexp.MustCompile(`(?i)(^|/)commonMain/`)

func isTestSource(path string) bool {
	return testDirRegex.MatchString(path) || testFileRegex.MatchString(path)
}

func isCommonMain(path string) bool {
	p := strings.ReplaceAll(path, `\`, "/")
	return commonMainRegex.MatchString(p)
}

// appliesToTestSources reports whether a rule is meaningful inside test code.
// Security and memory leaks matter everywhere; architecture/style noise does not.
func appliesToTestSources(r types.Rule) bool {
	switch r.Cluster {
	case "security", "memory":
		return true
	default:
		return false
	}
}
