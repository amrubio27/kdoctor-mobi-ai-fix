package rules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

var (
	presentationPathRegex = regexp.MustCompile(`(?i)[/\\](presentation|ui|view|composable)[/\\]|ViewModel\.kt$|Screen\.kt$`)
	dataImportRegex       = regexp.MustCompile(`(?m)^\s*import\s+[\w\.]+\.data\..*`)
	dataImplRefRegex      = regexp.MustCompile(`\b([A-Z]\w*(?:RepositoryImpl|DataSource|Dao|Room|Retrofit|(?:[A-Za-z0-9_]+Api)))\b`)
	useCasePathRegex      = regexp.MustCompile(`(?i)[/\\]usecase[/\\]|UseCase\.kt$`)
	viewModelClassRegex   = regexp.MustCompile(`class\s+([A-Za-z0-9_]+ViewModel)\b`)
	useCaseClassRegex     = regexp.MustCompile(`class\s+([A-Za-z0-9_]+UseCase)\b`)
	directInstRegex       = regexp.MustCompile(`\bval\s+\w+\s*=\s*([A-Z]\w*(?:RepositoryImpl|DataSource|Dao|Retrofit|HttpClient|Database))\s*\(`)
	mutableStateFlowRegex = regexp.MustCompile(`\bMutableStateFlow\b|\bmutableStateOf\b`)
	dtoRefRegex           = regexp.MustCompile(`\b([A-Z]\w*(?:Response|Entity|DTO))\b`)
	rawCatchRegex         = regexp.MustCompile(`catch\s*\(\s*\w+\s*:\s*(?:Exception|Throwable)\s*\)\s*\{`)
	sqlOrHttpRegex        = regexp.MustCompile(`\b(SELECT|INSERT|UPDATE|DELETE|Retrofit|HttpClient|HttpResponse)\b`)
	composableAnnoRegex   = regexp.MustCompile(`@Composable`)
	funDeclRegex          = regexp.MustCompile(`\bfun\s+([A-Za-z0-9_]+)\s*\(`)
	bizFuncRegex          = regexp.MustCompile(`\bfun\s+(calculate[A-Z]\w*|validate[A-Z]\w*|compute[A-Z]\w*|applyTax|processOrder)\b`)
	mutatorFuncRegex      = regexp.MustCompile(`\bfun\s+(?:on[A-Z]\w*Changed|set[A-Z]\w*|update[A-Z]\w*)\s*\(`)
	onMethodFuncRegex     = regexp.MustCompile(`\bfun\s+on[A-Z]\w*`)
	repoImplClassRegex    = regexp.MustCompile(`class\s+([A-Za-z0-9_]+RepositoryImpl)(?:<[^>]+>)?\s*(?:\([^)]*\))?\s*(?::\s*([^{]+))?\{?`)
)

func init() {
	registerDetector("arch-presentation-depends-on-data", func(r types.Rule) Detector { return &ArchPresentationDependsOnDataDetector{rule: r} })
	registerDetector("arch-viewmodel-contract", func(r types.Rule) Detector { return &ArchViewModelContractDetector{rule: r} })
	registerDetector("arch-usecase-contract", func(r types.Rule) Detector { return &ArchUseCaseContractDetector{rule: r} })
	registerDetector("arch-usecase-multiple-public-methods", func(r types.Rule) Detector { return &ArchUseCaseMultiplePublicMethodsDetector{rule: r} })
	registerDetector("arch-misplaced-domain-logic", func(r types.Rule) Detector { return &ArchMisplacedDomainLogicDetector{rule: r} })
	registerDetector("arch-misplaced-data-logic", func(r types.Rule) Detector { return &ArchMisplacedDataLogicDetector{rule: r} })
	registerDetector("arch-model-mapping-leak", func(r types.Rule) Detector { return &ArchModelMappingLeakDetector{rule: r} })
	registerDetector("error-handling-layer-mapping", func(r types.Rule) Detector { return &ErrorHandlingLayerMappingDetector{rule: r} })
	registerDetector("arch-viewmodel-mvi-suggestion", func(r types.Rule) Detector { return &ArchViewModelMviSuggestionDetector{rule: r} })
	registerDetector("testability-direct-instantiation", func(r types.Rule) Detector { return &TestabilityDirectInstantiationDetector{rule: r} })
	registerDetector("arch-udf-sealed-events", func(r types.Rule) Detector { return &ArchUdfSealedEventsDetector{rule: r} })
	registerDetector("arch-repository-impl-interface", func(r types.Rule) Detector { return &ArchRepositoryImplContractDetector{rule: r} })
}

func isIgnoredDataRef(code string, start int, match string) bool {
	if strings.HasPrefix(match, "Experimental") || match == "Api" {
		return true
	}
	prefixStart := start - 10
	if prefixStart < 0 {
		prefixStart = 0
	}
	prefix := code[prefixStart:start]
	return strings.Contains(prefix, "@") || strings.Contains(prefix, "OptIn")
}

func isViewModelFile(filePath, code string) bool {
	return strings.HasSuffix(filePath, "ViewModel.kt") || viewModelClassRegex.MatchString(code)
}

func isUseCaseFile(filePath, code string) bool {
	return useCasePathRegex.MatchString(filePath) || useCaseClassRegex.MatchString(code)
}

func isPresentationFile(filePath, code string) bool {
	return presentationPathRegex.MatchString(filePath) || composableAnnoRegex.MatchString(code) || viewModelClassRegex.MatchString(code)
}

// ArchPresentationDependsOnDataDetector flags data-layer imports and references in UI/ViewModels.
type ArchPresentationDependsOnDataDetector struct{ rule types.Rule }

func (d *ArchPresentationDependsOnDataDetector) ID() string { return d.rule.ID }
func (d *ArchPresentationDependsOnDataDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !isPresentationFile(filePath, stripped) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range dataImportRegex.FindAllStringIndex(stripped, -1) {
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"arch-presentation-depends-on-data: Presentation layer must not import data layer packages. Use domain UseCases or Repository interfaces."))
	}
	for _, m := range dataImplRefRegex.FindAllStringIndex(stripped, -1) {
		match := stripped[m[0]:m[1]]
		if isIgnoredDataRef(stripped, m[0], match) {
			continue
		}
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			fmt.Sprintf("arch-presentation-depends-on-data: Presentation layer directly references data implementation '%s'. Pass UseCases or Repository interfaces instead.", match)))
	}
	return findings
}

// ArchViewModelContractDetector flags concrete data dependencies inside ViewModels.
type ArchViewModelContractDetector struct{ rule types.Rule }

func (d *ArchViewModelContractDetector) ID() string { return d.rule.ID }
func (d *ArchViewModelContractDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !isViewModelFile(filePath, stripped) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range dataImplRefRegex.FindAllStringIndex(stripped, -1) {
		match := stripped[m[0]:m[1]]
		if isIgnoredDataRef(stripped, m[0], match) {
			continue
		}
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			fmt.Sprintf("arch-viewmodel-contract: ViewModel should receive UseCases rather than concrete '%s'. Repositories (interfaces) are allowed ONLY for passthrough UseCases without extra business logic.", match)))
	}
	return findings
}

// ArchUseCaseContractDetector flags concrete data dependencies inside UseCases.
type ArchUseCaseContractDetector struct{ rule types.Rule }

func (d *ArchUseCaseContractDetector) ID() string { return d.rule.ID }
func (d *ArchUseCaseContractDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !isUseCaseFile(filePath, stripped) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range dataImplRefRegex.FindAllStringIndex(stripped, -1) {
		match := stripped[m[0]:m[1]]
		if isIgnoredDataRef(stripped, m[0], match) {
			continue
		}
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			fmt.Sprintf("arch-usecase-contract: UseCase should depend only on domain Repository interfaces, not data implementation '%s'.", match)))
	}
	return findings
}

// ArchUseCaseMultiplePublicMethodsDetector enforces single-responsibility UseCases.
type ArchUseCaseMultiplePublicMethodsDetector struct{ rule types.Rule }

func (d *ArchUseCaseMultiplePublicMethodsDetector) ID() string { return d.rule.ID }
func (d *ArchUseCaseMultiplePublicMethodsDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !isUseCaseFile(filePath, stripped) {
		return nil
	}
	matches := funDeclRegex.FindAllStringSubmatchIndex(stripped, -1)
	li := newLineIndex(original)
	publicFuns := 0
	firstLine, firstCol := 0, 0
	for _, m := range matches {
		funName := stripped[m[2]:m[3]]
		preText := ""
		if m[0] >= 10 {
			preText = stripped[m[0]-10 : m[0]]
		}
		if strings.Contains(preText, "private") || strings.Contains(preText, "protected") {
			continue
		}
		if funName == "invoke" || funName == "execute" {
			continue
		}
		publicFuns++
		if publicFuns == 1 {
			firstLine, firstCol = li.pos(m[0])
		}
	}
	if publicFuns == 0 {
		return nil
	}
	return []types.Finding{makeFinding(d.rule, filePath, firstLine, firstCol,
		"arch-usecase-multiple-public-methods: UseCases should expose a single public method (operator fun invoke or execute) for Single Responsibility Principle.")}
}

// ArchMisplacedDomainLogicDetector flags business calculation functions inside ViewModels or UI.
type ArchMisplacedDomainLogicDetector struct{ rule types.Rule }

func (d *ArchMisplacedDomainLogicDetector) ID() string { return d.rule.ID }
func (d *ArchMisplacedDomainLogicDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !isViewModelFile(filePath, stripped) && !composableAnnoRegex.MatchString(stripped) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range bizFuncRegex.FindAllStringIndex(stripped, -1) {
		line, col := li.pos(m[0])
		match := stripped[m[0]:m[1]]
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			fmt.Sprintf("arch-misplaced-domain-logic: Business logic function '%s' should be placed in a UseCase instead of ViewModel/UI.", match)))
	}
	return findings
}

// ArchMisplacedDataLogicDetector flags SQL/HTTP logic inside UseCases or ViewModels.
type ArchMisplacedDataLogicDetector struct{ rule types.Rule }

func (d *ArchMisplacedDataLogicDetector) ID() string { return d.rule.ID }
func (d *ArchMisplacedDataLogicDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !isUseCaseFile(filePath, stripped) && !strings.HasSuffix(filePath, "ViewModel.kt") {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range sqlOrHttpRegex.FindAllStringIndex(stripped, -1) {
		line, col := li.pos(m[0])
		match := stripped[m[0]:m[1]]
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			fmt.Sprintf("arch-misplaced-data-logic: Low-level data access / HTTP logic '%s' should be in RepositoryImpl or DataSource, not in UseCase/ViewModel.", match)))
	}
	return findings
}

// ArchModelMappingLeakDetector flags DTO/Entity/Response types referenced in presentation files.
type ArchModelMappingLeakDetector struct{ rule types.Rule }

func (d *ArchModelMappingLeakDetector) ID() string { return d.rule.ID }
func (d *ArchModelMappingLeakDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !isPresentationFile(filePath, stripped) {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range dtoRefRegex.FindAllStringIndex(stripped, -1) {
		line, col := li.pos(m[0])
		match := stripped[m[0]:m[1]]
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			fmt.Sprintf("arch-model-mapping-leak: Data DTO '%s' leaked to Presentation layer. Map Data -> Domain -> UiModel.", match)))
	}
	return findings
}

// ErrorHandlingLayerMappingDetector flags broad Exception/Throwable catches that do not map or rethrow.
type ErrorHandlingLayerMappingDetector struct{ rule types.Rule }

func (d *ErrorHandlingLayerMappingDetector) ID() string { return d.rule.ID }
func (d *ErrorHandlingLayerMappingDetector) Check(filePath, original, _, stripped string) []types.Finding {
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range rawCatchRegex.FindAllStringIndex(stripped, -1) {
		if body, end := extractBlockBody(stripped, m[0]); end != -1 {
			if strings.Contains(body, "Result.") ||
				strings.Contains(body, "AppError") ||
				strings.Contains(body, "Either") ||
				strings.Contains(body, "Error") ||
				strings.Contains(body, "throw") ||
				strings.Contains(body, "emit(") ||
				strings.Contains(body, "Failure(") {
				continue
			}
		}
		line, col := li.pos(m[0])
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			"error-handling-layer-mapping: Avoid catching raw generic Exception without mapping to Domain Result/Exception for presentation error state."))
	}
	return findings
}

// ArchViewModelMviSuggestionDetector suggests unified UiState when a ViewModel holds 3+ state streams.
type ArchViewModelMviSuggestionDetector struct{ rule types.Rule }

func (d *ArchViewModelMviSuggestionDetector) ID() string { return d.rule.ID }
func (d *ArchViewModelMviSuggestionDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !isViewModelFile(filePath, stripped) {
		return nil
	}
	matches := mutableStateFlowRegex.FindAllStringIndex(stripped, -1)
	if len(matches) < 3 {
		return nil
	}
	line, col := getLineAndCol(original, matches[0][0])
	return []types.Finding{makeFinding(d.rule, filePath, line, col,
		fmt.Sprintf("arch-viewmodel-mvi-suggestion: ViewModel manages %d separate state streams. Consider MVI architecture (_uiState.update { ... } with a unified UiState data class).", len(matches)))}
}

// TestabilityDirectInstantiationDetector flags direct instantiation of concrete collaborators.
type TestabilityDirectInstantiationDetector struct{ rule types.Rule }

func (d *TestabilityDirectInstantiationDetector) ID() string { return d.rule.ID }
func (d *TestabilityDirectInstantiationDetector) Check(filePath, original, _, stripped string) []types.Finding {
	isTarget := strings.HasSuffix(filePath, "ViewModel.kt") || useCasePathRegex.MatchString(filePath) || strings.HasSuffix(filePath, "RepositoryImpl.kt")
	if !isTarget {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range directInstRegex.FindAllStringIndex(stripped, -1) {
		line, col := li.pos(m[0])
		match := stripped[m[0]:m[1]]
		findings = append(findings, makeFinding(d.rule, filePath, line, col,
			fmt.Sprintf("testability-direct-instantiation: Direct instantiation '%s' breaks unit testing and Dependency Inversion. Inject dependencies through constructor.", match)))
	}
	return findings
}

// ArchUdfSealedEventsDetector encourages sealed UiEvent/UiAction over many mutator methods.
type ArchUdfSealedEventsDetector struct{ rule types.Rule }

func (d *ArchUdfSealedEventsDetector) ID() string { return d.rule.ID }
func (d *ArchUdfSealedEventsDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !isViewModelFile(filePath, stripped) {
		return nil
	}
	if strings.Contains(stripped, "UiEvent") || strings.Contains(stripped, "UiAction") {
		return nil
	}
	if m := mutatorFuncRegex.FindStringIndex(stripped); m != nil {
		line, col := getLineAndCol(original, m[0])
		return []types.Finding{makeFinding(d.rule, filePath, line, col,
			"arch-udf-sealed-events: ViewModel exposes public mutator methods. Use sealed interface UiEvent to enforce Unidirectional Data Flow (UDF/MVI).")}
	}
	matches := onMethodFuncRegex.FindAllStringIndex(stripped, -1)
	if len(matches) >= 3 {
		line, col := getLineAndCol(original, matches[0][0])
		return []types.Finding{makeFinding(d.rule, filePath, line, col,
			fmt.Sprintf("arch-udf-sealed-events: ViewModel exposes %d separate on* event methods. Consider a sealed interface UiEvent to enforce Unidirectional Data Flow (UDF).", len(matches)))}
	}
	return nil
}

// ArchRepositoryImplContractDetector ensures RepositoryImpl implements a Repository interface.
type ArchRepositoryImplContractDetector struct{ rule types.Rule }

func (d *ArchRepositoryImplContractDetector) ID() string { return d.rule.ID }
func (d *ArchRepositoryImplContractDetector) Check(filePath, original, _, stripped string) []types.Finding {
	if !strings.HasSuffix(filePath, "RepositoryImpl.kt") && !strings.Contains(stripped, "RepositoryImpl") {
		return nil
	}
	li := newLineIndex(original)
	var findings []types.Finding
	for _, m := range repoImplClassRegex.FindAllStringSubmatchIndex(stripped, -1) {
		className := stripped[m[2]:m[3]]
		hasSuperType := m[4] != -1 && m[5] != -1 && strings.Contains(stripped[m[4]:m[5]], "Repository")
		if !hasSuperType {
			line, col := li.pos(m[0])
			findings = append(findings, makeFinding(d.rule, filePath, line, col,
				fmt.Sprintf("arch-repository-impl-interface: Class %s must implement a domain Repository interface (DIP contract violation).", className)))
		}
	}
	return findings
}
