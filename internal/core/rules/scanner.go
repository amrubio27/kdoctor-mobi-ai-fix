package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

type activeDetector struct {
	det  Detector
	rule types.Rule
}

// RunRegexDetectors walks projectDir, finds Kotlin files, runs all registered
// native detectors whose catalog status is "live", and returns findings in a
// deterministic order.
func RunRegexDetectors(projectDir string, rules []types.Rule) ([]types.Finding, error) {
	var active []activeDetector
	for _, r := range rules {
		if r.Status != "live" {
			continue
		}
		factory, ok := detectorRegistry[r.ID]
		if !ok {
			continue
		}
		active = append(active, activeDetector{det: factory(r), rule: r})
	}
	if len(active) == 0 {
		return nil, nil
	}

	files, err := findKotlinFiles(projectDir)
	if err != nil {
		return nil, fmt.Errorf("find Kotlin files: %w", err)
	}
	if len(files) == 0 {
		return nil, nil
	}

	findings := scanFiles(projectDir, files, active)
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		if findings[i].Column != findings[j].Column {
			return findings[i].Column < findings[j].Column
		}
		return findings[i].ID < findings[j].ID
	})
	return findings, nil
}

func scanFiles(projectDir string, files []string, active []activeDetector) []types.Finding {
	scanOne := func(file string) []types.Finding {
		absPath := filepath.Join(projectDir, file)
		data, err := os.ReadFile(absPath)
		if err != nil {
			return nil
		}
		content := string(data)
		commentStripped := stripComments(content)
		commentAndStringStripped := stripCommentsAndStrings(content)
		isTest := isTestSource(file)

		var out []types.Finding
		for _, ad := range active {
			if isTest && !appliesToTestSources(ad.rule) {
				continue
			}
			out = append(out, ad.det.Check(file, content, commentStripped, commentAndStringStripped)...)
		}
		return out
	}

	if len(files) <= 4 {
		var findings []types.Finding
		for _, f := range files {
			findings = append(findings, scanOne(f)...)
		}
		return findings
	}

	workers := runtime.NumCPU()
	if workers < 2 {
		workers = 2
	}
	if workers > len(files) {
		workers = len(files)
	}

	jobs := make(chan string, len(files))
	for _, f := range files {
		jobs <- f
	}
	close(jobs)

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		findings []types.Finding
	)
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			var local []types.Finding
			for f := range jobs {
				local = append(local, scanOne(f)...)
			}
			if len(local) > 0 {
				mu.Lock()
				findings = append(findings, local...)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return findings
}

func findKotlinFiles(projectDir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(projectDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if isIgnoredDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(path)
		if ext == ".kt" || ext == ".kts" {
			rel, err := filepath.Rel(projectDir, path)
			if err != nil {
				files = append(files, path)
			} else {
				files = append(files, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	return files, err
}

func isIgnoredDir(name string) bool {
	switch name {
	case "build", ".gradle", ".git", "bin", "out", "kspCaches", ".gemini", ".freebuff", "node_modules", "dist":
		return true
	}
	return false
}
