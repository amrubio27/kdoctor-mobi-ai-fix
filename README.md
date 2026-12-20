# kdoctor

**Auditoría de salud de código standalone para Android, Kotlin Multiplatform y Compose Multiplatform.**

Inspirado en `react-doctor`: binario único en Go, cero tokens de LLM por escaneo, nota de 0 a 100 normalizada por KLOC y hallazgos con fichero, línea, columna y pista de arreglo. Funciona de forma **totalmente independiente** en CLI, CI, servidor MCP o como Skill; incluye integración opcional con [MobiAI](https://github.com/ArisGuimera/MobiAI-Core).

```
Health Score: 85/100  ████████░░  Good
cmp · 75/75 rules
2 errors  ·  12 warnings  ·  34 info  ·  48 total

[kmp] 1 issues
  err  kmp-platform-api-leak  shared/src/commonMain/kotlin/Net.kt:4:1
       Platform-specific import 'java.io.' inside commonMain breaks KMP targets.
       → Remove Android/JVM-only imports from commonMain. Use expect/actual or multiplatform libraries.
```

---

## Instalación

**Windows (PowerShell)**
```powershell
irm https://raw.githubusercontent.com/amrubio27/kdoctor-mobi-ai-fix/main/install.ps1 | iex
```

**macOS / Linux**
```bash
curl -fsSL https://raw.githubusercontent.com/amrubio27/kdoctor-mobi-ai-fix/main/install.sh | sh
```

**Desde el código** (Go 1.23+)
```bash
go install github.com/amrubio27/kdoctor-mobi-ai-fix/cmd/kdoctor@latest
```

Hay binarios para Windows, macOS (Intel y Apple Silicon) y Linux (x86-64 y ARM64) en [Releases](https://github.com/amrubio27/kdoctor-mobi-ai-fix/releases), con `sha256sums.txt`.

### Requisitos

Un **JDK 11–21** para ejecutar `detekt` (los 31 detectores nativos en Go funcionan sin JVM).

kdoctor descarga y verifica por SHA-256 `detekt` **1.23.8** y `compose-rules` **0.4.22** en `~/.kdoctor/tools/` en el primer escaneo. También soporta **detekt 2.x** y **compose-rules ≥ 0.4.23** (`common-detekt`) de forma *opt-in*.

```bash
kdoctor doctor              # Qué podrá evaluar el próximo escaneo, y por qué
kdoctor doctor --provision  # Pre-descargar detekt y compose-rules
```

---

## Uso

```bash
cd tu-proyecto
kdoctor scan
```

| comando | qué hace |
|---|---|
| `kdoctor scan` | Analiza y puntúa |
| `kdoctor doctor` | Diagnostica JDK, detekt, Gradle y cobertura de reglas |
| `kdoctor fix` | Emite un plan de remediación para tu agente (sin llamar a ningún LLM) |
| `kdoctor init` | Genera `kdoctor.config.yaml`, `detekt.yml` y guía de agente |
| `kdoctor rules` | Lista o actualiza el catálogo de reglas |

### Formatos de salida

```bash
kdoctor scan --summary   # score + top clusters prioritarios
kdoctor scan --json      # JSON schema v3 (incluye degraded, rulesEvaluated, rulesTotal)
kdoctor scan --html      # informe HTML autocontenido (tema oscuro/claro, búsqueda y filtros)
kdoctor scan --md        # informe Markdown con aviso si el escaneo fue parcial
kdoctor scan --sarif     # SARIF 2.1.0 para GitHub Code Scanning
```

### Escaneo parcial honesto y CI

Si `detekt` o `compose-rules` no pueden ejecutarse, kdoctor marca el reporte como **`degraded: true`** con `rulesEvaluated` y `rulesTotal`, y **nunca** imprime `✓ No issues found.`.

En CI, `--fail-below` falla con código distinto de cero ante un escaneo parcial salvo que pases explícitamente `--allow-partial`:

```bash
kdoctor scan --json --fail-below 80                 # falla si score < 80 o si el scan es parcial
kdoctor scan --json --fail-below 80 --allow-partial # permite evaluar el umbral en modo degradado
kdoctor scan --diff main                            # sólo líneas modificadas respecto a main
```

---

## Para agentes de IA

kdoctor **no llama a ningún modelo ni edita tus ficheros**. Emite el contexto exacto para que lo aplique tu agente:

```bash
kdoctor fix --json
kdoctor fix --validate src/main/kotlin/MiFichero.kt
```

### Servidor MCP (`kdoctor-mcp`)

Expone `kdoctor_scan`, `kdoctor_rules`, `kdoctor_init`, `kdoctor_doctor` y `kdoctor_fix_suggest` por stdio:

```json
{
  "mcpServers": {
    "kdoctor": {
      "command": "/ruta/a/kdoctor-mcp",
      "env": { "KDOCTOR_BIN": "/ruta/a/kdoctor" }
    }
  }
}
```

### Skill portable (`SKILL.md`)

Compatible con Claude Code, Cursor, Codex, Copilot y Gemini CLI:

```bash
mkdir -p ~/.claude/skills/kdoctor && cp SKILL.md ~/.claude/skills/kdoctor/
```

---

## Catálogo de reglas

**117 reglas catalogadas, 75 activas.**

| origen | activas | cobertura |
|---|---:|---|
| Detectores nativos en Go | 31 | Arquitectura/MVI, KMP (`commonMain`), lifecycle, memoria, accesibilidad, Compose, corrutinas, seguridad |
| detekt core | 23 | Complejidad, naming, dead code, excepciones, formato, magic numbers |
| compose-rules plugin | 21 | Modifiers, `ViewModelForwarding`, `MutableParams`, Material 3 |

Clusters activos: `architecture`, `compose-performance`, `coroutines`, `kmp`, `lifecycle`, `memory`, `accessibility`, `security`, `error-handling`, `complexity`, `naming`, `dead-code`, `testing`, `formatting`, `magic-numbers`, `clean-code`.

Las 42 restantes figuran como `planned` en `rules/metadata.json`.

---

## Cómo se calcula el score

```
penalización = severidad × peso_del_cluster × rendimientos_decrecientes
score        = 100 − (críticos / √KLOC + resto / KLOC)
```

- **Severidad**: error 5, warning 2, info 0,5.
- **Peso del cluster**: seguridad ×2, arquitectura ×1,5, corrutinas/memoria/lifecycle ×1,25, Compose/testing/KMP ×1, resto ×0,75.
- **Rendimientos decrecientes**: repeticiones de la misma regla en el mismo fichero atenúan su penalización hasta 0,25×.
- **Código de test**: sólo evalúa seguridad y memoria.

---

## Configuración (`kdoctor.config.yaml`)

```yaml
projectType: cmp          # android | kmp | cmp
excludes:
  - "**/build/**"
rules:
  formatting: off
  security: warning
  coroutine-dispatchers-hardcoded: info
score:
  failBelow: 80           # --fail-below tiene prioridad
```

### Variables de entorno

| variable | descripción |
|---|---|
| `KDOCTOR_JAVA` | Ruta explícita a un JDK 11–21 (máxima prioridad) |
| `KDOCTOR_DETEKT_JAR` | Ruta a un jar de detekt propio (gana a `PATH` y Gradle) |
| `KDOCTOR_DETEKT_BIN` | Usada por `evalprojects` / scripts externos para fijar binario |
| `KDOCTOR_DETEKT_VERSION` | Versión de detekt (`1.23.8` por defecto; `2.x` usa `dev.detekt` automáticamente) |
| `KDOCTOR_DETEKT_BASE_URL` | Mirror o URL base de Maven para `detekt-cli` |
| `KDOCTOR_DETEKT_SHA256` | Checksum SHA-256 esperado al fijar versión/mirror personalizado |
| `KDOCTOR_COMPOSE_PLUGINS` | Lista separada por `os.PathListSeparator` de jars de `compose-rules` |
| `KDOCTOR_COMPOSE_RULES_VERSION` | Versión de `compose-rules` (`0.4.22` por defecto; `>=0.4.23` usa `common-detekt`) |
| `KDOCTOR_NO_DOWNLOAD` | Prohibir descargas de red (`1`/`true`) |
| `KDOCTOR_REQUIRE_DETEKT` | En tests de integración, fallar en vez de saltar si detekt no corre |
| `KDOCTOR_RULES_DIR` | Directorio con `metadata.json` explícito |
| `KDOCTOR_RULES_URL` | URL remota personalizada para `kdoctor rules update` |
| `KDOCTOR_BIN` | Ruta al binario `kdoctor` para `kdoctor-mcp` |
| `KDOCTOR_MOBIAI_URL` | Endpoint opcional de MobiAI Graph (`/graph/findings`) |
| `KDOCTOR_MOBIAI_TOKEN` | Token Bearer opcional para MobiAI Graph |

---

## Integración opcional con MobiAI

kdoctor es standalone, pero encaja directamente con MobiAI Graph:

```bash
kdoctor scan --mobiai --json  # escribe .mobiai/graph/findings.jsonl
```

Ver [docs/integrations/mobiai.md](docs/integrations/mobiai.md).

---

## Docker

```bash
docker build -t kdoctor .
docker run --rm -v "$PWD":/project kdoctor scan
```

Incluye JDK 17, `detekt` 1.23.8 y `compose-rules` 0.4.22 preinstalados (`KDOCTOR_NO_DOWNLOAD=1`).

---

## Contribuir

La fuente canónica del catálogo es [`scripts/genschema/main.go`](scripts/genschema/main.go):

```bash
go run ./scripts/genschema -out rules/metadata.json
cp rules/metadata.json internal/core/rulemap/metadata.json
gofmt -l .
go vet ./...
go test -race ./...
go build ./...
```

Lee [`HONEY.md`](HONEY.md) antes de abrir un PR.

## Licencia

MIT.
