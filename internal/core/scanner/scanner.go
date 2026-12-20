// Package scanner encapsulates the end-to-end kdoctor scan use case so CLI
// commands (`scan`, `fix`) share a single pipeline and report partial/degraded
// coverage honestly.
package scanner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/baseline"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/config"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/detektrunner"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/diff"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/grader"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/pathutil"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/rulemap"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/rules"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/sarif"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

// Request configures a single scan execution.
type Request struct {
	ProjectDir   string
	ProjectType  string
	SARIFPath    string
	ExplicitBin  string
	DetektMode   detektrunner.DetektMode
	NoDownload   bool
	Verbose      bool
	UpdateRules  bool
	BaselinePath string
	DiffRef      string

	// Progress / warnings stream (typically stderr).
	Stderr io.Writer
	// Verbose detekt stdout stream (typically stdout when Verbose is true).
	Stdout io.Writer
}

// Result contains the computed report alongside config/metadata needed by CLI
// quality gates and diagnostics.
type Result struct {
	Report       types.Report
	LoadResult   *rulemap.LoadResult
	Config       config.Config
	ConfigExists bool
	ConfigPath   string
	ConfigErr    error
	DetektPlan   detektrunner.Plan
	Warnings     []string
}

// RuleCoverage splits the live catalog into native Go rules, detekt core rules,
// and compose-rules plugin rules.
func RuleCoverage(catalog []types.Rule) (native, detektCore, composeDetekt int) {
	for _, r := range catalog {
		if r.Status != "live" {
			continue
		}
		switch {
		case r.DetektRule == "":
			native++
		case strings.HasPrefix(r.DetektRule, "Compose:"):
			composeDetekt++
		default:
			detektCore++
		}
	}
	return native, detektCore, composeDetekt
}

// Run executes the complete scan pipeline.
func Run(ctx context.Context, req Request) (Result, error) {
	var res Result
	stderr := req.Stderr
	if stderr == nil {
		stderr = io.Discard
	}
	stdout := req.Stdout
	if stdout == nil {
		stdout = io.Discard
	}

	if req.UpdateRules {
		if _, _, err := rulemap.FetchLatestRules(""); err != nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("failed to update rules from remote: %v", err))
			fmt.Fprintf(stderr, "Warning: failed to update rules from remote: %v\n", err)
		}
	}

	// 1. Load rule catalog (offline-first cascade).
	loadResult, err := rulemap.LoadRulesCascade(req.ProjectDir, "")
	if err != nil {
		return res, fmt.Errorf("load rules: %w", err)
	}
	res.LoadResult = loadResult
	catalog := loadResult.Rules
	if req.Verbose {
		fmt.Fprintf(stdout, "Loaded %d rules from %s (%s)\n", len(catalog), loadResult.Source, loadResult.Path)
	}

	nativeCount, detektCoreCount, composeDetektCount := RuleCoverage(catalog)
	rulesTotal := nativeCount + detektCoreCount + composeDetektCount

	// 2. Run detekt phase (fail-soft, but records exact coverage loss).
	sarifPath := req.SARIFPath
	if sarifPath == "" {
		sarifPath = filepath.Join(os.TempDir(), "kdoctor-detekt.sarif")
	}
	detektOutcome := runDetektPhase(ctx, req, sarifPath, stderr, stdout)
	res.DetektPlan = detektOutcome.Plan
	res.Warnings = append(res.Warnings, detektOutcome.Warnings...)

	rulesEvaluated := rulesTotal
	var degraded bool
	var degradedReason string
	switch {
	case detektOutcome.Degraded:
		degraded = true
		degradedReason = detektOutcome.Reason
		rulesEvaluated = nativeCount
		fmt.Fprintf(stderr, "\nPartial scan: %d of %d active rules evaluated (%d need detekt).\n",
			rulesEvaluated, rulesTotal, detektCoreCount+composeDetektCount)
		fmt.Fprintf(stderr, "Reason: %s\n\n", degradedReason)
	case !detektOutcome.ComposePluginLoaded && composeDetektCount > 0:
		degraded = true
		degradedReason = fmt.Sprintf("compose-rules plugin unavailable: %v", detektOutcome.ComposePluginErr)
		rulesEvaluated = nativeCount + detektCoreCount
		fmt.Fprintf(stderr, "\nPartial scan: %d of %d active rules evaluated (%d need compose-rules plugin).\n",
			rulesEvaluated, rulesTotal, composeDetektCount)
		fmt.Fprintf(stderr, "Reason: %s\n\n", degradedReason)
	}

	raw := detektOutcome.Findings

	// 3. Run native Go detectors.
	nativeFindings, err := rules.RunRegexDetectors(req.ProjectDir, catalog)
	if err != nil {
		return res, fmt.Errorf("run native rules: %w", err)
	}
	raw = append(raw, nativeFindings...)

	// 4. Map rule IDs and normalize file paths.
	idx := rulemap.BuildIndex(catalog)
	mapped := idx.Map(raw)
	for i := range mapped {
		mapped[i].File = pathutil.RelativeToProject(mapped[i].File, req.ProjectDir)
	}

	// 5. Apply kdoctor.config.yaml overrides and excludes.
	configPath := filepath.Join(req.ProjectDir, "kdoctor.config.yaml")
	_, statErr := os.Stat(configPath)
	configExists := statErr == nil
	cfg, cfgErr := config.Load(configPath)
	res.ConfigPath = configPath
	res.ConfigExists = configExists
	res.Config = cfg
	res.ConfigErr = cfgErr
	switch {
	case cfgErr == nil:
		mapped = rulemap.ApplyOverrides(mapped, cfg.Excludes, cfg.Rules)
	case !os.IsNotExist(cfgErr):
		msg := fmt.Sprintf("%s could not be read (%v); rule overrides and excludes were NOT applied.", configPath, cfgErr)
		res.Warnings = append(res.Warnings, msg)
		fmt.Fprintf(stderr, "Warning: %s\n", msg)
	}

	// 6. Baseline suppression.
	if req.BaselinePath != "" {
		baselineIDs, err := baseline.LoadBaseline(req.BaselinePath)
		if err != nil {
			return res, fmt.Errorf("load baseline: %w", err)
		}
		var filtered []types.Finding
		for _, finding := range mapped {
			if !baseline.IsSuppressedWithRoot(finding, baselineIDs, req.ProjectDir) {
				filtered = append(filtered, finding)
			}
		}
		mapped = filtered
	}

	// 7. Git diff filtering.
	if req.DiffRef != "" {
		baseRef, err := diff.GetMergeBase(req.DiffRef, req.ProjectDir)
		if err != nil {
			return res, fmt.Errorf("diff merge-base: %w", err)
		}
		diffMap, err := diff.GetLineDiff(baseRef, req.ProjectDir)
		if err != nil {
			return res, fmt.Errorf("diff line ranges: %w", err)
		}
		projectRootForFilter := req.ProjectDir
		if gitRoot, gitErr := diff.GetGitRoot(req.ProjectDir); gitErr == nil {
			projectRootForFilter = gitRoot
		} else {
			msg := fmt.Sprintf("could not detect git root (--project-dir=%s): %v; falling back to --project-dir for diff-path normalization.", req.ProjectDir, gitErr)
			res.Warnings = append(res.Warnings, msg)
			fmt.Fprintf(stderr, "warning: %s\n", msg)
		}
		mapped = diff.FilterFindingsByDiffWithRoot(mapped, diffMap, projectRootForFilter)
	}

	// 8. Calculate density-normalized Health Score.
	totalLines := grader.CountKotlinLines(req.ProjectDir)
	score, sum := grader.ScoreWithKLOC(mapped, totalLines)
	res.Report = types.Report{
		SchemaVersion:  types.SchemaVersion,
		ProjectType:    req.ProjectType,
		HealthScore:    score,
		Degraded:       degraded,
		DegradedReason: degradedReason,
		RulesEvaluated: rulesEvaluated,
		RulesTotal:     rulesTotal,
		Summary:        sum,
		Findings:       mapped,
	}
	return res, nil
}

type detektOutcome struct {
	Plan                detektrunner.Plan
	Findings            []types.Finding
	Degraded            bool
	Reason              string
	ComposePluginLoaded bool
	ComposePluginErr    error
	Warnings            []string
}

func runDetektPhase(ctx context.Context, req Request, sarifPath string, stderr, stdout io.Writer) detektOutcome {
	plan, err := detektrunner.Resolve(ctx, detektrunner.ResolveOptions{
		ProjectDir:  req.ProjectDir,
		ExplicitBin: req.ExplicitBin,
		Mode:        req.DetektMode,
		NoDownload:  req.NoDownload,
		Progress:    stderr,
	})
	if err != nil {
		return detektOutcome{Plan: plan, Degraded: true, Reason: err.Error()}
	}
	if req.Verbose && !plan.Degraded {
		fmt.Fprintf(stdout, "[kdoctor] detekt strategy: %s -- %s\n", plan.Mode, plan.Reason)
	}
	if plan.Degraded {
		return detektOutcome{Plan: plan, Degraded: true, Reason: plan.Reason}
	}

	detektOut := io.Discard
	if req.Verbose {
		detektOut = stdout
	}

	runRes, err := detektrunner.Run(ctx, detektrunner.Options{
		ProjectDir:     req.ProjectDir,
		SARIFOutput:    sarifPath,
		UseStandalone:  plan.Mode == detektrunner.ModeStandalone,
		StandalonePath: plan.BinPath,
		JavaPath:       plan.JavaPath,
		Stdout:         detektOut,
		NoDownload:     req.NoDownload,
		Progress:       stderr,
	})
	var warnings []string
	var rejected detektrunner.ErrProjectConfigRejected
	if errors.As(err, &rejected) {
		fmt.Fprintf(stderr, "Warning: %s\n", rejected.Error())
		warnings = append(warnings, rejected.Error())
		err = nil
	}
	if err != nil {
		if plan.Source == "PATH" {
			if outcome, ok := retryWithProvisionedJar(ctx, req, sarifPath, stderr, stdout, err); ok {
				outcome.Warnings = append(warnings, outcome.Warnings...)
				return outcome
			}
		}
		return detektOutcome{
			Plan:     plan,
			Degraded: true,
			Reason:   fmt.Sprintf("detekt was found (%s) but failed to run: %v", plan.Source, err),
			Warnings: warnings,
		}
	}

	file, err := os.Open(sarifPath)
	if err != nil {
		return detektOutcome{
			Plan:     plan,
			Degraded: true,
			Reason:   fmt.Sprintf("detekt ran but produced no SARIF report: %v", err),
			Warnings: warnings,
		}
	}
	defer func() { _ = file.Close() }()

	parsed, err := sarif.Parse(file)
	if err != nil {
		return detektOutcome{
			Plan:     plan,
			Degraded: true,
			Reason:   fmt.Sprintf("detekt produced a SARIF report that could not be parsed: %v", err),
			Warnings: warnings,
		}
	}
	return detektOutcome{
		Plan:                plan,
		Findings:            parsed,
		ComposePluginLoaded: runRes.ComposePluginLoaded,
		ComposePluginErr:    runRes.ComposePluginErr,
		Warnings:            append(warnings, runRes.Warnings...),
	}
}

func retryWithProvisionedJar(ctx context.Context, req Request, sarifPath string, stderr, stdout io.Writer, origErr error) (detektOutcome, bool) {
	plan, err := detektrunner.Resolve(ctx, detektrunner.ResolveOptions{
		ProjectDir: req.ProjectDir,
		Mode:       req.DetektMode,
		NoDownload: req.NoDownload,
		SkipPATH:   true,
		Progress:   stderr,
	})
	if err != nil || plan.Degraded {
		return detektOutcome{}, false
	}

	fmt.Fprintf(stderr, "Note: the detekt on PATH failed (%v); retrying with %s.\n", origErr, plan.Source)

	detektOut := io.Discard
	if req.Verbose {
		detektOut = stdout
	}
	runRes, err := detektrunner.Run(ctx, detektrunner.Options{
		ProjectDir:     req.ProjectDir,
		SARIFOutput:    sarifPath,
		UseStandalone:  plan.Mode == detektrunner.ModeStandalone,
		StandalonePath: plan.BinPath,
		JavaPath:       plan.JavaPath,
		Stdout:         detektOut,
		NoDownload:     req.NoDownload,
		Progress:       stderr,
	})
	if err != nil {
		return detektOutcome{}, false
	}

	file, err := os.Open(sarifPath)
	if err != nil {
		return detektOutcome{}, false
	}
	defer func() { _ = file.Close() }()
	parsed, err := sarif.Parse(file)
	if err != nil {
		return detektOutcome{}, false
	}
	return detektOutcome{
		Plan:                plan,
		Findings:            parsed,
		ComposePluginLoaded: runRes.ComposePluginLoaded,
		ComposePluginErr:    runRes.ComposePluginErr,
		Warnings:            runRes.Warnings,
	}, true
}
