---
name: kdoctor
description: "Use when the user wants to audit, review or measure the health of an Android / Kotlin Multiplatform / Compose Multiplatform codebase: Health Score 0-100, antipatterns in Compose, KMP commonMain, coroutines, lifecycle, memory, accessibility, architecture and security, with file:line findings. Standalone Go CLI with optional MobiAI integration."
license: MIT
compatibility: [claude-code, cursor, copilot, codex, gemini]
platforms: [android, kmp]
---

# kdoctor — Standalone Android / KMP / Compose health audit

Static analysis CLI (single Go binary) producing a **reproducible Health Score (0-100)**, honest coverage metadata, and **findings with file, line and column**. Works completely standalone; optionally integrates with MobiAI Graph.

## Pre-flight

Check **once** per conversation:

1. Verify `kdoctor` is on PATH (`kdoctor --version`).
2. If not installed, suggest once without running it:
   - Windows: `irm https://raw.githubusercontent.com/amrubio27/kdoctor-mobi-ai-fix/main/install.ps1 | iex`
   - macOS/Linux: `curl -fsSL https://raw.githubusercontent.com/amrubio27/kdoctor-mobi-ai-fix/main/install.sh | sh`
3. First scan downloads `detekt` (~50 MB) into `~/.kdoctor/tools/` and needs **JDK 11-21**. The 31 native Go detectors run without a JVM. Run `kdoctor doctor` to diagnose setup.

## Commands

```bash
kdoctor scan                      # minimalist console report
kdoctor scan --json               # structured JSON schema v3 (for agents)
kdoctor scan --summary            # score + top clusters
kdoctor scan --diff main          # only findings on changed lines vs main
kdoctor scan --html               # self-contained HTML report (light/dark)
kdoctor scan --md                 # Markdown report
kdoctor scan --sarif              # SARIF 2.1.0 (GitHub Code Scanning)
kdoctor scan --fail-below 80      # fails if score < 80 OR scan is partial
kdoctor scan --allow-partial      # allow --fail-below on a degraded scan
kdoctor fix --json                # remediation plan (exact replaceFrom..replaceTo)
kdoctor fix --validate Foo.kt     # structural delimiter sanity check after edits
kdoctor doctor                    # Java, detekt, Gradle, and rule coverage
```

## Interpreting partial scans

If `degraded: true` (JSON) or `! Partial scan` (console/stderr), report the missing coverage (`rulesEvaluated`/`rulesTotal` and `degradedReason`) clearly to the user. Never claim a project is clean after a partial scan.

## Recommended flow

1. Run `kdoctor scan --diff main --json` (or `kdoctor scan --json` for a full audit).
2. Group findings by severity and cluster; lead with `security`, `kmp`, `lifecycle`, `memory`, and `architecture`.
3. Apply fixes (kdoctor never edits source files), verify with `kdoctor fix --validate <files>`, then re-scan and report the score delta.

## Optional MobiAI integration

If MobiAI Graph is installed, narrow scope first with `mobiai graph context "audit module app"` and optionally export findings with `kdoctor scan --mobiai --json`.

## MCP server

`kdoctor-mcp` exposes `kdoctor_scan`, `kdoctor_rules`, `kdoctor_init`, `kdoctor_doctor`, and `kdoctor_fix_suggest` over stdio (`KDOCTOR_BIN` points at `kdoctor`).
