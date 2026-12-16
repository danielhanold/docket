package app

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danielhanold/docket/internal/config"
	"github.com/danielhanold/docket/internal/gitcli"
	"github.com/danielhanold/docket/internal/layout"
	"github.com/danielhanold/docket/internal/reposetup"
)

// preparableFacts returns a healthy-topology, attached, at-tip facts value: the
// remote metadata branch is a published parentless root, no live surface remains,
// and the local .docket worktree is registered and clean at the remote tip. A test
// perturbs one field (and passes the matching sync relationship) to exercise a
// single disposition row in isolation.
func preparableFacts() reposetup.Facts {
	return reposetup.Facts{
		RemoteConfigured:    reposetup.PresencePresent,
		RemoteDefaultBranch: reposetup.BranchFact{Presence: reposetup.PresencePresent, Tip: "d0"},
		RemoteIntegration:   reposetup.BranchFact{Presence: reposetup.PresencePresent, Tip: "i0"},
		RemoteMetadata:      reposetup.BranchFact{Presence: reposetup.PresencePresent, Tip: "m9"},
		MetadataRoot:        reposetup.RootParentless,
		LiveSurface:         reposetup.PresenceAbsent,
		LocalMetadata:       reposetup.BranchFact{Presence: reposetup.PresencePresent, Tip: "m9"},
		MetadataWorktreeRef: ".docket",
		DocketWorktree: reposetup.WorktreeFact{
			Presence:     reposetup.PresencePresent,
			Registered:   reposetup.PresencePresent,
			Clean:        reposetup.PresencePresent,
			Synchronized: reposetup.PresencePresent,
		},
		LocalMetadataSync: reposetup.SyncCurrent,
	}
}

// findingCode returns the single verdict finding code, failing the test when the
// verdict carries no finding.
func findingCode(t *testing.T, v prepareVerdict) string {
	t.Helper()
	if v.finding == nil {
		t.Fatalf("verdict %q carries no finding", v.disposition)
	}
	return v.finding.Code
}

// TestRepositoryPrepareFreshRefusesWithInitRemedy — a fresh repository refuses
// with the exact `docket repository init` remedy.
func TestRepositoryPrepareFreshRefusesWithInitRemedy(t *testing.T) {
	f := preparableFacts()
	f.RemoteMetadata = reposetup.BranchFact{Presence: reposetup.PresenceAbsent}
	f.LiveSurface = reposetup.PresenceAbsent

	f.LocalMetadataSync = reposetup.SyncUnknown
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionRefused {
		t.Fatalf("disposition = %q, want refused", v.disposition)
	}
	if v.state != reposetup.StateFresh {
		t.Errorf("state = %q, want fresh", v.state)
	}
	if code := findingCode(t, v); code != "repository-fresh" {
		t.Errorf("finding code = %q, want repository-fresh", code)
	}
	if !strings.Contains(v.finding.Remedy, "docket repository init") {
		t.Errorf("remedy %q must contain exactly \"docket repository init\"", v.finding.Remedy)
	}
	if v.action != prepareActionNone {
		t.Errorf("a refusal must plan no action, got %v", v.action)
	}
}

// TestRepositoryPrepareLegacyRefusesWithMigrateRemedy — a legacy live surface
// refuses with the exact `docket repository migrate` remedy.
func TestRepositoryPrepareLegacyRefusesWithMigrateRemedy(t *testing.T) {
	f := preparableFacts()
	f.RemoteMetadata = reposetup.BranchFact{Presence: reposetup.PresenceAbsent}
	f.LiveSurface = reposetup.PresencePresent

	f.LocalMetadataSync = reposetup.SyncUnknown
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionRefused || v.state != reposetup.StateLegacy {
		t.Fatalf("verdict = %q/%q, want refused/legacy", v.disposition, v.state)
	}
	if code := findingCode(t, v); code != "repository-legacy" {
		t.Errorf("finding code = %q, want repository-legacy", code)
	}
	if !strings.Contains(v.finding.Remedy, "docket repository migrate") {
		t.Errorf("remedy %q must contain exactly \"docket repository migrate\"", v.finding.Remedy)
	}
}

// TestRepositoryPrepareHealthyMissingWorktreeAttaches — a healthy remote with no
// local .docket worktree applies, recording the attach against the pinned remote
// metadata revision.
func TestRepositoryPrepareHealthyMissingWorktreeAttaches(t *testing.T) {
	f := preparableFacts()
	f.DocketWorktree = reposetup.WorktreeFact{Presence: reposetup.PresenceAbsent}
	f.LocalMetadata = reposetup.BranchFact{Presence: reposetup.PresenceAbsent}

	f.LocalMetadataSync = reposetup.SyncUnknown
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionApplied {
		t.Fatalf("disposition = %q, want applied", v.disposition)
	}
	if v.action != prepareActionAttach {
		t.Errorf("action = %v, want attach", v.action)
	}
	if v.targetRev != "m9" {
		t.Errorf("targetRev = %q, want the pinned remote metadata tip m9", v.targetRev)
	}
	if v.observedTip != "" {
		t.Errorf("observedTip = %q, want empty (no local branch: create it at the target)", v.observedTip)
	}
}

// TestRepositoryPrepareAbsentWorktreeRoutesOnFreshness pins every row of the
// absent-.docket table: prepare never attaches a stale, ahead, or diverged branch.
func TestRepositoryPrepareAbsentWorktreeRoutesOnFreshness(t *testing.T) {
	absent := func(local reposetup.BranchFact, rel reposetup.SyncRelation) reposetup.Facts {
		f := preparableFacts()
		f.DocketWorktree = reposetup.WorktreeFact{Presence: reposetup.PresenceAbsent}
		f.LocalMetadata = local
		f.LocalMetadataSync = rel
		return f
	}
	present := func(tip string) reposetup.BranchFact {
		return reposetup.BranchFact{Presence: reposetup.PresencePresent, Tip: tip}
	}
	rows := []struct {
		name         string
		f            reposetup.Facts
		held         reposetup.Presence
		wantDisp     string
		wantAction   prepareAction
		wantObserved string
		wantCode     string
	}{
		{"no local branch creates", absent(reposetup.BranchFact{Presence: reposetup.PresenceAbsent}, reposetup.SyncUnknown), reposetup.PresenceUnknown, PrepareDispositionApplied, prepareActionAttach, "", ""},
		{"local unknown refuses", absent(reposetup.BranchFact{}, reposetup.SyncUnknown), reposetup.PresenceUnknown, PrepareDispositionRefused, prepareActionNone, "", "prepare-local-state-unknown"},
		{"current free attaches", absent(present("m9"), reposetup.SyncCurrent), reposetup.PresenceAbsent, PrepareDispositionApplied, prepareActionAttach, "m9", ""},
		{"current held elsewhere refuses", absent(present("m9"), reposetup.SyncCurrent), reposetup.PresencePresent, PrepareDispositionRefused, prepareActionNone, "", "docket-worktree-ambiguous-registration"},
		{"current holder unknown refuses", absent(present("m9"), reposetup.SyncCurrent), reposetup.PresenceUnknown, PrepareDispositionRefused, prepareActionNone, "", "prepare-local-state-unknown"},
		{"behind free advances then attaches", absent(present("m1"), reposetup.SyncBehind), reposetup.PresenceAbsent, PrepareDispositionApplied, prepareActionAttach, "m1", ""},
		{"behind held elsewhere refuses", absent(present("m1"), reposetup.SyncBehind), reposetup.PresencePresent, PrepareDispositionRefused, prepareActionNone, "", "docket-worktree-ambiguous-registration"},
		{"behind holder unknown refuses", absent(present("m1"), reposetup.SyncBehind), reposetup.PresenceUnknown, PrepareDispositionRefused, prepareActionNone, "", "prepare-local-state-unknown"},
		{"ahead refuses", absent(present("mA"), reposetup.SyncAhead), reposetup.PresenceAbsent, PrepareDispositionRefused, prepareActionNone, "", "local-metadata-ahead"},
		{"diverged refuses", absent(present("mD"), reposetup.SyncDiverged), reposetup.PresenceAbsent, PrepareDispositionRefused, prepareActionNone, "", "local-metadata-diverged"},
		{"relation unknown refuses", absent(present("mX"), reposetup.SyncUnknown), reposetup.PresenceAbsent, PrepareDispositionRefused, prepareActionNone, "", "prepare-local-state-unknown"},
	}
	for _, row := range rows {
		v := prepareRoute(row.f, prepareHolder{presence: row.held})
		if v.disposition != row.wantDisp || v.action != row.wantAction || v.observedTip != row.wantObserved {
			t.Errorf("%s: verdict %q/%v observed %q, want %q/%v observed %q", row.name, v.disposition, v.action, v.observedTip, row.wantDisp, row.wantAction, row.wantObserved)
		}
		if row.wantCode != "" && (v.finding == nil || v.finding.Code != row.wantCode) {
			t.Errorf("%s: finding %+v, want code %s", row.name, v.finding, row.wantCode)
		}
		if row.wantDisp == PrepareDispositionApplied && v.targetRev != "m9" {
			t.Errorf("%s: targetRev = %q, want m9", row.name, v.targetRev)
		}
	}
}

// TestRepositoryPrepareHeldByStaleRegistrationNamesPrune — a docket branch held by a
// leftover registration (the deleted .docket's own, or one Git lists as prunable)
// refuses naming `git worktree prune`; a live holder never does.
func TestRepositoryPrepareHeldByStaleRegistrationNamesPrune(t *testing.T) {
	for _, rel := range []reposetup.SyncRelation{reposetup.SyncCurrent, reposetup.SyncBehind} {
		f := preparableFacts()
		f.DocketWorktree = reposetup.WorktreeFact{Presence: reposetup.PresenceAbsent}
		f.LocalMetadata = reposetup.BranchFact{Presence: reposetup.PresencePresent, Tip: "m1"}
		f.LocalMetadataSync = rel
		stale := prepareRoute(f, prepareHolder{presence: reposetup.PresencePresent, stale: true})
		if stale.disposition != PrepareDispositionRefused || stale.finding == nil ||
			stale.finding.Code != string(FCDocketWorktreeAmbiguousRegistration) ||
			!strings.Contains(stale.finding.Remedy, "git worktree prune") {
			t.Errorf("%v stale holder: verdict %q finding %+v, want refused naming git worktree prune", rel, stale.disposition, stale.finding)
		}
		live := prepareRoute(f, prepareHolder{presence: reposetup.PresencePresent})
		if live.finding == nil || strings.Contains(live.finding.Remedy, "prune") {
			t.Errorf("%v live holder: finding %+v, want a remedy that never names prune", rel, live.finding)
		}
	}
}

// TestRepositoryPrepareCleanBehindFastForwards — a clean, strictly-behind worktree
// applies, fast-forwarding to the pinned remote metadata revision.
func TestRepositoryPrepareCleanBehindFastForwards(t *testing.T) {
	f := preparableFacts()
	f.LocalMetadata.Tip = "m1" // behind m9
	f.DocketWorktree.Synchronized = reposetup.PresenceAbsent

	f.LocalMetadataSync = reposetup.SyncBehind
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionApplied {
		t.Fatalf("disposition = %q, want applied", v.disposition)
	}
	if v.action != prepareActionFastForward {
		t.Errorf("action = %v, want fast-forward", v.action)
	}
	if v.targetRev != "m9" {
		t.Errorf("targetRev = %q, want the pinned remote metadata tip m9", v.targetRev)
	}
	if v.observedTip != "m1" {
		t.Errorf("observedTip = %q, want the router's local tip m1 (the compare-and-swap source)", v.observedTip)
	}
}

// TestRepositoryPrepareCleanCurrentIsNoOp — a worktree already at the pinned
// revision is a no-op with no planned effect.
func TestRepositoryPrepareCleanCurrentIsNoOp(t *testing.T) {
	f := preparableFacts()
	f.LocalMetadataSync = reposetup.SyncCurrent
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionNoOp {
		t.Fatalf("disposition = %q, want no-op", v.disposition)
	}
	if v.action != prepareActionNone {
		t.Errorf("action = %v, want none", v.action)
	}
	if v.state != reposetup.StateHealthy {
		t.Errorf("state = %q, want healthy", v.state)
	}
}

// TestRepositoryPrepareDirtyRefuses — a dirty .docket worktree refuses without a
// touch.
func TestRepositoryPrepareDirtyRefuses(t *testing.T) {
	f := preparableFacts()
	f.DocketWorktree.Clean = reposetup.PresenceAbsent

	f.LocalMetadataSync = reposetup.SyncCurrent
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionRefused || v.action != prepareActionNone {
		t.Fatalf("verdict = %q/%v, want refused/none", v.disposition, v.action)
	}
	if code := findingCode(t, v); code != "metadata-worktree-dirty" {
		t.Errorf("finding code = %q, want metadata-worktree-dirty", code)
	}
}

// TestRepositoryPrepareAheadRefuses — a local branch ahead of the remote refuses;
// prepare never rewinds or force-updates.
func TestRepositoryPrepareAheadRefuses(t *testing.T) {
	f := preparableFacts()
	f.LocalMetadata.Tip = "mA"
	f.DocketWorktree.Synchronized = reposetup.PresenceAbsent

	f.LocalMetadataSync = reposetup.SyncAhead
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionRefused || v.action != prepareActionNone {
		t.Fatalf("verdict = %q/%v, want refused/none", v.disposition, v.action)
	}
	if code := findingCode(t, v); code != "local-metadata-ahead" {
		t.Errorf("finding code = %q, want local-metadata-ahead", code)
	}
}

// TestRepositoryPrepareDivergedRefuses — a diverged local branch refuses.
func TestRepositoryPrepareDivergedRefuses(t *testing.T) {
	f := preparableFacts()
	f.LocalMetadata.Tip = "mD"
	f.DocketWorktree.Synchronized = reposetup.PresenceAbsent

	f.LocalMetadataSync = reposetup.SyncDiverged
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionRefused {
		t.Fatalf("disposition = %q, want refused", v.disposition)
	}
	if code := findingCode(t, v); code != "local-metadata-diverged" {
		t.Errorf("finding code = %q, want local-metadata-diverged", code)
	}
}

// TestRepositoryPrepareForeignRefuses — a foreign .docket directory refuses before
// any topology decision.
func TestRepositoryPrepareForeignRefuses(t *testing.T) {
	f := preparableFacts()
	f.DocketWorktree.Foreign = true

	f.LocalMetadataSync = reposetup.SyncCurrent
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionRefused {
		t.Fatalf("disposition = %q, want refused", v.disposition)
	}
	if code := findingCode(t, v); code != "docket-dir-foreign" {
		t.Errorf("finding code = %q, want docket-dir-foreign", code)
	}
}

// TestRepositoryPrepareForeignRootRefusesAsForeign — a PROVEN foreign remote
// docket root (RootForeign, readable evidence with no ownership proof) yields the
// metadata-root-foreign refusal that sends the operator to a human.
func TestRepositoryPrepareForeignRootRefusesAsForeign(t *testing.T) {
	f := preparableFacts()
	f.MetadataRoot = reposetup.RootForeign

	f.LocalMetadataSync = reposetup.SyncCurrent
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionRefused {
		t.Fatalf("disposition = %q, want refused", v.disposition)
	}
	if v.state != reposetup.StateConflict {
		t.Errorf("state = %q, want conflict", v.state)
	}
	if code := findingCode(t, v); code != "metadata-root-foreign" {
		t.Errorf("finding code = %q, want metadata-root-foreign", code)
	}
	if v.finding.Message != reposetup.MetadataRootForeignMessage {
		t.Errorf("finding message = %q, want reposetup.MetadataRootForeignMessage", v.finding.Message)
	}
	if v.finding.Remedy != reposetup.MetadataRootForeignRemedy {
		t.Errorf("finding remedy = %q, want reposetup.MetadataRootForeignRemedy", v.finding.Remedy)
	}
}

// TestRepositoryPrepareUnknownRootRefusesAsReachability — an UNREADABLE remote
// docket root (RootUnknown, reachable while RemoteMetadata is proven present: the
// ls-remote presence probe and the object fetch are independent) must NOT be
// collapsed into the metadata-root-foreign "resolve it with a human" refusal. It
// routes to a reachability refusal whose remedy says the branch could not be read,
// mirroring reposetup.Classify (which reads RootUnknown as a generic conflict,
// never foreign) and repository_check.go.
func TestRepositoryPrepareUnknownRootRefusesAsReachability(t *testing.T) {
	f := preparableFacts()
	f.MetadataRoot = reposetup.RootUnknown // RemoteMetadata stays PresencePresent

	f.LocalMetadataSync = reposetup.SyncCurrent
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionRefused {
		t.Fatalf("disposition = %q, want refused (fail-closed, no mutation)", v.disposition)
	}
	if v.action != prepareActionNone {
		t.Errorf("action = %v, want none", v.action)
	}
	if v.state != reposetup.StateConflict {
		t.Errorf("state = %q, want conflict (mirroring Classify's generic conflict for RootUnknown)", v.state)
	}
	code := findingCode(t, v)
	if code == "metadata-root-foreign" {
		t.Fatalf("RootUnknown must NOT yield metadata-root-foreign; an unreadable root is not a proven-foreign one")
	}
	if code != "metadata-root-unresolved" {
		t.Errorf("finding code = %q, want metadata-root-unresolved", code)
	}
	// The remedy must point at reachability/retry, never at a human adjudication of
	// a foreign branch.
	if strings.Contains(v.finding.Remedy, "with a human") {
		t.Errorf("remedy %q must not send the operator to a human; the branch could not be read", v.finding.Remedy)
	}
	if !strings.Contains(v.finding.Remedy, "reachable") {
		t.Errorf("remedy %q must name reachability (retry / check connectivity)", v.finding.Remedy)
	}
}

// TestRepositoryPrepareAmbiguousRegistrationRefuses — a present-but-unregistered
// .docket worktree refuses with its own finding code.
func TestRepositoryPrepareAmbiguousRegistrationRefuses(t *testing.T) {
	f := preparableFacts()
	f.DocketWorktree.Registered = reposetup.PresenceUnknown

	f.LocalMetadataSync = reposetup.SyncCurrent
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionRefused {
		t.Fatalf("disposition = %q, want refused", v.disposition)
	}
	if code := findingCode(t, v); code != "docket-worktree-ambiguous-registration" {
		t.Errorf("finding code = %q, want docket-worktree-ambiguous-registration", code)
	}
}

// TestRepositoryPrepareProbeUnknownRefuses — a healthy topology whose local sync
// relationship could not be proven refuses (never guesses a fast-forward).
func TestRepositoryPrepareProbeUnknownRefuses(t *testing.T) {
	f := preparableFacts()
	f.LocalMetadataSync = reposetup.SyncUnknown
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionRefused {
		t.Fatalf("disposition = %q, want refused", v.disposition)
	}
	if v.action != prepareActionNone {
		t.Errorf("action = %v, want none", v.action)
	}
	if code := findingCode(t, v); code != "prepare-local-state-unknown" {
		t.Errorf("finding code = %q, want prepare-local-state-unknown", code)
	}
}

// TestRepositoryPrepareProbeErrorIsNotAbsence — an errored required topology probe
// (mapped to Unknown by the gatherer) yields an error disposition and never an
// attach. The fresh-looking absent worktree must not be read as attachable.
func TestRepositoryPrepareProbeErrorIsNotAbsence(t *testing.T) {
	root := setupProberRepoDir(t, "integration_branch: main\n")
	p := &fakeSetupProber{
		repo:       gitcli.Repository{PrimaryWorktree: root},
		defaultRef: gitcli.RefName("refs/heads/main"),
		probeErr:   errors.New("boom: ls-remote failed"), // metadata presence -> Unknown
	}
	f, _, err := gatherSetupFacts(context.Background(), p, root, true)
	if err != nil {
		t.Fatalf("gatherSetupFacts: %v", err)
	}
	if f.RemoteMetadata.Presence != reposetup.PresenceUnknown {
		t.Fatalf("RemoteMetadata.Presence = %v, want Unknown", f.RemoteMetadata.Presence)
	}

	f.LocalMetadataSync = reposetup.SyncUnknown
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	if v.disposition != PrepareDispositionError {
		t.Errorf("disposition = %q, want error (an errored probe is never a clean absence)", v.disposition)
	}
	if v.action == prepareActionAttach {
		t.Errorf("an errored metadata probe must never plan an attach")
	}
	if code := findingCode(t, v); code != "prepare-topology-unresolved" {
		t.Errorf("finding code = %q, want prepare-topology-unresolved", code)
	}
}

// countingSetupProber records the gatherRepoFacts probe calls so a test can prove
// that an invalid configuration short-circuits BEFORE any topology/sync probe.
type countingSetupProber struct {
	repo       gitcli.Repository
	defaultRef gitcli.RefName
	fetches    int
	probes     int
	changed    int
	worktrees  int
}

func (p *countingSetupProber) Discover(ctx context.Context, opts gitcli.DiscoverOptions) (gitcli.Repository, error) {
	return p.repo, nil
}
func (p *countingSetupProber) RemoteDefaultBranch(ctx context.Context, repo gitcli.Repository, remote gitcli.RemoteName) (gitcli.RefName, error) {
	return p.defaultRef, nil
}
func (p *countingSetupProber) FetchBranch(ctx context.Context, repo gitcli.Repository, remote gitcli.RemoteName, branch gitcli.RefName) (gitcli.Revision, error) {
	p.fetches++
	return gitcli.Revision{}, nil
}
func (p *countingSetupProber) ProbeRemoteBranch(ctx context.Context, repo gitcli.Repository, remote gitcli.RemoteName, ref gitcli.RefName) (gitcli.RemoteRef, error) {
	p.probes++
	return gitcli.RemoteRef{}, nil
}
func (p *countingSetupProber) OpenObjectSource(ctx context.Context, repo gitcli.Repository, rev gitcli.Revision) (gitcli.ObjectSource, error) {
	return nil, errors.New("unreachable")
}
func (p *countingSetupProber) ChangedPaths(ctx context.Context, dir string) ([]gitcli.PathChange, error) {
	p.changed++
	return nil, nil
}
func (p *countingSetupProber) ResolveRef(ctx context.Context, repo gitcli.Repository, ref gitcli.RefName) (gitcli.ObjectID, error) {
	return "", nil
}
func (p *countingSetupProber) ListWorktrees(ctx context.Context, repo gitcli.Repository) ([]gitcli.WorktreeInfo, error) {
	p.worktrees++
	return nil, nil
}
func (p *countingSetupProber) RemoteURL(ctx context.Context, repo gitcli.Repository, remote gitcli.RemoteName) (string, error) {
	return "git@github.com:o/r.git", nil
}

// TestRepositoryPrepareInvalidConfigRefusesBeforeSync — an invalid configuration
// refuses, and no synchronization/topology probe is reached: the gather fails at
// config resolution before gatherRepoFacts runs any probe.
func TestRepositoryPrepareInvalidConfigRefusesBeforeSync(t *testing.T) {
	// A malformed configuration (integration_branch typed as a sequence, not a
	// scalar) fails configuration resolution closed.
	root := setupProberRepoDir(t, "integration_branch:\n  - a\n  - b\n")
	p := &countingSetupProber{
		repo:       gitcli.Repository{PrimaryWorktree: root},
		defaultRef: gitcli.RefName("refs/heads/main"),
	}
	_, _, err := gatherSetupFacts(context.Background(), p, root, true)
	if err == nil {
		t.Fatal("invalid configuration must fail the gather")
	}
	if p.fetches != 0 || p.probes != 0 || p.changed != 0 || p.worktrees != 0 {
		t.Errorf("no topology/sync probe may run on an invalid config: fetches=%d probes=%d changed=%d worktrees=%d",
			p.fetches, p.probes, p.changed, p.worktrees)
	}

	res := prepareGatherFailure(err)
	if res.Disposition != PrepareDispositionRefused {
		t.Errorf("disposition = %q, want refused", res.Disposition)
	}
	if res.Result != ResultUnsupportedConfig {
		t.Errorf("result = %q, want unsupported-config", res.Result)
	}
}

// TestRepositoryPrepareContextFieldsTyped — the applied result's context is a
// closed typed structure: its JSON carries no DOCKET_ key and no flat string map,
// and it surfaces the resolved non-default configuration so the wiring is visible.
func TestRepositoryPrepareContextFieldsTyped(t *testing.T) {
	cfg := config.Effective{}
	cfg.IntegrationBranch.Value = "develop"
	cfg.ChangesDir.Value = "planning/changes"
	cfg.ADRsDir.Value = "planning/adrs"
	cfg.ResultsDir.Value = "planning/results"
	cfg.Finalize.Gate.Value = "local"
	cfg.Finalize.TestCommand.Value = "go run ./cmd/docket development test"
	cfg.Finalize.RequirePRApproval.Value = true
	// Resolved non-default resolver cap (change 0349): 4, not the built-in 3, so
	// the assertion proves the leaf is wired through rather than defaulted.
	cfg.Finalize.ResolverMaxAttempts.Value = 4
	// Resolved non-default repair cap (change 0419): 7, not the built-in 6, so the
	// assertion proves the leaf is wired through rather than defaulted.
	cfg.Finalize.RepairMaxAttempts.Value = 7
	// Divergent build policy: the build block mirrors build.* independently, so a
	// build command that differs from finalize's proves the two are not aliased.
	cfg.Build.Gate.Value = "off"
	cfg.Build.TestCommand.Value = "go test ./build-only"

	sc := setupContext{
		cfg:               cfg,
		repo:              gitcli.Repository{PrimaryWorktree: "/repo", CommonDir: "/repo/.git"},
		defaultBranch:     "develop",
		integrationBranch: "develop",
		layout:            layout.SharedLayout("/repo/.git", "/repo"),
	}
	f := preparableFacts()

	pc := buildPrepareContext(cfg, sc, f, "git@github.com:acme/widget.git")
	res := RepositoryPrepareResult{
		Envelope:        NewEnvelope(OperationRepositoryPrepare, ResultApplied),
		Disposition:     PrepareDispositionApplied,
		RepositoryState: string(reposetup.StateHealthy),
		Context:         pc,
	}

	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), "DOCKET_") {
		t.Errorf("result JSON must carry no DOCKET_ key: %s", raw)
	}

	// The context decodes into the closed typed shape (never a generic map), with
	// the resolved non-default values wired through.
	var decoded struct {
		Context struct {
			RepoRoot                  string `json:"repo_root"`
			OriginURL                 string `json:"origin_url"`
			IntegrationBranch         string `json:"integration_branch"`
			IntegrationBranchRevision string `json:"integration_branch_revision"`
			MetadataBranch            string `json:"metadata_branch"`
			MetadataBranchRevision    string `json:"metadata_branch_revision"`
			MetadataWorktreePath      string `json:"metadata_worktree_path"`
			MetadataRemote            string `json:"metadata_remote"`
			MetadataTrackingRef       string `json:"metadata_tracking_ref"`
			ChangesDir                string `json:"changes_dir"`
			AdrsDir                   string `json:"adrs_dir"`
			ResultsDir                string `json:"results_dir"`
			Finalize                  struct {
				Gate                string `json:"gate"`
				TestCommand         string `json:"test_command"`
				RequirePRApproval   bool   `json:"require_pr_approval"`
				ResolverMaxAttempts int    `json:"resolver_max_attempts"`
				RepairMaxAttempts   int    `json:"repair_max_attempts"`
			} `json:"finalize"`
			Build struct {
				Gate        string `json:"gate"`
				TestCommand string `json:"test_command"`
			} `json:"build"`
		} `json:"context"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	c := decoded.Context
	if c.IntegrationBranch != "develop" {
		t.Errorf("integration_branch = %q, want the resolved non-default develop", c.IntegrationBranch)
	}
	if c.IntegrationBranchRevision != "i0" {
		t.Errorf("integration_branch_revision = %q, want the pinned i0", c.IntegrationBranchRevision)
	}
	if c.MetadataBranch != layout.SharedName {
		t.Errorf("metadata_branch = %q, want %q", c.MetadataBranch, layout.SharedName)
	}
	if c.MetadataBranchRevision != "m9" {
		t.Errorf("metadata_branch_revision = %q, want the pinned m9", c.MetadataBranchRevision)
	}
	if c.MetadataWorktreePath != filepath.Join("/repo", layout.SharedWorktreeDir) {
		t.Errorf("metadata_worktree_path = %q, want the shared .docket path", c.MetadataWorktreePath)
	}
	if c.MetadataRemote != "origin" {
		t.Errorf("metadata_remote = %q, want origin", c.MetadataRemote)
	}
	if c.MetadataTrackingRef != "refs/remotes/origin/docket" {
		t.Errorf("metadata_tracking_ref = %q, want refs/remotes/origin/docket", c.MetadataTrackingRef)
	}
	// A non-default (private) layout arrives field-for-field: no metadata field
	// is a shared-spelling default (memory defaulted-param-hides-caller-wiring).
	priv := layout.PrivateLayout("/repo/.git", "/repo", "/d", "o-r")
	psc := sc
	psc.layout = priv
	ppc := buildPrepareContext(cfg, psc, f, "")
	if ppc.MetadataBranch != "dckt" || ppc.MetadataRemote != "dckt" || ppc.MetadataTrackingRef != "refs/remotes/dckt/dckt" || ppc.MetadataWorktreePath != priv.MetadataWorktree {
		t.Errorf("private layout not wired through: %+v", ppc)
	}
	if c.ChangesDir != "planning/changes" || c.AdrsDir != "planning/adrs" || c.ResultsDir != "planning/results" {
		t.Errorf("resolved dirs not wired through: %+v", c)
	}
	if c.Finalize.TestCommand != "go run ./cmd/docket development test" || c.Finalize.Gate != "local" || !c.Finalize.RequirePRApproval {
		t.Errorf("finalize not mirrored from config: %+v", c.Finalize)
	}
	if c.Finalize.ResolverMaxAttempts != 4 {
		t.Errorf("finalize.resolver_max_attempts = %d, want the resolved non-default 4", c.Finalize.ResolverMaxAttempts)
	}
	if c.Finalize.RepairMaxAttempts != 7 {
		t.Errorf("finalize.repair_max_attempts = %d, want the resolved non-default 7", c.Finalize.RepairMaxAttempts)
	}
	if c.Build.TestCommand != "go test ./build-only" || c.Build.Gate != "off" {
		t.Errorf("build not mirrored from config (independent of finalize): %+v", c.Build)
	}
	if c.OriginURL != "git@github.com:acme/widget.git" {
		t.Errorf("origin_url = %q, want the resolved origin", c.OriginURL)
	}
	if c.RepoRoot != "/repo" {
		t.Errorf("repo_root = %q, want /repo", c.RepoRoot)
	}
}

// TestBuildPrepareContextVisibility: the prepare context names the repository's
// visibility mode, so a workflow knows whether it writes for a private
// repository.
func TestBuildPrepareContextVisibility(t *testing.T) {
	sc := setupContext{
		repo:              gitcli.Repository{PrimaryWorktree: "/repo", CommonDir: "/repo/.git"},
		defaultBranch:     "main",
		integrationBranch: "main",
		layout:            layout.SharedLayout("/repo/.git", "/repo"),
	}
	if got := buildPrepareContext(sc.cfg, sc, preparableFacts(), "").Visibility; got != "shared" {
		t.Errorf("shared layout visibility = %q, want shared", got)
	}
	sc.layout = layout.PrivateLayout("/repo/.git", "/repo", "/d", "o-r")
	pc := buildPrepareContext(sc.cfg, sc, preparableFacts(), "")
	if pc.Visibility != "private" {
		t.Errorf("private layout visibility = %q, want private", pc.Visibility)
	}
	raw, err := json.Marshal(pc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"visibility":"private"`) {
		t.Errorf("context JSON lacks \"visibility\":\"private\": %s", raw)
	}
}

// TestRepositoryPrepareResolverCapAgreesWithConfigDiagnostics reads the resolver
// cap (change 0349) from both surfaces off ONE resolved fixture and asserts they
// agree (spec test 1): the prepare `context.finalize.resolver_max_attempts` and
// the effective-config diagnostics `effective.finalize.resolver_max_attempts`
// both report the same resolved 4. Two surfaces deriving from the same
// config.Effective must never disagree.
func TestRepositoryPrepareResolverCapAgreesWithConfigDiagnostics(t *testing.T) {
	sources := []config.Source{{
		Layer: config.LayerRepository,
		Name:  ".docket.yml",
		Data:  []byte("finalize:\n  resolver_max_attempts: 4\n"),
	}}
	snap, _, err := config.Resolve(sources, mainCtx())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	eff := snap.Effective

	// Context surface: the prepare document's context.finalize.
	sc := setupContext{
		cfg:               eff,
		repo:              gitcli.Repository{PrimaryWorktree: "/repo"},
		defaultBranch:     "main",
		integrationBranch: "main",
	}
	pc := buildPrepareContext(eff, sc, preparableFacts(), "git@github.com:acme/widget.git")
	contextVal := pc.Finalize.ResolverMaxAttempts

	// Diagnostics surface: the effective-config JSON, off the same source layers.
	diag := DiagnosticConfig(sources, mainCtx(), false)
	if diag.Effective == nil {
		t.Fatal("diagnostics produced no effective snapshot")
	}
	diagVal := diag.Effective.Finalize.ResolverMaxAttempts.Value

	if contextVal != 4 {
		t.Errorf("context.finalize.resolver_max_attempts = %d, want 4", contextVal)
	}
	if contextVal != diagVal {
		t.Errorf("surfaces disagree: context %d vs diagnostics %d", contextVal, diagVal)
	}
}

// TestRepositoryPrepareBuildMaxAttempts asserts build.max_attempts (change 0421)
// is mirrored into the prepare context's build block: a repo configured with a
// non-default value surfaces it (proving the leaf is wired through rather than
// defaulted), and a default repo surfaces the built-in 4.
func TestRepositoryPrepareBuildMaxAttempts(t *testing.T) {
	// Resolved non-default value proves the wiring, not just the default.
	nonDefault := []config.Source{{
		Layer: config.LayerRepository,
		Name:  ".docket.yml",
		Data:  []byte("build:\n  max_attempts: 6\n"),
	}}
	snap, _, err := config.Resolve(nonDefault, mainCtx())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	sc := setupContext{
		cfg:               snap.Effective,
		repo:              gitcli.Repository{PrimaryWorktree: "/repo"},
		defaultBranch:     "main",
		integrationBranch: "main",
	}
	pc := buildPrepareContext(snap.Effective, sc, preparableFacts(), "git@github.com:acme/widget.git")
	if pc.Build.MaxAttempts != 6 {
		t.Errorf("context.build.max_attempts = %d, want the resolved non-default 6", pc.Build.MaxAttempts)
	}

	// Default repo surfaces the built-in 4.
	defSnap, _, err := config.Resolve(nil, mainCtx())
	if err != nil {
		t.Fatalf("resolve defaults: %v", err)
	}
	defPC := buildPrepareContext(defSnap.Effective, sc, preparableFacts(), "git@github.com:acme/widget.git")
	if defPC.Build.MaxAttempts != 4 {
		t.Errorf("default context.build.max_attempts = %d, want the built-in 4", defPC.Build.MaxAttempts)
	}
}

// TestRepositoryPrepareRepairMaxAttempts asserts finalize.repair_max_attempts
// (change 0419) is mirrored into the prepare context's finalize block: a repo
// configured with a non-default value surfaces it (proving the leaf is wired
// through rather than defaulted, memory defaulted-param-hides-caller-wiring),
// and a default repo surfaces the built-in 6.
func TestRepositoryPrepareRepairMaxAttempts(t *testing.T) {
	// Resolved non-default value proves the wiring, not just the default.
	nonDefault := []config.Source{{
		Layer: config.LayerRepository,
		Name:  ".docket.yml",
		Data:  []byte("finalize:\n  repair_max_attempts: 9\n"),
	}}
	snap, _, err := config.Resolve(nonDefault, mainCtx())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	sc := setupContext{
		cfg:               snap.Effective,
		repo:              gitcli.Repository{PrimaryWorktree: "/repo"},
		defaultBranch:     "main",
		integrationBranch: "main",
	}
	pc := buildPrepareContext(snap.Effective, sc, preparableFacts(), "git@github.com:acme/widget.git")
	if pc.Finalize.RepairMaxAttempts != 9 {
		t.Errorf("context.finalize.repair_max_attempts = %d, want the resolved non-default 9", pc.Finalize.RepairMaxAttempts)
	}

	// Default repo surfaces the built-in 6.
	defSnap, _, err := config.Resolve(nil, mainCtx())
	if err != nil {
		t.Fatalf("resolve defaults: %v", err)
	}
	defPC := buildPrepareContext(defSnap.Effective, sc, preparableFacts(), "git@github.com:acme/widget.git")
	if defPC.Finalize.RepairMaxAttempts != 6 {
		t.Errorf("default context.finalize.repair_max_attempts = %d, want the built-in 6", defPC.Finalize.RepairMaxAttempts)
	}
}

// TestRepositoryPrepareResultOmitsContextOnRefusal — a refusal carries the
// diagnosis finding and no context.
func TestRepositoryPrepareResultOmitsContextOnRefusal(t *testing.T) {
	f := preparableFacts()
	f.RemoteMetadata = reposetup.BranchFact{Presence: reposetup.PresenceAbsent}
	f.LocalMetadataSync = reposetup.SyncUnknown
	v := prepareRoute(f, prepareHolder{presence: reposetup.PresenceAbsent})
	res := prepareDiagnosisResult(ResultInvalidState, PrepareDispositionRefused, v, nil)
	if res.Context != nil {
		t.Errorf("a refusal must carry no context, got %+v", res.Context)
	}
	if len(res.Findings) != 1 {
		t.Fatalf("a refusal must carry exactly one finding, got %d", len(res.Findings))
	}
}

func TestRepositoryPrepareMemoryEnabled(t *testing.T) {
	// The non-default false proves the wiring; the built-in default is true.
	off := []config.Source{{
		Layer: config.LayerRepository,
		Name:  ".docket.yml",
		Data:  []byte("memory:\n  enabled: false\n"),
	}}
	snap, _, err := config.Resolve(off, mainCtx())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	sc := setupContext{
		cfg:               snap.Effective,
		repo:              gitcli.Repository{PrimaryWorktree: "/repo"},
		defaultBranch:     "main",
		integrationBranch: "main",
	}
	pc := buildPrepareContext(snap.Effective, sc, preparableFacts(), "git@github.com:acme/widget.git")
	if pc.Memory.Enabled {
		t.Errorf("context.memory.enabled = true, want the resolved non-default false")
	}
	raw, err := json.Marshal(pc)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"memory":{"enabled":false}`) {
		t.Errorf("context JSON lacks \"memory\":{\"enabled\":false}: %s", raw)
	}

	defSnap, _, err := config.Resolve(nil, mainCtx())
	if err != nil {
		t.Fatalf("resolve defaults: %v", err)
	}
	defPC := buildPrepareContext(defSnap.Effective, sc, preparableFacts(), "git@github.com:acme/widget.git")
	if !defPC.Memory.Enabled {
		t.Errorf("default context.memory.enabled = false, want the built-in true")
	}
}
