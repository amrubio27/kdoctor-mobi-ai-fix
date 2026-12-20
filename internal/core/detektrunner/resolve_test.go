package detektrunner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolvePrefersEnvJarOverPATH(t *testing.T) {
	dir := t.TempDir()
	fakeJar := filepath.Join(dir, "custom-detekt.jar")
	if err := os.WriteFile(fakeJar, []byte("jar"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KDOCTOR_DETEKT_JAR", fakeJar)

	plan, err := Resolve(context.Background(), ResolveOptions{
		ProjectDir: dir,
		Mode:       ModeAuto,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.Degraded {
		// Acceptable only when no compatible JDK exists on the machine.
		if !strings.Contains(plan.Reason, "Java") {
			t.Fatalf("expected KDOCTOR_DETEKT_JAR to win; got degraded: %s", plan.Reason)
		}
		return
	}
	if plan.Source != string(SourceEnv) || plan.BinPath != fakeJar {
		t.Fatalf("expected KDOCTOR_DETEKT_JAR (%s) to beat PATH, got source=%q bin=%q", fakeJar, plan.Source, plan.BinPath)
	}
}

func TestArtifactURLUsesDevDetektForV2(t *testing.T) {
	t.Setenv("KDOCTOR_DETEKT_BASE_URL", "")
	t.Setenv("KDOCTOR_DETEKT_VERSION", "2.0.0-alpha.7")

	got := artifactURL(ProvisionOptions{})
	wantPrefix := "https://repo1.maven.org/maven2/dev/detekt/detekt-cli/2.0.0-alpha.7/"
	if !strings.HasPrefix(got, wantPrefix) {
		t.Fatalf("expected dev.detekt URL %q, got %q", wantPrefix, got)
	}
}

func TestUsesCommonDetektArtifact(t *testing.T) {
	cases := map[string]bool{
		"0.4.22":        false,
		"0.4.23":        true,
		"0.4.28":        true,
		"0.5.0":         true,
		"0.6.8":         true,
		"1.0.0-alpha.1": true,
	}
	for ver, want := range cases {
		if got := usesCommonDetektArtifact(ver); got != want {
			t.Errorf("usesCommonDetektArtifact(%q) = %v, want %v", ver, got, want)
		}
	}
}
