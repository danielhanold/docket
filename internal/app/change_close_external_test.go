package app

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/danielhanold/docket/internal/document"
	"github.com/danielhanold/docket/internal/domain"
	"github.com/danielhanold/docket/internal/githubcli"
	"github.com/danielhanold/docket/internal/render"
	"github.com/danielhanold/docket/internal/repository"
	"github.com/danielhanold/docket/internal/repository/transaction"
)

// --- fixtures ---------------------------------------------------------------

// closeExternalFiles is a proposed change 3 ("widget") plus the extra records.
func closeExternalFiles(record string, extra map[string]string) map[string]string {
	files := map[string]string{
		groomPath(3, miSlug):    record,
		"docs/changes/BOARD.md": "# Backlog\n\nold\n",
	}
	for p, content := range extra {
		files[p] = content
	}
	return files
}

// dependentOn renders a proposed change that lists change 3 in depends_on.
func dependentOn(id int, slug string) string {
	return strings.Replace(lifecycleChange(id, slug, "proposed"), "depends_on: []\n", "depends_on: [3]\n", 1)
}

func baseCloseExternalOp(facts externalPRFacts, confirmed string) changeCloseExternalOp {
	return changeCloseExternalOp{
		changeID:    3,
		path:        groomPath(3, miSlug),
		revision:    blobV,
		confirmed:   confirmed,
		facts:       facts,
		integration: "main",
		eff:         planningTestConfig([]string{"inline"}),
		clock:       testClock(),
		inline:      true,
		link:        render.LinkContext{MetadataBranch: "main"},
		changesDir:  "docs/changes",
	}
}

// closeExternalPlanFor runs one Plan attempt over files, failing the test only
// on an internal error (a refusal is returned for the caller to inspect).
func closeExternalPlanFor(t *testing.T, files map[string]string, op changeCloseExternalOp) (transaction.MutationPlan, transaction.OperationResult) {
	t.Helper()
	tree := newFakeTree(files)
	before, err := newPlanningLoader(op.eff).Load(context.Background(), tree)
	if err != nil {
		t.Fatalf("loader.Load: %v", err)
	}
	plan, opRes, err := op.Plan(context.Background(), transaction.AttemptState{
		Base: tree.Revision(), State: before, Tree: tree,
	})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	return plan, opRes
}

// closeExternalResultFor plans op over files and folds the outcome as the
// engine would report it: a refusal as is, a plan as applied.
func closeExternalResultFor(t *testing.T, files map[string]string, op changeCloseExternalOp) ChangeCloseExternalResult {
	t.Helper()
	plan, opRes := closeExternalPlanFor(t, files, op)
	if opRes.Refused {
		if len(plan.Files) != 0 {
			t.Errorf("a refusal planned files: %v", planPaths(plan))
		}
		return changeCloseExternalResultFromOutcome(transaction.Result{
			Disposition: transaction.DispositionRefused, Findings: opRes.Findings,
		}, nil)
	}
	return changeCloseExternalResultFromOutcome(transaction.Result{
		Disposition:   transaction.DispositionApplied,
		AppliedCommit: "cafebabecafebabecafebabecafebabecafebabe",
		Receipt:       plan.Receipt,
	}, nil)
}

// readFacts are the facts of acme/api#88 as docket read it.
func readFacts(state githubcli.State, base string, place externalPRPlace) externalPRFacts {
	return externalPRFacts{
		Given: true, URL: acmePR, Read: true, Number: 88, RepoName: "acme/api",
		State: state, Base: base, Place: place,
	}
}

func validCloseExternalRequest() ChangeCloseExternalRequest {
	return ChangeCloseExternalRequest{ChangeID: 3, Path: groomPath(3, miSlug), Revision: blobV, PRURL: acmePR}
}

// runCloseExternalUnread drives ChangeCloseExternal over corpus with a reader
// and an engine that must not be reached, and asserts neither was.
func runCloseExternalUnread(t *testing.T, corpus []StatusBlob, req ChangeCloseExternalRequest) ChangeCloseExternalResult {
	t.Helper()
	engine := &recordingEngine{}
	open, opened := openExternal(&fakeExternalPRReader{})
	reader := &fakeReader{pin: mainPin(t), corpus: corpus}
	res := ChangeCloseExternal(context.Background(), PlanningDeps{Engine: engine, Reader: reader, Clock: testClock()}, open, "", req)
	if len(engine.calls) != 0 {
		t.Errorf("engine called %d times, want 0", len(engine.calls))
	}
	if *opened != 0 {
		t.Errorf("GitHub opened %d times, want 0", *opened)
	}
	if res.Operation != OperationChangeCloseExternal {
		t.Errorf("operation = %q, want %q", res.Operation, OperationChangeCloseExternal)
	}
	return res
}

func activeBlob(id int, slug, record string) StatusBlob {
	return StatusBlob{
		Kind: repository.KindChange, Location: repository.LocationActive,
		Path: groomPath(id, slug), Revision: blobV, Data: []byte(record),
	}
}

// --- request shape ------------------------------------------------------------

func TestChangeCloseExternalRejectsBadShape(t *testing.T) {
	const secret = "tok3n"
	cases := []struct {
		name string
		mut  func(*ChangeCloseExternalRequest)
		code string
	}{
		{"non-positive change id", func(r *ChangeCloseExternalRequest) { r.ChangeID = 0 }, "invalid-change_id"},
		{"empty path", func(r *ChangeCloseExternalRequest) { r.Path = "" }, "empty-path"},
		{"empty revision", func(r *ChangeCloseExternalRequest) { r.Revision = "" }, "empty-revision"},
		{"url with another scheme", func(r *ChangeCloseExternalRequest) { r.PRURL = "ftp://github.com/acme/api/pull/88" }, "invalid-pr_url"},
		{"relative url", func(r *ChangeCloseExternalRequest) { r.PRURL = "/acme/api/pull/88" }, "invalid-pr_url"},
		{"shorthand", func(r *ChangeCloseExternalRequest) { r.PRURL = "acme/api#88" }, "invalid-pr_url"},
		{"url without a host", func(r *ChangeCloseExternalRequest) { r.PRURL = "https:///acme/api/pull/88" }, "invalid-pr_url"},
		{"url with only a port", func(r *ChangeCloseExternalRequest) { r.PRURL = "https://:443/acme/api/pull/88" }, "invalid-pr_url"},
		{"url with user info", func(r *ChangeCloseExternalRequest) { r.PRURL = "https://" + secret + "@github.com/acme/api/pull/88" }, "invalid-pr_url"},
		{"url with a password", func(r *ChangeCloseExternalRequest) { r.PRURL = "https://me:" + secret + "@github.com/acme/api/pull/88" }, "invalid-pr_url"},
		{"unparsable url with user info", func(r *ChangeCloseExternalRequest) { r.PRURL = "https://" + secret + "@github.com:x/acme" }, "invalid-pr_url"},
		{"url with a space", func(r *ChangeCloseExternalRequest) { r.PRURL = acmePR + " x" }, "invalid-pr_url"},
		{"blank url", func(r *ChangeCloseExternalRequest) { r.PRURL = " " }, "invalid-pr_url"},
		{"url with a line break", func(r *ChangeCloseExternalRequest) { r.PRURL = acmePR + "\n## Why" }, "invalid-pr_url"},
		{"url with a unicode line separator", func(r *ChangeCloseExternalRequest) { r.PRURL = acmePR + "\u2028x" }, "invalid-pr_url"},
		{"url with a control character", func(r *ChangeCloseExternalRequest) { r.PRURL = acmePR + "?a=\x01" }, "invalid-pr_url"},
		{"url opening a comment", func(r *ChangeCloseExternalRequest) { r.PRURL = acmePR + "?<!--" }, "invalid-pr_url"},
		{"url closing a comment", func(r *ChangeCloseExternalRequest) { r.PRURL = acmePR + "?-->" }, "invalid-pr_url"},
		{"url too long", func(r *ChangeCloseExternalRequest) { r.PRURL = acmePR + "?" + strings.Repeat("a", 2049-len(acmePR)-1) }, "invalid-pr_url"},
		{"note over two lines", func(r *ChangeCloseExternalRequest) { r.Note = "one\n## Why" }, "invalid-note"},
		{"note with a carriage return", func(r *ChangeCloseExternalRequest) { r.Note = "one\rtwo" }, "invalid-note"},
		{"note with a unicode line separator", func(r *ChangeCloseExternalRequest) { r.Note = "one\u2028two" }, "invalid-note"},
		{"note with a control character", func(r *ChangeCloseExternalRequest) { r.Note = "one\x1btwo" }, "invalid-note"},
		{"note opening a managed block", func(r *ChangeCloseExternalRequest) { r.Note = "<!-- docket:artifacts:start -->" }, "invalid-note"},
		{"note opening a plain comment", func(r *ChangeCloseExternalRequest) { r.Note = "see <!--x" }, "invalid-note"},
		{"note too long", func(r *ChangeCloseExternalRequest) { r.Note = strings.Repeat("a", maxAuthoredMarkdownBytes+1) }, "authored-input-too-large"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := validCloseExternalRequest()
			c.mut(&req)
			res := runCloseExternalUnread(t, []StatusBlob{activeBlob(3, miSlug, lifecycleChange(3, miSlug, "proposed"))}, req)
			if res.Result != ResultInvalidInput {
				t.Fatalf("result = %q, want invalid-input", res.Result)
			}
			if len(res.Findings) != 1 || res.Findings[0].Code != c.code {
				t.Errorf("findings = %v, want exactly %q", res.Findings, c.code)
			}
			if strings.Contains(fmt.Sprint(res.Findings), secret) {
				t.Errorf("a refusal echoed the URL's credentials: %v", res.Findings)
			}
		})
	}
}

// TestCloseExternalShapeAcceptsOrdinaryValues keeps the shape checks from
// refusing links and notes people really send.
func TestCloseExternalShapeAcceptsOrdinaryValues(t *testing.T) {
	for _, req := range []ChangeCloseExternalRequest{
		{},
		{PRURL: "http://git.example.com:8080/a/b/-/merge_requests/5"},
		{PRURL: "HTTPS://github.com/acme/api/pull/88/files?w=1&x=2#issuecomment-5"},
		{PRURL: acmePR + "?" + strings.Repeat("a", 2048-len(acmePR)-1)},
		{Note: "## Shipped by the platform team, 5 > 4 -->\tdone"},
	} {
		req.ChangeID, req.Path, req.Revision = 3, "p", "r"
		if got := validateCloseExternalShape(req); len(got) != 0 {
			t.Errorf("%.60q / %q refused: %v", req.PRURL, req.Note, got)
		}
	}
}

// --- refusals before any GitHub call -------------------------------------------

func TestChangeCloseExternalRefusesBeforeGitHub(t *testing.T) {
	withField := func(line string) string {
		return strings.Replace(lifecycleChange(3, miSlug, "proposed"), "blocked_by:\n", line+"\nblocked_by:\n", 1)
	}
	cases := []struct {
		name, record, code, message string
	}{
		{"in-progress", lifecycleChange(3, miSlug, "in-progress"), "illegal-source-status", "change 0003 is in-progress, so it cannot be closed as done outside docket."},
		{"blocked", lifecycleChange(3, miSlug, "blocked"), "illegal-source-status", "change 0003 is blocked, so it cannot be closed as done outside docket."},
		{"deferred", lifecycleChange(3, miSlug, "deferred"), "illegal-source-status", "change 0003 is deferred, so it cannot be closed as done outside docket."},
		{"implemented", lifecycleChange(3, miSlug, "implemented"), "illegal-source-status", "change 0003 is implemented, so it cannot be closed as done outside docket."},
		{"stacked-merged", lifecycleChange(3, miSlug, "stacked-merged"), "illegal-source-status", "change 0003 is stacked-merged, so it cannot be closed as done outside docket."},
		{"done as pr", lifecycleChange(3, miSlug, "done"), "illegal-source-status", "change 0003 is done, so it cannot be closed as done outside docket."},
		{"done as results-artifact", completeRecord("done"), "illegal-source-status", "change 0003 is done, so it cannot be closed as done outside docket."},
		{"killed", lifecycleChange(3, miSlug, "killed"), "illegal-source-status", "change 0003 is killed, so it cannot be closed as done outside docket."},
		{"branch recorded", withField("branch: feat/widget"), "branch-recorded", "change 0003 records branch feat/widget, so it was built through docket and cannot be closed as done outside docket."},
		{"pr recorded", withField("pr: 'https://github.com/o/r/pull/9'"), "pr-recorded", "change 0003 records pull request https://github.com/o/r/pull/9, so it was built through docket and cannot be closed as done outside docket."},
		{"malformed branch", withField("branch: [a, b]"), "branch-recorded", "change 0003 has a branch: value docket cannot read, so docket cannot rule out that it was built through docket and will not close it as done outside docket."},
		{"malformed pr", withField("pr: [a, b]"), "pr-recorded", "change 0003 has a pr: value docket cannot read, so docket cannot rule out that it was built through docket and will not close it as done outside docket."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := runCloseExternalUnread(t, []StatusBlob{activeBlob(3, miSlug, c.record)}, validCloseExternalRequest())
			if res.Result != ResultInvalidState || res.Disposition != "" || res.Confirmation != nil {
				t.Fatalf("result = (%q, %q, %v), want a plain invalid-state refusal", res.Result, res.Disposition, res.Confirmation)
			}
			if len(res.Findings) != 1 || res.Findings[0].Code != c.code || res.Findings[0].Message != c.message {
				t.Errorf("findings = %+v\nwant %s: %s", res.Findings, c.code, c.message)
			}
			if got, want := res.HumanText(), "change close-external: invalid-state\n  "+c.message; got != want {
				t.Errorf("HumanText = %q, want %q", got, want)
			}
		})
	}

	t.Run("absent", func(t *testing.T) {
		res := runCloseExternalUnread(t, nil, validCloseExternalRequest())
		if res.Result != ResultInvalidState || !hasFindingCode(res.Findings, "not-found") {
			t.Errorf("result = %q findings %v, want invalid-state not-found", res.Result, res.Findings)
		}
	})
	t.Run("two records claim the id", func(t *testing.T) {
		rec := lifecycleChange(3, miSlug, "proposed")
		res := runCloseExternalUnread(t, []StatusBlob{activeBlob(3, miSlug, rec), activeBlob(3, "other", rec)}, validCloseExternalRequest())
		if res.Result != ResultInvalidState || !hasFindingCode(res.Findings, "ambiguous-change") {
			t.Errorf("result = %q findings %v, want invalid-state ambiguous-change", res.Result, res.Findings)
		}
	})
	t.Run("path names another record", func(t *testing.T) {
		req := validCloseExternalRequest()
		req.Path = groomPath(4, "other")
		res := runCloseExternalUnread(t, []StatusBlob{
			activeBlob(3, miSlug, lifecycleChange(3, miSlug, "proposed")),
			activeBlob(4, "other", lifecycleChange(4, "other", "proposed")),
		}, req)
		if res.Result != ResultInvalidState || !hasFindingCode(res.Findings, "path-mismatch") {
			t.Errorf("result = %q findings %v, want invalid-state path-mismatch", res.Result, res.Findings)
		}
	})
}

// --- replay ----------------------------------------------------------------

func TestChangeCloseExternalReplaysAlreadyClosed(t *testing.T) {
	blob := externalDoneBlob(3, miSlug, "")
	res := runCloseExternalUnread(t, []StatusBlob{blob}, validCloseExternalRequest())
	if res.Result != ResultNoOp || res.Disposition != CloseExternalDispAlreadyClosed || res.ArchivePath != blob.Path || res.ID != 3 {
		t.Fatalf("replay = (%q, %q, %q, %d), want (no-op, already-closed, %q, 3)", res.Result, res.Disposition, res.ArchivePath, res.ID, blob.Path)
	}
	if res.Verified || res.PRInThisRepository || res.PRURL != "" {
		t.Errorf("a replay claimed a verified PR: %+v", res)
	}
	if got, want := res.HumanText(), "change 0003 already closed ("+blob.Path+")"; got != want {
		t.Errorf("HumanText = %q, want %q", got, want)
	}
}

// --- plan closure ------------------------------------------------------------

// TestChangeCloseExternalPlanRepeatsRefusals: the state may have moved since the
// first check, so Plan decides again on the tree it commits to.
func TestChangeCloseExternalPlanRepeatsRefusals(t *testing.T) {
	proposed := lifecycleChange(3, miSlug, "proposed")
	verified := baseCloseExternalOp(readFacts(githubcli.StateMerged, "main", externalPRHere), "")
	other := verified
	other.path = groomPath(4, "other")
	for _, c := range []struct {
		name  string
		files map[string]string
		op    changeCloseExternalOp
		code  string
	}{
		{"claimed", closeExternalFiles(lifecycleChange(3, miSlug, "in-progress"), nil), verified, "illegal-source-status"},
		{"branch recorded", closeExternalFiles(strings.Replace(proposed, "blocked_by:\n", "branch: feat/widget\nblocked_by:\n", 1), nil), verified, "branch-recorded"},
		{"absent", map[string]string{groomPath(4, "other"): lifecycleChange(4, "other", "proposed")}, verified, "not-found"},
		{"another record's path", closeExternalFiles(proposed, map[string]string{groomPath(4, "other"): lifecycleChange(4, "other", "proposed")}), other, "path-mismatch"},
	} {
		t.Run(c.name, func(t *testing.T) {
			res := closeExternalResultFor(t, c.files, c.op)
			if res.Result != ResultInvalidState || !hasFindingCode(res.Findings, c.code) {
				t.Errorf("result = %q findings %v, want invalid-state %s", res.Result, res.Findings, c.code)
			}
		})
	}
}

func TestChangeCloseExternalPlanVerifiedClose(t *testing.T) {
	recPath := groomPath(3, miSlug)
	archivePath := killArchivePath(3, miSlug)
	src := strings.Replace(lifecycleChange(3, miSlug, "proposed"), "spec:\n", "spec: '"+completeSpecPath+"'\n", 1)
	src = strings.Replace(src, "blocked_by:\n", "pr:\nblocked_by:\n", 1)
	files := closeExternalFiles(src, map[string]string{
		completeSpecPath: "<!-- docket:backlink:start (generated — do not hand-edit) -->\n" +
			"> ↩ **[Change 0003 — A change](../../changes/active/0003-widget.md)**\n" +
			"<!-- docket:backlink:end -->\n\n# Design\n\nBody.\n",
	})
	op := baseCloseExternalOp(readFacts(githubcli.StateMerged, "main", externalPRHere), "")
	op.note = "Shipped by the platform team."

	plan, opRes := closeExternalPlanFor(t, files, op)
	if opRes.Refused {
		t.Fatalf("unexpected refusal: %v", opRes.Findings)
	}
	assertPlanPaths(t, plan, map[string]transaction.MutationKind{
		archivePath:             transaction.MutationCreate,
		recPath:                 transaction.MutationDelete,
		completeSpecPath:        transaction.MutationReplace,
		"docs/changes/BOARD.md": transaction.MutationReplace,
	})
	if want := "change 0003 closed as done outside docket (archived)"; plan.CommitSubject != want {
		t.Errorf("commit subject = %q, want %q", plan.CommitSubject, want)
	}

	rec := killRecordBytes(t, plan, archivePath)
	for _, want := range []string{
		"\nstatus: 'done'\n", "\ndeliverable: 'external'\n", "\nupdated: '2026-08-16'\n", "\npr:\n",
		"docs/superpowers/specs/2026-08-01-widget-design.md", "## Why\n\nOriginal why.\n",
	} {
		if !strings.Contains(rec, want) {
			t.Errorf("archived record lacks %q:\n%s", want, rec)
		}
	}
	if want := "\n\n## Closed outside docket\n\n- PR: " + acmePR + "\n- Merge: verified by docket, merged into main\n- Note: Shipped by the platform team.\n"; !strings.HasSuffix(rec, want) {
		t.Errorf("record does not end with the section %q:\n%s", want, rec)
	}
	if spec := killRecordBytes(t, plan, completeSpecPath); !strings.Contains(spec, "../../changes/archive/2026-08-16-0003-widget.md") {
		t.Errorf("spec backlink not retargeted to the archive path:\n%s", spec)
	}
	if doc, err := document.Parse([]byte(rec)); err != nil {
		t.Errorf("archived record does not reparse: %v", err)
	} else if _, ok := doc.Field("pr"); !ok {
		t.Error("the pr: key was dropped")
	}
}

// TestChangeCloseExternalNotOwnedByGrooming: grooming must not be able to edit
// how a change was closed.
func TestChangeCloseExternalNotOwnedByGrooming(t *testing.T) {
	if slices.Contains(render.ChangeOwnedHeadings, closedOutsideHeading) {
		t.Errorf("%q is in render.ChangeOwnedHeadings", closedOutsideHeading)
	}
}

// TestChangeCloseExternalClosesOlderAndHeldRecords: readiness, hold, an unmet
// dependency, and an absent deliverable: key do not matter.
func TestChangeCloseExternalClosesOlderAndHeldRecords(t *testing.T) {
	base := lifecycleChange(3, miSlug, "proposed")
	if strings.Contains(base, "deliverable:") {
		t.Fatal("the base fixture carries a deliverable: key")
	}
	for name, record := range map[string]string{
		"no deliverable key": base,
		"held":               strings.Replace(base, "trivial: false\n", "trivial: false\nhold: true\n", 1),
		"unmet dependency":   strings.Replace(base, "depends_on: []\n", "depends_on: [4]\n", 1),
		"pr deliverable":     strings.Replace(base, "type: feat\n", "type: feat\ndeliverable: pr\n", 1),
		"no updated key":     strings.Replace(base, "updated: 2026-08-02\n", "", 1),
	} {
		t.Run(name, func(t *testing.T) {
			files := closeExternalFiles(record, map[string]string{groomPath(4, "base"): lifecycleChange(4, "base", "proposed")})
			plan, opRes := closeExternalPlanFor(t, files, baseCloseExternalOp(readFacts(githubcli.StateMerged, "main", externalPRHere), ""))
			if opRes.Refused {
				t.Fatalf("unexpected refusal: %v", opRes.Findings)
			}
			rec := killRecordBytes(t, plan, killArchivePath(3, miSlug))
			for _, want := range []string{"\nstatus: 'done'\n", "\ndeliverable: 'external'\n", "\nupdated: '2026-08-16'\n"} {
				if strings.Count(rec, want) != 1 {
					t.Errorf("archived record does not carry %q once:\n%s", want, rec)
				}
			}
		})
	}
}

// --- confirmation -------------------------------------------------------------

// confirmationCase is one outcome that needs a person's answer.
type confirmationCase struct {
	code      string
	facts     externalPRFacts
	files     map[string]string
	waiting   []int
	checklist bool
	section   string // how the closed record says the merge is known
	here      bool   // pr_in_this_repository on the confirmed close
	merged    string // merged_into on the confirmed close
}

func confirmationCases() []confirmationCase {
	alone := func() map[string]string { return closeExternalFiles(lifecycleChange(3, miSlug, "proposed"), nil) }
	awaited := closeExternalFiles(lifecycleChange(3, miSlug, "proposed"), map[string]string{
		groomPath(7, "later"): dependentOn(7, "later"),
		groomPath(5, "child"): stackedOn(lifecycleChange(5, "child", "proposed"), 3),
	})
	return []confirmationCase{
		{code: "pr-open", facts: readFacts(githubcli.StateOpen, "main", ""), files: alone(), waiting: []int{}, section: "not verified. The PR was open when this was closed."},
		{code: "pr-closed-unmerged", facts: readFacts(githubcli.StateClosed, "main", ""), files: alone(), waiting: []int{}, section: "not verified. The PR had been closed without merging."},
		{code: "pr-merged-elsewhere", facts: readFacts(githubcli.StateMerged, "release-1", externalPRHere), files: alone(), waiting: []int{}, section: "merged into release-1 in this repository, not into main", here: true, merged: "release-1"},
		{code: "pr-merged-other-repo", facts: readFacts(githubcli.StateMerged, "main", externalPRElsewhere), files: awaited, waiting: []int{5, 7}, section: "verified by docket, merged into main in acme/api", merged: "main"},
		{code: "pr-merged-repo-unknown", facts: readFacts(githubcli.StateMerged, "main", externalPRPlaceUnknown), files: alone(), waiting: []int{}, section: "merged into main. Docket could not tell whether that was this repository.", merged: "main"},
		{code: "pr-unverified", facts: externalPRFacts{Given: true, URL: acmePR, Reason: "gh executable not found"}, files: awaited, waiting: []int{5, 7}, checklist: true, section: "not verified. Docket could not read the PR."},
		{code: "no-pr", facts: externalPRFacts{}, files: alone(), waiting: []int{}, checklist: true, section: "not verified. No PR was given."},
	}
}

// requireConfirmation asserts res is the warning code and returns its token.
func requireConfirmation(t *testing.T, res ChangeCloseExternalResult, code string) string {
	t.Helper()
	if res.Result != ResultInvalidState || res.Disposition != CloseExternalDispConfirmationRequired || res.Confirmation == nil {
		t.Fatalf("result = (%q, %q, %v) findings %v, want confirmation-required", res.Result, res.Disposition, res.Confirmation, res.Findings)
	}
	c := res.Confirmation
	if c.Code != code || c.Token == "" || c.Token == code || c.Message == "" {
		t.Fatalf("confirmation = %+v, want code %q with an opaque token and a message", c, code)
	}
	if res.ArchivePath != "" || res.Revision != "" || res.Verified {
		t.Fatalf("a warning reported a close: %+v", res)
	}
	return c.Token
}

func TestChangeCloseExternalConfirmation(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range confirmationCases() {
		seen[c.code] = true
		t.Run(c.code, func(t *testing.T) {
			res := closeExternalResultFor(t, c.files, baseCloseExternalOp(c.facts, ""))
			token := requireConfirmation(t, res, c.code)
			if !slices.Equal(res.Confirmation.Waiting, c.waiting) || res.Confirmation.Waiting == nil {
				t.Errorf("waiting = %#v, want %#v", res.Confirmation.Waiting, c.waiting)
			}
			if c.checklist != slices.Equal(res.Confirmation.Checklist, externalCloseChecklist) || (!c.checklist && res.Confirmation.Checklist != nil) {
				t.Errorf("checklist = %v, wanted: %v", res.Confirmation.Checklist, c.checklist)
			}
			if len(res.Findings) != 1 || res.Findings[0].Code != c.code || res.Findings[0].Message != res.Confirmation.Message {
				t.Errorf("findings = %+v, want one %s finding carrying the message", res.Findings, c.code)
			}
			wantURL, wantRepo := "", ""
			if c.facts.Read {
				wantURL, wantRepo = acmePR, "acme/api"
			}
			if res.PRURL != wantURL || res.PRRepository != wantRepo || res.MergedInto != c.merged {
				t.Errorf("PR facts = (%q, %q, %q), want (%q, %q, %q)", res.PRURL, res.PRRepository, res.MergedInto, wantURL, wantRepo, c.merged)
			}
			human := res.HumanText()
			if strings.Contains(human, token) {
				t.Errorf("HumanText prints the token:\n%s", human)
			}
			want := res.Confirmation.Message
			for _, item := range res.Confirmation.Checklist {
				want += "\n- " + item
			}
			if human != want {
				t.Errorf("HumanText = %q, want %q", human, want)
			}

			// The bare code answers nothing.
			if again := requireConfirmation(t, closeExternalResultFor(t, c.files, baseCloseExternalOp(c.facts, c.code)), c.code); again != token {
				t.Errorf("the same warning minted a different token: %q then %q", token, again)
			}

			op := baseCloseExternalOp(c.facts, token)
			plan, opRes := closeExternalPlanFor(t, c.files, op)
			if opRes.Refused {
				t.Fatalf("the warning's own token was refused: %v", opRes.Findings)
			}
			rec := killRecordBytes(t, plan, killArchivePath(3, miSlug))
			if !strings.Contains(rec, "- Merge: "+c.section+"\n- Confirmed by a person: ") {
				t.Errorf("record does not say how the merge is known (%q):\n%s", c.section, rec)
			}
			closed := closeExternalResultFor(t, c.files, op)
			if closed.Result != ResultApplied || closed.Disposition != CloseExternalDispClosed || closed.Confirmation != nil {
				t.Fatalf("confirmed close = %+v", closed)
			}
			if closed.Verified || closed.PRInThisRepository != c.here || closed.PRURL != wantURL || closed.PRRepository != wantRepo || closed.MergedInto != c.merged {
				t.Errorf("confirmed close = %+v, want verified false, here %v, PR (%q, %q, %q)", closed, c.here, wantURL, wantRepo, c.merged)
			}
		})
	}
	for _, code := range []FindingCode{FCPROpen, FCPRClosedUnmerged, FCPRMergedElsewhere, FCPRMergedOtherRepo, FCPRMergedRepoUnknown, FCPRUnverified, FCNoPR} {
		if !seen[string(code)] {
			t.Errorf("no case covers %s", code)
		}
	}
}

// TestChangeCloseExternalStaleToken: a token answers only the warning it came
// from. Anything that changes the warning asks again, with a new token.
func TestChangeCloseExternalStaleToken(t *testing.T) {
	proposed := lifecycleChange(3, miSlug, "proposed")
	alone := closeExternalFiles(proposed, nil)
	awaited := closeExternalFiles(proposed, map[string]string{groomPath(7, "later"): dependentOn(7, "later")})
	open := readFacts(githubcli.StateOpen, "main", "")
	otherPR := open
	otherPR.URL, otherPR.Number = "https://github.com/acme/api/pull/89", 89

	cases := []struct {
		name                 string
		beforeFiles, files   map[string]string
		beforeFacts, facts   externalPRFacts
		beforeCode, wantCode string
	}{
		{"dependent added", alone, awaited, open, open, "pr-open", "pr-open"},
		{"dependent removed", awaited, alone, open, open, "pr-open", "pr-open"},
		{"different PR", alone, alone, open, otherPR, "pr-open", "pr-open"},
		{"PR closed since", alone, alone, open, readFacts(githubcli.StateClosed, "main", ""), "pr-open", "pr-closed-unmerged"},
		{"PR named since", alone, alone, externalPRFacts{}, open, "no-pr", "pr-open"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			old := requireConfirmation(t, closeExternalResultFor(t, c.beforeFiles, baseCloseExternalOp(c.beforeFacts, "")), c.beforeCode)
			fresh := requireConfirmation(t, closeExternalResultFor(t, c.files, baseCloseExternalOp(c.facts, old)), c.wantCode)
			if fresh == old {
				t.Error("the new warning reused the old token")
			}
		})
	}

	t.Run("record revised", func(t *testing.T) {
		old := requireConfirmation(t, closeExternalResultFor(t, alone, baseCloseExternalOp(open, "")), "pr-open")
		op := baseCloseExternalOp(open, old)
		op.revision = "another-revision"
		requireConfirmation(t, closeExternalResultFor(t, alone, op), "pr-open")
	})
}

// TestChangeCloseExternalOtherRepoWaitingRule: a merge in another repository
// asks only when a change that is not final waits directly on this one, judged on
// the tree the close commits to.
func TestChangeCloseExternalOtherRepoWaitingRule(t *testing.T) {
	proposed := lifecycleChange(3, miSlug, "proposed")
	elsewhere := readFacts(githubcli.StateMerged, "main", externalPRElsewhere)
	for name, extra := range map[string]map[string]string{
		"nothing waiting":  nil,
		"final dependents": {groomPath(7, "later"): strings.Replace(dependentOn(7, "later"), "status: proposed\n", "status: killed\n", 1)},
	} {
		t.Run(name, func(t *testing.T) {
			res := closeExternalResultFor(t, closeExternalFiles(proposed, extra), baseCloseExternalOp(elsewhere, ""))
			if res.Result != ResultApplied || !res.Verified || res.PRInThisRepository || res.PRRepository != "acme/api" || res.MergedInto != "main" {
				t.Errorf("close = %+v findings %v, want a verified close in another repository", res, res.Findings)
			}
		})
	}

	t.Run("dependent added after the PR was read", func(t *testing.T) {
		files := closeExternalFiles(proposed, map[string]string{
			groomPath(7, "later"):   dependentOn(7, "later"),
			groomPath(8, "further"): strings.Replace(lifecycleChange(8, "further", "proposed"), "depends_on: []\n", "depends_on: [7]\n", 1),
		})
		res := closeExternalResultFor(t, files, baseCloseExternalOp(elsewhere, ""))
		requireConfirmation(t, res, "pr-merged-other-repo")
		if !slices.Equal(res.Confirmation.Waiting, []int{7}) {
			t.Errorf("waiting = %v, want [7]", res.Confirmation.Waiting)
		}
	})
}

// TestChangeCloseExternalVerifiedIgnoresOldToken: once docket can verify the
// merge there is nothing left to confirm.
func TestChangeCloseExternalVerifiedIgnoresOldToken(t *testing.T) {
	files := closeExternalFiles(lifecycleChange(3, miSlug, "proposed"), nil)
	old := requireConfirmation(t, closeExternalResultFor(t, files, baseCloseExternalOp(readFacts(githubcli.StateOpen, "main", ""), "")), "pr-open")
	res := closeExternalResultFor(t, files, baseCloseExternalOp(readFacts(githubcli.StateMerged, "main", externalPRHere), old))
	if res.Result != ResultApplied || !res.Verified || !res.PRInThisRepository {
		t.Fatalf("close = %+v findings %v, want a verified close in this repository", res, res.Findings)
	}
	if want := "change 0003 closed as done outside docket (archived " + killArchivePath(3, miSlug) + ") — cafebabecafebabecafebabecafebabecafebabe"; res.HumanText() != want {
		t.Errorf("HumanText = %q, want %q", res.HumanText(), want)
	}
}

// --- outcome mapping -------------------------------------------------------

func TestChangeCloseExternalResultFromOutcome(t *testing.T) {
	contended := changeCloseExternalResultFromOutcome(transaction.Result{Disposition: transaction.DispositionContended}, nil)
	if contended.Result != ResultContended || contended.Disposition != CloseExternalDispContended {
		t.Fatalf("contended = %+v", contended)
	}

	failed := changeCloseExternalResultFromOutcome(transaction.Result{Disposition: transaction.DispositionFailed}, &transaction.Failure{
		Stage: transaction.StageLoadAfter, Kind: transaction.KindInvalidState, Detail: "boom",
	})
	if failed.Disposition != CloseExternalDispFailed || failed.Failure == nil {
		t.Fatalf("failed = %+v", failed)
	}
	if got := failed.HumanText(); got != "change close-external: invalid-state" {
		t.Errorf("HumanText = %q", got)
	}

	refused := changeCloseExternalResultFromOutcome(transaction.Result{
		Disposition: transaction.DispositionRefused,
		Findings:    []domain.Finding{{Code: "pr-recorded", Severity: domain.SeverityError}},
	}, nil)
	if refused.Result != ResultInvalidState || refused.Disposition != "" || refused.Confirmation != nil {
		t.Fatalf("refused = %+v", refused)
	}
}

// TestChangeCloseExternalReceiptKeepsBranchName: a branch may hold &, which the
// engine's canonical-receipt check accepts only unescaped.
func TestChangeCloseExternalReceiptKeepsBranchName(t *testing.T) {
	facts := readFacts(githubcli.StateMerged, "a&b", externalPRElsewhere)
	files := closeExternalFiles(lifecycleChange(3, miSlug, "proposed"), nil)
	plan, opRes := closeExternalPlanFor(t, files, baseCloseExternalOp(facts, ""))
	if opRes.Refused {
		t.Fatalf("unexpected refusal: %v", opRes.Findings)
	}
	want := `{"archive_path":"docs/changes/archive/2026-08-16-0003-widget.md","id":3,"merged_into":"a&b","op":"change.close-external",` +
		`"pr_in_this_repository":false,"pr_repository":"acme/api","pr_url":"https://github.com/acme/api/pull/88","verified":true}`
	if string(plan.Receipt) != want {
		t.Errorf("receipt = %s\nwant      %s", plan.Receipt, want)
	}
	if res := closeExternalResultFor(t, files, baseCloseExternalOp(facts, "")); res.MergedInto != "a&b" {
		t.Errorf("merged_into = %q, want a&b", res.MergedInto)
	}
}
