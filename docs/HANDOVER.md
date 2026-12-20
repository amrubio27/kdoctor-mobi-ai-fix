# kdoctor — Handover Document

> Single-page onboarding reference for humans and AI agents working on `kdoctor`.

## 1. Overview

**kdoctor** is a standalone Go CLI inspired by `react-doctor` for auditing Kotlin, Android, Kotlin Multiplatform (KMP), and Compose Multiplatform (CMP) projects.

- **Single Go binary** (`cmd/kdoctor`) + stdio MCP server (`cmd/kdoctor-mcp`) + portable `SKILL.md`.
- **Zero LLM calls** — emits structured remediation plans (`kdoctor fix --json`) for the caller's agent.
- **117 rules catalogued, 75 live**:
  - 31 native Go detectors (parallel scanner, zero JVM required)
  - 23 detekt core rules
  - 21 `io.nlopez.compose.rules` plugin rules
- **Optional MobiAI integration** via `kdoctor scan --mobiai` (writes `.mobiai/graph/findings.jsonl`).

## 2. Architecture

```
cmd/
  kdoctor/            # Cobra entrypoint (version injected via -ldflags)
  kdoctor-mcp/        # stdio JSON-RPC 2.0 MCP server
internal/
  cli/                # scan, fix, init, doctor, rules
  core/
    scanner/          # Shared scan pipeline use case (used by scan & fix)
    rules/            # Modular native detector engine (lexer, registry, scanner, detectors_*)
    detektrunner/     # Resolve (explicit > env > gradle > PATH > cache/download) + Run + provision
    toolchain/        # JDK 11-21 discovery with probe timeouts
    rulemap/          # Offline-first catalog cascade (go:embed fallback) + mapping + detekt 2.x aliases
    grader/           # Density-normalized Health Score (0-100)
    baseline/ diff/ config/ pathutil/ sarif/ types/
  aifixer/            # patchguard, qualityprompt, remediation
  mobiai/             # Optional MobiAI Graph exporter & HTTP client
  reporter/           # console, html (self-contained), jsonreporter, markdown, sarif
scripts/
  genschema/          # Canonical rule catalog -> rules/metadata.json
  evalprojects/       # End-to-end fixture smoke tests
dashboard/            # React + Vite + Tailwind report viewer
docs/website/         # Minimalist static landing page
```

## 3. Key Invariants

1. **Honest partial scans**: Whenever detekt or compose-rules fails, `types.Report` sets `degraded: true`, `degradedReason`, `rulesEvaluated`, and `rulesTotal`. Console/Markdown/HTML never claim a project is clean on a partial scan, and `--fail-below` returns `ErrDegradedScan` unless `--allow-partial` is passed.
2. **Override precedence**: `--detekt-bin` > `KDOCTOR_DETEKT_JAR` > `--detekt-mode=gradle` > `PATH` > cache/download.
3. **Rule catalog source of truth**: Edit `scripts/genschema/main.go`, run `go run ./scripts/genschema -out rules/metadata.json`, and copy to `internal/core/rulemap/metadata.json`. `TestLiveRulesHaveDetektMapping` verifies native rules dynamically against `rules.RegisteredIDs()`.
4. **detekt 1.23.8 + compose-rules 0.4.22 default pins**: `0.4.23–0.4.28` require Kotlin stdlib 2.2.0 (`SpillingKt` error on detekt 1.23.8) and renamed `common` → `common-detekt`. Opt-in detekt 2.x (`KDOCTOR_DETEKT_VERSION=2.x`) uses `dev.detekt` Maven coordinates and `common-detekt` automatically.

## 4. Validation Checklist

```bash
gofmt -l .
go vet ./...
go test -race -count=1 ./...
go build -o kdoctor.exe ./cmd/kdoctor
go build -o kdoctor-mcp.exe ./cmd/kdoctor-mcp
go build ./...
```

Do not commit compiled binaries (`*.exe`) or hardcode personal machine paths.
