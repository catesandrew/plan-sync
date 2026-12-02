package shadow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckShadowOwnerRefusesASecondRepo(t *testing.T) {
	f := newFixture(t)
	other := filepath.Join(f.tmpDir, "other-repo")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	f.git(other, "init", "-q")
	shadow := filepath.Join(f.tmpDir, "shared.git")
	f.git(f.tmpDir, "init", "--bare", "-q", shadow)

	if err := checkShadowOwner(shadow, f.anchorRepo, true); err != nil {
		t.Fatalf("first repo should claim the shadow repo: %v", err)
	}
	err := checkShadowOwner(shadow, other, true)
	if err == nil || !strings.Contains(err.Error(), "belongs to") {
		t.Fatalf("second repo must be refused, got %v", err)
	}
	if err := checkShadowOwner(shadow, f.anchorRepo, true); err != nil {
		t.Fatalf("owner must keep working: %v", err)
	}
}

func TestCheckShadowOwnerReclaimsWhenOwnerDirIsGone(t *testing.T) {
	f := newFixture(t)
	gone := filepath.Join(f.tmpDir, "gone-repo")
	if err := os.MkdirAll(gone, 0o755); err != nil {
		t.Fatal(err)
	}
	f.git(gone, "init", "-q")
	shadow := filepath.Join(f.tmpDir, "shared.git")
	f.git(f.tmpDir, "init", "--bare", "-q", shadow)
	if err := checkShadowOwner(shadow, gone, true); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}

	if err := checkShadowOwner(shadow, f.anchorRepo, true); err != nil {
		t.Fatalf("a shadow repo whose owner moved must be reclaimable: %v", err)
	}
}

// A moved repo often leaves a symlink at its old location. The recorded owner
// path then still exists, but it is the same repo, so it must not be refused.
func TestCheckShadowOwnerAcceptsOwnerPathThatSymlinksToThisRepo(t *testing.T) {
	f := newFixture(t)
	real := filepath.Join(f.tmpDir, "new-home")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	f.git(real, "init", "-q")
	link := filepath.Join(f.tmpDir, "old-home")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	shadow := filepath.Join(f.tmpDir, "shared.git")
	f.git(f.tmpDir, "init", "--bare", "-q", shadow)
	staleOwner := filepath.Join(link, ".git") // what an earlier run recorded
	f.git(f.tmpDir, "--git-dir="+shadow, "config", ownerKey, staleOwner)

	if err := checkShadowOwner(shadow, real, false); err != nil {
		t.Fatalf("same repo behind a symlink must be accepted read-only: %v", err)
	}
	if got := strings.TrimSpace(tryGit("--git-dir="+shadow, "config", "--get", ownerKey)); got != staleOwner {
		t.Fatalf("read-only check must not rewrite the owner, got %q", got)
	}
	if err := checkShadowOwner(shadow, real, true); err != nil {
		t.Fatalf("same repo behind a symlink must be accepted: %v", err)
	}
	want, err := filepath.EvalSymlinks(filepath.Join(real, ".git"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(tryGit("--git-dir="+shadow, "config", "--get", ownerKey)); got != want {
		t.Fatalf("owner should be canonicalised to %q, got %q", want, got)
	}
}

func TestCheckShadowOwnerStillRefusesADifferentRepoBehindASymlink(t *testing.T) {
	f := newFixture(t)
	a := filepath.Join(f.tmpDir, "repo-a")
	b := filepath.Join(f.tmpDir, "repo-b")
	for _, d := range []string{a, b} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		f.git(d, "init", "-q")
	}
	link := filepath.Join(f.tmpDir, "alias-of-a")
	if err := os.Symlink(a, link); err != nil {
		t.Fatal(err)
	}
	shadow := filepath.Join(f.tmpDir, "shared.git")
	f.git(f.tmpDir, "init", "--bare", "-q", shadow)
	f.git(f.tmpDir, "--git-dir="+shadow, "config", ownerKey, filepath.Join(link, ".git"))

	err := checkShadowOwner(shadow, b, true)
	if err == nil || !strings.Contains(err.Error(), "belongs to") {
		t.Fatalf("a different repo must still be refused, got %v", err)
	}
}
