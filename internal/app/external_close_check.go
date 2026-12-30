package app

// This file decides how a pull request outside docket closes a change. Reading
// GitHub (readExternalPR) only gathers facts; deciding (decideExternalClose) is
// pure, so a transaction can repeat it on the exact state it commits to.
//
// The rule throughout: what docket could not read is never reported as "not
// merged", and never as merged. Only a positively read merge closes a change
// without asking a person.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/danielhanold/docket/internal/domain"
	"github.com/danielhanold/docket/internal/githubcli"
)

// ExternalPRReader is the read-only GitHub access an outside close needs.
type ExternalPRReader interface {
	DiscoverRepository(ctx context.Context, dir string) (githubcli.Repository, error)
	ViewPullRequest(ctx context.Context, repo githubcli.Repository, number int) (githubcli.PullRequest, error)
}

// OpenExternalPRReader opens the reader when a PR is about to be read, so a
// missing gh is a failed read like any other rather than an error up front.
type OpenExternalPRReader func() (ExternalPRReader, error)

// externalPRPlace says where a merged PR's repository is relative to this one.
type externalPRPlace string

const (
	externalPRHere         externalPRPlace = "here"
	externalPRElsewhere    externalPRPlace = "elsewhere"
	externalPRPlaceUnknown externalPRPlace = "unknown"
)

// externalPRFacts is what docket learned about the PR a person named.
type externalPRFacts struct {
	Given    bool   // a pr_url was given
	URL      string // GitHub's own URL once read, else the typed one
	Read     bool
	Reason   string // why the read failed; one line
	Number   int
	RepoName string // "acme/api"; the host is prefixed when it is not github.com
	State    githubcli.State
	Draft    bool
	Approved bool
	Base     string
	Place    externalPRPlace // set only for a merged PR
}

// reasonNotGitHubPR is the read-failure reason for a link docket never tries.
const reasonNotGitHubPR = "it is not a GitHub pull request link"

// externalCloseChecklist is the one source of what a person confirms when
// docket could not check a PR itself.
var externalCloseChecklist = []string{
	"Any PR for this work is merged, not just approved.",
	"Any code later changes need is on the main branch.",
	"Nothing in the change is left undone.",
}

// readExternalPR reads the PR behind prURL with one ViewPullRequest call, and
// for a merged PR one DiscoverRepository call to place it. It never fails: a
// read that could not be done is a fact, with its reason.
func readExternalPR(ctx context.Context, open OpenExternalPRReader, repoDir, prURL string) externalPRFacts {
	if prURL == "" {
		return externalPRFacts{}
	}
	unread := func(reason string) externalPRFacts {
		return externalPRFacts{Given: true, URL: prURL, Reason: reason}
	}
	typedRepo, number, ok := parseGitHubPRURL(prURL)
	if !ok {
		return unread(reasonNotGitHubPR)
	}
	reader, err := open()
	if err != nil {
		return unread(externalReadReason(err))
	}
	pr, err := reader.ViewPullRequest(ctx, typedRepo, number)
	if err != nil {
		return unread(externalReadReason(err))
	}

	facts := externalPRFacts{
		Given:    true,
		URL:      prURL,
		Read:     true,
		Number:   number,
		RepoName: externalRepoName(typedRepo),
		State:    pr.State,
		Draft:    pr.Draft,
		Approved: pr.Approved,
		Base:     pr.BaseBranch,
	}
	// GitHub answers a renamed repository's old link with the current name, so
	// its own URL, not the typed one, says which repository the PR is in.
	actualRepo, _, known := parseGitHubPRURL(pr.URL)
	if known {
		facts.URL = pr.URL
		facts.RepoName = externalRepoName(actualRepo)
	}
	if pr.State != githubcli.StateMerged {
		return facts
	}
	facts.Place = externalPRPlaceUnknown
	if !known {
		return facts
	}
	here, err := reader.DiscoverRepository(ctx, repoDir)
	switch {
	case err != nil:
		// Not knowing this repository is not the PR being in another one.
	case strings.EqualFold(here.Spec(), actualRepo.Spec()):
		facts.Place = externalPRHere
	default:
		facts.Place = externalPRElsewhere
	}
	return facts
}

// parseGitHubPRURL reads the repository and number from a link whose path is
// /<owner>/<name>/pull/<number>, tolerating a sub-page, query, or fragment. Only
// that part of the path reaches parsePRRef, so its "#N" shorthand can never
// match a number in some other site's link.
func parseGitHubPRURL(raw string) (githubcli.Repository, int, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return githubcli.Repository{}, 0, false
	}
	parts := strings.SplitN(u.Path, "/", 5) // "", owner, name, "pull", rest
	if len(parts) != 5 || parts[0] != "" || parts[1] == "" || parts[2] == "" || parts[3] != "pull" {
		return githubcli.Repository{}, 0, false
	}
	number, ok := parsePRRef("/pull/" + parts[4])
	if !ok {
		return githubcli.Repository{}, 0, false
	}
	return githubcli.Repository{Host: u.Host, Owner: parts[1], Name: parts[2]}, number, true
}

// externalRepoName is the short repository name messages use.
func externalRepoName(r githubcli.Repository) string {
	if strings.EqualFold(r.Host, "github.com") {
		return r.Owner + "/" + r.Name
	}
	return r.Spec()
}

// externalReadReason renders why a read failed as one line with no trailing
// period, ready to sit inside a sentence.
func externalReadReason(err error) string {
	reason := err.Error()
	if f, ok := githubcli.AsFailure(err); ok && f.Detail != "" {
		reason = f.Detail
	}
	return strings.TrimSuffix(oneLine(reason), ".")
}

// externalCloseOutcome is the one decision about an outside close.
type externalCloseOutcome struct {
	Code      FindingCode // "" means docket verified it and nobody is asked
	Message   string
	Waiting   []domain.ChangeID
	Token     string
	Checklist []string
}

// decideExternalClose picks the one outcome for closing id on facts f, given
// the changes waiting on it. Verified is reached only from a PR that was read,
// is merged, and has a known place; anything unexpected asks a person.
func decideExternalClose(id domain.ChangeID, revision string, f externalPRFacts, integration string, waiting []domain.ChangeID) externalCloseOutcome {
	out := externalCloseOutcome{Waiting: slices.Clone(waiting)}
	pr := fmt.Sprintf("PR %s#%d", f.RepoName, f.Number)
	question := fmt.Sprintf("Close #%d as done anyway?", id)
	mergedInto := ""
	var fact string

	switch {
	case !f.Given:
		out.Code = FCNoPR
		fact = "No PR was given for this work."
	case !f.Read:
		out.Code = FCPRUnverified
		fact = fmt.Sprintf("Docket could not read PR %s: %s.", f.URL, f.Reason)
	case f.State == githubcli.StateOpen:
		out.Code = FCPROpen
		fact = pr + " is open, not merged."
		if f.Approved {
			fact += " It is approved."
		}
		if f.Draft {
			fact += " It is a draft."
		}
	case f.State == githubcli.StateClosed:
		out.Code = FCPRClosedUnmerged
		fact = pr + " was closed without merging."
	case f.State != githubcli.StateMerged:
		out.Code = FCPRUnverified
		fact = fmt.Sprintf("Docket could not read PR %s: GitHub reported the state %q.", f.URL, f.State)
	default:
		mergedInto = f.Base
		switch f.Place {
		case externalPRHere:
			if f.Base == integration {
				return out
			}
			out.Code = FCPRMergedElsewhere
			fact = fmt.Sprintf("%s is merged into %s, not into %s.", pr, f.Base, integration)
		case externalPRElsewhere:
			if len(waiting) == 0 {
				return out
			}
			out.Code = FCPRMergedOtherRepo
			fact = fmt.Sprintf("%s is merged into %s in %s, not in this repository.", pr, f.Base, f.RepoName)
			them := "them"
			if len(waiting) == 1 {
				them = "it"
			}
			question = fmt.Sprintf("Is that work ready for %s to use?", them)
		default:
			out.Code = FCPRMergedRepoUnknown
			fact = fmt.Sprintf("%s is merged into %s, but docket could not tell which repository it is in.", pr, f.Base)
		}
	}

	effect := fmt.Sprintf("No other change is waiting on #%d.", id)
	if len(waiting) > 0 {
		effect = fmt.Sprintf("Closing #%d unblocks %s.", id, changeRefList(waiting))
	}
	out.Message = fact + "\n" + effect + "\n" + question
	if out.Code == FCPRUnverified || out.Code == FCNoPR {
		out.Checklist = slices.Clone(externalCloseChecklist)
	}
	out.Token = externalCloseToken(out.Code, revision, f.URL, mergedInto, waiting)
	return out
}

// externalCloseToken identifies one exact warning, so an answer to it cannot be
// spent on another. It is opaque to callers. mergedInto is empty for a PR that
// is not merged.
func externalCloseToken(code FindingCode, revision, prURL, mergedInto string, waiting []domain.ChangeID) string {
	data, err := json.Marshal(struct {
		Code       FindingCode       `json:"code"`
		Revision   string            `json:"revision"`
		PR         string            `json:"pr"`
		MergedInto string            `json:"merged_into"`
		Waiting    []domain.ChangeID `json:"waiting"`
	}{code, revision, prURL, mergedInto, append([]domain.ChangeID{}, waiting...)})
	if err != nil {
		// Strings and integers always marshal.
		panic(fmt.Sprintf("external close token: %v", err))
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// changeRefList renders ids as "#1", "#1 and #2", or "#1, #2, and #3".
func changeRefList(ids []domain.ChangeID) string {
	refs := make([]string, len(ids))
	for i, id := range ids {
		refs[i] = fmt.Sprintf("#%d", id)
	}
	switch n := len(refs); n {
	case 0, 1:
		return strings.Join(refs, "")
	case 2:
		return refs[0] + " and " + refs[1]
	default:
		return strings.Join(refs[:n-1], ", ") + ", and " + refs[n-1]
	}
}

// externalCloseSection renders the body of the record's "Closed outside docket"
// section: how docket knows the work is finished. It never repeats why a read
// failed, because that text can describe a repository the record's readers
// cannot see.
func externalCloseSection(f externalPRFacts, out externalCloseOutcome, integration, note string) string {
	var merge string
	confirmed := "close anyway"
	switch out.Code {
	case "":
		merge = "verified by docket, merged into " + f.Base
		if f.Place != externalPRHere {
			merge += " in " + f.RepoName
		}
		confirmed = ""
	case FCPRMergedOtherRepo:
		merge = fmt.Sprintf("verified by docket, merged into %s in %s", f.Base, f.RepoName)
		confirmed = fmt.Sprintf("the work is ready for %s to use", changeRefList(out.Waiting))
	case FCPRMergedElsewhere:
		merge = fmt.Sprintf("merged into %s in this repository, not into %s", f.Base, integration)
	case FCPRMergedRepoUnknown:
		merge = fmt.Sprintf("merged into %s. Docket could not tell whether that was this repository.", f.Base)
	case FCPROpen:
		merge = "not verified. The PR was open when this was closed."
	case FCPRClosedUnmerged:
		merge = "not verified. The PR had been closed without merging."
	case FCNoPR:
		merge = "not verified. No PR was given."
		confirmed = "every item on the checklist"
	default: // FCPRUnverified
		merge = "not verified. Docket could not read the PR."
		confirmed = "every item on the checklist"
	}

	var lines []string
	if f.URL != "" {
		lines = append(lines, "- PR: "+f.URL)
	}
	lines = append(lines, "- Merge: "+merge)
	if confirmed != "" {
		lines = append(lines, "- Confirmed by a person: "+confirmed)
	}
	if note != "" {
		lines = append(lines, "- Note: "+note)
	}
	return strings.Join(lines, "\n")
}
