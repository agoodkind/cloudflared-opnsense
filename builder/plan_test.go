package main_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildPlanAndDefaultDirsCLI(t *testing.T) {
	t.Parallel()

	binary := filepath.Join(t.TempDir(), "cloudflared-builder")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".")

	output, err := build.CombinedOutput()
	if err != nil {
		t.Fatalf("build cloudflared-builder: %v\n%s", err, output)
	}

	t.Run(
		"missing build plan fails with repo root path",
		func(t *testing.T) {
			t.Parallel()

			fakeRepo := newFakeRepoLayout(t)
			planPath := filepath.Join(fakeRepo, "build-plan.json")
			cmd := exec.CommandContext(t.Context(), binary, "-preview", "publish")
			cmd.Dir = filepath.Join(fakeRepo, "builder")

			out, runErr := cmd.CombinedOutput()
			if runErr == nil {
				t.Fatalf("expected failure for missing build plan, got output: %s", out)
			}

			text := string(out)
			if !strings.Contains(text, "read build plan") {
				t.Fatalf("stderr = %q, want %q", text, "read build plan")
			}

			if !strings.Contains(text, planPath) {
				t.Fatalf("stderr = %q, want plan path %q", text, planPath)
			}
		},
	)

	t.Run(
		"malformed JSON build plan fails decode",
		func(t *testing.T) {
			t.Parallel()

			fakeRepo := newFakeRepoLayout(t)
			planPath := filepath.Join(fakeRepo, "build-plan.json")

			err := os.WriteFile(planPath, []byte("{bad"), 0o600)
			if err != nil {
				t.Fatalf("write malformed build plan: %v", err)
			}

			cmd := exec.CommandContext(t.Context(), binary, "-preview", "publish")
			cmd.Dir = filepath.Join(fakeRepo, "builder")

			out, runErr := cmd.CombinedOutput()
			if runErr == nil {
				t.Fatalf("expected failure for malformed build plan, got output: %s", out)
			}

			if !strings.Contains(string(out), "decode build plan") {
				t.Fatalf("stderr = %q, want %q", string(out), "decode build plan")
			}
		},
	)

	t.Run(
		"invalid revision in build plan fails validation",
		func(t *testing.T) {
			t.Parallel()

			fakeRepo := newFakeRepoLayout(t)
			planPath := filepath.Join(fakeRepo, "build-plan.json")
			invalidPlan := `{"version":"2026.8.1","revision":0,` +
				`"source_commit":"0123456789abcdef0123456789abcdef01234567"}`

			err := os.WriteFile(planPath, []byte(invalidPlan), 0o600)
			if err != nil {
				t.Fatalf("write invalid build plan: %v", err)
			}

			cmd := exec.CommandContext(t.Context(), binary, "-preview", "publish")
			cmd.Dir = filepath.Join(fakeRepo, "builder")

			out, runErr := cmd.CombinedOutput()
			if runErr == nil {
				t.Fatalf("expected failure for invalid build plan, got output: %s", out)
			}

			if !strings.Contains(string(out), "invalid build plan") {
				t.Fatalf("stderr = %q, want %q", string(out), "invalid build plan")
			}
		},
	)

	t.Run(
		"valid build plan resolves default build-packages dirs",
		func(t *testing.T) {
			t.Parallel()

			fakeRepo := newFakeRepoLayout(t)
			planPath := filepath.Join(fakeRepo, "build-plan.json")
			validPlan := `{"version":"2026.8.1","revision":2,` +
				`"source_commit":"0123456789abcdef0123456789abcdef01234567"}`

			err := os.WriteFile(planPath, []byte(validPlan), 0o600)
			if err != nil {
				t.Fatalf("write valid build plan: %v", err)
			}

			tempHome := t.TempDir()
			cmd := exec.CommandContext(t.Context(), binary, "build-packages")
			cmd.Dir = filepath.Join(fakeRepo, "builder")
			cmd.Env = append(
				os.Environ(),
				"HOME="+tempHome,
				"XDG_CONFIG_HOME="+tempHome,
				"GIT_CONFIG_GLOBAL="+filepath.Join(tempHome, "gitconfig"),
			)

			out, runErr := cmd.CombinedOutput()
			if runErr == nil {
				t.Fatalf("expected go build failure in minimal fake repo, got output: %s", out)
			}

			if strings.Contains(string(out), "build plan") {
				t.Fatalf("unexpected build plan error: %s", out)
			}

			workInfo, err := os.Stat(filepath.Join(fakeRepo, ".cache", "cf-build"))
			if err != nil || !workInfo.IsDir() {
				t.Fatalf("expected default work dir .cache/cf-build to be created: %v", err)
			}

			pkgRepoInfo, err := os.Stat(filepath.Join(fakeRepo, "pkg-repo-build", "All"))
			if err != nil || !pkgRepoInfo.IsDir() {
				t.Fatalf("expected default pkg-repo-build/All dir to be created: %v", err)
			}
		},
	)
}

func newFakeRepoLayout(t *testing.T) string {
	t.Helper()

	rawDir := t.TempDir()

	repoDir, err := filepath.EvalSymlinks(rawDir)
	if err != nil {
		t.Fatalf("resolve temp repo symlinks: %v", err)
	}

	builderDir := filepath.Join(repoDir, "builder")

	err = os.MkdirAll(builderDir, 0o755)
	if err != nil {
		t.Fatalf("create builder dir: %v", err)
	}

	err = os.WriteFile(filepath.Join(repoDir, "go.mod"), []byte("module example.com/root\n"), 0o600)
	if err != nil {
		t.Fatalf("write root go.mod: %v", err)
	}

	err = os.WriteFile(
		filepath.Join(builderDir, "go.mod"),
		[]byte("module example.com/builder\n"),
		0o600,
	)
	if err != nil {
		t.Fatalf("write builder go.mod: %v", err)
	}

	return repoDir
}
