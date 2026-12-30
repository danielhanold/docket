package app

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/danielhanold/docket/internal/domain"
	"github.com/danielhanold/docket/internal/githubcli"
)

// fakeExternalPRReader scripts the two GitHub reads an outside close may make
// and records every call.
type fakeExternalPRReader struct {
	pr      githubcli.PullRequest
	viewErr error
	repo    githubcli.Repository
	repoErr error

	viewRepos   []githubcli.Repository
	viewNumbers []int
	discoverIn  []string
}

func (f *fakeExternalPRReader) DiscoverRepository(_ context.Context, dir string) (githubcli.Repository, error) {
	f.discoverIn = append(f.discoverIn, dir)
	return f.repo, f.repoErr
}

func (f *fakeExternalPRReader) ViewPullRequest(_ context.Context, repo githubcli.Repository, number int) (githubcli.PullRequest, error) {
	f.viewRepos = append(f.viewRepos, repo)
	f.viewNumbers = append(f.viewNumbers, number)
	return f.pr, f.viewErr
}

// openExternal returns an opener for f and a counter of its calls.
func openExternal(f *fakeExternalPRReader) (OpenExternalPRReader, *int) {
	calls := 0
	return func() (ExternalPRReader, error) {
		calls++
		return f, nil
	}, &calls
}

var acmeAPI = githubcli.Repository{Host: "github.com", Owner: "acme", Name: "api"}

const acmePR = "https://github.com/acme/api/pull/88"

func TestReadExternalPRWithoutURL(t *testing.T) {
	open, opened := openExternal(&fakeExternalPRReader{})
	if got := readExternalPR(context.Background(), open, "/repo", ""); got != (externalPRFacts{}) {
		t.Errorf("facts = %+v, want the zero value", got)
	}
	if *opened != 0 {
		t.Errorf("opener called %d times, want 0", *opened)
	}
}

// TestReadExternalPRAcceptsSubPageLinks: a link copied from a sub-page of a PR
// reads that PR.
func TestReadExternalPRAcceptsSubPageLinks(t *testing.T) {
	for _, link := range []string{
		acmePR,
		acmePR + "/",
		acmePR + "/files",
		acmePR + "?w=1",
		acmePR + "#issuecomment-5",
	} {
		t.Run(link, func(t *testing.T) {
			f := &fakeExternalPRReader{pr: githubcli.PullRequest{
				Number: 88, URL: acmePR, State: githubcli.StateOpen, Draft: true, Approved: true, BaseBranch: "main",
			}}
			open, opened := openExternal(f)

			got := readExternalPR(context.Background(), open, "/repo", link)

			want := externalPRFacts{
				Given: true, URL: acmePR, Read: true, Number: 88, RepoName: "acme/api",
				State: githubcli.StateOpen, Draft: true, Approved: true, Base: "main",
			}
			if got != want {
				t.Errorf("facts = %+v\nwant    %+v", got, want)
			}
			if *opened != 1 || !slices.Equal(f.viewRepos, []githubcli.Repository{acmeAPI}) || !slices.Equal(f.viewNumbers, []int{88}) {
				t.Errorf("opened %d, viewed %v %v; want one view of acme/api 88", *opened, f.viewRepos, f.viewNumbers)
			}
		})
	}
}

// TestReadExternalPRForeignLink: a link that is not a GitHub PR is never read,
// and never matched by a number that happens to sit in it.
func TestReadExternalPRForeignLink(t *testing.T) {
	for _, link := range []string{
		"https://gitlab.com/a/b/-/merge_requests/5",
		"https://example.com/x/y#12",
		"https://example.com/x/y/pull#12",
		"https://github.com/acme/api/issues/88",
		"https://github.com/acme/api/pull/new",
		"https://github.com/acme/api/tree/pull/88",
		"https://github.com//api/pull/88",
	} {
		t.Run(link, func(t *testing.T) {
			open, opened := openExternal(&fakeExternalPRReader{})
			got := readExternalPR(context.Background(), open, "/repo", link)
			want := externalPRFacts{Given: true, URL: link, Reason: "it is not a GitHub pull request link"}
			if got != want {
				t.Errorf("facts = %+v\nwant    %+v", got, want)
			}
			if *opened != 0 {
				t.Errorf("opener called %d times, want 0", *opened)
			}
		})
	}
}

// TestReadExternalPRFailedReadIsNotAState: whatever stops the read, the facts
// say only that it failed and why. A failed read never carries a PR state.
func TestReadExternalPRFailedReadIsNotAState(t *testing.T) {
	failure := &githubcli.Failure{Op: "probe-pull-requests", Stage: githubcli.StageInvoke, Kind: githubcli.KindExternal,
		Detail: "gh pr view failed: GraphQL: Could not\n\tresolve  to a Repository.\n"}
	cases := []struct {
		name    string
		openErr error
		viewErr error
		want    string
	}{
		{"opener failure", &githubcli.Failure{Op: "new-client", Stage: githubcli.StageLaunch, Kind: githubcli.KindExternal, Detail: "gh executable not found"}, nil, "gh executable not found"},
		{"view failure", nil, failure, "gh pr view failed: GraphQL: Could not resolve to a Repository"},
		{"plain error", nil, errors.New("connection\nreset."), "connection reset"},
		{"failure without detail", nil, &githubcli.Failure{Op: "op", Stage: githubcli.StageInvoke, Kind: githubcli.KindTimedOut}, "githubcli op/invoke: timed-out"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// A reader that returns a merged PR beside its error proves the
			// value is not used.
			f := &fakeExternalPRReader{viewErr: tc.viewErr, repo: acmeAPI,
				pr: githubcli.PullRequest{Number: 88, URL: acmePR, State: githubcli.StateMerged, BaseBranch: "main"}}
			open := func() (ExternalPRReader, error) {
				if tc.openErr != nil {
					return nil, tc.openErr
				}
				return f, nil
			}
			got := readExternalPR(context.Background(), open, "/repo", acmePR)
			want := externalPRFacts{Given: true, URL: acmePR, Reason: tc.want}
			if got != want {
				t.Errorf("facts = %+v\nwant    %+v", got, want)
			}
			if len(f.discoverIn) != 0 {
				t.Errorf("DiscoverRepository called %d times after a failed read", len(f.discoverIn))
			}
			if out := decideExternalClose(650, "r1", got, "main", nil); out.Code != FCPRUnverified {
				t.Errorf("outcome = %q, want %q", out.Code, FCPRUnverified)
			}
		})
	}
}

func TestReadExternalPRUnmergedNeverDiscovers(t *testing.T) {
	for _, state := range []githubcli.State{githubcli.StateOpen, githubcli.StateClosed} {
		f := &fakeExternalPRReader{repo: acmeAPI, pr: githubcli.PullRequest{Number: 88, URL: acmePR, State: state, BaseBranch: "main"}}
		open, _ := openExternal(f)
		got := readExternalPR(context.Background(), open, "/repo", acmePR)
		if !got.Read || got.State != state || got.Place != "" {
			t.Errorf("%s: facts = %+v, want read with no place", state, got)
		}
		if len(f.discoverIn) != 0 {
			t.Errorf("%s: DiscoverRepository called %d times, want 0", state, len(f.discoverIn))
		}
	}
}

func TestReadExternalPRPlacesAMergedPR(t *testing.T) {
	cases := []struct {
		name     string
		typed    string
		returned string
		repo     githubcli.Repository
		repoErr  error
		place    externalPRPlace
		repoName string
		url      string
	}{
		{"same repository", acmePR, acmePR, acmeAPI, nil, externalPRHere, "acme/api", acmePR},
		{"same repository, other case", acmePR, acmePR,
			githubcli.Repository{Host: "GitHub.com", Owner: "Acme", Name: "API"}, nil, externalPRHere, "acme/api", acmePR},
		{"other name", acmePR, acmePR,
			githubcli.Repository{Host: "github.com", Owner: "acme", Name: "web"}, nil, externalPRElsewhere, "acme/api", acmePR},
		{"other owner", acmePR, acmePR,
			githubcli.Repository{Host: "github.com", Owner: "fork", Name: "api"}, nil, externalPRElsewhere, "acme/api", acmePR},
		{"other host", acmePR, acmePR,
			githubcli.Repository{Host: "ghe.corp", Owner: "acme", Name: "api"}, nil, externalPRElsewhere, "acme/api", acmePR},
		{"renamed repository, old link", "https://github.com/acme/old-api/pull/88", acmePR, acmeAPI, nil, externalPRHere, "acme/api", acmePR},
		{"typed name matches, returned name does not", acmePR, "https://github.com/acme/moved/pull/88", acmeAPI, nil,
			externalPRElsewhere, "acme/moved", "https://github.com/acme/moved/pull/88"},
		{"discovery failed", acmePR, acmePR, githubcli.Repository{}, errors.New("no remote"), externalPRPlaceUnknown, "acme/api", acmePR},
		{"returned link unreadable", acmePR, "not a link", acmeAPI, nil, externalPRPlaceUnknown, "acme/api", acmePR},
		{"enterprise host", "https://ghe.corp/acme/api/pull/88", "https://ghe.corp/acme/api/pull/88",
			githubcli.Repository{Host: "ghe.corp", Owner: "acme", Name: "api"}, nil, externalPRHere, "ghe.corp/acme/api", "https://ghe.corp/acme/api/pull/88"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeExternalPRReader{repo: tc.repo, repoErr: tc.repoErr,
				pr: githubcli.PullRequest{Number: 88, URL: tc.returned, State: githubcli.StateMerged, BaseBranch: "main"}}
			open, _ := openExternal(f)
			got := readExternalPR(context.Background(), open, "/repo", tc.typed)
			want := externalPRFacts{Given: true, URL: tc.url, Read: true, Number: 88, RepoName: tc.repoName,
				State: githubcli.StateMerged, Base: "main", Place: tc.place}
			if got != want {
				t.Errorf("facts = %+v\nwant    %+v", got, want)
			}
			if len(f.viewNumbers) != 1 || len(f.discoverIn) > 1 {
				t.Errorf("view calls %d, discover calls %d; want 1 and at most 1", len(f.viewNumbers), len(f.discoverIn))
			}
			for _, dir := range f.discoverIn {
				if dir != "/repo" {
					t.Errorf("discovered in %q, want /repo", dir)
				}
			}
		})
	}
}

// externalFacts builds the facts of a PR docket read, then applies edits.
func externalFacts(state githubcli.State, base string, place externalPRPlace, edits ...func(*externalPRFacts)) externalPRFacts {
	f := externalPRFacts{Given: true, URL: acmePR, Read: true, Number: 88, RepoName: "acme/api", State: state, Base: base, Place: place}
	for _, edit := range edits {
		edit(&f)
	}
	return f
}

func TestDecideExternalClose(t *testing.T) {
	const none = "No other change is waiting on #650.\nClose #650 as done anyway?"
	merged, open := githubcli.StateMerged, githubcli.StateOpen
	unread := externalPRFacts{Given: true, URL: "https://gitlab.com/a/b/-/merge_requests/5", Reason: "it is not a GitHub pull request link"}
	cases := []struct {
		name    string
		facts   externalPRFacts
		waiting []domain.ChangeID
		code    FindingCode
		message string
	}{
		{"merged here", externalFacts(merged, "main", externalPRHere), nil, "", ""},
		{"merged here, others waiting", externalFacts(merged, "main", externalPRHere), []domain.ChangeID{700}, "", ""},
		{"merged elsewhere, nothing waiting", externalFacts(merged, "main", externalPRElsewhere), nil, "", ""},
		{"merged elsewhere into another branch, nothing waiting", externalFacts(merged, "trunk", externalPRElsewhere), nil, "", ""},

		{"open and approved", externalFacts(open, "main", "", func(f *externalPRFacts) { f.Approved = true }), []domain.ChangeID{700, 712},
			"pr-open", "PR acme/api#88 is open, not merged. It is approved.\nClosing #650 unblocks #700 and #712.\nClose #650 as done anyway?"},
		{"open", externalFacts(open, "main", ""), nil, "pr-open", "PR acme/api#88 is open, not merged.\n" + none},
		{"open draft", externalFacts(open, "main", "", func(f *externalPRFacts) { f.Draft = true }), nil,
			"pr-open", "PR acme/api#88 is open, not merged. It is a draft.\n" + none},
		{"open, approved draft", externalFacts(open, "main", "", func(f *externalPRFacts) { f.Approved, f.Draft = true, true }), nil,
			"pr-open", "PR acme/api#88 is open, not merged. It is approved. It is a draft.\n" + none},
		{"closed", externalFacts(githubcli.StateClosed, "main", ""), nil, "pr-closed-unmerged", "PR acme/api#88 was closed without merging.\n" + none},
		{"merged here into another branch", externalFacts(merged, "release-1", externalPRHere), []domain.ChangeID{700}, "pr-merged-elsewhere",
			"PR acme/api#88 is merged into release-1, not into main.\nClosing #650 unblocks #700.\nClose #650 as done anyway?"},
		{"merged elsewhere, two waiting", externalFacts(merged, "main", externalPRElsewhere), []domain.ChangeID{700, 712}, "pr-merged-other-repo",
			"PR acme/api#88 is merged into main in acme/api, not in this repository.\nClosing #650 unblocks #700 and #712.\nIs that work ready for them to use?"},
		{"merged elsewhere, one waiting", externalFacts(merged, "main", externalPRElsewhere), []domain.ChangeID{700}, "pr-merged-other-repo",
			"PR acme/api#88 is merged into main in acme/api, not in this repository.\nClosing #650 unblocks #700.\nIs that work ready for it to use?"},
		{"merged, place unknown", externalFacts(merged, "main", externalPRPlaceUnknown), nil, "pr-merged-repo-unknown",
			"PR acme/api#88 is merged into main, but docket could not tell which repository it is in.\n" + none},
		{"merged, place never set", externalFacts(merged, "main", ""), nil, "pr-merged-repo-unknown",
			"PR acme/api#88 is merged into main, but docket could not tell which repository it is in.\n" + none},
		{"not read", unread, nil, "pr-unverified",
			"Docket could not read PR https://gitlab.com/a/b/-/merge_requests/5: it is not a GitHub pull request link.\n" + none},
		{"unexpected state", externalFacts("queued", "main", externalPRHere), nil, "pr-unverified",
			"Docket could not read PR " + acmePR + ": GitHub reported the state \"queued\".\n" + none},
		{"none given", externalPRFacts{}, nil, "no-pr", "No PR was given for this work.\n" + none},
		{"three waiting", externalPRFacts{}, []domain.ChangeID{7, 700, 712}, "no-pr",
			"No PR was given for this work.\nClosing #650 unblocks #7, #700, and #712.\nClose #650 as done anyway?"},
	}
	checklist := []string{
		"Any PR for this work is merged, not just approved.",
		"Any code later changes need is on the main branch.",
		"Nothing in the change is left undone.",
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := decideExternalClose(650, "r1", tc.facts, "main", tc.waiting)
			if got.Code != tc.code {
				t.Errorf("Code = %q, want %q", got.Code, tc.code)
			}
			if got.Message != tc.message {
				t.Errorf("Message = %q\nwant      %q", got.Message, tc.message)
			}
			if !slices.Equal(got.Waiting, tc.waiting) {
				t.Errorf("Waiting = %v, want %v", got.Waiting, tc.waiting)
			}
			if (got.Token == "") != (tc.code == "") || (tc.code != "" && got.Token == string(tc.code)) {
				t.Errorf("Token = %q for code %q", got.Token, tc.code)
			}
			var want []string
			if tc.code == "pr-unverified" || tc.code == "no-pr" {
				want = checklist
			}
			if !slices.Equal(got.Checklist, want) {
				t.Errorf("Checklist = %q, want %q", got.Checklist, want)
			}
		})
	}
}

// TestExternalCloseToken: the token answers one exact warning. It is stable for
// the same inputs and moves with each of the five it is derived from.
func TestExternalCloseToken(t *testing.T) {
	merged := githubcli.StateMerged
	base := externalFacts(merged, "main", externalPRElsewhere)
	token := func(rev string, f externalPRFacts, waiting ...domain.ChangeID) string {
		return decideExternalClose(650, rev, f, "main", waiting).Token
	}
	want := token("r1", base, 700, 712)
	if len(want) != 64 || strings.Trim(want, "0123456789abcdef") != "" {
		t.Fatalf("token = %q, want 64 lowercase hex digits", want)
	}
	if got := token("r1", base, 700, 712); got != want {
		t.Errorf("same inputs gave %q, then %q", want, got)
	}

	differs := map[string]string{
		"revision":        token("r2", base, 700, 712),
		"url":             token("r1", externalFacts(merged, "main", externalPRElsewhere, func(f *externalPRFacts) { f.URL += "9" }), 700, 712),
		"merged-into":     token("r1", externalFacts(merged, "trunk", externalPRElsewhere), 700, 712),
		"waiting added":   token("r1", base, 700, 712, 713),
		"waiting removed": token("r1", base, 700),
		"waiting swapped": token("r1", base, 700, 713),
		"code":            token("r1", externalFacts(merged, "main", externalPRPlaceUnknown), 700, 712),
	}
	seen := map[string]string{want: "base"}
	for name, got := range differs {
		if prev, dup := seen[got]; dup {
			t.Errorf("%s gave the same token as %s", name, prev)
		}
		seen[got] = name
	}

	// Neither the reason a read failed nor how an empty waiting list is spelled
	// is part of the warning's identity.
	unread := externalPRFacts{Given: true, URL: acmePR, Reason: "timed out"}
	again := unread
	again.Reason = "no access"
	if token("r1", unread) != token("r1", again) {
		t.Error("the failure reason changed the token")
	}
	if a, b := decideExternalClose(650, "r1", unread, "main", nil), decideExternalClose(650, "r1", unread, "main", []domain.ChangeID{}); a.Token != b.Token {
		t.Error("nil and empty waiting lists gave different tokens")
	}

	// The base of a PR that is not merged is not a branch it merged into.
	if token("r1", externalFacts(githubcli.StateOpen, "main", "")) != token("r1", externalFacts(githubcli.StateOpen, "dev", "")) {
		t.Error("the base of an open PR changed the token")
	}
}

func TestExternalCloseSection(t *testing.T) {
	merged := githubcli.StateMerged
	two := []domain.ChangeID{700, 712}
	pr := "- PR: " + acmePR + "\n"
	cases := []struct {
		name    string
		facts   externalPRFacts
		waiting []domain.ChangeID
		note    string
		code    FindingCode
		want    string
	}{
		{"verified here", externalFacts(merged, "main", externalPRHere), two, "", "",
			pr + "- Merge: verified by docket, merged into main"},
		{"verified here with a note", externalFacts(merged, "main", externalPRHere), nil, "Platform team shipped this.", "",
			pr + "- Merge: verified by docket, merged into main\n- Note: Platform team shipped this."},
		{"verified elsewhere", externalFacts(merged, "main", externalPRElsewhere), nil, "", "",
			pr + "- Merge: verified by docket, merged into main in acme/api"},
		{"other repo", externalFacts(merged, "main", externalPRElsewhere), two, "", FCPRMergedOtherRepo,
			pr + "- Merge: verified by docket, merged into main in acme/api\n- Confirmed by a person: the work is ready for #700 and #712 to use"},
		{"merged elsewhere", externalFacts(merged, "release-1", externalPRHere), nil, "", FCPRMergedElsewhere,
			pr + "- Merge: merged into release-1 in this repository, not into main\n- Confirmed by a person: close anyway"},
		{"repo unknown", externalFacts(merged, "main", externalPRPlaceUnknown), nil, "", FCPRMergedRepoUnknown,
			pr + "- Merge: merged into main. Docket could not tell whether that was this repository.\n- Confirmed by a person: close anyway"},
		{"open", externalFacts(githubcli.StateOpen, "main", ""), nil, "Platform team shipped this.", FCPROpen,
			pr + "- Merge: not verified. The PR was open when this was closed.\n- Confirmed by a person: close anyway\n- Note: Platform team shipped this."},
		{"closed unmerged", externalFacts(githubcli.StateClosed, "main", ""), nil, "", FCPRClosedUnmerged,
			pr + "- Merge: not verified. The PR had been closed without merging.\n- Confirmed by a person: close anyway"},
		{"unverified", externalPRFacts{Given: true, URL: acmePR, Reason: "secret-reason"}, nil, "", FCPRUnverified,
			pr + "- Merge: not verified. Docket could not read the PR.\n- Confirmed by a person: every item on the checklist"},
		{"no pr", externalPRFacts{}, nil, "", FCNoPR,
			"- Merge: not verified. No PR was given.\n- Confirmed by a person: every item on the checklist"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := decideExternalClose(650, "r1", tc.facts, "main", tc.waiting)
			if out.Code != tc.code {
				t.Fatalf("outcome = %q, want %q", out.Code, tc.code)
			}
			got := externalCloseSection(tc.facts, out, "main", tc.note)
			if got != tc.want {
				t.Errorf("section:\n%s\nwant:\n%s", got, tc.want)
			}
			if tc.code == FCPRMergedRepoUnknown && strings.Contains(got, "verified by docket") {
				t.Error("a merge in an unknown repository is recorded as verified")
			}
			if strings.Contains(got, "secret-reason") {
				t.Error("the failure reason reached the record")
			}
		})
	}
}

// TestExternalCloseRefusalCodes ties the domain's refusal reasons to registered
// finding codes, and pins the sentence an illegal source status reads with.
func TestExternalCloseRefusalCodes(t *testing.T) {
	present := domain.OptionalString{State: domain.FieldPresent, Value: "x"}
	_, branch := domain.CloseExternal(domain.NewChange(domain.ChangeSpec{ID: 3, Status: domain.StatusProposed, Branch: present}))
	_, pr := domain.CloseExternal(domain.NewChange(domain.ChangeSpec{ID: 3, Status: domain.StatusProposed, PR: present}))
	_, status := domain.CloseExternal(domain.NewChange(domain.ChangeSpec{ID: 3, Status: domain.StatusBlocked}))
	if branch == nil || pr == nil || status == nil {
		t.Fatalf("CloseExternal did not refuse: %v, %v, %v", branch, pr, status)
	}
	if branch.Reason != string(FCBranchRecorded) {
		t.Errorf("branch reason = %q, want %q", branch.Reason, FCBranchRecorded)
	}
	for _, code := range []FindingCode{
		FindingCode(branch.Reason), FindingCode(pr.Reason), FindingCode(status.Reason),
		FCPROpen, FCPRClosedUnmerged, FCPRMergedElsewhere, FCPRMergedOtherRepo, FCPRMergedRepoUnknown,
		FCPRUnverified, FCNoPR, FCInvalidPRURL, FCInvalidNote,
	} {
		if !slices.Contains(AllFindingCodes, code) {
			t.Errorf("%q is not registered in AllFindingCodes", code)
		}
	}
	_, op, err := refuseLifecyclePolicy(status)
	if err != nil || len(op.Findings) != 1 {
		t.Fatalf("refuseLifecyclePolicy = %+v, %v", op, err)
	}
	if got, want := op.Findings[0].Detail["message"], "change 0003 is blocked, so it cannot be closed as done outside docket."; got != want {
		t.Errorf("message = %q, want %q", got, want)
	}
}
