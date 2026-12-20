package rulemap

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

// Index es un índice in-memory construido desde []types.Rule.
// Permite lookup O(1) por DetektRule o ID. Sólo reglas "live" se indexan.
type Index struct {
	byDetekt map[string]types.Rule
	byID     map[string]types.Rule
}

// BuildIndex construye el índice a partir del catálogo.
// Reglas con status != "live" se omiten del índice.
func BuildIndex(rules []types.Rule) *Index {
	idx := &Index{
		byDetekt: make(map[string]types.Rule),
		byID:     make(map[string]types.Rule),
	}
	for _, r := range rules {
		if r.Status != "live" {
			continue
		}
		idx.byID[r.ID] = r
		if r.DetektRule != "" {
			idx.byDetekt[r.DetektRule] = r
		}
	}
	return idx
}

// Map enriquece cada Finding con id/cluster/severity/fixHint del catálogo.
// Devuelve una NUEVA lista; el input queda intacto. Las reglas sin matchear
// quedan con id="unmapped:<orig>" y cluster="unknown".
//
// Detekt 1.23.x SARIF outputs qualified ruleIds como "detekt.complexity.TooManyFunctions".
// El catálogo solo guarda el nombre corto ("TooManyFunctions"). Normalizamos
// queryID quitando cualquier prefijo "<vendor>.<ruleset>." antes del lookup.
// Si no se encuentra por DetektRule, intentamos buscar por ID nativo directamente.
func (idx *Index) Map(findings []types.Finding) []types.Finding {
	out := make([]types.Finding, 0, len(findings))
	for _, f := range findings {
		queryID := normalizeDetektRuleID(f.Rule)

		var matched bool
		var r types.Rule

		if rule, ok := idx.byDetekt[queryID]; ok {
			r = rule
			matched = true
		} else if alias := detektRuleAlias(queryID); alias != "" {
			if rule, ok := idx.byDetekt[alias]; ok {
				r = rule
				matched = true
			}
		}
		if !matched {
			if rule, ok := idx.byID[queryID]; ok {
				r = rule
				matched = true
			}
		}

		if matched {
			f.ID = r.ID
			f.Cluster = r.Cluster
			f.Severity = r.Severity
			f.FixHint = r.FixHint
			if f.Severity == "" && r.Severity != "" {
				f.Severity = r.Severity
			}
		} else {
			f.ID = "unmapped:" + f.Rule
			f.Cluster = "unknown"
			if f.Severity == "" {
				f.Severity = types.SeverityInfo
			}
		}
		out = append(out, f)
	}
	// orden estable (file, line, col) — útil para reporter.
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		if out[i].Line != out[j].Line {
			return out[i].Line < out[j].Line
		}
		return out[i].Column < out[j].Column
	})
	return out
}

// ApplyOverrides aplica la configuración del equipo (kdoctor.config.yaml).
// - Si f.File hace match con algún patrón de cfg.Excludes, se descarta.
// - Si cfg.Rules tiene un override para f.ID o f.Cluster, se aplica.
// - Si la severidad resultante es "off", "disabled" o "none", se descarta.
// Requiere importar filepath y config.
func ApplyOverrides(findings []types.Finding, excludes []string, overrides map[string]string) []types.Finding {
	if len(excludes) == 0 && len(overrides) == 0 {
		return findings
	}

	var out []types.Finding
	for _, f := range findings {
		// 1. Excludes
		excluded := false
		for _, pattern := range excludes {
			match, err := filepath.Match(pattern, f.File)
			// filepath.Match sólo funciona con un directorio o nombre base si no hay slashes.
			// Para globs más robustos se usaría filepath.Match recursivo o strings.Contains,
			// pero para Fase 1 asumiremos que pueden usar strings.Contains o filepath.Match
			if err == nil && match {
				excluded = true
				break
			}
			// Fallback manual para globs tipo "**/*"
			if strings.Contains(pattern, "**") {
				if strings.Contains(f.File, strings.ReplaceAll(pattern, "**", "")) {
					excluded = true
					break
				}
			}
		}
		if excluded {
			continue
		}

		// 2. Severity Overrides
		effectiveSeverity := string(f.Severity)

		// Rule-level override wins over Cluster-level
		if sev, ok := overrides[f.ID]; ok {
			effectiveSeverity = sev
		} else if sev, ok := overrides[f.Cluster]; ok {
			effectiveSeverity = sev
		}

		// 3. Drop "off"
		lowerSev := strings.ToLower(effectiveSeverity)
		if lowerSev == "off" || lowerSev == "disabled" || lowerSev == "none" {
			continue
		}

		f.Severity = types.Severity(effectiveSeverity)
		out = append(out, f)
	}
	return out
}

// detektRuleAlias maps renamed detekt 2.x (and 1.x singular/plural) rule names
// to the catalog's canonical DetektRule key.
func detektRuleAlias(rule string) string {
	switch rule {
	case "UnusedImport":
		return "UnusedImports"
	case "UnusedImports":
		return "UnusedImport"
	case "UnusedPrivateFunction", "UnusedVariable", "UnusedPrivateProperty":
		return "UnusedPrivateMember"
	case "DocumentationOverPrivateFunction":
		return "CommentOverPrivateFunction"
	default:
		return ""
	}
}

// Len devuelve el número de reglas indexadas (para diagnóstico).
func (idx *Index) Len() int { return len(idx.byID) }

// normalizeDetektRuleID turns a SARIF ruleId emitted by detekt into the key
// used in the kdoctar catalog DetektRule field.
//
// Core rules arrive as "detekt.complexity.LongMethod", so the last segment is
// the rule name. Rules contributed by a plugin arrive as
// "detekt.Compose.ModifierMissing", where the ruleset matters: the catalog
// spells those "Compose:ModifierMissing". Stripping to the last segment alone
// silently unmapped every Compose rule.
func normalizeDetektRuleID(rule string) string {
	parts := strings.Split(rule, ".")
	if len(parts) >= 3 && parts[0] == "detekt" {
		ruleset := parts[len(parts)-2]
		name := parts[len(parts)-1]
		// A ruleset in PascalCase is a plugin namespace (Compose); detekt own
		// rulesets are lower-case or kebab-case (style, potential-bugs).
		if ruleset != "" && ruleset[0] >= 'A' && ruleset[0] <= 'Z' {
			return ruleset + ":" + name
		}
		return name
	}
	if lastDot := strings.LastIndex(rule, "."); lastDot != -1 {
		return rule[lastDot+1:]
	}
	return rule
}
