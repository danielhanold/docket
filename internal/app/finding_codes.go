package app

import "github.com/danielhanold/docket/internal/repository"

// FindingCode is the typed vocabulary of stable machine reasons that surface as
// StatusFinding.Code and domain.Finding.Code on the request/result schema. Every
// production finding code in package app is minted from a constant declared
// here; this file is the one sanctioned site for a finding-code string literal.
// TestNoInlineFindingCodeLiterals enforces that rule by syntactic shape across
// the internal/app package.
type FindingCode string

// The census constants: one per distinct finding code minted at a production
// site in package app. Values are the exact stable tokens the schema emits and
// must not be respelled — a consumer keys on them.
const (
	// Request-shape findings on the change/lifecycle/finalize operations
	// (minted through lifecycleFinding and the StatusFinding literal form).
	FCAuthoredInputTooLarge FindingCode = "authored-input-too-large"
	FCEmptyAttempt          FindingCode = "empty-attempt"
	FCEmptyChildPRRevision  FindingCode = "empty-child_pr_revision"
	FCEmptyEvidence         FindingCode = "empty-evidence"
	FCEmptyNoteEntry        FindingCode = "empty-note-entry"
	FCEmptyPath             FindingCode = "empty-path"
	FCEmptyPR               FindingCode = "empty-pr"
	FCEmptyReason           FindingCode = "empty-reason"
	FCEmptyReport           FindingCode = "empty-report"
	FCEmptyRevision         FindingCode = "empty-revision"
	FCEmptyWhyDeferred      FindingCode = "empty-why_deferred"
	FCEmptyWhyKilled        FindingCode = "empty-why_killed"
	FCDuplicateChildID      FindingCode = "duplicate-child_id"
	FCInvalidChangeID       FindingCode = "invalid-change_id"
	FCInvalidChildID        FindingCode = "invalid-child_id"
	FCInvalidChildPRNumber  FindingCode = "invalid-child_pr_number"
	FCInvalidHead           FindingCode = "invalid-head"
	FCInvalidID             FindingCode = "invalid-id"
	FCInvalidNoteEntry      FindingCode = "invalid-note-entry"

	// State-shape refusals built by refuseLifecycle inside a Plan closure.
	FCArtifactRenderFailed FindingCode = "artifact-render-failed"
	FCNotFound             FindingCode = "not-found"
	FCNothingToReEnable    FindingCode = "nothing-to-re-enable"
	FCPathMismatch         FindingCode = "path-mismatch"
	FCSectionEditFailed    FindingCode = "section-edit-failed"

	// FCNotRetitleable refuses a change-groom title that would rename a record
	// still carrying feature-branch artifacts (branch:, plan:, results:), whose
	// title-bearing backlinks are identity-checked downstream (change 0461).
	FCNotRetitleable FindingCode = "not-retitleable"

	// FCNotRestackable refuses a change-groom stacked_on edit that would change
	// the base of a change whose branch: is already cut (change 0563); mirrors
	// not-retitleable.
	FCNotRestackable FindingCode = "not-restackable"

	// FCNotDeferrable refuses change.defer on a change being built (in
	// progress); mirrors domain.ReasonNotDeferrable, the token Plan matches on.
	FCNotDeferrable FindingCode = "not-deferrable"

	// FCBuiltStackDescendants refuses change.kill on a change whose built
	// stacked descendants still depend on its branch; mirrors
	// domain.ReasonBuiltStackDescendants, the token Plan matches on.
	FCBuiltStackDescendants FindingCode = "built-stack-descendants"

	// change create request-shape findings.
	FCInvalidSlug     FindingCode = "invalid-slug"
	FCUnknownType     FindingCode = "unknown-type"
	FCUnknownPriority FindingCode = "unknown-priority"
	// FCUnknownDeliverable refuses a deliverable no request may name;
	// FCResultsArtifactNotStackable refuses any stacking involving a
	// results-artifact change (change 0559).
	FCUnknownDeliverable          FindingCode = "unknown-deliverable"
	FCResultsArtifactNotStackable FindingCode = "results-artifact-not-stackable"
	FCDanglingReference           FindingCode = "dangling-reference"
	FCInvalidDependsOn            FindingCode = "invalid-depends_on"
	FCInvalidRelated              FindingCode = "invalid-related"
	FCInvalidDiscoveredFrom       FindingCode = "invalid-discovered_from"
	FCInvalidADRs                 FindingCode = "invalid-adrs"
	FCInvalidRelatesTo            FindingCode = "invalid-relates_to"
	FCInvalidChanges              FindingCode = "invalid-changes"
	FCDuplicateDependsOn          FindingCode = "duplicate-depends_on"
	FCDuplicateRelated            FindingCode = "duplicate-related"
	FCDuplicateDiscoveredFrom     FindingCode = "duplicate-discovered_from"
	FCDuplicateADRs               FindingCode = "duplicate-adrs"
	FCDuplicateRelatesTo          FindingCode = "duplicate-relates_to"
	FCDuplicateChanges            FindingCode = "duplicate-changes"

	// change groom section-edit request-shape findings.
	FCInvalidSectionHeading  FindingCode = "invalid-section-heading"
	FCInvalidSectionMarkdown FindingCode = "invalid-section-markdown"
	FCInvalidSectionIntent   FindingCode = "invalid-section-intent"

	// Repository-preparation classifier findings (reposetup.Finding minted in
	// package app) and the corpus artifact/parse findings.
	FCPrepareTopologyUnresolved           FindingCode = "prepare-topology-unresolved"
	FCPrepareLocalStateUnknown            FindingCode = "prepare-local-state-unknown"
	FCDocketDirForeign                    FindingCode = "docket-dir-foreign"
	FCDocketWorktreeAmbiguousRegistration FindingCode = "docket-worktree-ambiguous-registration"
	FCMetadataRootForeign                 FindingCode = "metadata-root-foreign"
	FCMetadataRootUnresolved              FindingCode = "metadata-root-unresolved"
	FCMetadataWorktreeDirty               FindingCode = "metadata-worktree-dirty"
	FCMigrationIncomplete                 FindingCode = "migration-incomplete"
	FCLocalMetadataAhead                  FindingCode = "local-metadata-ahead"
	FCLocalMetadataDiverged               FindingCode = "local-metadata-diverged"
	FCRepositoryFresh                     FindingCode = "repository-fresh"
	FCRepositoryLegacy                    FindingCode = "repository-legacy"
	FCArtifactMissing                     FindingCode = "artifact-missing"
	FCParseFailed                         FindingCode = "parse-failed"
	FCSweepPRFactsUnresolved              FindingCode = "sweep-pr-facts-unresolved"

	// Whole-repository status branch check (change 0454): a displayed active
	// change records a branch: value that is not a valid git branch name. The
	// token deliberately reuses the spelling finalize's skip reason and
	// recordedBranch's errBranchMalformed already emit.
	FCBranchMalformed FindingCode = "branch-malformed"

	// FCBranchLeftBehind warns on an applied change.kill whose record carried
	// branch:: the kill clears the field but leaves the git branch and any
	// worktree in place, so the result names the branch.
	FCBranchLeftBehind FindingCode = "branch-left-behind"

	// Schema-surface request-shape finding (change 0399, Task 7): SchemaFor
	// returns ok=false for an id absent from the operation-schema registry, and
	// the cli maps that to ResultInvalidInput carrying this code.
	FCUnknownOperation FindingCode = "unknown-operation"

	// Request-shape findings the change-create / adr.record / memory.record /
	// change-groom / change-reconcile / finalize block/clear-block shape
	// validators mint through their addShape/adrFinding/memoryFinding closures
	// (change 0399, review). Each is a concrete, wire-emitted code; the composed
	// empty-<field> patterns are enumerated to one constant per field these ops
	// can produce, so the vocabulary is closed over every value that can appear.
	FCInvalidRequestID          FindingCode = "invalid-request_id"
	FCInvalidStackedOn          FindingCode = "invalid-stacked_on"
	FCInvalidBranchPrefix       FindingCode = "invalid-branch_prefix"
	FCEmptyTitle                FindingCode = "empty-title"
	FCInvalidTitle              FindingCode = "invalid-title"
	FCInvalidPriority           FindingCode = "invalid-priority"
	FCInvalidDeliverable        FindingCode = "invalid-deliverable" // groom abstain refusal (change 0559)
	FCInvalidType               FindingCode = "invalid-type"        // groom abstain refusal (change 0559)
	FCEmptyWhy                  FindingCode = "empty-why"
	FCEmptyWhatChanges          FindingCode = "empty-what_changes"
	FCEmptyOutOfScope           FindingCode = "empty-out_of_scope"
	FCEmptyContext              FindingCode = "empty-context"
	FCEmptyDecision             FindingCode = "empty-decision"
	FCEmptyConsequences         FindingCode = "empty-consequences"
	FCEmptyAlternatives         FindingCode = "empty-alternatives"
	FCInvalidChangeDotID        FindingCode = "invalid-change-id"
	FCEmptyChangePath           FindingCode = "empty-change-path"
	FCEmptyChangeRevision       FindingCode = "empty-change-revision"
	FCInvalidTargetID           FindingCode = "invalid-target-id"
	FCEmptyTargetPath           FindingCode = "empty-target-path"
	FCEmptyTargetRevision       FindingCode = "empty-target-revision"
	FCEmptyHook                 FindingCode = "empty-hook"
	FCInvalidHook               FindingCode = "invalid-hook"
	FCEmptyApply                FindingCode = "empty-apply"
	FCEmptyWarStory             FindingCode = "empty-war_story"
	FCInvalidTopics             FindingCode = "invalid-topics"
	FCInvalidPromotionState     FindingCode = "invalid-promotion_state"
	FCEmptySpecMarkdown         FindingCode = "empty-spec_markdown"
	FCInvalidSpecMarkdown       FindingCode = "invalid-spec_markdown"
	FCEmptySpecRevision         FindingCode = "empty-spec_revision"
	FCInvalidSpecRevision       FindingCode = "invalid-spec_revision"
	FCEmptyRevise               FindingCode = "empty-revise"
	FCEmptyBlockedNote          FindingCode = "empty-blocked_note"
	FCInvalidBlockedNote        FindingCode = "invalid-blocked_note"
	FCInvalidSections           FindingCode = "invalid-sections"
	FCInvalidOutcome            FindingCode = "invalid-outcome"
	FCInvalidSpecSectionHeading FindingCode = "invalid-spec-section-heading"
	FCEmptyReconcileLogEntry    FindingCode = "empty-reconcile_log_entry"
	FCInvalidPRNumber           FindingCode = "invalid-pr_number"
	FCInvalidAttempt            FindingCode = "invalid-attempt"
	FCEmptyHead                 FindingCode = "empty-head"

	// Hold request findings (change.groom and change.create): abstain refuses a
	// hold, a hold_reason needs hold: true in the same request, and a reason
	// must be usable as the "## Why on hold" section body.
	FCInvalidHold           FindingCode = "invalid-hold"
	FCHoldReasonWithoutHold FindingCode = "hold-reason-without-hold"
	FCInvalidHoldReason     FindingCode = "invalid-hold_reason"

	// FCInvalidAcceptanceCriteria: change.create's acceptance_criteria is not
	// usable as the "## Acceptance criteria" section body.
	FCInvalidAcceptanceCriteria FindingCode = "invalid-acceptance_criteria"

	// Ticket link request findings (change.create): the three ticket fields
	// come together or not at all, and each must pass domain.ValidateTicket.
	FCPartialTicket         FindingCode = "partial-ticket"
	FCInvalidTicketProvider FindingCode = "invalid-ticket-provider"
	FCInvalidTicketID       FindingCode = "invalid-ticket-id"
	FCInvalidTicketURL      FindingCode = "invalid-ticket-url"

	// change.link-ticket findings: unlink takes no ticket field and no replace;
	// a link request names at least one ticket field; and a record already
	// carrying a different link (or broken ticket fields) is replaced only on
	// an explicit replace request.
	FCUnlinkWithTicket       FindingCode = "unlink-with-ticket"
	FCEmptyTicketRequest     FindingCode = "empty-request"
	FCAlreadyLinkedElsewhere FindingCode = "already-linked-elsewhere"

	// Install-maintenance findings. collection-pending is the reason an explicit
	// `install collect` reports and the warning code an automatic post-install
	// collection surfaces when a version tree could not be reclaimed; the primary
	// install/uninstall result is unaffected.
	FCCollectionPending FindingCode = "collection-pending"

	// binary-alias-missing / binary-alias-foreign are the warning codes an
	// install check or development install surfaces for the dckt alias beside
	// an installed binary. They are warnings only: the primary result is
	// unaffected.
	FCBinaryAliasForeign FindingCode = "binary-alias-foreign"
	FCBinaryAliasMissing FindingCode = "binary-alias-missing"

	// hook-file-not-editable is the warning code an install, development
	// install, or install check surfaces for a hooks file docket cannot edit in
	// place (a dotfiles manager's symlink, or a file it cannot parse): the file
	// is left untouched and that harness's trigger is not installed. A warning
	// only: the primary result is unaffected.
	FCHookFileNotEditable FindingCode = "hook-file-not-editable"

	// agent-cache-ttl-dropped is the warning code an install, development
	// install, or install check surfaces when a resolved `cache_ttl` pin reaches
	// a harness with no prompt-cache TTL setting (Cursor, Codex, opencode). The
	// field is left out of that harness's agent file. A warning only: the
	// configuration never blocks.
	FCAgentCacheTTLDropped FindingCode = "agent-cache-ttl-dropped"

	// Outside-close outcomes: why docket could not verify on its own that a
	// change's outside work is finished, so a person has to answer.
	FCNoPR                FindingCode = "no-pr"
	FCPRClosedUnmerged    FindingCode = "pr-closed-unmerged"
	FCPRMergedElsewhere   FindingCode = "pr-merged-elsewhere"
	FCPRMergedOtherRepo   FindingCode = "pr-merged-other-repo"
	FCPRMergedRepoUnknown FindingCode = "pr-merged-repo-unknown"
	FCPROpen              FindingCode = "pr-open"
	FCPRUnverified        FindingCode = "pr-unverified"

	// Outside-close refusals: a recorded branch (mirrors the reason
	// domain.CloseExternal gives), and the two optional request fields.
	FCBranchRecorded FindingCode = "branch-recorded"
	FCInvalidNote    FindingCode = "invalid-note"
	FCInvalidPRURL   FindingCode = "invalid-pr_url"
)

// AllFindingCodes is the authoritative, sorted, deduplicated vocabulary of every
// finding code that surfaces on the request/result schema — the census constants
// above, the status classification reason tokens (ReasonStatus*, folded in by
// FindingCode conversion), and the domain policy-reason tokens that surface as
// finding codes through fail.Reason (the domain constants are unexported, so
// their tokens appear here as the registry's own sanctioned literals). It is
// hand-maintained and hand-sorted; TestFindingCodeRegistryIntegrity asserts the
// ordering, deduplication, and token shape. Task 6 (change 0399) adds the AST
// completeness guard that ties each declared constant to this list.
//
// The request-shape codes the change-create / adr.record / memory.record /
// change-groom / change-reconcile / finalize block/clear-block validators mint
// through their addShape/adrFinding/memoryFinding closures are now registered
// FindingCode constants (change 0399, review): invalid-request_id,
// invalid-stacked_on, invalid-{target-id,topics,change-id,outcome,pr_number,
// attempt,spec_markdown,spec_revision,spec-section-heading}, and the
// enumerated empty-<field> expansions (empty-{title,why,what_changes,
// out_of_scope,context,decision,consequences,alternatives,change-path,
// change-revision,target-path,target-revision,hook,apply,war_story,spec_markdown,
// spec_revision,reconcile_log_entry,head}). Each expands to exactly
// one registered member, so the vocabulary is closed over every value these
// ops can emit and the minting guard (addShape/adrFinding/memoryFinding in
// ctorLit, plus the composite-literal and FindingCode("…") backstops) reddens
// on any unregistered mint.
//
// KNOWN GAPS (still deferred): the app-local ReasonCloseout* reason family
// surfaces through fail.Reason rather than a literal Code:/
// constructor mint the shape guard reaches, so it is not enumerated here.
// AllFindingCodes is authoritative for the const-backed vocabulary the AST
// completeness guard covers.
var AllFindingCodes = []FindingCode{
	FindingCode("adr-not-accepted"),
	FCAgentCacheTTLDropped,
	FCAlreadyLinkedElsewhere,
	FindingCode("ambiguous-adr"),
	FindingCode("ambiguous-change"),
	FCArtifactMissing,
	FindingCode(ReasonAttachPathMismatch),
	FindingCode(ReasonAttachPathOccupied),
	FCArtifactRenderFailed,
	FCAuthoredInputTooLarge,
	FCBinaryAliasForeign,
	FCBinaryAliasMissing,
	FCBranchLeftBehind,
	FCBranchMalformed,
	FCBranchRecorded,
	FCBuiltStackDescendants,
	FCCollectionPending,
	FCDanglingReference,
	FCDocketDirForeign,
	FCDocketWorktreeAmbiguousRegistration,
	FCDuplicateADRs,
	FCDuplicateChanges,
	FCDuplicateChildID,
	FCDuplicateDependsOn,
	FCDuplicateDiscoveredFrom,
	FCDuplicateRelated,
	FCDuplicateRelatesTo,
	FCEmptyAlternatives,
	FCEmptyApply,
	FCEmptyAttempt,
	FCEmptyBlockedNote,
	FCEmptyChangePath,
	FCEmptyChangeRevision,
	FCEmptyChildPRRevision,
	FCEmptyConsequences,
	FCEmptyContext,
	FCEmptyDecision,
	FCEmptyEvidence,
	FCEmptyHead,
	FCEmptyHook,
	FCEmptyNoteEntry,
	FCEmptyOutOfScope,
	FCEmptyPath,
	FCEmptyPR,
	FCEmptyReason,
	FCEmptyReconcileLogEntry,
	FCEmptyReport,
	FCEmptyTicketRequest,
	FCEmptyRevise,
	FCEmptyRevision,
	FCEmptySpecMarkdown,
	FCEmptySpecRevision,
	FCEmptyTargetPath,
	FCEmptyTargetRevision,
	FCEmptyTitle,
	FCEmptyWarStory,
	FCEmptyWhatChanges,
	FCEmptyWhy,
	FCEmptyWhyDeferred,
	FCEmptyWhyKilled,
	FindingCode(ReasonStatusExternal),
	FCHoldReasonWithoutHold,
	FCHookFileNotEditable,
	FindingCode("illegal-source-status"),
	FindingCode(ReasonStatusInternalError),
	FindingCode(ReasonStatusInterrupted),
	FCInvalidAcceptanceCriteria,
	FCInvalidADRs,
	FCInvalidAttempt,
	FCInvalidBlockedNote,
	FCInvalidBranchPrefix,
	FCInvalidChangeDotID,
	FCInvalidChangeID,
	FCInvalidChanges,
	FCInvalidChildID,
	FCInvalidChildPRNumber,
	FCInvalidDeliverable,
	FCInvalidDependsOn,
	FCInvalidDiscoveredFrom,
	FCInvalidHead,
	FCInvalidHold,
	FCInvalidHoldReason,
	FCInvalidHook,
	FCInvalidID,
	FindingCode(ReasonStatusInvalidInput),
	FCInvalidNote,
	FCInvalidNoteEntry,
	FCInvalidOutcome,
	FCInvalidPRNumber,
	FCInvalidPRURL,
	FCInvalidPriority,
	FCInvalidPromotionState,
	FCInvalidRelated,
	FCInvalidRelatesTo,
	FCInvalidRequestID,
	FCInvalidSectionHeading,
	FCInvalidSectionIntent,
	FCInvalidSectionMarkdown,
	FCInvalidSections,
	FCInvalidSlug,
	FCInvalidSpecSectionHeading,
	FCInvalidSpecMarkdown,
	FCInvalidSpecRevision,
	FCInvalidStackedOn,
	FindingCode("invalid-successor-id"),
	FCInvalidTargetID,
	FCInvalidTicketID,
	FCInvalidTicketProvider,
	FCInvalidTicketURL,
	FCInvalidTitle,
	FCInvalidTopics,
	FCInvalidType,
	FCLocalMetadataAhead,
	FCLocalMetadataDiverged,
	FCMetadataRootForeign,
	FCMetadataRootUnresolved,
	FCMetadataWorktreeDirty,
	FCMigrationIncomplete,
	FCNoPR,
	FCNotDeferrable,
	FCNotFound,
	FindingCode(ReasonImplementedNotPRDeliverable),
	FCNotRestackable,
	FindingCode("not-results-artifact"),
	FCNotRetitleable,
	FCNothingToReEnable,
	FCParseFailed,
	FCPartialTicket,
	FCPathMismatch,
	FCPRClosedUnmerged,
	FCPRMergedElsewhere,
	FCPRMergedOtherRepo,
	FCPRMergedRepoUnknown,
	FCPROpen,
	FindingCode("pr-recorded"),
	FCPRUnverified,
	FCPrepareLocalStateUnknown,
	FCPrepareTopologyUnresolved,
	FCRepositoryFresh,
	FCRepositoryLegacy,
	FCResultsArtifactNotStackable,
	FindingCode(ReasonImplementedResultsMissing),
	FindingCode("root-ambiguous"),
	FindingCode("root-not-found"),
	FCSectionEditFailed,
	FindingCode("self-reference"),
	FCSweepPRFactsUnresolved,
	FindingCode(repository.CodeTicketLinkInvalid),
	FindingCode("unknown-adr"),
	FindingCode("unknown-change"),
	FCUnknownDeliverable,
	FCUnknownOperation,
	FCUnknownPriority,
	FCUnknownType,
	FCUnlinkWithTicket,
}

// invalidIDCodeByKey selects the id-shape finding code for a lifecycle request
// by the JSON key the caller decodes the id under. This replaces the former
// "invalid-"+idKey composition (change 0399, Task 2) with a registry lookup over
// the closed key set the lifecycle operations use.
var invalidIDCodeByKey = map[string]FindingCode{
	"id":        FCInvalidID,
	"change_id": FCInvalidChangeID,
}

// invalidIDCode is the fail-closed lookup over invalidIDCodeByKey: it returns the
// registered id-shape FindingCode for idKey, falling back to the generic
// FCInvalidID for any key absent from the map rather than emitting an empty
// Code:"". Every lifecycle caller passes one of the two mapped keys today, so the
// fallback is unreachable in production; it exists so a future caller that adds a
// new key still mints a real, registered finding code (fail-closed ethos, change
// 0399 review). TestInvalidIDCodeByKeyCoversCallSiteKeys guards the closed key
// set the shape validators actually use.
func invalidIDCode(idKey string) FindingCode {
	if code, ok := invalidIDCodeByKey[idKey]; ok {
		return code
	}
	return FCInvalidID
}
