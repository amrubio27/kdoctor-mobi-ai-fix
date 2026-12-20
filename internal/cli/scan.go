// kdoctor scan: comando principal. Escanea el proyecto y calcula Health Score.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/scanner"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/mobiai"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/reporter/console"
	htmlrep "github.com/amrubio27/kdoctor-mobi-ai-fix/internal/reporter/html"
	jsonrep "github.com/amrubio27/kdoctor-mobi-ai-fix/internal/reporter/jsonreporter"
	mdrep "github.com/amrubio27/kdoctor-mobi-ai-fix/internal/reporter/markdown"
	sarifrep "github.com/amrubio27/kdoctor-mobi-ai-fix/internal/reporter/sarif"
)

// ErrFailBelow is returned when Health Score falls below --fail-below / config threshold.
var ErrFailBelow = errors.New("health score below fail-below threshold")

// ErrDegradedScan is returned when a quality gate (--fail-below) is enforced on
// a partial scan without --allow-partial.
var ErrDegradedScan = errors.New("cannot enforce --fail-below on a partial scan; fix detekt or pass --allow-partial")

func validateOutputFlags(f *scanFlags) error {
	var formats int
	if f.asJSON {
		formats++
	}
	if f.asSARIF {
		formats++
	}
	if f.asMD {
		formats++
	}
	if formats > 1 {
		return fmt.Errorf("only one output format can be used among --json, --sarif, --md")
	}
	if f.summary && (f.asJSON || f.asSARIF) {
		return fmt.Errorf("--summary cannot be combined with --json or --sarif")
	}
	return nil
}

type scanFlags struct {
	asJSON            bool
	asSARIF           bool
	projectType       string
	preferStandalone  bool
	detektMode        string
	noDownload        bool
	detektBin         string
	projectDir        string
	failBelow         int
	allowPartial      bool
	outputPath        string
	diffRef           string
	baselinePath      string
	mobiai            bool
	mobiaiURL         string
	mobiaiToken       string
	mobiaiFailOnError bool
	asMD              bool
	summary           bool
	verbose           bool
	updateRules       bool
	asHTML            bool
}

func NewScanCmd() *cobra.Command {
	f := &scanFlags{}
	cmd := &cobra.Command{
		Use:   "scan",
		Short: "Scan the project and compute Health Score",
		Long: `kdoctor scan analyzes Kotlin, Android, KMP, and Compose Multiplatform code,
computes a density-normalized Health Score (0-100), and reports prioritized findings.

Default output: minimalist console.
--json            : structured JSON schema v3 (CI / AI agents)
--sarif           : SARIF 2.1.0 (GitHub Code Scanning)
--html            : self-contained interactive HTML report
--md              : legible Markdown report
--summary         : score + top clusters only
--diff <ref>      : only findings in lines changed since git ref
--fail-below <N>  : non-zero exit if score < N (fails on partial scan unless --allow-partial)`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutputFlags(f); err != nil {
				return err
			}
			return runScan(cmd, f)
		},
	}
	cmd.Flags().BoolVar(&f.asJSON, "json", false, "output JSON instead of console")
	cmd.Flags().BoolVar(&f.asSARIF, "sarif", false, "output SARIF 2.1.0 (GitHub Code Scanning)")
	cmd.Flags().StringVar(&f.projectType, "type", "android", "project type: android|kmp|cmp")
	cmd.Flags().BoolVar(&f.preferStandalone, "prefer-standalone", false, "deprecated: standalone is now the default")
	cmd.Flags().StringVar(&f.detektMode, "detekt-mode", "auto", "how to run detekt: auto|standalone|gradle")
	cmd.Flags().BoolVar(&f.noDownload, "no-download", false, "never fetch detekt over the network; use only a cached or explicit binary")
	cmd.Flags().StringVar(&f.detektBin, "detekt-bin", "", "explicit path to detekt binary (overrides PATH lookup)")
	cmd.Flags().StringVar(&f.projectDir, "project-dir", "", "project directory to scan (default: cwd)")
	cmd.Flags().IntVar(&f.failBelow, "fail-below", 0, "non-zero exit code if health score is below this value")
	cmd.Flags().BoolVar(&f.allowPartial, "allow-partial", false, "allow --fail-below to evaluate a partial (degraded) scan")
	cmd.Flags().StringVar(&f.outputPath, "out", "", "write report to file instead of stdout")
	cmd.Flags().StringVar(&f.diffRef, "diff", "", "filter findings to only those added/modified compared to the git reference")
	cmd.Flags().StringVar(&f.baselinePath, "baseline", "", "suppress findings listed in the specified baseline.xml")
	cmd.Flags().BoolVar(&f.mobiai, "mobiai", false, "output findings as JSONL to .mobiai/graph/findings.jsonl")
	cmd.Flags().StringVar(&f.mobiaiURL, "mobiai-url", os.Getenv("KDOCTOR_MOBIAI_URL"), "MobiAI Graph endpoint URL (also env KDOCTOR_MOBIAI_URL)")
	cmd.Flags().StringVar(&f.mobiaiToken, "mobiai-token", os.Getenv("KDOCTOR_MOBIAI_TOKEN"), "MobiAI Graph bearer token (also env KDOCTOR_MOBIAI_TOKEN)")
	cmd.Flags().BoolVar(&f.mobiaiFailOnError, "mobiai-fail-on-error", false, "fail the scan if the MobiAI Graph upload fails")
	cmd.Flags().BoolVar(&f.asMD, "md", false, "generate kdoctor-report.md in the project directory")
	cmd.Flags().BoolVar(&f.asHTML, "html", false, "generate interactive kdoctor-report.html in the project directory")
	cmd.Flags().BoolVar(&f.summary, "summary", false, "show only summary and top clusters")
	cmd.Flags().BoolVar(&f.updateRules, "update-rules", false, "update rules catalog from remote GitHub before scanning")
	cmd.Flags().BoolVar(&f.verbose, "verbose", false, "show detekt output (default hides JVM warnings)")
	return cmd
}

func runScan(cmd *cobra.Command, f *scanFlags) error {
	wd := f.projectDir
	if wd == "" && len(cmd.Flags().Args()) > 0 {
		wd = cmd.Flags().Args()[0]
	}
	if wd == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("getwd: %w", err)
		}
		wd = cwd
	}

	res, err := scanner.Run(context.Background(), scanner.Request{
		ProjectDir:   wd,
		ProjectType:  f.projectType,
		SARIFPath:    filepath.Join(os.TempDir(), "kdoctor-detekt.sarif"),
		ExplicitBin:  f.detektBin,
		DetektMode:   detektModeFromFlags(f.detektMode),
		NoDownload:   f.noDownload,
		Verbose:      f.verbose,
		UpdateRules:  f.updateRules,
		BaselinePath: f.baselinePath,
		DiffRef:      f.diffRef,
		Stderr:       cmd.ErrOrStderr(),
		Stdout:       cmd.OutOrStdout(),
	})
	if err != nil {
		return err
	}
	report := res.Report

	target := cmd.OutOrStdout()
	if f.outputPath != "" {
		f2, err := os.Create(f.outputPath)
		if err != nil {
			return err
		}
		defer func() { _ = f2.Close() }()
		target = f2
	}

	switch {
	case f.asJSON:
		if err := jsonrep.Write(report, target); err != nil {
			return err
		}
	case f.asSARIF:
		if err := sarifrep.Write(report, target); err != nil {
			return err
		}
	case f.asMD:
		if err := renderMarkdown(report, wd, target, f.outputPath, f.summary); err != nil {
			return err
		}
	case f.asHTML:
		htmlTarget := target
		outPath := f.outputPath
		if outPath == "" {
			outPath = filepath.Join(wd, "kdoctor-report.html")
			fHtml, err := os.Create(outPath)
			if err != nil {
				return fmt.Errorf("create html report file: %w", err)
			}
			defer func() { _ = fHtml.Close() }()
			htmlTarget = fHtml
		}
		if err := htmlrep.RenderHTML(report, htmlTarget); err != nil {
			return fmt.Errorf("render html report: %w", err)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "✓ Interactive HTML report generated: %s\n", outPath)
	default:
		hasTty := isTerminal(cmd.OutOrStdout())
		if f.summary {
			console.RenderSummary(report, target, hasTty)
		} else {
			console.RenderReport(report, target, hasTty)
		}
	}

	if f.mobiai || f.mobiaiURL != "" {
		if err := mobiai.Export(context.Background(), wd, report.Findings, f.mobiaiURL, f.mobiaiToken, f.mobiaiFailOnError, cmd.ErrOrStderr()); err != nil {
			return err
		}
	}

	threshold := f.failBelow
	if !cmd.Flags().Changed("fail-below") && res.ConfigExists && res.ConfigErr == nil && res.Config.Score.FailBelowSet {
		threshold = res.Config.Score.FailBelow
		if f.verbose && threshold > 0 {
			fmt.Fprintf(cmd.ErrOrStderr(), "Using score.failBelow=%d from %s\n", threshold, res.ConfigPath)
		}
	}
	if threshold > 0 {
		if report.Degraded && !f.allowPartial {
			fmt.Fprintf(cmd.ErrOrStderr(),
				"\n× Partial scan (%d/%d rules evaluated); refusing to evaluate --fail-below %d. Fix detekt or pass --allow-partial.\n",
				report.RulesEvaluated, report.RulesTotal, threshold)
			return ErrDegradedScan
		}
		if report.HealthScore < threshold {
			fmt.Fprintf(cmd.ErrOrStderr(),
				"\n× Health Score %d < fail-below %d\n",
				report.HealthScore, threshold)
			return ErrFailBelow
		}
	}
	return nil
}

func renderMarkdown(report types.Report, wd string, target io.Writer, outputPath string, summary bool) error {
	write := func(w io.Writer) error {
		if summary {
			return mdrep.WriteSummary(report, w)
		}
		return mdrep.Write(report, w)
	}

	if outputPath != "" {
		if err := write(target); err != nil {
			return fmt.Errorf("write markdown report: %w", err)
		}
		fmt.Fprintf(os.Stdout, "Markdown report written to %s\n", outputPath)
		return nil
	}

	path := filepath.Join(wd, "kdoctor-report.md")
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create markdown report: %w", err)
	}
	defer func() { _ = f.Close() }()
	if err := write(f); err != nil {
		return fmt.Errorf("write markdown report: %w", err)
	}
	fmt.Fprintf(target, "Markdown report written to %s\n", path)
	return nil
}

func isTerminal(w any) bool {
	if w == nil {
		return false
	}
	if f, ok := w.(*os.File); ok {
		info, err := f.Stat()
		if err != nil {
			return false
		}
		return (info.Mode() & os.ModeCharDevice) != 0
	}
	return false
}
