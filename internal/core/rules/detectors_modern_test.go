package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/amrubio27/kdoctor-mobi-ai-fix/internal/core/types"
)

func testRule(id, cluster string, sev types.Severity) types.Rule {
	return types.Rule{ID: id, Cluster: cluster, Severity: sev, Status: "live"}
}

func check(det Detector, path, src string) []types.Finding {
	return det.Check(path, src, stripComments(src), stripCommentsAndStrings(src))
}

func TestLineIndexMatchesLinear(t *testing.T) {
	src := "package a\n\nfun hello() {\n    val x = \"áéí\"\n    println(x)\n}\n"
	li := newLineIndex(src)
	for i := 0; i < len(src); i++ {
		gl, gc := li.pos(i)
		if gl < 1 || gc < 1 {
			t.Fatalf("invalid pos (%d,%d) at offset %d", gl, gc, i)
		}
	}
	line, col := li.pos(len(src) - 1)
	if line != 6 || col != 2 {
		t.Fatalf("expected (6,2), got (%d,%d)", line, col)
	}
}

func TestContainsWordBoundaries(t *testing.T) {
	if !containsWord("items(list, key = { it.id })", "key") {
		t.Fatal("expected key match")
	}
	if containsWord("items(list, monkey = 1)", "key") {
		t.Fatal("monkey must not match key")
	}
	if containsWord("keyName = 1", "key") {
		t.Fatal("keyName must not match key")
	}
}

func TestKmpModernDetectors(t *testing.T) {
	t.Run("kmp-platform-api-leak", func(t *testing.T) {
		det := &KmpPlatformAPILeakDetector{rule: testRule("kmp-platform-api-leak", "kmp", types.SeverityError)}
		bad := "package x\nimport java.io.File\nimport android.os.Bundle\n"
		if got := check(det, "shared/src/commonMain/kotlin/A.kt", bad); len(got) != 2 {
			t.Fatalf("want 2 findings in commonMain, got %d", len(got))
		}
		if got := check(det, "shared/src/androidMain/kotlin/A.kt", bad); len(got) != 0 {
			t.Fatalf("want 0 findings in androidMain, got %d", len(got))
		}
	})

	t.Run("kmp-expect-actual-mutable-state", func(t *testing.T) {
		det := &KmpExpectActualMutableStateDetector{rule: testRule("kmp-expect-actual-mutable-state", "kmp", types.SeverityWarning)}
		bad := "expect var count: Int\nexpect val state: MutableStateFlow<Int>\n"
		if got := check(det, "src/commonMain/kotlin/State.kt", bad); len(got) != 2 {
			t.Fatalf("want 2 findings, got %d", len(got))
		}
		good := "expect val state: StateFlow<Int>\n"
		if got := check(det, "src/commonMain/kotlin/State.kt", good); len(got) != 0 {
			t.Fatalf("want 0 findings, got %d", len(got))
		}
	})

	t.Run("kmp-coroutines-supervisor-in-common", func(t *testing.T) {
		det := &KmpCoroutinesSupervisorDetector{rule: testRule("kmp-coroutines-supervisor-in-common", "kmp", types.SeverityWarning)}
		bad := "val scope = CoroutineScope(Dispatchers.Default)\n"
		if got := check(det, "src/commonMain/kotlin/Scope.kt", bad); len(got) != 1 {
			t.Fatalf("want 1 finding, got %d", len(got))
		}
		good := "val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)\n"
		if got := check(det, "src/commonMain/kotlin/Scope.kt", good); len(got) != 0 {
			t.Fatalf("want 0 findings, got %d", len(got))
		}
	})
}

func TestLifecycleMemoryA11yComposeCoroutineDetectors(t *testing.T) {
	t.Run("lifecycle-collect-as-state-missing", func(t *testing.T) {
		det := &LifecycleCollectAsStateMissingDetector{rule: testRule("lifecycle-collect-as-state-missing", "lifecycle", types.SeverityError)}
		bad := "@Composable fun S(f: Flow<Int>) { val x by f.collectAsState() }\n"
		if got := check(det, "ui/S.kt", bad); len(got) != 1 {
			t.Fatalf("want 1 finding, got %d", len(got))
		}
		good := "@Composable fun S(f: Flow<Int>) { val x by f.collectAsStateWithLifecycle() }\n"
		if got := check(det, "ui/S.kt", good); len(got) != 0 {
			t.Fatalf("want 0 findings, got %d", len(got))
		}
	})

	t.Run("lifecycle-context-leak", func(t *testing.T) {
		det := &LifecycleContextLeakDetector{rule: testRule("lifecycle-context-leak", "lifecycle", types.SeverityError)}
		bad := "class MainViewModel(private val context: Context) : ViewModel()\n"
		if got := check(det, "ui/MainViewModel.kt", bad); len(got) != 1 {
			t.Fatalf("want 1 finding, got %d", len(got))
		}
		good := "class MainViewModel(private val app: Application) : AndroidViewModel(app)\n"
		if got := check(det, "ui/MainViewModel.kt", good); len(got) != 0 {
			t.Fatalf("want 0 findings, got %d", len(got))
		}
	})

	t.Run("mem-static-context", func(t *testing.T) {
		det := &MemStaticContextDetector{rule: testRule("mem-static-context", "memory", types.SeverityError)}
		bad := "object Holder { var ctx: Context? = null }\n"
		if got := check(det, "app/Holder.kt", bad); len(got) != 1 {
			t.Fatalf("want 1 finding, got %d", len(got))
		}
	})

	t.Run("mem-coroutine-job-leak", func(t *testing.T) {
		det := &MemCoroutineJobLeakDetector{rule: testRule("mem-coroutine-job-leak", "memory", types.SeverityError)}
		bad := "@Composable fun C() { val s = CoroutineScope(Dispatchers.Main) }\n"
		if got := check(det, "ui/C.kt", bad); len(got) != 1 {
			t.Fatalf("want 1 finding, got %d", len(got))
		}
		good := "@Composable fun C() { val s = rememberCoroutineScope() }\n"
		if got := check(det, "ui/C.kt", good); len(got) != 0 {
			t.Fatalf("want 0 findings, got %d", len(got))
		}
	})

	t.Run("a11y-content-description", func(t *testing.T) {
		det := &A11yContentDescriptionDetector{rule: testRule("a11y-content-description", "accessibility", types.SeverityWarning)}
		bad := "@Composable fun C() { Icon(imageVector = Icons.Default.Add) }\n"
		if got := check(det, "ui/C.kt", bad); len(got) != 1 {
			t.Fatalf("want 1 finding, got %d", len(got))
		}
		good := "@Composable fun C() { Icon(imageVector = Icons.Default.Add, contentDescription = null) }\n"
		if got := check(det, "ui/C.kt", good); len(got) != 0 {
			t.Fatalf("want 0 findings, got %d", len(got))
		}
	})

	t.Run("compose-derived-state-unremembered", func(t *testing.T) {
		det := &ComposeDerivedStateUnrememberedDetector{rule: testRule("compose-derived-state-unremembered", "compose-performance", types.SeverityError)}
		bad := "@Composable fun C() { val x = derivedStateOf { 1 } }\n"
		if got := check(det, "ui/C.kt", bad); len(got) != 1 {
			t.Fatalf("want 1 finding, got %d", len(got))
		}
		good := "@Composable fun C() { val x = remember { derivedStateOf { 1 } } }\n"
		if got := check(det, "ui/C.kt", good); len(got) != 0 {
			t.Fatalf("want 0 findings, got %d", len(got))
		}
	})

	t.Run("compose-launcheffect-unit-key", func(t *testing.T) {
		det := &ComposeLaunchEffectUnitKeyDetector{rule: testRule("compose-launcheffect-unit-key", "compose-performance", types.SeverityWarning)}
		bad := "@Composable fun C() { LaunchedEffect(Unit) { load() } }\n"
		if got := check(det, "ui/C.kt", bad); len(got) != 1 {
			t.Fatalf("want 1 finding, got %d", len(got))
		}
		good := "@Composable fun C(id: String) { LaunchedEffect(id) { load(id) } }\n"
		if got := check(det, "ui/C.kt", good); len(got) != 0 {
			t.Fatalf("want 0 findings, got %d", len(got))
		}
	})

	t.Run("coroutine-naked-try-catch-in-flow", func(t *testing.T) {
		det := &CoroutineNakedTryCatchInFlowDetector{rule: testRule("coroutine-naked-try-catch-in-flow", "coroutines", types.SeverityWarning)}
		bad := "fun f() = flow { try { emit(1) } catch (e: Exception) { } }\n"
		if got := check(det, "data/F.kt", bad); len(got) != 1 {
			t.Fatalf("want 1 finding, got %d", len(got))
		}
		good := "fun f() = flow { emit(1) }.catch { emit(0) }\n"
		if got := check(det, "data/F.kt", good); len(got) != 0 {
			t.Fatalf("want 0 findings, got %d", len(got))
		}
	})
}

func TestParallelScanIsDeterministic(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 12; i++ {
		name := filepath.Join(dir, fmt.Sprintf("File%02d.kt", i))
		content := "package demo\nfun f() { val d = Dispatchers.IO }\n"
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	catalog := []types.Rule{testRule("coroutine-dispatchers-hardcoded", "coroutines", types.SeverityInfo)}
	first, err := RunRegexDetectors(dir, catalog)
	if err != nil {
		t.Fatal(err)
	}
	second, err := RunRegexDetectors(dir, catalog)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 12 || len(second) != 12 {
		t.Fatalf("want 12 findings each, got %d and %d", len(first), len(second))
	}
	for i := range first {
		if first[i].File != second[i].File || first[i].Line != second[i].Line {
			t.Fatalf("non-deterministic order at %d: %+v vs %+v", i, first[i], second[i])
		}
	}
}
