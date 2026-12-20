package mobiai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

// Export writes findings to <projectDir>/.mobiai/graph/findings.jsonl and, when
// url is non-empty, POSTs flattened annotations to the MobiAI Graph endpoint.
func Export(ctx context.Context, projectDir string, findings []types.Finding, url, token string, failOnError bool, warn io.Writer) error {
	mobiaiDir := filepath.Join(projectDir, ".mobiai", "graph")
	if err := os.MkdirAll(mobiaiDir, 0o755); err != nil {
		return fmt.Errorf("create mobiai dir: %w", err)
	}
	mobiaiFile := filepath.Join(mobiaiDir, "findings.jsonl")
	fOut, err := os.Create(mobiaiFile)
	if err != nil {
		return fmt.Errorf("create mobiai output file: %w", err)
	}
	defer func() { _ = fOut.Close() }()

	enc := json.NewEncoder(fOut)
	for _, finding := range findings {
		if err := enc.Encode(finding); err != nil {
			return fmt.Errorf("encode finding for mobiai: %w", err)
		}
	}

	if url != "" {
		c := New(url, token)
		if err := c.UploadFindings(ctx, projectDir, findings); err != nil {
			if failOnError {
				return fmt.Errorf("mobiai upload: %w", err)
			}
			if warn != nil {
				fmt.Fprintf(warn, "warning: mobiai upload failed: %v\n", err)
			}
		}
	}
	return nil
}
