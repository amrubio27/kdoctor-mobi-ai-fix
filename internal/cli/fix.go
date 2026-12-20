package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/aifixer/patchguard"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/aifixer/remediation"
	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/scanner"
)

// NewFixCmd builds the `fix` command.
func NewFixCmd() *cobra.Command {
	var ai bool
	var mode string
	var preferStandalone bool
	var projectDir string
	var detektBin string
	var contextLines int
	var detektMode string
	var noDownload bool
	var asJSON bool
	var validate bool

	cmd := &cobra.Command{
		Use:   "fix",
		Short: "Emit a remediation plan for the findings (for an agent to apply)",
		Long: "Scan the project and emit a remediation plan: for every finding, the " +
			"source window around it, the rule, the fix hint and the exact line range to " +
			"replace.\n\nkdoctor does not call a language model and never edits your " +
			"source files.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if ai {
				fmt.Fprintln(cmd.ErrOrStderr(), "Note: --ai is deprecated and ignored. kdoctor emits a remediation plan for your agent instead of calling a model itself.")
			}
			if mode == "auto" || mode == "interactive" {
				fmt.Fprintf(cmd.ErrOrStderr(), "Note: --mode=%s is deprecated and ignored. kdoctor no longer edits source files; apply the plan yourself and validate it with `kdoctor fix --validate`.\n", mode)
			}

			wd := projectDir
			if wd == "" {
				wd, _ = os.Getwd()
			}
			out := cmd.OutOrStdout()

			if validate {
				return runValidate(cmd, wd, args)
			}

			fmt.Fprintln(cmd.ErrOrStderr(), "Scanning project for issues...")
			res, err := scanner.Run(context.Background(), scanner.Request{
				ProjectDir:  wd,
				SARIFPath:   filepath.Join(os.TempDir(), "kdoctor-detekt-fix.sarif"),
				ExplicitBin: detektBin,
				DetektMode:  detektModeFromFlags(detektMode),
				NoDownload:  noDownload,
				Stderr:      cmd.ErrOrStderr(),
				Stdout:      out,
			})
			if err != nil {
				return err
			}
			mapped := res.Report.Findings
			score := res.Report.HealthScore

			if len(mapped) == 0 {
				if res.Report.Degraded {
					fmt.Fprintf(cmd.ErrOrStderr(), "No issues found in %d evaluated rules (%d skipped — partial scan).\n",
						res.Report.RulesEvaluated, res.Report.RulesTotal-res.Report.RulesEvaluated)
					return nil
				}
				fmt.Fprintln(cmd.ErrOrStderr(), "No issues found to fix.")
				return nil
			}

			fmt.Fprintf(cmd.ErrOrStderr(), "Found %d issue(s).\n", len(mapped))

			read := func(rel string) (string, error) {
				path := rel
				if !filepath.IsAbs(path) {
					path = filepath.Join(wd, rel)
				}
				b, err := os.ReadFile(path)
				return string(b), err
			}

			plan, skipped := remediation.Build(wd, score, mapped, contextLines, read)
			for _, f := range skipped {
				fmt.Fprintf(cmd.ErrOrStderr(), "Warning: could not read %s; its findings were left out of the plan.\n", f)
			}

			if asJSON {
				return remediation.WriteJSON(plan, out)
			}

			fixesFile := filepath.Join(wd, "fixes.md")
			f, err := os.Create(fixesFile)
			if err != nil {
				return fmt.Errorf("create %s: %w", fixesFile, err)
			}
			defer func() { _ = f.Close() }()
			if err := remediation.WriteMarkdown(plan, f); err != nil {
				return fmt.Errorf("write %s: %w", fixesFile, err)
			}

			fmt.Fprintf(out, "Remediation plan for %d finding(s) written to %s\n", len(plan.Items), fixesFile)
			fmt.Fprintf(out, "Health Score: %d/100\n", score)
			return nil
		},
	}

	cmd.Flags().BoolVar(&ai, "ai", false, "deprecated: ignored, kdoctor no longer calls a model")
	cmd.Flags().StringVar(&mode, "mode", "suggest", "deprecated: ignored, kdoctor never writes to source files")
	cmd.Flags().BoolVar(&preferStandalone, "prefer-standalone", false, "deprecated: standalone is now the default")
	cmd.Flags().StringVar(&projectDir, "project-dir", "", "project directory to fix (default: cwd)")
	cmd.Flags().StringVar(&detektBin, "detekt-bin", "", "explicit path to detekt binary")
	cmd.Flags().StringVar(&detektMode, "detekt-mode", "auto", "how to run detekt: auto|standalone|gradle")
	cmd.Flags().BoolVar(&noDownload, "no-download", false, "never fetch detekt over the network")
	cmd.Flags().BoolVar(&asJSON, "json", false, "emit the remediation plan as JSON on stdout (for agents and the MCP server)")
	cmd.Flags().BoolVar(&validate, "validate", false, "check that the given Kotlin files still parse (run this after applying a plan)")
	cmd.Flags().IntVar(&contextLines, "context-lines", 10, "source lines of context to include around each finding (0 or negative falls back to 10)")

	return cmd
}

func runValidate(cmd *cobra.Command, wd string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("--validate needs at least one file, e.g. kdoctor fix --validate src/Foo.kt")
	}
	out := cmd.OutOrStdout()
	var failed int
	for _, rel := range args {
		path := rel
		if !filepath.IsAbs(path) {
			path = filepath.Join(wd, rel)
		}
		src, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "%s: %v\n", rel, err)
			failed++
			continue
		}
		if err := patchguard.Validate(string(src)); err != nil {
			fmt.Fprintf(out, "FAIL %s: %v\n", rel, err)
			failed++
			continue
		}
		fmt.Fprintf(out, "ok   %s\n", rel)
	}
	if failed > 0 {
		return fmt.Errorf("%d file(s) failed validation", failed)
	}
	return nil
}
