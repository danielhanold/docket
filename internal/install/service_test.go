// The service tests live in install_test rather than install so they may
// import the real harness adapters: internal/harness imports internal/install,
// so only an external test package can close the loop. Everything they assert
// is therefore part of the package's exported surface, which is the point — the
// operations are what internal/app will hold.
package install_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"syscall"
	"testing"

	"github.com/danielhanold/docket/internal/assets"
	"github.com/danielhanold/docket/internal/buildinfo"
	"github.com/danielhanold/docket/internal/config"
	"github.com/danielhanold/docket/internal/harness"
	"github.com/danielhanold/docket/internal/harness/claude"
	"github.com/danielhanold/docket/internal/harness/codex"
	"github.com/danielhanold/docket/internal/harness/cursor"
	"github.com/danielhanold/docket/internal/harness/opencode"
	"github.com/danielhanold/docket/internal/install"
	"github.com/danielhanold/docket/internal/testsupport"
)

// ---------------------------------------------------------------------------
// Fixtures
// ---------------------------------------------------------------------------

// world is one isolated installation universe. The data root sits BESIDE the
// fake home rather than inside it, so a test that asserts "this operation
// touched nothing in the user's home" is not confused by the version tree the
// same operation legitimately extracts under the data root.
type world struct {
	t     *testing.T
	home  string
	data  string
	roots install.UserRoots
}

func newWorld(t *testing.T, harnessDirs ...string) *world {
	t.Helper()
	base := canonical(t, testsupport.TempDir(t))
	home := filepath.Join(base, "home")
	data := filepath.Join(base, "data")
	mkdirAll(t, home)
	mkdirAll(t, data)
	for _, d := range harnessDirs {
		mkdirAll(t, filepath.Join(home, filepath.FromSlash(d)))
	}
	roots, err := install.ResolveRoots(
		func() (string, error) { return home, nil },
		func(k string) string {
			if k == "XDG_DATA_HOME" {
				return data
			}
			return ""
		},
	)
	if err != nil {
		t.Fatalf("ResolveRoots: %v", err)
	}
	return &world{t: t, home: home, data: data, roots: roots}
}

// allHarnessDirs are the four detection roots, spelled as the adapters read
// them: claude/codex/cursor under the home, opencode under XDG config home.
var allHarnessDirs = []string{".claude", ".codex", ".cursor", ".config/opencode"}

func (w *world) path(parts ...string) string {
	return filepath.Join(append([]string{w.home}, parts...)...)
}

func canonical(t *testing.T, p string) string {
	t.Helper()
	// macOS resolves /tmp through a symlink, so every fixture path is
	// canonicalised once here: an installed link's destination is canonical, and
	// comparing it against an uncanonicalised fixture path would fail for a
	// reason that has nothing to do with the installer.
	resolved, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatalf("canonicalising %s: %v", p, err)
	}
	return resolved
}

func mkdirAll(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", p, err)
	}
}

func writeFile(t *testing.T, p, body string) {
	t.Helper()
	mkdirAll(t, filepath.Dir(p))
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	body, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	return string(body)
}

func embeddedCatalog(t *testing.T) assets.Catalog {
	t.Helper()
	cat, err := assets.EmbeddedCatalog()
	if err != nil {
		t.Fatalf("EmbeddedCatalog: %v", err)
	}
	return cat
}

// adapterPlanners adapts the four real harness adapters into the closure seam
// the installer consumes. It is the shape internal/app will build.
func adapterPlanners(roots install.UserRoots, agents config.AgentsTable) []install.Planner {
	adapters := []harness.Adapter{claude.New(), codex.New(), cursor.New(), opencode.New()}
	// The historical user-global dispatch destination each adapter USED to plan
	// and no longer does (change 0351); the installer retires a proven leftover.
	globalDispatch := map[string]func(install.UserRoots) install.Target{
		claude.Name:   claude.GlobalDispatchTarget,
		codex.Name:    codex.GlobalDispatchTarget,
		cursor.Name:   cursor.GlobalDispatchTarget,
		opencode.Name: opencode.GlobalDispatchTarget,
	}
	planners := make([]install.Planner, 0, len(adapters))
	for _, a := range adapters {
		a := a
		planners = append(planners, install.Planner{
			Name: a.Name(),
			Detect: func(r install.UserRoots) (bool, string) {
				d := a.Detect(r)
				return d.Present, d.Root
			},
			Plan: func(mode install.Mode, assetsDir string, cat assets.Catalog) ([]install.Target, error) {
				hm := harness.ModeRelease
				if mode == install.ModeDevelopment {
					hm = harness.ModeDevelopment
				}
				return a.Plan(harness.PlanInput{
					Assets:    cat,
					Mode:      hm,
					AssetsDir: assetsDir,
					Roots:     roots,
					Agents:    agents,
				})
			},
			GlobalDispatchTarget: globalDispatch[a.Name()],
		})
	}
	return planners
}

func (w *world) options(agents config.AgentsTable) install.Options {
	return install.Options{
		Roots:       w.roots,
		Planners:    adapterPlanners(w.roots, agents),
		Catalog:     embeddedCatalog(w.t),
		Config:      &config.Snapshot{},
		Info:        buildinfo.Info{Version: "test", Commit: "cafe", BuildDate: "2026-08-13"},
		FS:          install.RealFS{},
		AgentDigest: "sha256:agents-baseline",
	}
}

// toy is a synthetic harness whose plan a test controls exactly. Real adapters
// prove integration; this proves the service's own arithmetic — prunes,
// upgrades, recovery — without a 100-target plan in the way.
type toy struct {
	name  string
	root  string
	files map[string]string // relative path -> content
	links []string          // relative path; destination is <assetsDir>/skills/<base>
}

func (x toy) planner() install.Planner {
	return install.Planner{
		Name: x.name,
		Detect: func(install.UserRoots) (bool, string) {
			info, err := os.Stat(x.root)
			return err == nil && info.IsDir(), x.root
		},
		Plan: func(mode install.Mode, assetsDir string, _ assets.Catalog) ([]install.Target, error) {
			out := make([]install.Target, 0, len(x.files)+len(x.links))
			for _, rel := range sortedKeys(x.files) {
				out = append(out, install.Target{
					Path:    filepath.Join(x.root, filepath.FromSlash(rel)),
					Kind:    install.KindFile,
					Content: []byte(x.files[rel]),
					Role:    "agent",
				})
			}
			for _, rel := range x.links {
				out = append(out, install.Target{
					Path:       filepath.Join(x.root, filepath.FromSlash(rel)),
					Kind:       install.KindSymlink,
					LinkTarget: filepath.Join(assetsDir, "skills", filepath.Base(rel)),
					Role:       "skill",
				})
			}
			return out, nil
		},
	}
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (w *world) toyOptions(x toy) install.Options {
	o := w.options(nil)
	o.Planners = []install.Planner{x.planner()}
	return o
}

// ---------------------------------------------------------------------------
// Mutation snapshots
// ---------------------------------------------------------------------------

type node struct {
	kind string // "dir" | "file" | "link"
	body string // file bytes or link destination
	mode os.FileMode
}

// snapshot records a whole tree by value, so "this operation changed nothing"
// is an assertion about bytes rather than about which calls a fake observed.
func snapshot(t *testing.T, root string) map[string]node {
	t.Helper()
	out := map[string]node{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			return relErr
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return infoErr
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			dest, linkErr := os.Readlink(p)
			if linkErr != nil {
				return linkErr
			}
			out[rel] = node{kind: "link", body: dest}
		case d.IsDir():
			out[rel] = node{kind: "dir", mode: info.Mode().Perm()}
		default:
			body, readErr := os.ReadFile(p)
			if readErr != nil {
				return readErr
			}
			out[rel] = node{kind: "file", body: string(body), mode: info.Mode().Perm()}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("snapshotting %s: %v", root, err)
	}
	return out
}

func assertUnchanged(t *testing.T, before, after map[string]node, context string) {
	t.Helper()
	for path, want := range before {
		got, ok := after[path]
		if !ok {
			t.Errorf("%s: %s disappeared", context, path)
			continue
		}
		if got != want {
			t.Errorf("%s: %s changed\n  before: %+v\n  after:  %+v", context, path, want, got)
		}
	}
	for path := range after {
		if _, ok := before[path]; !ok {
			t.Errorf("%s: %s appeared", context, path)
		}
	}
}

func actionPaths(out install.Outcome) []string {
	paths := make([]string, 0, len(out.Actions))
	for _, a := range out.Actions {
		paths = append(paths, a.Path)
	}
	return paths
}

// Every install and development install now names the repository no-op: with no
// repository phase wired yet (the app layer supplies it in Task 10), that is the
// fixed "repository reconciliation not authorized" keep action. A test that
// counts or scans MACHINE work filters it out; a no-op run is exactly this one
// action, so its presence is asserted on its own where it matters.
func isRepoNotAuthorized(a install.Action) bool {
	return a.Op == install.OpKeep && strings.Contains(a.Detail, "repository reconciliation not authorized")
}

func machineActions(out install.Outcome) []install.Action {
	kept := make([]install.Action, 0, len(out.Actions))
	for _, a := range out.Actions {
		if isRepoNotAuthorized(a) {
			continue
		}
		kept = append(kept, a)
	}
	return kept
}

func hasRepoNotAuthorized(out install.Outcome) bool {
	for _, a := range out.Actions {
		if isRepoNotAuthorized(a) {
			return true
		}
	}
	return false
}

func hasAction(out install.Outcome, op, path string) bool {
	_, ok := findAction(out, op, path)
	return ok
}

// findAction returns the reported action for one op and path, so a test can
// assert on its detail as well as its existence.
func findAction(out install.Outcome, op, path string) (install.Action, bool) {
	for _, a := range out.Actions {
		if a.Op == op && a.Path == path {
			return a, true
		}
	}
	return install.Action{}, false
}

func loadState(t *testing.T, roots install.UserRoots) *install.State {
	t.Helper()
	s, err := install.LoadState(roots.StatePath())
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	return s
}

// staleVersionTree installs a second, complete version tree that no published
// state references. It is deliberately a real manifest/tree rather than an
// empty directory, so automatic collection has the same proof obligation as
// the public collector.
func staleVersionTree(t *testing.T, roots install.UserRoots) string {
	t.Helper()
	body := []byte("stale automatic collection fixture\n")
	sum := sha256.Sum256(body)
	manifest := assets.Manifest{
		FormatVersion: assets.ManifestFormatVersion,
		AssetProtocol: assets.AssetProtocol,
		Entries: []assets.Entry{{
			Path: "skills/stale/SKILL.md", Role: assets.RoleSkill, Mode: 0o644,
			Size: int64(len(body)), SHA256: hex.EncodeToString(sum[:]),
		}},
	}
	id, err := assets.ComputeAssetSetID(manifest)
	if err != nil {
		t.Fatalf("ComputeAssetSetID: %v", err)
	}
	manifest.AssetSetID = id
	path, _, err := install.EnsureVersionTree(roots, manifest, func(string) ([]byte, error) { return body, nil })
	if err != nil {
		t.Fatalf("EnsureVersionTree(stale): %v", err)
	}
	return filepath.Dir(path)
}

// ---------------------------------------------------------------------------
// Install
// ---------------------------------------------------------------------------

func TestInstallAutomaticCollectionAfterSuccessfulChangedAndUnchangedPlans(t *testing.T) {
	w := newWorld(t)
	root := w.path(".toy")
	mkdirAll(t, root)
	o := w.toyOptions(toy{name: "toy", root: root, files: map[string]string{"agent.md": "v1\n"}})

	t.Run("changed install", func(t *testing.T) {
		stale := staleVersionTree(t, w.roots)
		out := install.Install(o)
		if out.Err != nil || !out.Applied {
			t.Fatalf("Install = %#v", out)
		}
		if _, err := os.Lstat(stale); !os.IsNotExist(err) {
			t.Fatalf("successful changed install left stale version tree: %v", err)
		}
	})

	t.Run("unchanged install", func(t *testing.T) {
		stale := staleVersionTree(t, w.roots)
		out := install.Install(o)
		if out.Err != nil || out.Applied {
			t.Fatalf("unchanged Install = %#v", out)
		}
		if _, err := os.Lstat(stale); !os.IsNotExist(err) {
			t.Fatalf("successful unchanged install left stale version tree: %v", err)
		}
	})
}

// collectorFailingFS wraps a real FSOps but refuses a targeted mutation, so a
// black-box test can make post-commit collection fail without disturbing the
// primary install's own writes.
type collectorFailingFS struct {
	inner install.FSOps
	fail  func(op, path string) error
}

func (f collectorFailingFS) check(op, path string) error {
	if f.fail == nil {
		return nil
	}
	return f.fail(op, path)
}

func (f collectorFailingFS) WriteFile(path string, data []byte, mode os.FileMode) error {
	if err := f.check("WriteFile", path); err != nil {
		return err
	}
	return f.inner.WriteFile(path, data, mode)
}

func (f collectorFailingFS) Chmod(path string, mode os.FileMode) error {
	if err := f.check("Chmod", path); err != nil {
		return err
	}
	return f.inner.Chmod(path, mode)
}

func (f collectorFailingFS) Rename(oldPath, newPath string) error {
	if err := f.check("Rename", newPath); err != nil {
		return err
	}
	return f.inner.Rename(oldPath, newPath)
}

func (f collectorFailingFS) Symlink(target, path string) error {
	if err := f.check("Symlink", path); err != nil {
		return err
	}
	return f.inner.Symlink(target, path)
}

func (f collectorFailingFS) Remove(path string) error {
	if err := f.check("Remove", path); err != nil {
		return err
	}
	return f.inner.Remove(path)
}

func (f collectorFailingFS) MkdirAll(path string, mode os.FileMode) error {
	if err := f.check("MkdirAll", path); err != nil {
		return err
	}
	return f.inner.MkdirAll(path, mode)
}

// failCollectionQuarantine refuses only the collector's quarantine rename, so a
// primary install completes while its post-commit collection fails.
func failCollectionQuarantine(op, path string) error {
	if op == "Rename" && filepath.Base(path) == "quarantine" && filepath.Base(filepath.Dir(path)) == "collection" {
		return errors.New("collection unavailable")
	}
	return nil
}

// TestInstallAutomaticCollectionRunsAfterStatePublication is the ordering-gate
// fixture for the release path: collection must run only AFTER applyPlan has
// published the state that references the just-extracted tree. If collection
// were moved ahead of applyPlan, the fresh install's own version tree would be
// unreferenced (no state published yet) and reclaimed — so this test proves the
// installed tree survives while an unreferenced stale tree is still collected.
func TestInstallAutomaticCollectionRunsAfterStatePublication(t *testing.T) {
	w := newWorld(t)
	root := w.path(".toy")
	mkdirAll(t, root)
	o := w.toyOptions(toy{name: "toy", root: root, files: map[string]string{"agent.md": "v1\n"}})
	stale := staleVersionTree(t, w.roots)

	out := install.Install(o)
	if out.Err != nil || !out.Applied {
		t.Fatalf("Install = %#v", out)
	}
	ownTree := filepath.Dir(w.roots.VersionDir(out.AssetSetID))
	if _, err := os.Lstat(ownTree); err != nil {
		t.Fatalf("collection reclaimed the installed version tree %s: %v", ownTree, err)
	}
	if _, err := os.Lstat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale version tree not collected after a successful install: %v", err)
	}
}

// TestInstallDoesNotCollectWhenPlanRefused is the ordering-gate fixture for the
// no-success path: an install that refuses (an ownership conflict never
// publishes state) must not run collection at all. A collectable stale tree is
// present; it must survive, because reclamation is a post-commit step reserved
// for a successful or no-op install.
func TestInstallDoesNotCollectWhenPlanRefused(t *testing.T) {
	w := newWorld(t, allHarnessDirs...)
	// Somebody else's file where an agent wrapper belongs: the whole install
	// refuses as an ownership conflict.
	writeFile(t, w.path(".claude", "agents", "docket-status.md"), "hand-written by the user\n")
	stale := staleVersionTree(t, w.roots)

	out := install.Install(w.options(nil))
	if out.Err == nil || out.Applied || out.Reason != install.ReasonOwnershipConflict {
		t.Fatalf("expected an ownership-conflict refusal, got %#v", out)
	}
	if len(out.Collection.Entries) != 0 || out.Collection.Applied || out.Collection.Err != nil {
		t.Fatalf("collection ran after a refused install: %#v", out.Collection)
	}
	if _, err := os.Lstat(stale); err != nil {
		t.Fatalf("refused install collected the stale version tree %s: %v", stale, err)
	}
}

// TestInstallCollectorFailureIsWarningNotFailure proves a post-commit collection
// failure never reclassifies a successful install: the install stays applied
// with no Err/Reason, and the failure is reported only in Outcome.Collection.
func TestInstallCollectorFailureIsWarningNotFailure(t *testing.T) {
	w := newWorld(t)
	root := w.path(".toy")
	mkdirAll(t, root)
	o := w.toyOptions(toy{name: "toy", root: root, files: map[string]string{"agent.md": "v1\n"}})
	o.FS = collectorFailingFS{inner: install.RealFS{}, fail: failCollectionQuarantine}
	stale := staleVersionTree(t, w.roots)

	out := install.Install(o)
	if out.Err != nil || out.Reason != "" || !out.Applied {
		t.Fatalf("collection failure reclassified the primary install: %#v", out)
	}
	if out.Collection.Err == nil || out.Collection.Applied {
		t.Fatalf("collection outcome should carry the failure: %#v", out.Collection)
	}
	var sawFailed bool
	for _, entry := range out.Collection.Entries {
		if entry.Status == install.CollectionStatusFailed {
			sawFailed = true
		}
	}
	if !sawFailed {
		t.Fatalf("collection entries lack a failed candidate: %#v", out.Collection.Entries)
	}
	// The uncollectable tree is left in place for a later `install collect`.
	if _, err := os.Lstat(stale); err != nil {
		t.Fatalf("stale tree unexpectedly removed despite a failed quarantine: %v", err)
	}
}

func TestInstallFreshApplies(t *testing.T) {
	w := newWorld(t, allHarnessDirs...)
	o := w.options(nil)

	out := install.Install(o)
	if out.Err != nil {
		t.Fatalf("Install: %v (reason %q)", out.Err, out.Reason)
	}
	if !out.Applied {
		t.Fatalf("fresh install reported no work")
	}
	if got, want := strings.Join(out.Harnesses, ","), "claude,codex,cursor,opencode"; got != want {
		t.Fatalf("harnesses = %q, want %q", got, want)
	}
	if out.Mode != install.ModeRelease {
		t.Errorf("mode = %q, want release", out.Mode)
	}
	cat := embeddedCatalog(t)
	if out.AssetSetID != cat.Manifest.AssetSetID {
		t.Errorf("asset set id = %q, want %q", out.AssetSetID, cat.Manifest.AssetSetID)
	}

	// Every harness's three artefact shapes landed, in that harness's own
	// native spelling.
	versionAssets := w.roots.VersionDir(cat.Manifest.AssetSetID)
	link := w.path(".claude", "skills", "docket-build")
	dest, err := os.Readlink(link)
	if err != nil {
		t.Fatalf("readlink %s: %v", link, err)
	}
	if want := filepath.Join(versionAssets, "skills", "docket-build"); dest != want {
		t.Errorf("claude skill link -> %s, want %s", dest, want)
	}
	if body := readFile(t, w.path(".claude", "agents", "docket-build-standard.md")); !strings.Contains(body, "docket-build-standard") {
		t.Errorf("claude agent wrapper does not name its agent:\n%s", body)
	}
	// Codex reads skills from $HOME/.agents, not from its own root.
	if _, err := os.Lstat(w.path(".agents", "skills", "docket-build")); err != nil {
		t.Errorf("codex skill link: %v", err)
	}
	if _, err := os.Lstat(w.path(".codex", "agents", "docket-build-standard.toml")); err != nil {
		t.Errorf("codex agent wrapper: %v", err)
	}
	// Change 0351: a fresh install plans NO user-global dispatch surface. Parent
	// routing belongs to a repository's own files, so none of these personal
	// global destinations are created.
	for _, p := range [][]string{
		{".claude", "CLAUDE.md"},
		{".cursor", "rules", "docket-dispatch.mdc"},
		{".config", "opencode", "AGENTS.md"},
	} {
		if _, err := os.Lstat(w.path(p...)); !os.IsNotExist(err) {
			t.Errorf("fresh install created a global dispatch surface at %v (err=%v)", p, err)
		}
	}
	// ~/.codex/AGENTS.md does exist now, but it holds only the content-free
	// private-instructions pointer, never a dispatch block.
	codexAgents := readFile(t, w.path(".codex", "AGENTS.md"))
	if strings.Contains(codexAgents, "docket:dispatch") || strings.Contains(codexAgents, harness.DispatchHeading) {
		t.Errorf("fresh install wrote a dispatch block into ~/.codex/AGENTS.md:\n%s", codexAgents)
	}
	if !strings.Contains(codexAgents, "<!-- "+harness.PointerBlockName+":start") || !strings.Contains(codexAgents, harness.PointerInterior) {
		t.Errorf("~/.codex/AGENTS.md lacks the private-instructions pointer:\n%s", codexAgents)
	}
	// Every harness's content-free trigger landed at its user-level path.
	for _, tc := range []struct {
		path []string
		want string
	}{
		{[]string{".claude", "settings.json"}, harness.ClaudeDispatchHookCommand},
		{[]string{".claude", "settings.json"}, harness.ClaudeLessonsHookCommand},
		{[]string{".cursor", "hooks.json"}, harness.CursorHookCommand},
		{[]string{".config", "opencode", "plugins", harness.OpenCodePluginFile}, harness.OpenCodePlugin},
	} {
		if body := readFile(t, w.path(tc.path...)); !strings.Contains(body, tc.want) {
			t.Errorf("%v lacks %q:\n%s", tc.path, tc.want, body)
		}
	}

	state := loadState(t, w.roots)
	if state == nil {
		t.Fatalf("no state published")
	}
	if state.Mode != install.ModeRelease || state.AssetSetID != cat.Manifest.AssetSetID {
		t.Errorf("state = %+v", state)
	}
	if state.AgentDigest != o.AgentDigest || state.ProductVersion != "test" {
		t.Errorf("state identity = %q/%q", state.AgentDigest, state.ProductVersion)
	}
	if machine := machineActions(out); len(state.Targets) != len(machine) {
		t.Errorf("state records %d targets, outcome reported %d machine actions", len(state.Targets), len(machine))
	}
	// The repository no-op is named even on a fresh machine-only install: with no
	// opt-in wired, the outcome says so rather than implying it.
	if !hasRepoNotAuthorized(out) {
		t.Errorf("fresh install did not name the repository no-op: %v", out.Actions)
	}
	for _, rec := range state.Targets {
		if rec.Harness == "" {
			t.Fatalf("record %s carries no harness attribution", rec.Path)
		}
	}

	// Second run: the same inputs must be a no-op, or the installer is not
	// idempotent and every run churns the user's files.
	before := snapshot(t, w.home)
	again := install.Install(w.options(nil))
	if again.Err != nil {
		t.Fatalf("second Install: %v", again.Err)
	}
	if again.Applied || len(machineActions(again)) != 0 || again.Reason != "" {
		t.Fatalf("second Install did work: applied=%v reason=%q actions=%v", again.Applied, again.Reason, actionPaths(again))
	}
	// A no-op run still names the repository no-op — that is the one action it
	// legitimately carries.
	if !hasRepoNotAuthorized(again) {
		t.Errorf("no-op install did not name the repository no-op: %v", again.Actions)
	}
	assertUnchanged(t, before, snapshot(t, w.home), "second install")
}

func TestInstallNoHarnessDetected(t *testing.T) {
	w := newWorld(t)
	before := snapshot(t, w.home)

	out := install.Install(w.options(nil))
	if out.Reason != install.ReasonNoHarnessDetected {
		t.Fatalf("reason = %q, want %q", out.Reason, install.ReasonNoHarnessDetected)
	}
	if out.Err == nil || out.Applied {
		t.Fatalf("outcome = %+v", out)
	}
	assertUnchanged(t, before, snapshot(t, w.home), "no harness detected")
	if _, err := os.Stat(w.roots.StatePath()); !os.IsNotExist(err) {
		t.Errorf("state published anyway: %v", err)
	}
}

func TestInstallExplicitHarnessCreatesRoot(t *testing.T) {
	w := newWorld(t) // nothing detected
	o := w.options(nil)
	o.Harnesses = []string{"claude"}

	out := install.Install(o)
	if out.Err != nil {
		t.Fatalf("Install: %v (reason %q)", out.Err, out.Reason)
	}
	if got := strings.Join(out.Harnesses, ","); got != "claude" {
		t.Fatalf("harnesses = %q", got)
	}
	if _, err := os.Lstat(w.path(".claude", "agents", "docket-status.md")); err != nil {
		t.Errorf("claude root not created: %v", err)
	}
	if _, err := os.Lstat(w.path(".codex")); !os.IsNotExist(err) {
		t.Errorf("unselected harness root created: %v", err)
	}
}

func TestInstallUnknownHarnessIsInvalidInput(t *testing.T) {
	w := newWorld(t, allHarnessDirs...)
	before := snapshot(t, w.home)
	o := w.options(nil)
	o.Harnesses = []string{"claude", "emacs"}

	out := install.Install(o)
	if !errors.Is(out.Err, install.ErrInvalidInput) {
		t.Fatalf("err = %v, want ErrInvalidInput", out.Err)
	}
	if out.Reason != install.ReasonUnknownHarness {
		t.Errorf("reason = %q", out.Reason)
	}
	assertUnchanged(t, before, snapshot(t, w.home), "unknown harness")
}

func TestInstallConflictPreservesEverything(t *testing.T) {
	w := newWorld(t, allHarnessDirs...)
	// Somebody else's file where an agent wrapper belongs. Nothing about the
	// name proves ownership, so the whole installation must refuse.
	foreign := w.path(".claude", "agents", "docket-status.md")
	writeFile(t, foreign, "hand-written by the user\n")
	before := snapshot(t, w.home)

	out := install.Install(w.options(nil))
	if out.Reason != install.ReasonOwnershipConflict {
		t.Fatalf("reason = %q, want %q (err %v)", out.Reason, install.ReasonOwnershipConflict, out.Err)
	}
	if out.Applied {
		t.Fatalf("conflicted install reported applied work")
	}
	action, ok := findAction(out, install.OpConflict, foreign)
	if !ok {
		t.Fatalf("conflict not reported for %s: %v", foreign, out.Actions)
	}
	// There is no --force: the report is the user's only way forward, so it
	// carries the stable reason AND what to do about this particular target.
	for _, want := range []string{install.ReasonOwnershipConflict, "docket did not write", "move or delete", "re-run"} {
		if !strings.Contains(action.Detail, want) {
			t.Errorf("conflict detail = %q, want it to contain %q", action.Detail, want)
		}
	}
	assertUnchanged(t, before, snapshot(t, w.home), "ownership conflict")
	if _, err := os.Stat(w.roots.StatePath()); !os.IsNotExist(err) {
		t.Errorf("state published despite a conflict: %v", err)
	}
}

// One unprovable global dispatch surface refuses the ENTIRE installation:
// change 0351's retirement conflicts join the plan's own, so a single edited
// leftover blocks every wrapper, skill, and the published state alike — the same
// all-or-nothing boundary a foreign wrapper enforces.
func TestInstallGlobalDispatchConflictBlocksEverything(t *testing.T) {
	w := newWorld(t, allHarnessDirs...)
	// A well-formed but unprovable dispatch block in the personal global CLAUDE.md:
	// balanced markers (so it parses), but an interior that is neither a prior
	// docket install nor the frozen legacy reproducer's bytes.
	claudeMD := w.path(".claude", "CLAUDE.md")
	writeFile(t, claudeMD, "# my instructions\n\n"+
		"<!-- docket:dispatch:start (managed by docket — do not hand-edit) -->\n"+
		"I hand-wrote this dispatch block myself; it is not docket's.\n"+
		"<!-- docket:dispatch:end -->\n\nmore of my own notes\n")
	before := snapshot(t, w.home)

	out := install.Install(w.options(nil))
	if out.Reason != install.ReasonOwnershipConflict {
		t.Fatalf("reason = %q, want %q (err %v)", out.Reason, install.ReasonOwnershipConflict, out.Err)
	}
	if out.Applied {
		t.Fatalf("conflicted install reported applied work")
	}
	if _, ok := findAction(out, install.OpConflict, claudeMD); !ok {
		t.Fatalf("conflict not reported for %s: %v", claudeMD, out.Actions)
	}
	// Nothing else was touched: no skills, no agent wrappers, no dispatch retired,
	// no state published — the whole home tree is byte-for-byte as it was found.
	assertUnchanged(t, before, snapshot(t, w.home), "global dispatch conflict")
	if _, err := os.Stat(w.roots.StatePath()); !os.IsNotExist(err) {
		t.Errorf("state published despite a conflict: %v", err)
	}
}

func TestInstallManagedBlockInvalidRefuses(t *testing.T) {
	w := newWorld(t, ".claude")
	// A start marker with no end: rewriting an unbounded range would eat the
	// rest of the user's file.
	writeFile(t, w.path(".claude", "CLAUDE.md"), "# mine\n\n<!-- docket:dispatch:start -->\nstuff\n")
	before := snapshot(t, w.home)

	o := w.options(nil)
	o.Harnesses = []string{"claude"}
	out := install.Install(o)
	if out.Reason != install.ReasonManagedBlockInvalid {
		t.Fatalf("reason = %q, want %q", out.Reason, install.ReasonManagedBlockInvalid)
	}
	blocked, ok := findAction(out, install.OpConflict, w.path(".claude", "CLAUDE.md"))
	if !ok {
		t.Fatalf("conflict not reported for the managed-block file: %v", out.Actions)
	}
	// Only the user can repair their own markers, so the remedy names them.
	for _, want := range []string{install.ReasonManagedBlockInvalid, "docket:dispatch", "by hand", "re-run"} {
		if !strings.Contains(blocked.Detail, want) {
			t.Errorf("conflict detail = %q, want it to contain %q", blocked.Detail, want)
		}
	}
	assertUnchanged(t, before, snapshot(t, w.home), "managed block invalid")
}

func TestInstallGlobalPinChangeTouchesOnlyAgents(t *testing.T) {
	w := newWorld(t, ".claude")
	o := w.options(nil)
	o.Harnesses = []string{"claude"}
	if out := install.Install(o); out.Err != nil {
		t.Fatalf("first Install: %v", out.Err)
	}

	pinned := config.AgentsTable{"claude": {"build-standard": {
		Model:  config.Value[string]{Value: "opus-5", Explicit: true},
		Effort: config.Value[string]{Value: "high", Explicit: true},
	}}}
	o2 := w.options(pinned)
	o2.Harnesses = []string{"claude"}
	out := install.Install(o2)
	if out.Err != nil {
		t.Fatalf("second Install: %v (reason %q)", out.Err, out.Reason)
	}
	if !out.Applied {
		t.Fatalf("a changed pin produced no work")
	}
	for _, a := range machineActions(out) {
		if !strings.Contains(a.Path, string(filepath.Separator)+"agents"+string(filepath.Separator)) {
			t.Errorf("a pin change touched %s (%s)", a.Path, a.Op)
		}
	}
	if body := readFile(t, w.path(".claude", "agents", "docket-build-standard.md")); !strings.Contains(body, "opus-5") {
		t.Errorf("pin not rendered:\n%s", body)
	}
}

func TestInstallUpgradePrunesOwned(t *testing.T) {
	w := newWorld(t)
	root := w.path(".toy")
	mkdirAll(t, root)
	v1 := toy{name: "toy", root: root, files: map[string]string{"a.md": "a1\n", "b.md": "b1\n"}}
	if out := install.Install(w.toyOptions(v1)); out.Err != nil {
		t.Fatalf("first Install: %v", out.Err)
	}

	v2 := toy{name: "toy", root: root, files: map[string]string{"a.md": "a1\n"}}
	out := install.Install(w.toyOptions(v2))
	if out.Err != nil {
		t.Fatalf("upgrade: %v (reason %q)", out.Err, out.Reason)
	}
	if !hasAction(out, install.OpRemove, filepath.Join(root, "b.md")) {
		t.Errorf("stale target not pruned: %v", out.Actions)
	}
	if _, err := os.Lstat(filepath.Join(root, "b.md")); !os.IsNotExist(err) {
		t.Errorf("pruned file still present: %v", err)
	}
	if readFile(t, filepath.Join(root, "a.md")) != "a1\n" {
		t.Errorf("surviving target was disturbed")
	}
	state := loadState(t, w.roots)
	for _, rec := range state.Targets {
		if strings.HasSuffix(rec.Path, "b.md") {
			t.Errorf("state still records the pruned target")
		}
	}
}

func TestInstallUpgradeDriftBlocks(t *testing.T) {
	w := newWorld(t)
	root := w.path(".toy")
	mkdirAll(t, root)
	v1 := toy{name: "toy", root: root, files: map[string]string{"a.md": "a1\n", "b.md": "b1\n"}}
	if out := install.Install(w.toyOptions(v1)); out.Err != nil {
		t.Fatalf("first Install: %v", out.Err)
	}
	// The user has since edited the target the upgrade would drop. Its bytes
	// are no longer ours to delete.
	writeFile(t, filepath.Join(root, "b.md"), "the user's own notes\n")
	before := snapshot(t, w.home)
	stateBefore := readFile(t, w.roots.StatePath())

	v2 := toy{name: "toy", root: root, files: map[string]string{"a.md": "a2\n"}}
	out := install.Install(w.toyOptions(v2))
	if out.Reason != install.ReasonInstallationDrift {
		t.Fatalf("reason = %q, want %q (err %v)", out.Reason, install.ReasonInstallationDrift, out.Err)
	}
	if out.Applied {
		t.Fatalf("blocked upgrade reported applied work")
	}
	assertUnchanged(t, before, snapshot(t, w.home), "drifted prune")
	if readFile(t, w.roots.StatePath()) != stateBefore {
		t.Errorf("state republished despite a blocked upgrade")
	}
}

// Change 0351: a managed block that leaves the plan is no longer silently
// retained. It becomes a proof-gated removal — the block's own lines are struck
// while every surrounding user byte survives, the file is left in place, and no
// stale record remains.
func TestManagedBlockPruneRetiresBlockAndPreservesProse(t *testing.T) {
	w := newWorld(t)
	root := w.path(".toy")
	mkdirAll(t, root)
	notes := filepath.Join(root, "NOTES.md")
	// User prose the install must never disturb, into which the block is appended.
	const prose = "# My notes\n\nkeep me exactly\n"
	writeFile(t, notes, prose)

	blocky := install.Planner{
		Name:   "toy",
		Detect: func(install.UserRoots) (bool, string) { return true, root },
		Plan: func(install.Mode, string, assets.Catalog) ([]install.Target, error) {
			return []install.Target{{
				Path:       notes,
				Kind:       install.KindManagedBlock,
				BlockName:  "dispatch",
				Annotation: "managed by docket",
				Content:    []byte("hello"),
				Role:       "dispatch",
			}}, nil
		},
	}
	o := w.options(nil)
	o.Planners = []install.Planner{blocky}
	if out := install.Install(o); out.Err != nil {
		t.Fatalf("first Install: %v", out.Err)
	}
	withBlock := readFile(t, notes)
	if !strings.Contains(withBlock, "docket:dispatch:start") {
		t.Fatalf("first install did not write the managed block:\n%s", withBlock)
	}

	// The block leaves the plan. Its record still matches disk, so the block is
	// proven docket's and retired — not kept, and not a whole-file delete.
	empty := toy{name: "toy", root: root, files: map[string]string{"a.md": "a\n"}}
	o2 := w.options(nil)
	o2.Planners = []install.Planner{empty.planner()}
	out := install.Install(o2)
	if out.Err != nil {
		t.Fatalf("second Install: %v (reason %q)", out.Err, out.Reason)
	}
	if !hasAction(out, install.OpRemove, notes) {
		t.Errorf("the retired block was not reported as a removal; actions: %v", out.Actions)
	}
	after := readFile(t, notes)
	if strings.Contains(after, "docket:dispatch") {
		t.Errorf("the managed block was not retired:\n%s", after)
	}
	if !strings.Contains(after, "keep me exactly") || !strings.HasPrefix(after, "# My notes\n") {
		t.Errorf("surrounding user prose was not preserved:\n%s", after)
	}
	if _, err := os.Stat(notes); err != nil {
		t.Fatalf("the file was deleted rather than having its block retired: %v", err)
	}
	// No stale record: the retired block leaves the published state.
	for _, rec := range loadState(t, w.roots).Targets {
		if rec.Path == notes {
			t.Errorf("a stale record for the retired block survives: %+v", rec)
		}
	}
}

func TestInstallRecoversPendingJournal(t *testing.T) {
	w := newWorld(t)
	root := w.path(".toy")
	mkdirAll(t, root)
	x := toy{name: "toy", root: root, files: map[string]string{"a.md": "installed\n"}}
	if out := install.Install(w.toyOptions(x)); out.Err != nil {
		t.Fatalf("first Install: %v", out.Err)
	}
	target := filepath.Join(root, "a.md")

	// An interrupted run: the journal is on disk with the pre-image captured,
	// the destination has already been half-rewritten, and nobody rolled it
	// back.
	pending := install.Target{Path: target, Kind: install.KindFile, Content: []byte("half-applied\n"), Role: "agent"}
	insp, err := install.InspectTarget(pending, loadState(t, w.roots), nil)
	if err != nil {
		t.Fatalf("InspectTarget: %v", err)
	}
	txn, err := install.BeginTxn(install.RealFS{}, w.roots, []install.Inspection{insp})
	if err != nil {
		t.Fatalf("BeginTxn: %v", err)
	}
	writeFile(t, target, "half-applied\n")

	out := install.Install(w.toyOptions(x))
	if out.Err != nil {
		t.Fatalf("Install over a pending journal: %v (reason %q)", out.Err, out.Reason)
	}
	if !hasAction(out, install.OpRecover, filepath.Join(w.roots.TransactionsDir(), txn.ID())) {
		t.Errorf("recovery not reported: %v", out.Actions)
	}
	if got := readFile(t, target); got != "installed\n" {
		t.Errorf("recovery did not restore the pre-image: %q", got)
	}
	if _, found, err := install.DetectRecovery(w.roots); err != nil || found {
		t.Errorf("journal survived recovery: found=%v err=%v", found, err)
	}
}

func TestInstallRefusesCorruptState(t *testing.T) {
	w := newWorld(t)
	root := w.path(".toy")
	mkdirAll(t, root)
	x := toy{name: "toy", root: root, files: map[string]string{"a.md": "a\n"}}
	if out := install.Install(w.toyOptions(x)); out.Err != nil {
		t.Fatalf("first Install: %v", out.Err)
	}
	writeFile(t, w.roots.StatePath(), "{not json")
	before := snapshot(t, w.home)

	out := install.Install(w.toyOptions(x))
	if !errors.Is(out.Err, install.ErrStateInvalid) {
		t.Fatalf("err = %v, want ErrStateInvalid", out.Err)
	}
	// Corruption is never "not installed": overwriting here would silently
	// adopt targets nothing can prove docket owns.
	assertUnchanged(t, before, snapshot(t, w.home), "corrupt state")
}

func TestInstallBlockedByDeferredCapability(t *testing.T) {
	w := newWorld(t, allHarnessDirs...)
	before := snapshot(t, w.home)
	o := w.options(nil)
	o.Config = &config.Snapshot{Diagnostics: []config.Diagnostic{{
		Code:    config.CodeDeferredCapRequested,
		Path:    "agents.claude",
		Message: "deferred capability requested",
	}}}

	out := install.Install(o)
	if out.Reason != install.ReasonDeferredCapability {
		t.Fatalf("reason = %q, want %q", out.Reason, install.ReasonDeferredCapability)
	}
	if !errors.Is(out.Err, config.ErrUnsupportedConfig) {
		t.Errorf("err = %v, want ErrUnsupportedConfig", out.Err)
	}
	assertUnchanged(t, before, snapshot(t, w.home), "blocked configuration")
}

func TestSharedAncestorOwnership(t *testing.T) {
	w := newWorld(t, ".claude", ".codex")
	if out := install.Install(w.options(nil)); out.Err != nil {
		t.Fatalf("Install: %v", out.Err)
	}
	state := loadState(t, w.roots)

	claudeRoot := w.path(".claude")
	codexRoots := []string{w.path(".codex"), w.path(".agents")}
	for _, rec := range state.Targets {
		switch rec.Harness {
		case "claude":
			for _, r := range codexRoots {
				if strings.HasPrefix(rec.Path, r+string(filepath.Separator)) {
					t.Errorf("claude claims %s, which sits under codex's %s", rec.Path, r)
				}
			}
		case "codex":
			if strings.HasPrefix(rec.Path, claudeRoot+string(filepath.Separator)) {
				t.Errorf("codex claims %s, which sits under claude's root", rec.Path)
			}
		default:
			t.Errorf("unexpected harness %q in state", rec.Harness)
		}
	}

	// Re-running for one harness only must not sweep the other's targets: a
	// selection is a scope, never an uninstall of everything outside it.
	codexBefore := map[string]node{}
	for _, r := range codexRoots {
		for k, v := range snapshot(t, r) {
			codexBefore[r+"::"+k] = v
		}
	}
	pinned := config.AgentsTable{"claude": {"status": {Model: config.Value[string]{Value: "opus-5", Explicit: true}}}}
	o := w.options(pinned)
	o.Harnesses = []string{"claude"}
	out := install.Install(o)
	if out.Err != nil {
		t.Fatalf("scoped Install: %v (reason %q)", out.Err, out.Reason)
	}
	for _, a := range out.Actions {
		for _, r := range codexRoots {
			if strings.HasPrefix(a.Path, r+string(filepath.Separator)) {
				t.Errorf("a claude-scoped install acted on %s (%s)", a.Path, a.Op)
			}
		}
	}
	codexAfter := map[string]node{}
	for _, r := range codexRoots {
		for k, v := range snapshot(t, r) {
			codexAfter[r+"::"+k] = v
		}
	}
	assertUnchanged(t, codexBefore, codexAfter, "codex material under a claude-scoped install")

	after := loadState(t, w.roots)
	if !contains(after.Harnesses, "codex") {
		t.Errorf("state forgot codex: %v", after.Harnesses)
	}
	if countHarness(after, "codex") != countHarness(state, "codex") {
		t.Errorf("codex records changed: %d -> %d", countHarness(state, "codex"), countHarness(after, "codex"))
	}
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func countHarness(s *install.State, name string) int {
	n := 0
	for _, rec := range s.Targets {
		if rec.Harness == name {
			n++
		}
	}
	return n
}

func TestRepoLayerNeverLoaded(t *testing.T) {
	w := newWorld(t, ".claude")
	o := w.options(nil)
	o.Harnesses = []string{"claude"}
	if out := install.Install(o); out.Err != nil {
		t.Fatalf("first Install: %v", out.Err)
	}
	before := snapshot(t, w.home)
	stateBefore := readFile(t, w.roots.StatePath())

	// A repository configuration sitting in the working directory is not an
	// input to this operation: the service takes a resolved snapshot, never a
	// path, so there is nothing for a repo layer to reach.
	repo := testsupport.TempDir(t)
	writeFile(t, filepath.Join(repo, ".docket.yml"), "agents:\n  claude:\n    build-standard:\n      model: sonnet-9\n")
	t.Chdir(repo)

	out := install.Install(w.options(nil))
	if out.Err != nil {
		t.Fatalf("second Install: %v (reason %q)", out.Err, out.Reason)
	}
	if out.Applied || len(machineActions(out)) != 0 {
		t.Fatalf("a repo-local .docket.yml changed the installation: %v", actionPaths(out))
	}
	assertUnchanged(t, before, snapshot(t, w.home), "repo-local config")
	if readFile(t, w.roots.StatePath()) != stateBefore {
		t.Errorf("state changed under a repo-local config")
	}
}

// ---------------------------------------------------------------------------
// The exclusive installation lock
// ---------------------------------------------------------------------------

// holdInstallLock takes the installation lock the way a second docket process
// would: an independent descriptor on the same file, flocked exclusively. An
// flock belongs to the open file description rather than to the process, so
// this contends with the installer's own acquisition even from inside the same
// test binary — which is what makes a concurrency defect testable without
// forking one.
func holdInstallLock(t *testing.T, roots install.UserRoots) func() {
	t.Helper()
	mkdirAll(t, roots.DataRoot)
	f, err := os.OpenFile(roots.LockPath(), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatalf("opening %s: %v", roots.LockPath(), err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatalf("flocking %s: %v", roots.LockPath(), err)
	}
	released := false
	release := func() {
		if released {
			return
		}
		released = true
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
	}
	t.Cleanup(release)
	return release
}

// A journal on disk says an installation was interrupted; it does not say by
// whom. Without the lock a second run reads a LIVE run's journal as wreckage
// and rolls it back mid-apply, leaving a world neither journal describes. The
// lock is what tells the two apart.
func TestInstallRefusesWhileAnotherRunHoldsTheLock(t *testing.T) {
	w := newWorld(t)
	root := w.path(".toy")
	mkdirAll(t, root)
	x := toy{name: "toy", root: root, files: map[string]string{"a.md": "installed\n"}}
	if out := install.Install(w.toyOptions(x)); out.Err != nil {
		t.Fatalf("first Install: %v", out.Err)
	}
	target := filepath.Join(root, "a.md")

	// Another run, mid-apply: its journal is published, its pre-image captured,
	// and its destination already rewritten. On disk this is indistinguishable
	// from an interrupted run — the holder of the lock is the difference.
	pending := install.Target{Path: target, Kind: install.KindFile, Content: []byte("half-applied\n"), Role: "agent"}
	insp, err := install.InspectTarget(pending, loadState(t, w.roots), nil)
	if err != nil {
		t.Fatalf("InspectTarget: %v", err)
	}
	txn, err := install.BeginTxn(install.RealFS{}, w.roots, []install.Inspection{insp})
	if err != nil {
		t.Fatalf("BeginTxn: %v", err)
	}
	writeFile(t, target, "half-applied\n")
	release := holdInstallLock(t, w.roots)
	before := snapshot(t, w.home)

	out := install.Install(w.toyOptions(x))
	if out.Reason != install.ReasonInstallInProgress {
		t.Fatalf("reason = %q, want %q (err %v)", out.Reason, install.ReasonInstallInProgress, out.Err)
	}
	if !errors.Is(out.Err, install.ErrInstallLocked) {
		t.Errorf("err = %v, want ErrInstallLocked", out.Err)
	}
	if out.Applied {
		t.Errorf("a refused install reported applied work")
	}
	assertUnchanged(t, before, snapshot(t, w.home), "install under a held lock")
	if id, found, err := install.DetectRecovery(w.roots); err != nil || !found || id != txn.ID() {
		t.Fatalf("the live run's journal was rolled back: found=%v id=%q err=%v", found, id, err)
	}

	// Once the holder is gone the very same journal IS orphaned — an flock dies
	// with its process — and the next run recovers it.
	release()
	out = install.Install(w.toyOptions(x))
	if out.Err != nil {
		t.Fatalf("Install after the lock was released: %v (reason %q)", out.Err, out.Reason)
	}
	if !hasAction(out, install.OpRecover, filepath.Join(w.roots.TransactionsDir(), txn.ID())) {
		t.Errorf("recovery not reported: %v", out.Actions)
	}
	if got := readFile(t, target); got != "installed\n" {
		t.Errorf("recovery did not restore the pre-image: %q", got)
	}
}

// A run killed while holding the lock leaves the lock FILE behind and takes the
// flock with it. Were the file's existence the lock, that crash would refuse
// every installation from then on.
func TestInstallProceedsOverAStaleLockFile(t *testing.T) {
	w := newWorld(t)
	root := w.path(".toy")
	mkdirAll(t, root)
	x := toy{name: "toy", root: root, files: map[string]string{"a.md": "installed\n"}}
	writeFile(t, w.roots.LockPath(), "left behind by a killed run\n")

	out := install.Install(w.toyOptions(x))
	if out.Err != nil {
		t.Fatalf("Install over a stale lock file: %v (reason %q)", out.Err, out.Reason)
	}
	if !out.Applied {
		t.Errorf("the install did no work")
	}
	if readFile(t, filepath.Join(root, "a.md")) != "installed\n" {
		t.Errorf("the target was not written")
	}
}

// The lock spans one run, not one machine: two installs back to back must both
// proceed, including the second one whose only outcome is a no-op.
func TestSequentialInstallsReleaseTheLock(t *testing.T) {
	w := newWorld(t)
	root := w.path(".toy")
	mkdirAll(t, root)
	x := toy{name: "toy", root: root, files: map[string]string{"a.md": "installed\n"}}

	for i, want := range []bool{true, false} {
		out := install.Install(w.toyOptions(x))
		if out.Err != nil {
			t.Fatalf("Install %d: %v (reason %q)", i+1, out.Err, out.Reason)
		}
		if out.Applied != want {
			t.Errorf("Install %d applied = %v, want %v", i+1, out.Applied, want)
		}
		// A lock the previous run leaked would be indistinguishable from a run
		// still in flight, so the release is asserted from outside.
		holdInstallLock(t, w.roots)()
	}
}

// ---------------------------------------------------------------------------
// Check
// ---------------------------------------------------------------------------

// panicFS refuses every mutation. Check must be read-only, and the guard is
// double: this seam catches a write routed through FSOps, and the snapshot
// compare below catches one that bypasses it.
type panicFS struct{}

func (panicFS) WriteFile(path string, _ []byte, _ os.FileMode) error {
	panic("install check wrote " + path)
}
func (panicFS) Chmod(path string, _ os.FileMode) error {
	panic("install check chmodded " + path)
}
func (panicFS) Rename(old, _ string) error   { panic("install check renamed " + old) }
func (panicFS) Symlink(_, path string) error { panic("install check linked " + path) }
func (panicFS) Remove(path string) error     { panic("install check removed " + path) }
func (panicFS) MkdirAll(path string, _ os.FileMode) error {
	panic("install check created " + path)
}

func TestCheckReadOnly(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(t *testing.T, w *world) // runs after a healthy install unless installed is false
		install bool
		reason  string
	}{
		{
			name:    "healthy installation",
			install: true,
			reason:  "",
		},
		{
			name:    "nothing installed",
			install: false,
			reason:  install.ReasonInstallationRequired,
		},
		{
			name:    "drifted target",
			install: true,
			arrange: func(t *testing.T, w *world) {
				p := w.path(".claude", "agents", "docket-status.md")
				writeFile(t, p, readFile(t, p)+"\nedited by hand\n")
			},
			reason: install.ReasonInstallationDrift,
		},
		{
			name:    "pending journal",
			install: true,
			arrange: func(t *testing.T, w *world) {
				target := install.Target{
					Path:    w.path(".claude", "agents", "docket-status.md"),
					Kind:    install.KindFile,
					Content: []byte("pending\n"),
					Role:    "agent",
				}
				insp, err := install.InspectTarget(target, nil, nil)
				if err != nil {
					t.Fatalf("InspectTarget: %v", err)
				}
				insp.Disposition = install.DispositionUpdate
				if _, err := install.BeginTxn(install.RealFS{}, w.roots, []install.Inspection{insp}); err != nil {
					t.Fatalf("BeginTxn: %v", err)
				}
			},
			reason: install.ReasonTransactionRecoveryRequired,
		},
		{
			name:    "asset protocol mismatch",
			install: true,
			arrange: func(t *testing.T, w *world) {
				body := readFile(t, w.roots.StatePath())
				writeFile(t, w.roots.StatePath(),
					strings.Replace(body, `"asset_protocol": 1`, `"asset_protocol": 99`, 1))
			},
			reason: install.ReasonAssetProtocolMismatch,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, ".claude")
			if tc.install {
				o := w.options(nil)
				o.Harnesses = []string{"claude"}
				if out := install.Install(o); out.Err != nil {
					t.Fatalf("arranging the installation: %v (reason %q)", out.Err, out.Reason)
				}
			}
			if tc.arrange != nil {
				tc.arrange(t, w)
			}

			homeBefore := snapshot(t, w.home)
			dataBefore := snapshot(t, w.data)

			o := w.options(nil)
			o.Harnesses = []string{"claude"}
			o.FS = panicFS{}
			out := install.Check(o)

			if out.Reason != tc.reason {
				t.Errorf("reason = %q, want %q (err %v)", out.Reason, tc.reason, out.Err)
			}
			if out.Applied {
				t.Errorf("check reported applied work")
			}
			if tc.reason == "" && out.Err != nil {
				t.Errorf("healthy check returned %v", out.Err)
			}
			if tc.reason != "" && out.Err == nil {
				t.Errorf("failing check returned no error")
			}
			assertUnchanged(t, homeBefore, snapshot(t, w.home), "check over the home")
			assertUnchanged(t, dataBefore, snapshot(t, w.data), "check over the data root")
		})
	}
}

func TestCheckNamesTheDriftedTarget(t *testing.T) {
	w := newWorld(t, ".claude")
	o := w.options(nil)
	o.Harnesses = []string{"claude"}
	if out := install.Install(o); out.Err != nil {
		t.Fatalf("Install: %v", out.Err)
	}
	drifted := w.path(".claude", "agents", "docket-status.md")
	writeFile(t, drifted, "replaced\n")

	o.FS = panicFS{}
	out := install.Check(o)
	if out.Reason != install.ReasonInstallationDrift {
		t.Fatalf("reason = %q", out.Reason)
	}
	action, ok := findAction(out, install.OpDrift, drifted)
	if !ok {
		t.Fatalf("drift action missing for %s: %v", drifted, out.Actions)
	}
	// A conflict is a dead end whichever operation found it, so `check` states
	// the same way forward `install` would have.
	for _, want := range []string{install.ReasonOwnershipConflict, "no longer matches the recorded install", "re-run"} {
		if !strings.Contains(action.Detail, want) {
			t.Errorf("drift detail = %q, want it to contain %q", action.Detail, want)
		}
	}
}

// A release install records no binary: the downloader placed it and its own
// record says where. Check reads that record and classifies the alias beside
// the binary it names, reporting a missing one as a finding, never drift.
func TestCheckReportsTheReleaseAlias(t *testing.T) {
	w := newWorld(t, ".claude")
	o := w.options(nil)
	o.Harnesses = []string{"claude"}
	if out := install.Install(o); out.Err != nil {
		t.Fatalf("Install: %v (reason %q)", out.Err, out.Reason)
	}
	bin := filepath.Join(w.home, ".local", "bin")
	mkdirAll(t, bin)
	binary := filepath.Join(bin, "docket")
	writeFile(t, binary, "release binary\n")
	writeFile(t, filepath.Join(w.home, ".local", "state", "docket", "release-binary.record"),
		"path="+binary+"\nversion=v1.0.0\nsha256=x\n")

	check := o
	check.FS = panicFS{}
	out := install.Check(check)
	if out.Reason != "" || out.Err != nil {
		t.Fatalf("check: reason %q err %v", out.Reason, out.Err)
	}
	if len(out.AliasFindings) != 1 || out.AliasFindings[0].Kind != install.AliasMissing ||
		out.AliasFindings[0].Path != filepath.Join(bin, install.AliasName) {
		t.Fatalf("alias findings = %+v, want one missing", out.AliasFindings)
	}

	if err := os.Symlink("docket", filepath.Join(bin, install.AliasName)); err != nil {
		t.Fatal(err)
	}
	if out := install.Check(check); out.Err != nil || len(out.AliasFindings) != 0 {
		t.Fatalf("a healthy release alias: err %v findings %+v", out.Err, out.AliasFindings)
	}

	// An alias that cannot be resolved is a foreign finding, never a failed
	// check: the downloader's final `install check` must still exit clean.
	if err := os.Remove(filepath.Join(bin, install.AliasName)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(install.AliasName, filepath.Join(bin, install.AliasName)); err != nil {
		t.Fatal(err)
	}
	if out := install.Check(check); out.Err != nil || out.Reason != "" ||
		len(out.AliasFindings) != 1 || out.AliasFindings[0].Kind != install.AliasForeign {
		t.Fatalf("a self-looping release alias: reason %q err %v findings %+v", out.Reason, out.Err, out.AliasFindings)
	}
}

func TestCheckDetectsMissingVersionTree(t *testing.T) {
	w := newWorld(t, ".claude")
	o := w.options(nil)
	o.Harnesses = []string{"claude"}
	if out := install.Install(o); out.Err != nil {
		t.Fatalf("Install: %v", out.Err)
	}
	tree := filepath.Dir(w.roots.VersionDir(embeddedCatalog(t).Manifest.AssetSetID))
	if err := os.RemoveAll(tree); err != nil {
		t.Fatalf("removing the version tree: %v", err)
	}

	o.FS = panicFS{}
	out := install.Check(o)
	if out.Reason != install.ReasonInstallationDrift {
		t.Fatalf("reason = %q, want %q (err %v)", out.Reason, install.ReasonInstallationDrift, out.Err)
	}
}

// Check is read-only, and the installation lock is a write lock. Taking it
// would make `install check` mutate the data root — and would make a report
// impossible for exactly the person most likely to want one: someone watching
// an install that is still running.
func TestCheckNeverTakesTheLock(t *testing.T) {
	w := newWorld(t, ".claude")
	o := w.options(nil)
	o.Harnesses = []string{"claude"}
	if out := install.Install(o); out.Err != nil {
		t.Fatalf("Install: %v (reason %q)", out.Err, out.Reason)
	}
	// The install left the lock file behind; removing it makes any reappearance
	// unambiguously check's doing.
	if err := os.Remove(w.roots.LockPath()); err != nil {
		t.Fatalf("removing the lock file: %v", err)
	}

	o.FS = panicFS{}
	if out := install.Check(o); out.Reason != "" || out.Err != nil {
		t.Fatalf("healthy check: reason %q err %v", out.Reason, out.Err)
	}
	if _, err := os.Lstat(w.roots.LockPath()); !os.IsNotExist(err) {
		t.Errorf("check created the installation lock: %v", err)
	}

	// And a check taken while another run holds the lock still answers, rather
	// than refusing or waiting.
	holdInstallLock(t, w.roots)
	if out := install.Check(o); out.Reason != "" || out.Err != nil {
		t.Errorf("check under a held lock: reason %q err %v", out.Reason, out.Err)
	}
}

// A real Claude install over a realistic settings.json adds the finalize rules
// after the user's own, is a byte-identical no-op the second time, and uninstall
// restores the user's file exactly.
func TestInstallClaudeAllowRulesKeepEveryUserByte(t *testing.T) {
	w := newWorld(t, ".claude")
	seed := "{\n  \"model\": \"opus\",\n  \"permissions\": {\n    \"allow\": [\n      \"Bash(git status:*)\"\n    ],\n" +
		"    \"deny\": [\n      \"Bash(rm -rf:*)\"\n    ],\n    \"defaultMode\": \"acceptEdits\"\n  }\n}\n"
	settings := w.path(".claude", "settings.json")
	writeFile(t, settings, seed)
	if out := install.Install(w.options(nil)); out.Err != nil || !out.Applied {
		t.Fatalf("Install: %v (reason %q)", out.Err, out.Reason)
	}
	body := readFile(t, settings)
	var doc struct {
		Permissions struct {
			Allow       []string `json:"allow"`
			Deny        []string `json:"deny"`
			DefaultMode string   `json:"defaultMode"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatalf("decoding settings: %v", err)
	}
	want := []string{"Bash(git status:*)", harness.ClaudeFinalizePublishAllowRule, harness.ClaudeFinalizeMergeAllowRule}
	if !reflect.DeepEqual(doc.Permissions.Allow, want) || !reflect.DeepEqual(doc.Permissions.Deny, []string{"Bash(rm -rf:*)"}) ||
		doc.Permissions.DefaultMode != "acceptEdits" || !strings.Contains(body, harness.ClaudeDispatchHookCommand) {
		t.Errorf("settings after install:\n%s", body)
	}
	if again := install.Install(w.options(nil)); again.Err != nil || again.Applied || readFile(t, settings) != body {
		t.Errorf("second Install: err %v, applied %v (want a byte-identical no-op)", again.Err, again.Applied)
	}
	u := install.Uninstall(install.UninstallOptions{Roots: w.roots, FS: install.RealFS{},
		SupportedHarnesses: []string{"claude", "codex", "cursor", "opencode"}})
	if u.Err != nil || readFile(t, settings) != seed {
		t.Errorf("Uninstall: err %v; settings now\n%s", u.Err, readFile(t, settings))
	}
}

// TestInstallReplacesV1OpenCodeFiles proves the upgrade from docket's OpenCode
// v1 files: a recorded, unmodified plugin and agent file are rewritten, and an
// edited plugin is kept and named.
func TestInstallReplacesV1OpenCodeFiles(t *testing.T) {
	const v1Plugin = "export const DcktInstructions = async ({ $, directory }) => ({\n" +
		"  \"experimental.chat.system.transform\": async (_input, output) => {},\n" +
		"})\n"
	const v1Agent = "---\ndescription: 'x'\nmode: subagent\nmodel: openrouter/x/y\nreasoningEffort: medium\n---\n\nbody\n"
	agents := config.AgentsTable{"opencode": {"status": {
		Model:  config.Value[string]{Value: "openrouter/x/y"},
		Effort: config.Value[string]{Value: "low"},
	}}}
	setup := func(t *testing.T) (*world, string, string) {
		t.Helper()
		w := newWorld(t, ".config/opencode")
		plugin := w.path(".config", "opencode", "plugins", harness.OpenCodePluginFile)
		agent := w.path(".config", "opencode", "agents", "docket-status.md")
		o := w.options(agents)
		for i := range o.Planners {
			if o.Planners[i].Name != opencode.Name {
				continue
			}
			plan := o.Planners[i].Plan
			o.Planners[i].Plan = func(mode install.Mode, assetsDir string, cat assets.Catalog) ([]install.Target, error) {
				targets, err := plan(mode, assetsDir, cat)
				for j := range targets {
					switch targets[j].Path {
					case plugin:
						targets[j].Content = []byte(v1Plugin)
					case agent:
						targets[j].Content = []byte(v1Agent)
					}
				}
				return targets, err
			}
		}
		if out := install.Install(o); out.Err != nil {
			t.Fatalf("v1 Install: %v (reason %q)", out.Err, out.Reason)
		}
		if readFile(t, plugin) != v1Plugin || readFile(t, agent) != v1Agent {
			t.Fatalf("the v1 fixture did not land")
		}
		return w, plugin, agent
	}

	t.Run("unmodified files are replaced", func(t *testing.T) {
		w, plugin, agent := setup(t)
		if out := install.Install(w.options(agents)); out.Err != nil || !out.Applied {
			t.Fatalf("v2 Install: applied=%v err=%v (reason %q)", out.Applied, out.Err, out.Reason)
		}
		if got := readFile(t, plugin); got != harness.OpenCodePlugin {
			t.Errorf("plugin not replaced:\n%s", got)
		}
		body := readFile(t, agent)
		if !strings.Contains(body, "\nmodel: openrouter/x/y#low\n") || strings.Contains(body, "reasoningEffort") {
			t.Errorf("agent file not replaced:\n%s", body)
		}
	})

	t.Run("an edited plugin is kept and named", func(t *testing.T) {
		w, plugin, _ := setup(t)
		edited := v1Plugin + "// mine\n"
		writeFile(t, plugin, edited)
		out := install.Install(w.options(agents))
		if out.Reason != install.ReasonOwnershipConflict || !hasAction(out, install.OpConflict, plugin) {
			t.Fatalf("reason = %q, actions %v; want a conflict naming %s", out.Reason, out.Actions, plugin)
		}
		if got := readFile(t, plugin); got != edited {
			t.Errorf("the user's edit was overwritten:\n%s", got)
		}
	})
}
