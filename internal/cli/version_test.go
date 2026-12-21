package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The Raycast extension reads `vmt --version` to refuse a vmt too old for it,
// so the output format is a contract: "vmt version <semver>".

func TestVersionFlagPrintsVersionWithoutLoadingConfig(t *testing.T) {
	// A config that fails to parse must not stop --version: the version is what
	// a caller checks before trusting anything else vmt does.
	broken := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(broken, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{"--config", broken, "--version"})
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
		rootCmd.SetArgs(nil)
		_ = rootCmd.Flags().Set("version", "false")
	})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("vmt --version: %v", err)
	}
	if got, want := out.String(), "vmt version dev\n"; got != want {
		t.Errorf("vmt --version printed %q, want %q", got, want)
	}
}

// TestReleaseBuildReportsTagVersion builds vmt with the ldflags goreleaser
// uses, so renaming the version variable cannot silently ship releases that
// report "dev".
func TestReleaseBuildReportsTagVersion(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	goreleaser, err := os.ReadFile(filepath.Join(root, ".goreleaser.yml"))
	if err != nil {
		t.Fatal(err)
	}
	flag := regexp.MustCompile(`-X (\S+)=\{\{ *\.Version *\}\}`).FindSubmatch(goreleaser)
	if flag == nil {
		t.Fatal(".goreleaser.yml sets no -X <var>={{.Version}} ldflag")
	}

	bin := filepath.Join(t.TempDir(), "vmt")
	build := exec.Command("go", "build", "-o", bin, "-ldflags", "-X "+string(flag[1])+"=1.2.3", "./cmd/vmt")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	out, err := exec.Command(bin, "--version").Output()
	if err != nil {
		t.Fatalf("vmt --version: %v", err)
	}
	if got, want := strings.TrimSpace(string(out)), "vmt version 1.2.3"; got != want {
		t.Errorf("release build printed %q, want %q", got, want)
	}
}
