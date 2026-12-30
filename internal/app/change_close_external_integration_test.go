//go:build integration

package app

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/danielhanold/docket/internal/domain"
	"github.com/danielhanold/docket/internal/gitcli"
	"github.com/danielhanold/docket/internal/githubcli"
	"github.com/danielhanold/docket/internal/repository"
	"github.com/danielhanold/docket/internal/repository/transaction"
)

// TestIntegrationChangeRuntimeCloseExternalUnblocksDependent drives the whole
// exchange through the real engine: the first call writes nothing and names the
// waiting change, the call carrying the warning's token closes the change, the
// waiting change becomes build-ready, and a repeat writes nothing.
func TestIntegrationChangeRuntimeCloseExternalUnblocksDependent(t *testing.T) {
	requireRealGit(t)
	ctx := context.Background()
	recPath, depPath := groomPath(3, "widget"), groomPath(5, "later")
	dependent := strings.Replace(lifecycleChange(5, "later", "proposed"), "depends_on: []\n", "depends_on: [3]\n", 1)
	dependent = strings.Replace(dependent, "spec:\n", "spec: '"+completeSpecPath+"'\n", 1)
	repo := newWorkingRepo(t, map[string]string{
		recPath:          lifecycleChange(3, "widget", "proposed"),
		depPath:          dependent,
		completeSpecPath: "# Design\n\nBody.\n",
	})
	node := planningDepsFor(t, repo.invocation)
	tip := func() string { return originTip(t, repo.origin, "docket") }
	readiness := func() string {
		t.Helper()
		st := Status(ctx, node.deps.Reader, StatusOptions{RepoDir: node.dir})
		for _, c := range st.Changes {
			if c.ID == 5 {
				return c.Readiness
			}
		}
		t.Fatalf("status lists no change 5: %+v", st.Changes)
		return ""
	}
	open, opened := openExternal(&fakeExternalPRReader{})
	req := ChangeCloseExternalRequest{ChangeID: 3, Path: recPath, Revision: blobRevisionAt(t, repo.origin, "docket", recPath)}
	start := tip()
	if got := readiness(); got == string(domain.ReadyBuildReady) {
		t.Fatalf("the dependent is %q before the close", got)
	}

	asked := ChangeCloseExternal(ctx, node.deps, open, node.dir, req)
	if asked.Disposition != CloseExternalDispConfirmationRequired || asked.Confirmation == nil {
		t.Fatalf("first call = (%q, %q) findings %v failure %v, want confirmation-required", asked.Result, asked.Disposition, asked.Findings, asked.Failure)
	}
	if asked.Confirmation.Code != "no-pr" || !slices.Equal(asked.Confirmation.Waiting, []int{5}) {
		t.Errorf("confirmation = %+v, want no-pr naming change 5", asked.Confirmation)
	}
	if got := tip(); got != start {
		t.Fatalf("an unanswered warning moved the metadata branch %s -> %s", start, got)
	}

	req.Confirmed = asked.Confirmation.Token
	closed := ChangeCloseExternal(ctx, node.deps, open, node.dir, req)
	if closed.Result != ResultApplied || closed.Disposition != CloseExternalDispClosed || closed.ID != 3 {
		t.Fatalf("confirmed call = %+v (failure %+v)", closed, closed.Failure)
	}
	done := tip()
	if done == start || closed.Revision != done {
		t.Errorf("committed revision %q, tip %q (was %q)", closed.Revision, done, start)
	}
	if _, ok := originFile(t, repo.origin, "docket", recPath); ok {
		t.Error("the active record survived the close")
	}
	rec, ok := originFile(t, repo.origin, "docket", closed.ArchivePath)
	if !ok || !strings.Contains(rec, "- Merge: not verified. No PR was given.\n- Confirmed by a person: every item on the checklist\n") {
		t.Errorf("archived record (present %v):\n%s", ok, rec)
	}
	if got := readiness(); got != string(domain.ReadyBuildReady) {
		t.Errorf("the dependent is %q after the close, want build-ready", got)
	}

	again := ChangeCloseExternal(ctx, node.deps, open, node.dir, req)
	if again.Result != ResultNoOp || again.Disposition != CloseExternalDispAlreadyClosed || again.ArchivePath != closed.ArchivePath {
		t.Errorf("repeat = (%q, %q, %q), want (no-op, already-closed, %q)", again.Result, again.Disposition, again.ArchivePath, closed.ArchivePath)
	}
	if got := tip(); got != done {
		t.Errorf("a repeat moved the metadata branch %s -> %s", done, got)
	}
	if *opened != 0 {
		t.Errorf("GitHub opened %d times with no pr_url, want 0", *opened)
	}
}

// TestIntegrationChangeRuntimeCloseExternalVerifiedReceipt: a merged PR whose
// branch name holds & closes through the real engine, whose receipt check is
// byte-exact.
func TestIntegrationChangeRuntimeCloseExternalVerifiedReceipt(t *testing.T) {
	requireRealGit(t)
	recPath := groomPath(3, "widget")
	repo := newWorkingRepo(t, map[string]string{recPath: lifecycleChange(3, "widget", "proposed")})
	node := planningDepsFor(t, repo.invocation)
	gh := &fakeExternalPRReader{
		pr:   githubcli.PullRequest{Number: 88, URL: acmePR, State: githubcli.StateMerged, BaseBranch: "a&b"},
		repo: githubcli.Repository{Host: "github.com", Owner: "me", Name: "here"},
	}
	open, _ := openExternal(gh)

	res := ChangeCloseExternal(context.Background(), node.deps, open, node.dir, ChangeCloseExternalRequest{
		ChangeID: 3, Path: recPath, Revision: blobRevisionAt(t, repo.origin, "docket", recPath), PRURL: acmePR + "/files",
	})
	if res.Result != ResultApplied || !res.Verified || res.PRInThisRepository || res.PRURL != acmePR || res.PRRepository != "acme/api" || res.MergedInto != "a&b" {
		t.Fatalf("close = %+v (failure %+v)", res, res.Failure)
	}
	if len(gh.viewNumbers) != 1 || len(gh.discoverIn) != 1 {
		t.Errorf("GitHub reads = %d views, %d discoveries; want one of each", len(gh.viewNumbers), len(gh.discoverIn))
	}
}

// TestIntegrationChangeRuntimeCloseExternalContends: a stale submitted revision
// loses the exact-blob pin, which is contended, not a refusal, and the
// transaction runs under the named change's validation scope.
func TestIntegrationChangeRuntimeCloseExternalContends(t *testing.T) {
	deps, repoDir, engine := completeEngineDeps(t, transaction.Result{Disposition: transaction.DispositionContended})
	deps.Reader = &fakeReader{pin: mainPin(t), corpus: []StatusBlob{{
		Kind: repository.KindChange, Location: repository.LocationActive,
		Path: groomPath(3, miSlug), Revision: blobV, Data: []byte(lifecycleChange(3, miSlug, "proposed")),
	}}}
	open, _ := openExternal(&fakeExternalPRReader{})
	req := validCloseExternalRequest()
	req.PRURL = ""

	res := ChangeCloseExternal(context.Background(), deps, open, repoDir, req)

	if res.Result != ResultContended || res.Disposition != CloseExternalDispContended {
		t.Fatalf("result = (%q, %q), want (contended, contended); findings %v", res.Result, res.Disposition, res.Findings)
	}
	if len(engine.calls) != 1 {
		t.Fatalf("engine calls = %d, want 1", len(engine.calls))
	}
	call := engine.calls[0]
	if len(call.Expected) != 1 || call.Expected[0].Path != gitcli.RepoPath(groomPath(3, miSlug)) ||
		call.Expected[0].Revision.Kind != transaction.RevisionBlob || call.Expected[0].Revision.ObjectID != gitcli.ObjectID(blobV) {
		t.Errorf("engine expectation = %+v, want the exact submitted blob pin", call.Expected)
	}
	if call.Scope == nil || call.Operation.Key() != OperationChangeCloseExternal {
		t.Errorf("engine request = scope %v key %q, want a scoped %s", call.Scope, call.Operation.Key(), OperationChangeCloseExternal)
	}
}
