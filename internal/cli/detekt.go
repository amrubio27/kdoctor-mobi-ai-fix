package cli

import (
	"strings"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/detektrunner"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/scanner"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

// ruleCoverage splits the live catalog into rules evaluated natively and rules
// delegated to detekt (core + compose-rules).
func ruleCoverage(catalog []types.Rule) (native, viaDetekt int) {
	n, detektCore, composeDetekt := scanner.RuleCoverage(catalog)
	return n, detektCore + composeDetekt
}

// detektModeFromFlags maps a --detekt-mode string onto the resolver enum.
func detektModeFromFlags(mode string) detektrunner.DetektMode {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case string(detektrunner.ModeGradleOnly):
		return detektrunner.ModeGradleOnly
	case string(detektrunner.ModeStandaloneOnly):
		return detektrunner.ModeStandaloneOnly
	default:
		return detektrunner.ModeAuto
	}
}
