package rules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

var (
	itemsKeywordsRegex = regexp.MustCompile(`\b(items|itemsIndexed)\b`)
	textLiteralRegex   = regexp.MustCompile(`\bText\s*\(\s*"([^"]+)"`)
	modifierAnimRegex  = regexp.MustCompile(`Modifier\.(?:alpha|translationX|translationY|rotationZ)\s*\(`)
	unstableColRegex   = regexp.MustCompile(`@Composable\s+fun\s+\w+\s*\([^)]*:\s*(?:List|Set|Map)<`)
	derivedStateRegex  = regexp.MustCompile(`\bderivedStateOf\b`)
	launchEffectRegex  = regexp.MustCompile(`\bLaunchedEffect\s*\(\s*(?:Unit|true)\s*\)`)
)

func init() {
	registerDetector("compose-missing-key", func(r types.Rule) Detector { return &ComposeMissingKeyDetector{rule: r} })
	registerDetector("compose-heavy-composable", func(r types.Rule) Detector { return &ComposeHeavyComposableDetector{rule: r} })
	registerDetector("compose-graphics-layer", func(r types.Rule) Detector { return &ComposeGraphicsLayerDetector{rule: r} })
	registerDetector("compose-recomposition-optimizer", func(r types.Rule) Detector { return &ComposeRecompositionOptimizerDetector{rule: r} })
	registerDetector("ui-hardcoded-strings", func(r types.Rule) Detector { return &UIHardcodedStringsDetector{rule: r} })
	registerDetector("compose-derived-state-unremembered", func(r types.Rule) Detector { return &ComposeDerivedStateUnrememberedDetector{rule: r} })
	registerDetector("compose-launcheffect-unit-key", func(r types.Rule) Detector { return &ComposeLaunchEffectUnitKeyDetector{rule: r} })
}

// ComposeMissingKeyDetector flags LazyColumn/LazyRow items() calls without key.
type ComposeMissingKeyDetector struct{ rule types.Rule }

func (d *ComposeMissingKeyDetector) ID() string { return d.rule.ID }
func (d *ComposeMissingKeyDetector) Check(filePath, original, _, stripped string) []types.Finding {
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range itemsKeywordsRegex.FindAllStringIndex(stripped, -1) {
		startIdx := m[0]
		keyword := stripped[m[0]:m[1]]
		precededBy := ""
		if startIdx > 7 {
			precededBy = stripped[startIdx-7 : startIdx]
		}
		if strings.Contains(precededBy, "fun ") || strings.Contains(precededBy, "import ") {
			continue
		}
		args, endIdx := extractArguments(stripped, startIdx+len(keyword))
		if endIdx == -1 || containsWord(args, "key") {
			continue
		}
		line, col := li.pos(startIdx)
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"compose-missing-key: items() or itemsIndexed() inside lazy lists should specify a key to avoid unnecessary recompositions."))
	}
	return findings
}

// ComposeHeavyComposableDetector flags Composable files exceeding 80 lines.
type ComposeHeavyComposableDetector struct{ rule types.Rule }

func (d *ComposeHeavyComposableDetector) ID() string { return d.rule.ID }
func (d *ComposeHeavyComposableDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !composableAnnoRegex.MatchString(stripped) {
		return nil
	}
	lines := strings.Split(original, "\n")
	if len(lines) <= 80 {
		return nil
	}
	return []types.Finding{makeFinding(d.rule, filePath, 1, 1,
		fmt.Sprintf("compose-heavy-composable: Composable file has %d lines. Break down large UI components into smaller modular composables.", len(lines)))}
}

// ComposeGraphicsLayerDetector flags non-lambda animation modifiers.
type ComposeGraphicsLayerDetector struct{ rule types.Rule }

func (d *ComposeGraphicsLayerDetector) ID() string { return d.rule.ID }
func (d *ComposeGraphicsLayerDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !composableAnnoRegex.MatchString(stripped) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range modifierAnimRegex.FindAllStringIndex(stripped, -1) {
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"compose-graphics-layer: Use graphicsLayer { ... } for animation state properties to skip composition and layout phases during updates."))
	}
	return findings
}

// ComposeRecompositionOptimizerDetector flags standard List/Set/Map parameters in Composables.
// Under Strong Skipping (default since Kotlin 2.0.20), unstable parameters compare by
// reference identity (===), so new instances still prevent skipping recomposition.
type ComposeRecompositionOptimizerDetector struct{ rule types.Rule }

func (d *ComposeRecompositionOptimizerDetector) ID() string { return d.rule.ID }
func (d *ComposeRecompositionOptimizerDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !composableAnnoRegex.MatchString(stripped) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range unstableColRegex.FindAllStringIndex(stripped, -1) {
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"compose-recomposition-optimizer: Standard List/Set/Map parameters are unstable; even with Strong Skipping they compare by identity (===). Prefer ImmutableList or @Immutable state models."))
	}
	return findings
}

// UIHardcodedStringsDetector flags hardcoded literal strings inside Text("...").
type UIHardcodedStringsDetector struct{ rule types.Rule }

func (d *UIHardcodedStringsDetector) ID() string { return d.rule.ID }
func (d *UIHardcodedStringsDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !composableAnnoRegex.MatchString(stripped) || strings.Contains(stripped, "@Preview") {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range textLiteralRegex.FindAllStringIndex(original, -1) {
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"ui-hardcoded-strings: Hardcoded UI string in Text(...). Extract to stringResource(...) for localization and reuse."))
	}
	return findings
}

// ComposeDerivedStateUnrememberedDetector flags derivedStateOf not wrapped in remember.
type ComposeDerivedStateUnrememberedDetector struct{ rule types.Rule }

func (d *ComposeDerivedStateUnrememberedDetector) ID() string { return d.rule.ID }
func (d *ComposeDerivedStateUnrememberedDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !composableAnnoRegex.MatchString(stripped) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range derivedStateRegex.FindAllStringIndex(stripped, -1) {
		preStart := m[0] - 40
		if preStart < 0 {
			preStart = 0
		}
		if strings.Contains(stripped[preStart:m[0]], "remember") {
			continue
		}
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"compose-derived-state-unremembered: derivedStateOf must be wrapped in remember { derivedStateOf { ... } } so it is not recreated on every recomposition."))
	}
	return findings
}

// ComposeLaunchEffectUnitKeyDetector flags LaunchedEffect(Unit) or LaunchedEffect(true).
type ComposeLaunchEffectUnitKeyDetector struct{ rule types.Rule }

func (d *ComposeLaunchEffectUnitKeyDetector) ID() string { return d.rule.ID }
func (d *ComposeLaunchEffectUnitKeyDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !composableAnnoRegex.MatchString(stripped) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range launchEffectRegex.FindAllStringIndex(stripped, -1) {
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"compose-launcheffect-unit-key: Avoid constant LaunchedEffect(Unit/true) for dynamic work; bind the key to the state/ID that should restart the effect."))
	}
	return findings
}
