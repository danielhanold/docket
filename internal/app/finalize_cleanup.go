package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/danielhanold/docket/internal/domain"
	"github.com/danielhanold/docket/internal/gitcli"
	"github.com/danielhanold/docket/internal/githubcli"
	"github.com/danielhanold/docket/internal/workspace"
)

// This file is `finalize cleanup` and `gate cleanup`: the two ownership-safe
// destructive suffixes of the closing half. Both are RETRYABLE suffixes, never
// evidence that anything upstream succeeded, and both fail closed on every probe
// they cannot answer — present, cleanly absent, and unknown are three outcomes,
// and only cleanly-absent certifies an already-completed destructive leg
// (memory probe-error-is-not-clean-absence).
//
// `finalize cleanup` runs an ordered suffix over one final change: it reloads
// the archived/stacked state and the verified merge destination; repairs the
// merged PR's description backlink first when needed;
// removes the feature checkout through the landed manifest-fact-driven
// workspace.Cleanup (never a base recomputed from the now-archived record); deletes the LOCAL feature ref only when the exact
// recorded tip is detached from every worktree AND contained in the verified
// merge chain; deletes the REMOTE feature ref only under an exact old-value lease
// AND only after a fresh probe proves no open child PR still targets it; and
// keeps the cleaned tombstone for replay and health attribution. A killed change
// is final but never merged, so its workspace and branches are retained (a
// no-op, killed-retained). A stacked-merged change retains its workspace and
// branches until its root reaches the integration branch. Once the root lands,
// a carried child is done but its PR merged into its parent's branch, not the
// integration branch: it is cleaned like any done change only after
// finalizeCleanupProveCarried proves, with closeout's own carry walk and content
// proof, that its work reached the integration branch through its stack, and
// that content proof stands in for the local leg's merge-chain containment
// check. An unproven carry keeps everything (destination-mismatch, or
// carry-unproven with no delete advice). An out-of-band parent
// merge with unretargeted children archives truthfully but retains the parent
// branch and reports children-retarget-required. Any probe failure, moved ref,
// unproven ancestry, blocked workspace, malformed manifest, or exact-lease
// rejection returns cleanup pending and preserves the resource. It never calls a
// global worktree prune, force-removes a checkout, or touches the primary,
// metadata, transaction, sibling, or foreign worktree, and never recursively
// deletes by pathname except where workspace.Cleanup finishes a removal Git
// already committed to (a leftover it cannot delete is reported as a
// workspace-remnant warning, never a stop). A done results-artifact or
// external change has no docket PR, so its cleanup
// (finalizeCleanupResultsArtifact) skips every GitHub call and the remote ref,
// removing only the workspace and a local branch whose tip the integration
// branch already contains.
//
// `gate cleanup` removes ONE exact private run directory's logs only after
// validating ownership (a manifest whose run id matches the slot), a durable
// terminal record, no live lock/group, and either durable exact-head green
// evidence (a passed run) or a persisted halt/finalize stop report (a stopped
// run). Failed, signalled, vanished, ambiguous, or unreported runs are retained
// so their diagnostics survive; a cleaned run leaves an owned tombstone receipt
// so a replay reads clean absence PLUS an owned receipt, never a foreign absence.

// Operation keys the two cleanup operations record in their result envelopes.
const (
	OperationFinalizeCleanup = "finalize.cleanup"
	OperationGateCleanup     = "gate.cleanup"
)

// gateCleanupReceiptFile is the owned tombstone `gate cleanup` writes into a run
// directory it cleaned, so a replay reads clean absence PLUS an owned receipt.
const gateCleanupReceiptFile = "cleanup-receipt.json"

// The closed set of dispositions a cleanup result may carry.
const (
	// CleanupDispCleaned: every applicable destructive leg completed.
	CleanupDispCleaned = "cleaned"
	// CleanupDispAlready: the promised clean state already holds (a replay keyed on
	// clean absence plus the owned tombstone/receipt); a verified no-op.
	CleanupDispAlready = "already-clean"
	// CleanupDispPending: a retained-refusal — a probe could not be answered, a ref
	// moved, ancestry is unproven, the workspace is blocked, or a lease was
	// rejected. Nothing was destroyed; the leg is independently retryable.
	CleanupDispPending = "pending"
	// CleanupDispRetained: the resource is deliberately retained (a stacked-merged
	// change kept until its root closes, a killed change whose workspace and
	// branches finalize cleanup does not remove, or a gate run kept for its
	// diagnostics).
	CleanupDispRetained = "retained"
	// CleanupDispChildrenRetargetRequired: the parent archived truthfully but an
	// open child PR still targets its branch; the remote branch is retained.
	CleanupDispChildrenRetargetRequired = "children-retarget-required"
	// CleanupDispRebaseScratchCleared: the one pre-final exception — an
	// explicitly-aborted owned rebase that restored its original head; the owned
	// scratch refs and receipt were cleared.
	CleanupDispRebaseScratchCleared = "rebase-scratch-cleared"
)

// The stable machine reasons a cleanup result reports. Message text is
// explanatory and must not be parsed.
const (
	ReasonCleanupNotFinal         = "not-final"
	ReasonCleanupKilledRetained   = "killed-retained"
	ReasonCleanupNotFinalizable   = "not-finalizable"
	ReasonCleanupRepoUnresolved   = "repository-unresolved"
	ReasonCleanupProbeUnknown     = "merge-probe-unknown"
	ReasonCleanupNotMerged        = "pr-not-merged"
	ReasonCleanupDestination      = "destination-mismatch"
	ReasonCleanupUnresolvedBase   = "unresolved-base"
	ReasonCleanupWorkspaceProbe   = "workspace-probe-failed"
	ReasonCleanupWorkspaceBlocked = "workspace-blocked"
	ReasonCleanupRefProbe         = "ref-probe-failed"
	ReasonCleanupTipMoved         = "recorded-tip-moved"
	ReasonCleanupAncestryProbe    = "ancestry-probe-failed"
	ReasonCleanupUnreachable      = "tip-not-in-merge-chain"
	ReasonCleanupListProbe        = "worktree-list-probe-failed"
	ReasonCleanupCheckedOut       = "branch-checked-out"
	ReasonCleanupLocalDelete      = "local-ref-delete-failed"
	ReasonCleanupChildProbe       = "child-pr-probe-failed"
	ReasonCleanupRemoteProbe      = "remote-ref-probe-failed"
	ReasonCleanupRemoteMoved      = "remote-ref-moved"
	ReasonCleanupLeaseRejected    = "remote-lease-rejected"
	ReasonCleanupReceiptRead      = "receipt-read-failed"
	// ReasonCleanupCarryUnproven: a done change merged into its stack parent's
	// branch, its carry relationship up to the root is proven, but its work could
	// not be found on the integration branch. Everything is kept, and it is
	// deliberately not a kept-branch finding: the branch may be the only copy of
	// that work, so no delete advice is ever given.
	ReasonCleanupCarryUnproven = "carry-unproven"
	// gate cleanup reasons
	ReasonGateCleanupUnownable = "run-unownable"
	ReasonGateCleanupLive      = "run-live"
	ReasonGateCleanupRetained  = "run-retained"
	ReasonGateCleanupWrite     = "receipt-write-failed"
	ReasonGateCleanupInvalidID = "invalid-run-dir"
)

// FindingWorkspaceRemnant is the warning a finalize-cleanup result carries
// when Git removed the worktree but part of its folder could not be deleted.
// The workspace leg is done; this is a note for a human and never makes the
// result pending.
const FindingWorkspaceRemnant = "workspace-remnant"

// CleanupOpResult is the protocol-v1 document both cleanup operations return. It
// names identity, the closed disposition, the refs it removed on a success, and
// — on a refusal or a partial — a stable reason and message plus retryable
// findings. It leaks no authored bytes, no logs, and no credentialed data.
type CleanupOpResult struct {
	Envelope
	ID          int             `json:"id,omitempty"`
	RunDir      string          `json:"run_dir,omitempty"`
	Disposition string          `json:"disposition,omitempty" docket:"enum=cleanup_dispositions"`
	RemovedRefs []string        `json:"removed_refs,omitempty"`
	Reason      string          `json:"reason,omitempty"`
	Message     string          `json:"message,omitempty"`
	Findings    []StatusFinding `json:"findings"`
}

// HumanText renders a one-line summary naming identity and disposition, plus
// any workspace-remnant warning so a leftover folder is never silent, and every
// kept-on-purpose branch warning (isKeptBranchFinding) on both the success and
// the refusal form, so a kept branch is always named with its delete command.
func (r CleanupOpResult) HumanText() string {
	if r.Result == ResultApplied || r.Result == ResultNoOp {
		if r.RunDir != "" {
			return r.Operation + ": " + r.Disposition + " " + r.RunDir
		}
		out := r.Operation + ": change " + itoa(r.ID) + " " + r.Disposition
		for _, f := range r.Findings {
			if f.Code == FindingWorkspaceRemnant {
				out += "; warning " + FindingWorkspaceRemnant + ": " + f.Message
			}
		}
		return out + r.keptBranchText()
	}
	if r.Reason != "" {
		return r.Operation + ": " + string(r.Result) + " (" + r.Reason + ")" + r.keptBranchText()
	}
	return r.Operation + ": " + string(r.Result) + r.keptBranchText()
}

// keptBranchText renders every kept-on-purpose branch warning as a
// "; warning: <message>" suffix for HumanText.
func (r CleanupOpResult) keptBranchText() string {
	out := ""
	for _, f := range r.Findings {
		if isKeptBranchFinding(f) {
			out += "; warning: " + f.Message
		}
	}
	return out
}

// newCleanupResult stamps the envelope for opKey and normalizes Findings so the
// array marshals as [] on every path.
func newCleanupResult(opKey string, result Result, out CleanupOpResult) CleanupOpResult {
	out.Envelope = NewEnvelope(opKey, result)
	if out.Findings == nil {
		out.Findings = []StatusFinding{}
	}
	return out
}

// cleanupRefusal builds a finalize-cleanup refusal carrying a stable reason,
// message, and disposition.
func cleanupRefusal(result Result, disposition, reason, message string, id int) CleanupOpResult {
	return newCleanupResult(OperationFinalizeCleanup, result, CleanupOpResult{
		ID: id, Disposition: disposition, Reason: reason, Message: message,
	})
}

// cleanupWarning builds a warning finding; it is retryable only when placed in
// the pending list.
func cleanupWarning(code, msg string) StatusFinding {
	return StatusFinding{Code: code, Severity: string(domain.SeverityWarning), Message: msg}
}

// isKeptBranchFinding reports whether f is one of the four findings where
// cleanup kept a branch on purpose (it moved, carries its own commits, or is
// checked out elsewhere). Only these carry "delete it by hand" advice; every
// probe failure, failed delete, or rejected lease keeps its plain wording.
func isKeptBranchFinding(f StatusFinding) bool {
	switch f.Code {
	case ReasonCleanupTipMoved, ReasonCleanupUnreachable, ReasonCleanupCheckedOut, ReasonCleanupRemoteMoved:
		return true
	}
	return false
}

// keptBranchWarning builds the warning for a branch cleanup kept on purpose:
// it names the branch and gives the git command that deletes it by hand. When a
// live (non-final) change now records the same branch name, the advice is
// replaced by naming that change, so no one deletes another change's branch.
func keptBranchWarning(cc *closeoutContext, code, branch string) StatusFinding {
	kind := "local branch "
	if code == ReasonCleanupRemoteMoved {
		kind = "remote branch "
	}
	if other, ok := branchInUseBy(cc.snap, cc.change.ID(), branch); ok {
		return cleanupWarning(code, kind+branch+" was kept: change #"+itoa(int(other))+" is now using it.")
	}
	var msg string
	switch code {
	case ReasonCleanupTipMoved:
		msg = "local branch " + branch + " was kept: it moved off the merged commit. Review it, then delete it by hand (git branch -D " + branch + ")."
	case ReasonCleanupUnreachable:
		msg = "local branch " + branch + " was kept: it has commits that are not on " + cc.integrationBranch + ". Review it, then delete it by hand (git branch -D " + branch + ")."
	case ReasonCleanupCheckedOut:
		msg = "local branch " + branch + " was kept: it is checked out in another worktree. Review that worktree, then delete the branch by hand (git branch -D " + branch + ")."
	case ReasonCleanupRemoteMoved:
		msg = "remote branch " + branch + " was kept: it moved after the merge. Review it, then delete it by hand (git push " + string(originRemote) + " --delete " + branch + ")."
	}
	return cleanupWarning(code, msg)
}

// branchInUseBy returns the lowest-id change other than self that is not final
// and records branch as its feature branch.
func branchInUseBy(snap domain.Snapshot, self domain.ChangeID, branch string) (domain.ChangeID, bool) {
	var found domain.ChangeID
	ok := false
	for _, c := range snap.Changes() {
		if c.ID() == self || c.Status().Final() {
			continue
		}
		if b := c.Branch(); b.State != domain.FieldPresent || b.Value != branch {
			continue
		}
		if !ok || c.ID() < found {
			found, ok = c.ID(), true
		}
	}
	return found, ok
}

// cleanupGit returns the branch-deletion Git seam: the injected CleanupGit when
// set, else the concrete Planning.Client (which satisfies the seam). Production
// leaves CleanupGit nil; a cleanup test injects a faulting wrapper.
func cleanupGit(deps FinalizeDeps) FinalizeCleanupGit {
	if deps.CleanupGit != nil {
		return deps.CleanupGit
	}
	return deps.Planning.Client
}

// FinalizeCleanup runs the ordered ownership-safe destructive suffix over one
// final change (or clears the owned scratch of an explicitly-aborted owned
// rebase). Every leg fails closed: a probe error, a moved ref, unproven
// ancestry, a blocked workspace, an open child, or a lease rejection returns
// cleanup pending and preserves the resource.
func FinalizeCleanup(ctx context.Context, deps FinalizeDeps, repoDir string, id int) CleanupOpResult {
	if id <= 0 {
		return newCleanupResult(OperationFinalizeCleanup, ResultInvalidInput, CleanupOpResult{
			ID: id, Findings: []StatusFinding{lifecycleFinding(FCInvalidID, "id must be a positive change id")},
		})
	}

	cc, refusal := loadCloseoutContext(ctx, deps, repoDir, id)
	if refusal != nil {
		return cleanupFromCloseoutRefusal(*refusal, id)
	}

	switch cc.change.Status() {
	case domain.StatusDone:
		if cc.change.Deliverable().EndsWithoutPR() {
			return finalizeCleanupResultsArtifact(ctx, deps, cc)
		}
		return finalizeCleanupDone(ctx, deps, cc)
	case domain.StatusStackedMerged:
		// Retained until the stack root reaches the integration branch: the
		// workspace and both branches carry the stacked code the root still needs.
		return newCleanupResult(OperationFinalizeCleanup, ResultNoOp, CleanupOpResult{
			ID: id, Disposition: CleanupDispRetained, Reason: ReasonCleanupNotFinal,
			Message: "change is stacked-merged; its workspace and branches are retained until its root closes",
		})
	case domain.StatusKilled:
		// Final, but never merged: finalize cleanup removes only a merged change's
		// resources, so a killed change's workspace and branches are retained. A
		// kill is reachable only from proposed/in-progress, never from the
		// implemented state where finalize rebases run, so no aborted-rebase
		// scratch is consulted.
		return newCleanupResult(OperationFinalizeCleanup, ResultNoOp, CleanupOpResult{
			ID: id, Disposition: CleanupDispRetained, Reason: ReasonCleanupKilledRetained,
			Message: "change is killed; finalize cleanup removes only a merged change's resources — its workspace and branches are retained",
		})
	default:
		// The one pre-final exception: an explicitly-aborted owned rebase that
		// restored its own original head, whose owned scratch may still linger.
		if res, handled := finalizeCleanupAbortedRebase(ctx, deps, cc); handled {
			return res
		}
		return cleanupRefusal(ResultInvalidState, CleanupDispPending, ReasonCleanupNotFinal,
			"change is not final and carries no aborted-rebase scratch to clear; nothing to clean", id)
	}
}

// cleanupFromCloseoutRefusal folds a loadCloseoutContext refusal (a
// CloseoutResult) into a CleanupOpResult with the same result/reason/message.
func cleanupFromCloseoutRefusal(cr CloseoutResult, id int) CleanupOpResult {
	return newCleanupResult(OperationFinalizeCleanup, cr.Result, CleanupOpResult{
		ID: id, Disposition: CleanupDispPending, Reason: cr.Reason, Message: cr.Message,
	})
}

// finalizeCleanupDone runs the destructive suffix over a done, archived change:
// reprobe the verified merge, repair backlinks, remove the workspace, then delete
// the local and remote feature refs under proof.
func finalizeCleanupDone(ctx context.Context, deps FinalizeDeps, cc *closeoutContext) CleanupOpResult {
	id := int(cc.change.ID())

	// Reprobe the verified merge authoritatively (idempotency keyed on the promised
	// state, not a local proxy). A probe error is unknown; a not-merged PR is
	// pending; a merge into a non-integration destination is a mismatch.
	number, ok := parsePRNumber(cc.change.PR().Value)
	if !finalizeHasPRRef(cc.change) || !ok {
		return cleanupRefusal(ResultBlocked, CleanupDispPending, ReasonCleanupNotFinalizable,
			"change carries no canonical pull-request reference to verify before cleanup", id)
	}
	ghRepo, err := deps.GitHub.DiscoverRepository(ctx, cc.repo.PrimaryWorktree)
	if err != nil {
		return cleanupRefusal(ResultExternalFailed, CleanupDispPending, ReasonCleanupRepoUnresolved, err.Error(), id)
	}
	outcome, facts, err := deps.GitHub.ProbeMerged(ctx, ghRepo, number)
	if err != nil {
		return cleanupRefusal(ResultExternalFailed, CleanupDispPending, ReasonCleanupProbeUnknown, err.Error(), id)
	}
	if outcome != githubcli.MergeMerged && outcome != githubcli.MergeAlreadyMerged {
		return cleanupRefusal(ResultBlocked, CleanupDispPending, ReasonCleanupNotMerged,
			"the pull request is not merged; cleanup preserves the resources", id)
	}

	// Leg 1: repoint the merged PR's description backlink at the archived record
	// when close-out left it pending. Best-effort and independent: a failure is a
	// retryable pr-backlink-pending finding and never blocks the other legs. It is
	// non-destructive and needs only the PR number and the archived record, so it
	// runs BEFORE the merge-destination check: a carried stacked descendant
	// (merged into its parent's branch, never the integration branch) whose carry
	// cannot be proven still gets its retry for a close-out repoint that failed.
	var findings []StatusFinding
	if f := finalizeCleanupPRBacklinkRepair(ctx, deps, cc, ghRepo, number); f != nil {
		findings = append(findings, *f)
	}

	git := cleanupGit(deps)

	// A merge into any branch other than the integration branch is cleaned only as
	// a carried stacked child: its relationship up to the stack root AND its work
	// on the integration branch must both be proven, and that content proof stands
	// in for the local leg's merge-chain containment check (the child's own merge
	// result sits on its parent's branch, never on the integration branch).
	carried := false
	if facts.BaseRef != cc.integrationBranch {
		if r := finalizeCleanupProveCarried(ctx, deps, git, ghRepo, cc, facts); r != nil {
			r.Findings = append(r.Findings, findings...)
			return *r
		}
		carried = true
	}

	// Delete the change's own feature ref by its RECORDED branch, never a
	// slug-derived name. A record with no usable branch fails closed before any ref
	// deletion — the branches are retained.
	featureBranch, berr := recordedBranch(cc.change)
	if berr != nil {
		r := cleanupRefusal(ResultInvalidState, CleanupDispPending, berr.Error(),
			"the change's recorded feature branch is unusable; the branches are retained", id)
		r.Findings = append(r.Findings, findings...)
		return r
	}
	featureRef := gitcli.RefName(branchRefPrefix + featureBranch)

	var removed []string

	// Leg 2: remove the feature checkout through the landed manifest-fact-driven
	// Cleanup. A blocked workspace or an unanswerable inspection retains the
	// workspace and — because the branch may still be checked out — skips the ref
	// legs entirely. A remnant note is kept apart from the retryable findings: it
	// never turns a cleaned result pending.
	var notes []StatusFinding
	workspaceClean, _, wsFinding, wsNote := finalizeCleanupWorkspace(ctx, deps, cc)
	if wsFinding != nil {
		findings = append(findings, *wsFinding)
	}
	if wsNote != nil {
		notes = append(notes, *wsNote)
	}
	if !workspaceClean {
		return finalizeCleanupResult(id, CleanupDispPending, removed, findings,
			"the feature workspace could not be cleanly removed; the branches are retained")
	}

	// Leg 3: delete the local feature ref only under exact tip + worktree-detached
	// + merge-chain containment (for a proven carried child, the carry content
	// proof above).
	localDone, localRef, localFinding := finalizeCleanupLocalRef(ctx, deps, git, cc, featureRef, featureBranch, facts, carried)
	if localFinding != nil {
		findings = append(findings, *localFinding)
	}
	if localRef != "" {
		removed = append(removed, localRef)
	}

	// Leg 4: delete the remote feature ref only under an exact lease and only after
	// a fresh probe proves no open child PR still targets it.
	remoteDone, remoteRef, childRetarget, remoteFinding := finalizeCleanupRemoteRef(ctx, deps, git, ghRepo, cc, featureRef, featureBranch, facts)
	if remoteFinding != nil {
		findings = append(findings, *remoteFinding)
	}
	if remoteRef != "" {
		removed = append(removed, remoteRef)
	}

	if childRetarget {
		r := newCleanupResult(OperationFinalizeCleanup, ResultApplied, CleanupOpResult{
			ID: id, Disposition: CleanupDispChildrenRetargetRequired, RemovedRefs: removed, Findings: findings,
			Reason:  ReasonCleanupChildProbe,
			Message: "an open child pull request still targets this branch; the remote branch is retained until the children are retargeted",
		})
		r.Findings = append(r.Findings, notes...)
		return r
	}
	if localDone && remoteDone && len(findings) == 0 {
		r := newCleanupResult(OperationFinalizeCleanup, ResultApplied, CleanupOpResult{
			ID: id, Disposition: CleanupDispCleaned, RemovedRefs: removed, Findings: findings,
			Message: "the final change was cleaned: workspace removed and feature refs deleted",
		})
		r.Findings = append(r.Findings, notes...)
		return r
	}
	r := finalizeCleanupResult(id, CleanupDispPending, removed, findings,
		"cleanup is partially complete; the retained legs are independently retryable")
	r.Findings = append(r.Findings, notes...)
	return r
}

// finalizeCleanupProveCarried proves that a done change whose PR merged into a
// branch other than the integration branch is a carried stacked child whose
// work reached the integration branch through its stack. It returns nil only
// when both are proven; otherwise it returns the pending refusal that keeps the
// folder and both branches.
//
// The relationship is closeout's own carry walk (domain.ProveDoneCarry) over
// freshly probed PR facts for the child and each ancestor up to the root; a
// relationship that fails is today's destination-mismatch refusal. The content
// is closeout's own per-descendant proof (proveCarriedContent) against the
// root's merge result, after that merge result is re-checked as reachable from
// the freshly fetched integration tip. A probe that errors is unknown, never a
// verdict; an unproven content proof is carry-unproven, which never advises a
// delete because the branch may be the only copy of the work.
func finalizeCleanupProveCarried(ctx context.Context, deps FinalizeDeps, git FinalizeCleanupGit, ghRepo githubcli.Repository, cc *closeoutContext, childFacts githubcli.MergedFacts) *CleanupOpResult {
	id := int(cc.change.ID())
	refuse := func(result Result, reason, msg string) *CleanupOpResult {
		r := cleanupRefusal(result, CleanupDispPending, reason, msg, id)
		return &r
	}
	probeFailed := func() *CleanupOpResult {
		return refuse(ResultExternalFailed, ReasonCleanupAncestryProbe,
			"the integration branch could not be checked for this stacked change's work; cleanup preserves the resources")
	}
	unproven := func() *CleanupOpResult {
		return refuse(ResultBlocked, ReasonCleanupCarryUnproven,
			"change #"+itoa(id)+" merged into its stack parent's branch, but its work could not be found on "+cc.integrationBranch+
				" through its stack, so its folder and branches were kept: the branch may be the only copy of that work. Cleanup tries again on the next full sweep.")
	}

	facts, err := probeCarryAncestorFacts(ctx, deps, ghRepo, cc.snap, cc.change, cc.integrationBranch)
	if err != nil {
		return refuse(ResultExternalFailed, ReasonCleanupProbeUnknown,
			"a stack ancestor's pull request could not be read ("+err.Error()+"); cleanup preserves the resources")
	}
	number, _ := parsePRNumber(cc.change.PR().Value)
	facts[cc.change.ID()] = mergedPRFacts(number, githubcli.MergeMerged, childFacts)
	root, token := domain.ProveDoneCarry(cc.snap, cc.change.ID(), facts, cc.integrationBranch)
	if token != "" {
		return refuse(ResultBlocked, ReasonCleanupDestination,
			"the verified merge destination is not the integration branch; cleanup preserves the resources")
	}

	rootMerge := gitcli.ObjectID(facts[root].MergeCommit)
	if !validFullObjectID(string(rootMerge)) {
		return unproven()
	}
	rev, err := git.FetchBranch(ctx, cc.repo, originRemote, gitcli.RefName(branchRefPrefix+cc.integrationBranch))
	if err != nil {
		return probeFailed()
	}
	reachable, err := git.IsAncestor(ctx, cc.repo, rootMerge, rev.Commit)
	if err != nil {
		return probeFailed()
	}
	if !reachable {
		return unproven()
	}
	content, err := proveCarriedContent(ctx, git, cc.repo, childFacts.MergeCommit, rootMerge, rev.Commit)
	if err != nil {
		return probeFailed()
	}
	if !content.Proven {
		return unproven()
	}
	return nil
}

// probeCarryAncestorFacts probes the live PR of each of c's stack ancestors,
// nearest first, for domain.ProveDoneCarry. It stops right after the first
// ancestor whose PR merged into integration: that ancestor is the stack root,
// and nothing above it is part of the carry. An ancestor with no canonical PR
// reference contributes no facts (the walk reads that as an unconfirmable
// link); a probe error is returned so the caller keeps everything as unknown.
func probeCarryAncestorFacts(ctx context.Context, deps FinalizeDeps, ghRepo githubcli.Repository, snap domain.Snapshot, c domain.Change, integration string) (map[domain.ChangeID]domain.PRFacts, error) {
	facts := map[domain.ChangeID]domain.PRFacts{}
	for _, aid := range domain.StackAncestors(snap, c) {
		a, out := snap.Change(aid)
		if out != domain.LookupFound {
			continue
		}
		number, ok := parsePRNumber(a.PR().Value)
		if !finalizeHasPRRef(a) || !ok {
			continue
		}
		outcome, mf, err := deps.GitHub.ProbeMerged(ctx, ghRepo, number)
		if err != nil {
			return nil, err
		}
		facts[aid] = mergedPRFacts(number, outcome, mf)
		if (outcome == githubcli.MergeMerged || outcome == githubcli.MergeAlreadyMerged) && mf.BaseRef == integration {
			break
		}
	}
	return facts, nil
}

// finalizeCleanupResult builds a pending/partial cleanup result.
func finalizeCleanupResult(id int, disp string, removed []string, findings []StatusFinding, msg string) CleanupOpResult {
	reason := ""
	if len(findings) > 0 {
		reason = findings[0].Code
	}
	result := ResultBlocked
	if disp == CleanupDispCleaned {
		result = ResultApplied
	}
	return newCleanupResult(OperationFinalizeCleanup, result, CleanupOpResult{
		ID: id, Disposition: disp, RemovedRefs: removed, Findings: findings, Reason: reason, Message: msg,
	})
}

// finalizeCleanupPRBacklinkRepair re-runs the PR-body repoint idempotently for a
// done, archived change. In the normal flow (close-out already repointed it) it
// reads the PR and issues no edit; when close-out left the leg pending it lands
// the block-only edit. No editor wired runs nothing.
func finalizeCleanupPRBacklinkRepair(ctx context.Context, deps FinalizeDeps, cc *closeoutContext, ghRepo githubcli.Repository, number int) *StatusFinding {
	if !prBacklinksApply(cc.pin.Layout) {
		return nil
	}
	ed := prBodyEditor(deps)
	if ed == nil {
		return nil
	}
	id := int(cc.change.ID())
	interior, err := archivedBacklinkInterior(cc.eff, cc.change.Path(), cc.body, cc.link)
	if err != nil {
		f := cleanupWarning(ReasonPRBacklinkPending, "the archived backlink could not be rendered; retry cleanup")
		return &f
	}
	return prBacklinkFinding(id, number, repointPRBacklink(ctx, ed, ghRepo, number, cc.change.Path(), interior))
}

// finalizeCleanupWorkspace removes the feature checkout through workspace.Cleanup.
// It returns clean=true when the checkout is gone (cleaned or an already-clean
// tombstone) and clean=false with a retryable finding when the base is
// unresolved, the target is malformed, the inspection could not be answered, or
// the workspace is blocked — each retaining the workspace byte-untouched. A
// cleaned result whose folder could not be fully deleted also returns a
// non-retryable workspace-remnant note naming the leftover path. removed reports
// that this call removed the checkout (cleaned, not an already-clean tombstone).
func finalizeCleanupWorkspace(ctx context.Context, deps FinalizeDeps, cc *closeoutContext) (clean, removed bool, finding *StatusFinding, note *StatusFinding) {
	base := domain.ResolveEffectiveBase(cc.snap, cc.change, domain.NewBranchFacts(nil))
	if base.Kind != domain.BaseResolved {
		f := cleanupWarning(ReasonCleanupUnresolvedBase, "the change's effective base did not resolve; the workspace is retained")
		return false, false, &f, nil
	}
	branch, berr := recordedBranch(cc.change)
	if berr != nil {
		f := cleanupWarning(berr.Error(), "the change's recorded feature branch is unusable; the workspace is retained")
		return false, false, &f, nil
	}
	target, err := workspace.NewTarget(cc.change.ID(), cc.change.Slug(), base, branch)
	if err != nil {
		f := cleanupWarning(ReasonCleanupUnresolvedBase, "the change's workspace target is malformed; the workspace is retained")
		return false, false, &f, nil
	}
	res, err := deps.Workspace.Cleanup(ctx, workspace.CleanupRequest{Repository: cc.repo, Target: target})
	if err != nil {
		f := cleanupWarning(ReasonCleanupWorkspaceProbe, "the feature workspace could not be inspected; it is retained")
		return false, false, &f, nil
	}
	switch res.Disposition {
	case workspace.CleanupCleaned, workspace.CleanupAlreadyClean:
		removed := res.Disposition == workspace.CleanupCleaned
		if res.Remnant != "" {
			n := cleanupWarning(FindingWorkspaceRemnant,
				"Git removed the worktree but part of the folder could not be deleted; delete "+res.Remnant+" by hand")
			return true, removed, nil, &n
		}
		return true, removed, nil, nil
	default:
		msg := "the feature workspace is not a clean, ready checkout; it is retained"
		if len(res.BlockedBy) > 0 {
			msg = "the feature workspace is not a clean, ready checkout (" + strings.Join(res.BlockedBy, ", ") + "); it is retained"
		}
		f := cleanupWarning(ReasonCleanupWorkspaceBlocked, msg)
		return false, false, &f, nil
	}
}

// finalizeCleanupLocalRef deletes the local feature ref only when the live tip
// equals the exact merged head, the ref is checked out in no worktree, and the
// recorded merge-result commit is contained in the verified merge chain (an
// ancestor of the freshly-fetched integration tip). The containment proof keys
// on the merge-result commit, not the original head, so it holds identically
// for a two-parent merge commit, a single-parent squash, and a rebased chain.
// containmentProven is true only for a carried stacked child whose content
// proof (finalizeCleanupProveCarried) already established its work on the
// integration branch; that proof replaces the merge-chain containment check,
// which a carried child's merge result (on its parent's branch) can never pass.
// The exact-tip, worktree-detached, and checked-delete proofs always run.
// A cleanly-absent ref is an already-done leg; every unprovable probe or unmet
// proof is a pending finding with the ref intact.
func finalizeCleanupLocalRef(ctx context.Context, deps FinalizeDeps, git FinalizeCleanupGit, cc *closeoutContext, featureRef gitcli.RefName, featureBranch string, facts githubcli.MergedFacts, containmentProven bool) (done bool, removedRef string, finding *StatusFinding) {
	expectedTip := gitcli.ObjectID(facts.HeadOID)
	if !validFullObjectID(string(expectedTip)) {
		f := cleanupWarning(ReasonCleanupRefProbe, "the verified merge carries no usable head; the local ref is retained")
		return false, "", &f
	}

	tip, err := git.ResolveRef(ctx, cc.repo, featureRef)
	if err != nil {
		if f, ok := gitcli.AsFailure(err); ok && f.Kind == gitcli.KindRefUnavailable {
			return true, "", nil // cleanly absent: already deleted
		}
		w := cleanupWarning(ReasonCleanupRefProbe, "the local feature ref could not be probed; it is retained")
		return false, "", &w
	}
	if tip != expectedTip {
		w := keptBranchWarning(cc, ReasonCleanupTipMoved, featureBranch)
		return false, "", &w
	}

	// Merge-chain containment: fetch the integration tip and prove the recorded
	// merge-result commit is an ancestor of it. Keying the proof on the merge
	// commit (the commit verifyMerge already certified reachable) rather than the
	// original head keeps it graph-shape independent: a rebase or squash merge
	// rewrites the head into a fresh chain the head is no longer an ancestor of,
	// but the recorded merge commit is always contained in the integration tip.
	// A fetch or ancestry probe error is unknown (retain).
	if !containmentProven {
		mergeCommit := gitcli.ObjectID(facts.MergeCommit)
		if !validFullObjectID(string(mergeCommit)) {
			w := cleanupWarning(ReasonCleanupRefProbe, "the verified merge carries no usable merge-result commit; the local ref is retained")
			return false, "", &w
		}
		rev, err := git.FetchBranch(ctx, cc.repo, originRemote, gitcli.RefName(branchRefPrefix+cc.integrationBranch))
		if err != nil {
			w := cleanupWarning(ReasonCleanupAncestryProbe, "the integration tip could not be fetched; the local ref is retained")
			return false, "", &w
		}
		reachable, err := git.IsAncestor(ctx, cc.repo, mergeCommit, rev.Commit)
		if err != nil {
			w := cleanupWarning(ReasonCleanupAncestryProbe, "merge-chain containment could not be proven; the local ref is retained")
			return false, "", &w
		}
		if !reachable {
			w := keptBranchWarning(cc, ReasonCleanupUnreachable, featureBranch)
			return false, "", &w
		}
	}

	// Worktree-detached: the merged branch must be checked out nowhere.
	infos, err := git.ListWorktrees(ctx, cc.repo)
	if err != nil {
		w := cleanupWarning(ReasonCleanupListProbe, "the worktree list could not be read; the local ref is retained")
		return false, "", &w
	}
	for _, wi := range infos {
		if wi.Branch == featureRef {
			w := keptBranchWarning(cc, ReasonCleanupCheckedOut, featureBranch)
			return false, "", &w
		}
	}

	if err := git.DeleteLocalBranchChecked(ctx, cc.repo, featureRef, expectedTip); err != nil {
		w := cleanupWarning(ReasonCleanupLocalDelete, "the checked local ref delete did not land; the ref is retained")
		return false, "", &w
	}
	return true, "local:" + featureBranch, nil
}

// finalizeCleanupResultsArtifact cleans up a done change that closed without a
// docket pull request — a results-artifact change, or an external one whose work
// was done outside docket: it never calls GitHub and never touches a remote ref.
// A change closed with no recorded branch has nothing to clean. Otherwise
// it removes the owned workspace exactly as the PR path does (a workspace that is
// not clean retains the branch), then deletes the local feature branch only under
// finalizeCleanupLocalRefNoPR's proofs. Any finding is pending; a removed
// workspace or ref is cleaned; nothing removed is already-clean.
func finalizeCleanupResultsArtifact(ctx context.Context, deps FinalizeDeps, cc *closeoutContext) CleanupOpResult {
	id := int(cc.change.ID())
	featureBranch, berr := recordedBranch(cc.change)
	if errors.Is(berr, errBranchMissing) {
		return newCleanupResult(OperationFinalizeCleanup, ResultNoOp, CleanupOpResult{
			ID: id, Disposition: CleanupDispAlready,
			Message: "the completed change has no recorded feature branch; nothing to clean",
		})
	}
	if berr != nil {
		return cleanupRefusal(ResultInvalidState, CleanupDispPending, berr.Error(),
			"the change's recorded feature branch is unusable; the branches are retained", id)
	}
	featureRef := gitcli.RefName(branchRefPrefix + featureBranch)

	var findings, notes []StatusFinding
	var removed []string
	// A change claimed but never prepared on this machine — or cleaned on another
	// — has no workspace manifest, which workspace Cleanup refuses as blocked. A
	// proven-absent inspection is no workspace work; anything else (a foreign or
	// leftover state, or an inspection error) goes through Cleanup as before.
	workspaceClean, wsRemoved := true, false
	var wsFinding, wsNote *StatusFinding
	if !finalizeCleanupWorkspaceProvenAbsent(ctx, deps, cc) {
		workspaceClean, wsRemoved, wsFinding, wsNote = finalizeCleanupWorkspace(ctx, deps, cc)
	}
	if wsFinding != nil {
		findings = append(findings, *wsFinding)
	}
	if wsNote != nil {
		notes = append(notes, *wsNote)
	}
	if !workspaceClean {
		return finalizeCleanupResult(id, CleanupDispPending, removed, findings,
			"the feature workspace could not be cleanly removed; the branch is retained")
	}

	_, localRef, localFinding := finalizeCleanupLocalRefNoPR(ctx, cleanupGit(deps), cc, featureRef, featureBranch)
	if localRef != "" {
		removed = append(removed, localRef)
	}
	var r CleanupOpResult
	switch {
	case localFinding != nil:
		findings = append(findings, *localFinding)
		r = finalizeCleanupResult(id, CleanupDispPending, removed, findings,
			"the local feature branch could not be proven safe to delete; it is retained")
	case wsRemoved || localRef != "":
		r = newCleanupResult(OperationFinalizeCleanup, ResultApplied, CleanupOpResult{
			ID: id, Disposition: CleanupDispCleaned, RemovedRefs: removed,
			Message: resultsArtifactCleanedMessage(wsRemoved, localRef != ""),
		})
	default:
		r = newCleanupResult(OperationFinalizeCleanup, ResultNoOp, CleanupOpResult{
			ID: id, Disposition: CleanupDispAlready,
			Message: "the completed change's workspace and local feature branch are already gone",
		})
	}
	r.Findings = append(r.Findings, notes...)
	return r
}

// finalizeCleanupLocalRefNoPR deletes a completed change's local feature branch
// with no merged pull request to key on: the live tip must be contained in the
// freshly-fetched integration tip (so the branch holds no commit of its own),
// checked out in no worktree, and still equal to the probed tip at delete time.
// A cleanly-absent ref is an already-done leg; every unprovable probe or unmet
// proof is a pending finding with the ref intact.
func finalizeCleanupLocalRefNoPR(ctx context.Context, git FinalizeCleanupGit, cc *closeoutContext, featureRef gitcli.RefName, featureBranch string) (done bool, removedRef string, finding *StatusFinding) {
	tip, err := git.ResolveRef(ctx, cc.repo, featureRef)
	if err != nil {
		if f, ok := gitcli.AsFailure(err); ok && f.Kind == gitcli.KindRefUnavailable {
			return true, "", nil // cleanly absent: already deleted
		}
		w := cleanupWarning(ReasonCleanupRefProbe, "the local feature ref could not be probed; it is retained")
		return false, "", &w
	}
	rev, err := git.FetchBranch(ctx, cc.repo, originRemote, gitcli.RefName(branchRefPrefix+cc.integrationBranch))
	if err != nil {
		w := cleanupWarning(ReasonCleanupAncestryProbe, "the integration tip could not be fetched; the local ref is retained")
		return false, "", &w
	}
	contained, err := git.IsAncestor(ctx, cc.repo, tip, rev.Commit)
	if err != nil {
		w := cleanupWarning(ReasonCleanupAncestryProbe, "the integration branch's containment of the feature tip could not be proven; the local ref is retained")
		return false, "", &w
	}
	if !contained {
		w := keptBranchWarning(cc, ReasonCleanupUnreachable, featureBranch)
		return false, "", &w
	}
	infos, err := git.ListWorktrees(ctx, cc.repo)
	if err != nil {
		w := cleanupWarning(ReasonCleanupListProbe, "the worktree list could not be read; the local ref is retained")
		return false, "", &w
	}
	for _, wi := range infos {
		if wi.Branch == featureRef {
			w := keptBranchWarning(cc, ReasonCleanupCheckedOut, featureBranch)
			return false, "", &w
		}
	}
	if err := git.DeleteLocalBranchChecked(ctx, cc.repo, featureRef, tip); err != nil {
		w := cleanupWarning(ReasonCleanupLocalDelete, "the checked local ref delete did not land; the ref is retained")
		return false, "", &w
	}
	return true, "local:" + featureBranch, nil
}

// finalizeCleanupRemoteRef deletes the remote feature ref only under an exact
// old-value lease and only after a fresh probe proves no open child PR still
// targets the branch. An open child retains the remote and signals
// children-retarget-required; a cleanly-absent remote is an already-done leg;
// every unprovable probe, moved remote, or rejected lease is a pending finding
// with the remote intact.
func finalizeCleanupRemoteRef(ctx context.Context, deps FinalizeDeps, git FinalizeCleanupGit, ghRepo githubcli.Repository, cc *closeoutContext, featureRef gitcli.RefName, featureBranch string, facts githubcli.MergedFacts) (done bool, removedRef string, childRetarget bool, finding *StatusFinding) {
	// Fresh no-open-child probe: any direct stack child whose live PR is open and
	// targets this branch retains the remote. A probe error is unknown (retain).
	for _, childID := range domain.StackChildren(cc.snap, cc.change.ID()) {
		child, ok := cc.snap.Change(childID)
		if ok != domain.LookupFound {
			continue
		}
		// Probe the child by ITS OWN recorded branch (spec: "Stack parent and child
		// operations use each record's branch independently"), never a slug-derived
		// name. A child whose branch is unusable retains the remote ref, no delete.
		childHead, berr := recordedBranch(child)
		if berr != nil {
			w := cleanupWarning(berr.Error(), "a stack child's recorded feature branch is unusable; the remote ref is retained")
			return false, "", false, &w
		}
		prs, err := deps.GitHub.FindOpenPullRequestsByHead(ctx, ghRepo, childHead)
		if err != nil {
			w := cleanupWarning(ReasonCleanupChildProbe, "an open-child probe could not be answered; the remote ref is retained")
			return false, "", false, &w
		}
		for _, pr := range prs {
			if pr.State == githubcli.StateOpen && pr.BaseBranch == featureBranch {
				return false, "", true, nil
			}
		}
	}

	expectedTip := gitcli.ObjectID(facts.HeadOID)
	rr, err := git.ProbeRemoteBranch(ctx, cc.repo, originRemote, featureRef)
	if err != nil {
		w := cleanupWarning(ReasonCleanupRemoteProbe, "the remote feature ref could not be probed; it is retained")
		return false, "", false, &w
	}
	if rr.State == gitcli.RemoteRefAbsent {
		return true, "", false, nil // cleanly absent: already deleted
	}
	if rr.Commit != expectedTip {
		w := keptBranchWarning(cc, ReasonCleanupRemoteMoved, featureBranch)
		return false, "", false, &w
	}

	out, err := git.DeleteRemoteRefLease(ctx, cc.repo, originRemote, featureRef, expectedTip)
	if err != nil {
		w := cleanupWarning(ReasonCleanupRemoteProbe, "the remote ref delete could not be issued; it is retained")
		return false, "", false, &w
	}
	if out.Disposition != gitcli.PushApplied {
		w := cleanupWarning(ReasonCleanupLeaseRejected, "the exact-lease remote delete did not land; the remote ref is retained")
		return false, "", false, &w
	}
	return true, "remote:" + featureBranch, false, nil
}

// finalizeCleanupAbortedRebase clears the owned scratch (the two anchor refs and
// the receipt) of an explicitly-aborted owned rebase whose head was restored to
// the receipt's recorded original head. It returns (result, true) when this
// pre-final exception applies, and (_, false) when there is no such
// aborted-restored scratch (the caller then refuses the non-final change).
func finalizeCleanupAbortedRebase(ctx context.Context, deps FinalizeDeps, cc *closeoutContext) (CleanupOpResult, bool) {
	id := int(cc.change.ID())
	if deps.Workspace == nil {
		return CleanupOpResult{}, false
	}
	// Locate the owned scratch by the change's RECORDED branch, never a
	// slug-derived name. A record with no usable branch fails closed — the owned
	// scratch is retained.
	featureBranch, berr := recordedBranch(cc.change)
	if berr != nil {
		return cleanupRefusal(ResultInvalidState, CleanupDispPending, berr.Error(),
			"the change's recorded feature branch is unusable; the owned scratch is retained", id), true
	}
	featureRef := gitcli.RefName(branchRefPrefix + featureBranch)
	metaDir := workspace.MetaDir(cc.repo.CommonDir, featureRef)

	rec, present, err := deps.Workspace.ReadRebaseReceipt(ctx, metaDir)
	if err != nil {
		return cleanupRefusal(ResultExternalFailed, CleanupDispPending, ReasonCleanupReceiptRead,
			"the owned rebase receipt could not be read; nothing is cleared", id), true
	}
	if !present {
		return CleanupOpResult{}, false
	}

	// The rewrite must be undone: the live feature tip equals the receipt's
	// original head. A probe error retains everything; a tip that still differs is
	// not a restored abort, so the non-final change is refused by the caller.
	tip, err := deps.Planning.Client.ResolveRef(ctx, cc.repo, featureRef)
	if err != nil {
		return cleanupRefusal(ResultExternalFailed, CleanupDispPending, ReasonCleanupRefProbe,
			"the feature ref could not be probed; the owned scratch is retained", id), true
	}
	if string(tip) != rec.OrigHead {
		return CleanupOpResult{}, false
	}

	// No rebase may be in progress in the feature workspace. An in-progress or
	// conflicted rebase is live work — retain, never adopt.
	if wsPath := finalizeCleanupWorkspacePath(ctx, deps, cc); wsPath != "" {
		if st, serr := deps.Planning.Client.RebaseState(ctx, wsPath); serr == nil && st.Disposition != gitcli.RebaseUnchanged {
			return cleanupRefusal(ResultBlocked, CleanupDispPending, ReasonCleanupNotFinal,
				"a rebase is in progress in the feature workspace; the owned scratch is retained", id), true
		}
	}

	prefix := ownedRefPrefixFor(id)
	_ = deps.Planning.Client.DeleteOwnedRef(ctx, cc.repo, gitcli.RefName(prefix+"/orig"))
	_ = deps.Planning.Client.DeleteOwnedRef(ctx, cc.repo, gitcli.RefName(prefix+"/base"))
	_ = deps.Workspace.ClearRebaseReceipt(ctx, metaDir)

	return newCleanupResult(OperationFinalizeCleanup, ResultApplied, CleanupOpResult{
		ID: id, Disposition: CleanupDispRebaseScratchCleared,
		Message: "the aborted owned rebase left its head restored; its owned scratch refs and receipt were cleared",
	}), true
}

// finalizeCleanupWorkspacePath resolves the feature workspace's checkout path
// through a read-only inspect, returning "" when the base is unresolved or the
// inspection cannot name a path (the caller then skips the rebase-state check).
func finalizeCleanupWorkspacePath(ctx context.Context, deps FinalizeDeps, cc *closeoutContext) string {
	target, ok := finalizeCleanupTarget(cc)
	if !ok {
		return ""
	}
	insp, err := deps.Workspace.Inspect(ctx, workspace.InspectRequest{Repository: cc.repo, Target: target})
	if err != nil {
		return ""
	}
	if !insp.Registered {
		return ""
	}
	return insp.Path
}

// finalizeCleanupTarget derives the change's workspace target from its resolved
// base and recorded branch; ok is false when either is unusable.
func finalizeCleanupTarget(cc *closeoutContext) (workspace.Target, bool) {
	base := domain.ResolveEffectiveBase(cc.snap, cc.change, domain.NewBranchFacts(nil))
	if base.Kind != domain.BaseResolved {
		return workspace.Target{}, false
	}
	branch, berr := recordedBranch(cc.change)
	if berr != nil {
		return workspace.Target{}, false
	}
	target, err := workspace.NewTarget(cc.change.ID(), cc.change.Slug(), base, branch)
	if err != nil {
		return workspace.Target{}, false
	}
	return target, true
}

// finalizeCleanupWorkspaceProvenAbsent reports whether the change's workspace is
// proven cleanly absent on this machine: no manifest, and — as Inspect's
// StateAbsent certifies — the local feature ref cleanly absent (never a probe
// error), the intended .worktrees/<slug> path unoccupied, and no worktree
// registered on the feature ref or that path. Any other state, and any
// inspection error, is false: a foreign manifest or a leftover never certifies
// absence.
func finalizeCleanupWorkspaceProvenAbsent(ctx context.Context, deps FinalizeDeps, cc *closeoutContext) bool {
	target, ok := finalizeCleanupTarget(cc)
	if !ok {
		return false
	}
	insp, err := deps.Workspace.Inspect(ctx, workspace.InspectRequest{Repository: cc.repo, Target: target})
	return err == nil && workspaceProvenAbsent(insp)
}

// workspaceProvenAbsent is the shared absence predicate for a completed change's
// workspace leg (cleanup and the sweep's assessment): Inspect classifies a
// missing manifest as StateAbsent only when the ref, path, and registrations are
// also cleanly absent; a leftover is StateForeign.
func workspaceProvenAbsent(insp workspace.Inspection) bool {
	return insp.Kind == workspace.StateAbsent && insp.NoManifest
}

// --- gate cleanup ---------------------------------------------------------

// gateCleanupReceipt is the owned tombstone `gate cleanup` writes into a cleaned
// run directory. Field order is alphabetical for a canonical compact form.
type gateCleanupReceipt struct {
	CleanedAt string `json:"cleaned_at"`
	Op        string `json:"op"`
	RunID     string `json:"run_id"`
}

// GateCleanup removes one exact private run directory's logs only after
// validating ownership, a durable terminal record, no live lock/group, and
// either durable exact-head green evidence (a passed run) or a persisted
// halt/finalize stop report (a stopped run). Failed, signalled, vanished,
// ambiguous, or unreported runs are retained; a cleaned run leaves an owned
// tombstone receipt so a replay reads clean absence PLUS an owned receipt.
func GateCleanup(ctx context.Context, _ FinalizeDeps, runDir string) CleanupOpResult {
	if runDir == "" || !filepath.IsAbs(runDir) {
		return newCleanupResult(OperationGateCleanup, ResultInvalidInput, CleanupOpResult{
			RunDir: runDir, Disposition: CleanupDispPending, Reason: ReasonGateCleanupInvalidID,
			Message: "run directory must be an absolute path",
		})
	}

	// Receipt-first idempotency: an owned tombstone proves WE cleaned this exact
	// run (clean absence plus an owned receipt), so a replay is a no-op. A foreign
	// absence carries no owned receipt and is never adopted.
	if rec, ok := readGateCleanupReceipt(runDir); ok {
		return newCleanupResult(OperationGateCleanup, ResultNoOp, CleanupOpResult{
			RunDir: runDir, Disposition: CleanupDispAlready,
			Message: "run " + rec.RunID + " was already cleaned (owned tombstone receipt present)",
		})
	}

	obs, res, reason := observeGateRun(runDir)
	if obs == nil {
		// An unownable or malformed run slot: retain, never treat as clean.
		return newCleanupResult(OperationGateCleanup, res, CleanupOpResult{
			RunDir: runDir, Disposition: CleanupDispRetained, Reason: ReasonGateCleanupUnownable, Message: reason,
		})
	}

	if !gateRunRemovable(obs) {
		return newCleanupResult(OperationGateCleanup, ResultNoOp, CleanupOpResult{
			RunDir: runDir, Disposition: CleanupDispRetained, Reason: ReasonGateCleanupRetained,
			Message: "run is " + string(obs.State) + " without durable exact-head evidence or a persisted stop report; retained",
		})
	}

	// Write the owned tombstone FIRST, so a crash before the log removal still
	// replays as an owned no-op, then remove only the named log files (never a
	// recursive pathname delete).
	if err := writeGateCleanupReceipt(runDir, obs.RunID); err != nil {
		return newCleanupResult(OperationGateCleanup, ResultExternalFailed, CleanupOpResult{
			RunDir: runDir, Disposition: CleanupDispPending, Reason: ReasonGateCleanupWrite,
			Message: "the cleanup receipt could not be written; the run is retained",
		})
	}
	for _, name := range []string{"stdout.log", "stderr.log", "supervisor.log"} {
		if err := os.Remove(filepath.Join(runDir, name)); err != nil && !os.IsNotExist(err) {
			// The receipt is already durable; a stubborn log is a retryable pending
			// finding, never a false clean.
			return newCleanupResult(OperationGateCleanup, ResultExternalFailed, CleanupOpResult{
				RunDir: runDir, Disposition: CleanupDispPending, Reason: ReasonGateCleanupWrite,
				Message: "a run log could not be removed; retry cleanup",
			})
		}
	}
	return newCleanupResult(OperationGateCleanup, ResultApplied, CleanupOpResult{
		RunDir: runDir, Disposition: CleanupDispCleaned,
		Message: "run " + obs.RunID + " logs removed; owned tombstone receipt retained for replay and health attribution",
	})
}

// readGateCleanupReceipt reads and validates the owned tombstone in runDir. It
// returns ok only for a well-formed receipt whose run id matches the slot name,
// so a foreign or malformed file is never adopted as our own clean proof.
func readGateCleanupReceipt(runDir string) (gateCleanupReceipt, bool) {
	raw, err := os.ReadFile(filepath.Join(runDir, gateCleanupReceiptFile))
	if err != nil {
		return gateCleanupReceipt{}, false
	}
	var rec gateCleanupReceipt
	if err := json.Unmarshal(raw, &rec); err != nil {
		return gateCleanupReceipt{}, false
	}
	if rec.Op != OperationGateCleanup || rec.RunID == "" || rec.RunID != filepath.Base(runDir) {
		return gateCleanupReceipt{}, false
	}
	return rec, true
}

// writeGateCleanupReceipt writes the owned tombstone atomically (a temp file
// beside the destination, then a rename) so a partial write never reads as a
// valid receipt.
func writeGateCleanupReceipt(runDir, runID string) error {
	rec := gateCleanupReceipt{CleanedAt: "", Op: OperationGateCleanup, RunID: runID}
	body, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(runDir, gateCleanupReceiptFile+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(body); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, filepath.Join(runDir, gateCleanupReceiptFile)); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

// ensure the concrete StatusFinding severity import is exercised even when a
// build trims the warning path.

// resultsArtifactCleanedMessage names only what a results-artifact cleanup
// actually removed: the workspace, the local feature branch, or both.
func resultsArtifactCleanedMessage(wsRemoved, branchDeleted bool) string {
	var parts []string
	if wsRemoved {
		parts = append(parts, "workspace removed")
	}
	if branchDeleted {
		parts = append(parts, "local feature branch deleted")
	}
	return "the completed change was cleaned: " + strings.Join(parts, " and ")
}
