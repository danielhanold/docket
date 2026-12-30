package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/danielhanold/docket/internal/config"
	"github.com/danielhanold/docket/internal/domain"
	"github.com/danielhanold/docket/internal/gitcli"
	"github.com/danielhanold/docket/internal/githubcli"
	"github.com/danielhanold/docket/internal/render"
	"github.com/danielhanold/docket/internal/repository"
	"github.com/danielhanold/docket/internal/repository/transaction"
)

// This file is the `change close-external` operation: the ending for work done
// entirely outside docket. It moves a proposed change straight to done with the
// external deliverable, archives it, and records how docket knows the work is
// finished: a merge docket verified, or a person's answer.
//
// done unblocks every change that depends on this one, so closing too early is
// the risk here. GitHub is read once, before the transaction, for facts only.
// Everything decided from those facts (the refusals, the waiting changes, the
// one outcome, and whether the confirmation answers it) is decided inside Plan,
// on the exact tree the commit lands on.

// OperationChangeCloseExternal is the operation key `change close-external`
// records in its result envelope and its transaction trailer.
const OperationChangeCloseExternal = "change.close-external"

// closedOutsideHeading is the section that says how the change was closed. It
// is deliberately absent from render.ChangeOwnedHeadings, so no groom can edit
// it.
const closedOutsideHeading = "## Closed outside docket"

// maxExternalPRURLBytes bounds pr_url; it is a link, not authored text.
const maxExternalPRURLBytes = 2048

// The close_external_dispositions vocabulary: the closed set a
// `change close-external` result's Disposition draws from. Any other refusal
// carries no disposition; its reason is the first finding's code.
const (
	// CloseExternalDispClosed: the change was archived as done.
	CloseExternalDispClosed = "closed"
	// CloseExternalDispAlreadyClosed: the change is already archived as done
	// outside docket; nothing was written.
	CloseExternalDispAlreadyClosed = "already-closed"
	// CloseExternalDispConfirmationRequired: a person has to answer the warning
	// in the result's confirmation; nothing was written.
	CloseExternalDispConfirmationRequired = "confirmation-required"
	// CloseExternalDispContended: the exact-revision transaction lost to a fresh
	// incompatible state; nothing was written.
	CloseExternalDispContended = "contended"
	// CloseExternalDispFailed: a transaction failure; the cause is in the
	// envelope's failure field.
	CloseExternalDispFailed = "failed"
)

// ChangeCloseExternalRequest is the closed, caller-supplied request for one
// outside close. Path and Revision pin the exact submitted record; Confirmed is
// the token of the warning a person answered.
type ChangeCloseExternalRequest struct {
	ChangeID  int    `json:"change_id" docket:"required"`
	Path      string `json:"path" docket:"required"`
	Revision  string `json:"revision" docket:"required"`
	PRURL     string `json:"pr_url,omitempty"`
	Note      string `json:"note,omitempty"`
	Confirmed string `json:"confirmed,omitempty"`
}

// ChangeCloseExternalConfirmation is the warning a person has to answer before
// the change can close. Token names this exact warning: sent back as confirmed,
// it closes the change only while the warning would still read the same.
type ChangeCloseExternalConfirmation struct {
	Code      string   `json:"code" docket:"enum=finding_codes"`
	Message   string   `json:"message"`
	Waiting   []int    `json:"waiting"` // [] never null
	Token     string   `json:"token"`
	Checklist []string `json:"checklist,omitempty"`
}

// ChangeCloseExternalResult is the protocol-v1 document `change close-external`
// returns.
type ChangeCloseExternalResult struct {
	Envelope
	ID                 int                              `json:"id,omitempty"`
	Disposition        string                           `json:"disposition,omitempty" docket:"enum=close_external_dispositions"`
	ArchivePath        string                           `json:"archive_path,omitempty"`
	Revision           string                           `json:"committed_revision,omitempty"`
	Verified           bool                             `json:"verified"`                // closed on a merge docket verified, with no confirmation needed
	PRInThisRepository bool                             `json:"pr_in_this_repository"`   // docket read the PR as merged in this repository
	PRURL              string                           `json:"pr_url,omitempty"`        // set when docket read the PR
	PRRepository       string                           `json:"pr_repository,omitempty"` // set when docket read the PR
	MergedInto         string                           `json:"merged_into,omitempty"`   // set when the PR is merged
	Confirmation       *ChangeCloseExternalConfirmation `json:"confirmation,omitempty"`
	Findings           []StatusFinding                  `json:"findings"` // present on every path (marshalled as [] never null)
}

// HumanText renders the human summary of an outside close. A warning prints its
// message and checklist but never its token: the token is for the caller that
// puts the question to a person, not for the person.
func (r ChangeCloseExternalResult) HumanText() string {
	switch {
	case r.Result == ResultApplied:
		return fmt.Sprintf("change %04d closed as done outside docket (archived %s) — %s", r.ID, r.ArchivePath, r.Revision)
	case r.Disposition == CloseExternalDispAlreadyClosed:
		return fmt.Sprintf("change %04d already closed (%s)", r.ID, r.ArchivePath)
	case r.Confirmation != nil:
		return strings.Join(append([]string{r.Confirmation.Message}, r.Confirmation.Checklist...), "\n- ")
	default:
		return unappliedText("change close-external", r.Result, r.Findings)
	}
}

// newChangeCloseExternalResult stamps the envelope and normalizes Findings to
// an empty slice so the array marshals as [] on every path.
func newChangeCloseExternalResult(result Result, r ChangeCloseExternalResult) ChangeCloseExternalResult {
	r.Envelope = NewEnvelope(OperationChangeCloseExternal, result)
	if r.Findings == nil {
		r.Findings = []StatusFinding{}
	}
	return r
}

// changeCloseExternalReceipt is the canonical receipt persisted with an outside
// close. Field order is alphabetical, the sorted-key form the engine's receipt
// validator requires.
type changeCloseExternalReceipt struct {
	ArchivePath        string `json:"archive_path"`
	ID                 int    `json:"id"`
	MergedInto         string `json:"merged_into"`
	Op                 string `json:"op"`
	PRInThisRepository bool   `json:"pr_in_this_repository"`
	PRRepository       string `json:"pr_repository"`
	PRURL              string `json:"pr_url"`
	Verified           bool   `json:"verified"`
}

// ChangeCloseExternal validates the request, answers an already-closed change
// as a no-op replay, refuses a change that cannot close this way, reads the
// outside PR once, and drives one atomic, scoped transaction that closes the
// change or returns the warning a person has to answer. The refusals come
// before the PR read, so nobody is asked about a change that cannot close.
func ChangeCloseExternal(ctx context.Context, deps PlanningDeps, open OpenExternalPRReader, repoDir string, req ChangeCloseExternalRequest) ChangeCloseExternalResult {
	if findings := validateCloseExternalShape(req); len(findings) > 0 {
		return newChangeCloseExternalResult(ResultInvalidInput, ChangeCloseExternalResult{Findings: findings})
	}

	pin, err := deps.Reader.PinContext(ctx, repoDir)
	if err != nil {
		result, reason := classifyStatusError(ctx, err)
		return closeExternalErrorResult(result, reason, err.Error())
	}
	eff := pin.Config.Effective

	inline, err := resolveBoardSurface(eff)
	if err != nil {
		if pe, ok := asPlanningError(err); ok {
			return closeExternalErrorResult(pe.Result, pe.Reason, pe.Message)
		}
		return closeExternalErrorResult(ResultInternalError, ReasonStatusInternalError, err.Error())
	}

	if early, done := closeExternalPrecheck(ctx, deps, pin, eff, req); done {
		return early
	}

	facts := readExternalPR(ctx, open, repoDir, req.PRURL)

	repo, err := deps.Client.Discover(ctx, gitcli.DiscoverOptions{InvocationPath: repoDir})
	if err != nil {
		result, reason := classifyStatusError(ctx, classifyGitFailure(err))
		return closeExternalErrorResult(result, reason, err.Error())
	}

	op := changeCloseExternalOp{
		changeID:    req.ChangeID,
		path:        req.Path,
		revision:    req.Revision,
		note:        strings.TrimSpace(req.Note),
		confirmed:   req.Confirmed,
		facts:       facts,
		integration: closeoutIntegrationBranch(pin),
		eff:         eff,
		clock:       deps.Clock,
		inline:      inline,
		link:        linkContextOf(pin),
		changesDir:  eff.ChangesDir.Value,
	}
	res, execErr := deps.Engine.Execute(ctx, transaction.Request{
		Repository: repo,
		Remote:     metadataRemote(pin.Layout),
		TargetRef:  metadataRef(pin.Layout),
		Expected: []transaction.EntityExpectation{{
			Path:     gitcli.RepoPath(req.Path),
			Revision: transaction.ExpectedRevision{Kind: transaction.RevisionBlob, ObjectID: gitcli.ObjectID(req.Revision)},
		}},
		Loader:    newPlanningLoader(eff),
		Scope:     changeScope(req.ChangeID, req.Path, false),
		Operation: op,
	})
	return changeCloseExternalResultFromOutcome(res, execErr)
}

// validateCloseExternalShape checks everything the request alone can get wrong.
func validateCloseExternalShape(req ChangeCloseExternalRequest) []StatusFinding {
	findings := validateLifecycleShape("change_id", req.ChangeID, req.Path, req.Revision)
	if msg := externalPRURLProblem(req.PRURL); msg != "" {
		findings = append(findings, lifecycleFinding(FCInvalidPRURL, msg))
	}
	if msg := externalNoteProblem(req.Note); msg != "" {
		findings = append(findings, lifecycleFinding(FCInvalidNote, msg))
	}
	boundAuthored(&findings, "note", req.Note)
	return findings
}

// externalPRURLProblem returns why pr_url is unusable, or "". The URL is written
// into the record exactly as typed when docket cannot read the PR, so this is
// what keeps credentials and comment markers out of it. No message repeats the
// value, which may hold a credential.
func externalPRURLProblem(raw string) string {
	if raw == "" {
		return ""
	}
	if len(raw) > maxExternalPRURLBytes {
		return fmt.Sprintf("pr_url is %d bytes, over the %d-byte bound", len(raw), maxExternalPRURLBytes)
	}
	if strings.ContainsFunc(raw, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || r == '<' || r == '>'
	}) {
		return "pr_url must not contain whitespace, control characters, < or >"
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "pr_url must be a full http or https URL"
	}
	if u.User != nil {
		return "pr_url must not carry a user name or password; send the plain link"
	}
	return ""
}

// externalNoteProblem returns why note cannot be written as one bullet line, or
// "". One line cannot open a section, and without <!-- it cannot open a managed
// block or hide the rest of the record.
func externalNoteProblem(note string) string {
	if strings.ContainsFunc(note, func(r rune) bool {
		return (unicode.IsControl(r) && r != '\t') || r == '\u2028' || r == '\u2029'
	}) {
		return "note must be a single line with no line breaks or control characters"
	}
	if strings.Contains(note, "<!--") {
		return "note must not contain <!--, which opens a comment in the record"
	}
	return ""
}

// closeExternalErrorResult builds a pre-transaction error result carrying one
// error-severity finding.
func closeExternalErrorResult(result Result, reason, message string) ChangeCloseExternalResult {
	return newChangeCloseExternalResult(result, ChangeCloseExternalResult{
		Findings: []StatusFinding{{Code: reason, Severity: string(domain.SeverityError), Message: message}},
	})
}

// closeExternalPrecheck reads the corpus once and reports a final result when
// the change is already closed outside docket or cannot be closed this way.
// Plan repeats the refusals on the tree it commits to.
func closeExternalPrecheck(ctx context.Context, deps PlanningDeps, pin StatusPin, eff config.Effective, req ChangeCloseExternalRequest) (ChangeCloseExternalResult, bool) {
	blobs, err := deps.Reader.ReadCorpus(ctx, pin)
	if err != nil {
		result, reason := classifyStatusError(ctx, err)
		return closeExternalErrorResult(result, reason, err.Error()), true
	}
	inputs, _ := parseCorpus(blobs)
	build, err := repository.BuildSnapshot(repository.BuildInput{Config: eff, Documents: inputs})
	if err != nil {
		return closeExternalErrorResult(ResultInternalError, ReasonStatusInternalError, err.Error()), true
	}
	c, out := build.Snapshot.Change(domain.ChangeID(req.ChangeID))
	if out == domain.LookupFound && c.Status() == domain.StatusDone && c.Deliverable() == domain.DeliverableExternal {
		return newChangeCloseExternalResult(ResultNoOp, ChangeCloseExternalResult{
			ID: req.ChangeID, Disposition: CloseExternalDispAlreadyClosed, ArchivePath: c.Path(),
		}), true
	}
	if _, _, refusal := closeExternalGate(build.Snapshot, req.ChangeID, req.Path); refusal != nil {
		return changeCloseExternalResultFromOutcome(transaction.Result{
			Disposition: transaction.DispositionRefused, Findings: refusal.Findings,
		}, nil), true
	}
	return ChangeCloseExternalResult{}, false
}

// closeExternalGate resolves the change and decides whether it may close as
// done outside docket. A non-nil refusal is final. recPath must be the change's
// own record: the revision pin covers the path, so a path naming another record
// would otherwise close this change with that record's text.
func closeExternalGate(snap domain.Snapshot, id int, recPath string) (domain.Change, domain.ActionResult, *transaction.OperationResult) {
	refuse := func(code FindingCode, msg string) (domain.Change, domain.ActionResult, *transaction.OperationResult) {
		_, refusal, _ := refuseLifecycle(code, msg)
		return domain.Change{}, domain.ActionResult{}, &refusal
	}
	c, out := snap.Change(domain.ChangeID(id))
	switch out {
	case domain.LookupFound:
	case domain.LookupAmbiguous:
		return refuse("ambiguous-change", fmt.Sprintf("more than one record claims change id %04d; refusing to choose", id))
	default:
		return refuse(FCNotFound, fmt.Sprintf("change %04d is not present in the current corpus", id))
	}
	result, fail := domain.CloseExternal(c)
	if fail != nil {
		_, refusal, _ := refuseLifecyclePolicy(fail)
		if msg := builtThroughDocketMessage(id, fail); msg != "" {
			refusal.Findings[0].Detail["message"] = msg
		}
		return domain.Change{}, domain.ActionResult{}, &refusal
	}
	if c.Path() != recPath {
		return refuse(FCPathMismatch, fmt.Sprintf("change %04d's record is %q, not the submitted path %q", id, c.Path(), recPath))
	}
	return c, result, nil
}

// builtThroughDocketMessage is the refusal sentence for a change that records a
// branch or a pull request, or "" for any other refusal. A malformed field may
// carry no readable value.
func builtThroughDocketMessage(id int, fail *domain.PolicyFailure) string {
	var field, noun string
	switch fail.Reason {
	case "branch-recorded":
		field, noun = "branch", "branch"
	case "pr-recorded":
		field, noun = "pr", "pull request"
	default:
		return ""
	}
	value := strings.TrimSpace(fail.Detail[field])
	if value == "" {
		return fmt.Sprintf("change %04d has a %s: value docket cannot read, so docket cannot rule out that it was built through docket and will not close it as done outside docket.", id, field)
	}
	return fmt.Sprintf("change %04d records %s %s, so it was built through docket and cannot be closed as done outside docket.", id, noun, value)
}

// The detail keys a confirmation finding carries from Plan to
// changeCloseExternalResultFromOutcome. Only that finding carries a token.
const (
	closeExternalDetailToken      = "token"
	closeExternalDetailWaiting    = "waiting"
	closeExternalDetailPRURL      = "pr_url"
	closeExternalDetailPRRepo     = "pr_repository"
	closeExternalDetailMergedInto = "merged_into"
)

// refuseUnconfirmed refuses an attempt whose warning nobody has answered,
// carrying the warning in the finding's detail.
func refuseUnconfirmed(out externalCloseOutcome, prURL, prRepo, mergedInto string) (transaction.MutationPlan, transaction.OperationResult, error) {
	waiting := make([]string, len(out.Waiting))
	for i, id := range out.Waiting {
		waiting[i] = strconv.Itoa(int(id))
	}
	plan, refusal, err := refuseLifecycle(out.Code, out.Message)
	detail := refusal.Findings[0].Detail
	detail[closeExternalDetailToken] = out.Token
	detail[closeExternalDetailWaiting] = strings.Join(waiting, ",")
	detail[closeExternalDetailPRURL] = prURL
	detail[closeExternalDetailPRRepo] = prRepo
	detail[closeExternalDetailMergedInto] = mergedInto
	return plan, refusal, err
}

// confirmationFromDetail rebuilds the warning refuseUnconfirmed carried.
func confirmationFromDetail(f domain.Finding) *ChangeCloseExternalConfirmation {
	c := &ChangeCloseExternalConfirmation{
		Code:    f.Code,
		Message: f.Detail["message"],
		Waiting: []int{},
		Token:   f.Detail[closeExternalDetailToken],
	}
	for _, s := range strings.Split(f.Detail[closeExternalDetailWaiting], ",") {
		if id, err := strconv.Atoi(s); err == nil {
			c.Waiting = append(c.Waiting, id)
		}
	}
	if code := FindingCode(f.Code); code == FCPRUnverified || code == FCNoPR {
		c.Checklist = append([]string(nil), externalCloseChecklist...)
	}
	return c
}

// changeCloseExternalResultFromOutcome folds a transaction outcome into the
// result document. Every refusal is state-shaped (invalid-state); only an
// unanswered warning carries a disposition.
func changeCloseExternalResultFromOutcome(res transaction.Result, execErr error) ChangeCloseExternalResult {
	result, _ := mapOutcome(res, execErr, ResultInvalidState)
	out := ChangeCloseExternalResult{Findings: findingsToStatus(res.Findings)}
	for i, f := range res.Findings {
		// A refusal carries its own sentence, as in changeKillResultFromOutcome.
		if msg := f.Detail["message"]; msg != "" {
			out.Findings[i].Message = msg
		}
		if res.Disposition == transaction.DispositionRefused && f.Detail[closeExternalDetailToken] != "" {
			out.Disposition = CloseExternalDispConfirmationRequired
			out.Confirmation = confirmationFromDetail(f)
			out.PRInThisRepository = FindingCode(f.Code) == FCPRMergedElsewhere
			out.PRURL = f.Detail[closeExternalDetailPRURL]
			out.PRRepository = f.Detail[closeExternalDetailPRRepo]
			out.MergedInto = f.Detail[closeExternalDetailMergedInto]
		}
	}
	switch {
	case result == ResultApplied:
		out.Disposition = CloseExternalDispClosed
		var rec changeCloseExternalReceipt
		if err := json.Unmarshal(res.Receipt, &rec); err == nil {
			out.ID = rec.ID
			out.ArchivePath = rec.ArchivePath
			out.Verified = rec.Verified
			out.PRInThisRepository = rec.PRInThisRepository
			out.PRURL = rec.PRURL
			out.PRRepository = rec.PRRepository
			out.MergedInto = rec.MergedInto
		}
		out.Revision = string(res.AppliedCommit)
	case result == ResultContended:
		out.Disposition = CloseExternalDispContended
	case res.Disposition == transaction.DispositionFailed || res.Disposition == "":
		out.Disposition = CloseExternalDispFailed
	}
	r := newChangeCloseExternalResult(result, out)
	r.Failure = failureStatus(res, execErr)
	return r
}

// changeCloseExternalOp is the SemanticOperation the engine drives per attempt.
// Every field is fixed before the transaction. facts says only what GitHub
// answered; what it means for this change is decided again on each attempt's
// own fresh state.
type changeCloseExternalOp struct {
	changeID    int
	path        string
	revision    string
	note        string
	confirmed   string
	facts       externalPRFacts
	integration string
	eff         config.Effective
	clock       transaction.Clock
	inline      bool
	link        render.LinkContext
	changesDir  string
}

func (o changeCloseExternalOp) Key() transaction.OperationKey { return OperationChangeCloseExternal }

// Plan repeats the refusals on the attempt's snapshot, works out which changes
// are waiting on this one, picks the one outcome, and closes the change only
// when docket verified the merge or confirmed is that exact warning's token.
func (o changeCloseExternalOp) Plan(ctx context.Context, st transaction.AttemptState) (transaction.MutationPlan, transaction.OperationResult, error) {
	snap := st.State.Snapshot

	c, result, refusal := closeExternalGate(snap, o.changeID, o.path)
	if refusal != nil {
		return transaction.MutationPlan{}, *refusal, nil
	}
	src, ok := st.State.Sources[o.path]
	if !ok {
		return refuseLifecycle(FCPathMismatch,
			fmt.Sprintf("no record source loaded at %q for change %04d", o.path, o.changeID))
	}

	var prURL, prRepo, mergedInto string
	if o.facts.Read {
		prURL, prRepo = o.facts.URL, o.facts.RepoName
		if o.facts.State == githubcli.StateMerged {
			mergedInto = o.facts.Base
		}
	}
	out := decideExternalClose(c.ID(), o.revision, o.facts, o.integration, domain.DirectlyWaitingOn(snap, c.ID()))
	if out.Code != "" && (o.confirmed == "" || o.confirmed != out.Token) {
		return refuseUnconfirmed(out, prURL, prRepo, mergedInto)
	}

	owned := append(append([]string(nil), render.ChangeOwnedHeadings...), closedOutsideHeading)
	edited, err := render.ApplySectionEdits(src, owned, []render.SectionEdit{{
		Heading: closedOutsideHeading, Intent: render.SectionReplace,
		Markdown: externalCloseSection(o.facts, out, o.integration, o.note),
	}})
	if err != nil {
		return refuseLifecycle(FCSectionEditFailed, err.Error())
	}

	// One field at a time: an older record may lack both deliverable: and
	// updated:, and one patch cannot insert two keys at the same place.
	now := o.clock.Now().UTC()
	record := edited
	fields := append(slices.Clone(result.Changed), domain.FieldChange{Field: "updated", To: now.Format("2006-01-02")})
	for _, fc := range fields {
		if record, err = upsertFieldBytes(record, fc.Field, lifecycleFieldValue(fc.To)); err != nil {
			return transaction.MutationPlan{}, transaction.OperationResult{}, fmt.Errorf("change close-external: patching %s: %w", fc.Field, err)
		}
	}

	archivePath, files, refusal, err := doneArchiveMove{
		op: "change close-external", changeID: o.changeID, slug: c.Slug(), activePath: o.path, date: now,
		record: record, eff: o.eff, inline: o.inline, link: o.link, changesDir: o.changesDir,
	}.plan(ctx, st)
	if err != nil {
		return transaction.MutationPlan{}, transaction.OperationResult{}, err
	}
	if refusal != nil {
		return transaction.MutationPlan{}, *refusal, nil
	}

	receipt, err := marshalReceipt(changeCloseExternalReceipt{
		ArchivePath: archivePath, ID: o.changeID, MergedInto: mergedInto, Op: OperationChangeCloseExternal,
		PRInThisRepository: o.facts.Place == externalPRHere, PRRepository: prRepo, PRURL: prURL, Verified: out.Code == "",
	})
	if err != nil {
		return transaction.MutationPlan{}, transaction.OperationResult{}, fmt.Errorf("change close-external: encoding receipt: %w", err)
	}
	return transaction.MutationPlan{
		Files:         files,
		CommitSubject: fmt.Sprintf("change %04d closed as done outside docket (archived)", o.changeID),
		Receipt:       receipt,
	}, transaction.OperationResult{}, nil
}
