package repository

import (
	"fmt"
	"strings"
	"testing"

	"github.com/danielhanold/docket/internal/domain"
)

// minimalChange writes a well-formed change manifest, with extra frontmatter
// lines appended verbatim so a case can add or override exactly the field it
// is about.
func minimalChange(id int, slug, status string, extra ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "---\nid: %d\nslug: %s\ntitle: 'A change'\nstatus: %s\n", id, slug, status)
	b.WriteString("priority: medium\ntype: feat\ncreated: 2026-08-01\nupdated: 2026-08-02\n")
	for _, line := range extra {
		b.WriteString(line + "\n")
	}
	b.WriteString("---\n\n## Why\n\nBody.\n")
	return b.String()
}

// minimalADR writes a well-formed ADR record.
func minimalADR(id int, slug, status string, extra ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "---\nid: %d\nslug: %s\ntitle: 'A decision'\nstatus: %s\ndate: 2026-08-01\n", id, slug, status)
	for _, line := range extra {
		b.WriteString(line + "\n")
	}
	b.WriteString("---\n\n## Decision\n\nBody.\n")
	return b.String()
}

// minimalMemory writes a well-formed memory.
func minimalMemory(slug string, extra ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "---\nslug: %s\nhook: \"A hook.\"\ntopics: [process]\nchanges: []\n", slug)
	b.WriteString("created: 2026-08-01\nupdated: 2026-08-01\npromotion_state: retained\n")
	for _, line := range extra {
		b.WriteString(line + "\n")
	}
	b.WriteString("---\n\n## Apply\n\nBody.\n")
	return b.String()
}

// record builds one supplied document.
func record(t *testing.T, kind RecordKind, loc RecordLocation, recordPath, source string) InputDocument {
	t.Helper()
	return input(t, kind, loc, recordPath, source)
}

// buildRecords builds a snapshot over the given documents, failing on a
// call-shape error: every case here supplies a well-formed call.
func buildRecords(t *testing.T, docs ...InputDocument) BuildResult {
	t.Helper()
	result, err := BuildSnapshot(BuildInput{Config: effectiveConfig(), Documents: docs})
	if err != nil {
		t.Fatalf("BuildSnapshot: %v", err)
	}
	return result
}

// changeEntity is the finding subject a change record produces.
func changeEntity(id int, slug, recordPath string) domain.EntityRef {
	return domain.EntityRef{Kind: domain.EntityChange, ID: id, Slug: slug, Path: recordPath}
}

func TestValidateSingleSnapshot(t *testing.T) {
	activePath := "docs/changes/active/0042-widget.md"
	archivePath := "docs/changes/archive/2026-08-01-0042-widget.md"

	cases := []struct {
		name     string
		docs     []InputDocument
		code     string
		severity domain.Severity
		field    string
		entity   domain.EntityRef
		absent   bool // the code must NOT appear
	}{
		{
			name:     "unusable numeric id",
			docs:     []InputDocument{record(t, KindChange, LocationActive, "docs/changes/active/0000-widget.md", minimalChange(0, "widget", "proposed"))},
			code:     CodeChangeIDInvalid,
			severity: domain.SeverityError,
			field:    "id",
			entity:   changeEntity(0, "widget", "docs/changes/active/0000-widget.md"),
		},
		{
			name:     "slug outside the token grammar",
			docs:     []InputDocument{record(t, KindChange, LocationActive, activePath, minimalChange(42, "Widget Thing", "proposed"))},
			code:     CodeChangeSlugInvalid,
			severity: domain.SeverityError,
			field:    "slug",
			entity:   changeEntity(42, "Widget Thing", activePath),
		},
		{
			name:     "status outside the closed set",
			docs:     []InputDocument{record(t, KindChange, LocationActive, activePath, minimalChange(42, "widget", "shipped"))},
			code:     CodeChangeStatusUnknown,
			severity: domain.SeverityError,
			field:    "status",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name: "priority outside the closed set is a warning",
			docs: []InputDocument{record(t, KindChange, LocationActive, activePath,
				strings.Replace(minimalChange(42, "widget", "proposed"), "priority: medium", "priority: urgent", 1))},
			code:     CodeChangePriorityUnknown,
			severity: domain.SeverityWarning,
			field:    "priority",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name:     "filename disagrees with frontmatter identity",
			docs:     []InputDocument{record(t, KindChange, LocationActive, "docs/changes/active/0043-widget.md", minimalChange(42, "widget", "proposed"))},
			code:     CodeChangeFilenameMismatch,
			severity: domain.SeverityError,
			field:    "path",
			entity:   changeEntity(42, "widget", "docs/changes/active/0043-widget.md"),
		},
		{
			name: "filename slug is a bare prefix of the frontmatter slug",
			docs: []InputDocument{record(t, KindChange, LocationActive, "docs/changes/active/0042-w.md",
				minimalChange(42, "widget", "proposed"))},
			code:     CodeChangeFilenameMismatch,
			severity: domain.SeverityError,
			field:    "path",
			entity:   changeEntity(42, "widget", "docs/changes/active/0042-w.md"),
		},
		{
			name: "filename carries no slug at all",
			docs: []InputDocument{record(t, KindChange, LocationActive, "docs/changes/active/0042-.md",
				minimalChange(42, "widget", "proposed"))},
			code:     CodeChangeFilenameMismatch,
			severity: domain.SeverityError,
			field:    "path",
			entity:   changeEntity(42, "widget", "docs/changes/active/0042-.md"),
		},
		{
			name: "filename slug truncated against a long frontmatter slug",
			docs: []InputDocument{record(t, KindChange, LocationActive, "docs/changes/active/0042-widget-with-a-very-long.md",
				minimalChange(42, "widget-with-a-very-long-authored-slug", "proposed"))},
			code:     CodeChangeFilenameMismatch,
			severity: domain.SeverityError,
			field:    "path",
			entity:   changeEntity(42, "widget-with-a-very-long-authored-slug", "docs/changes/active/0042-widget-with-a-very-long.md"),
		},
		{
			name: "filename matching the frontmatter identity exactly is no mismatch",
			docs: []InputDocument{record(t, KindChange, LocationActive, activePath,
				minimalChange(42, "widget", "proposed"))},
			code:   CodeChangeFilenameMismatch,
			absent: true,
		},
		{
			name:     "final status left in active",
			docs:     []InputDocument{record(t, KindChange, LocationActive, activePath, minimalChange(42, "widget", "done"))},
			code:     CodeChangePlacementInvalid,
			severity: domain.SeverityError,
			field:    "status",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name:     "live status found in archive",
			docs:     []InputDocument{record(t, KindChange, LocationArchive, archivePath, minimalChange(42, "widget", "proposed"))},
			code:     CodeChangePlacementInvalid,
			severity: domain.SeverityError,
			field:    "status",
			entity:   changeEntity(42, "widget", archivePath),
		},
		{
			name:     "archive filename carries no usable date",
			docs:     []InputDocument{record(t, KindChange, LocationArchive, "docs/changes/archive/0042-widget.md", minimalChange(42, "widget", "done"))},
			code:     CodeChangeArchiveDateInvalid,
			severity: domain.SeverityError,
			field:    "path",
			entity:   changeEntity(42, "widget", "docs/changes/archive/0042-widget.md"),
		},
		{
			name: "in-progress without a branch",
			docs: []InputDocument{record(t, KindChange, LocationActive, activePath,
				minimalChange(42, "widget", "in-progress", "claimed_at: 2026-08-01T10:00:00Z"))},
			code:     CodeChangeStateIncoherent,
			severity: domain.SeverityError,
			field:    "branch",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name:     "blocked without a reason",
			docs:     []InputDocument{record(t, KindChange, LocationActive, activePath, minimalChange(42, "widget", "blocked"))},
			code:     CodeChangeStateIncoherent,
			severity: domain.SeverityError,
			field:    "blocked_by",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name: "implemented without a pull request",
			docs: []InputDocument{record(t, KindChange, LocationActive, activePath,
				minimalChange(42, "widget", "implemented", "branch: feat/widget",
					"claimed_at: 2026-08-01T10:00:00Z", "plan: docs/plans/p.md", "reconciled: true"))},
			code:     CodeChangeStateIncoherent,
			severity: domain.SeverityError,
			field:    "pr",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name: "implemented without reconciliation",
			docs: []InputDocument{record(t, KindChange, LocationActive, activePath,
				minimalChange(42, "widget", "implemented", "branch: feat/widget",
					"claimed_at: 2026-08-01T10:00:00Z", "plan: docs/plans/p.md", "pr: 7"))},
			code:     CodeChangeStateIncoherent,
			severity: domain.SeverityError,
			field:    "reconciled",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name: "stacked-merged without a stack parent",
			docs: []InputDocument{record(t, KindChange, LocationActive, activePath,
				minimalChange(42, "widget", "stacked-merged", "branch: feat/widget",
					"claimed_at: 2026-08-01T10:00:00Z", "plan: docs/plans/p.md", "pr: 7", "reconciled: true"))},
			code:     CodeChangeStateIncoherent,
			severity: domain.SeverityError,
			field:    "stacked_on",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name:   "proposed record with no claim key at all is coherent",
			docs:   []InputDocument{record(t, KindChange, LocationActive, activePath, minimalChange(42, "widget", "proposed"))},
			code:   CodeChangeStateIncoherent,
			absent: true,
		},
		{
			name: "depends_on names no supplied change",
			docs: []InputDocument{record(t, KindChange, LocationActive, activePath,
				minimalChange(42, "widget", "proposed", "depends_on: [41]"))},
			code:     CodeChangeReferenceDangling,
			severity: domain.SeverityError,
			field:    "depends_on",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name: "stacked_on names no supplied change",
			docs: []InputDocument{record(t, KindChange, LocationActive, activePath,
				minimalChange(42, "widget", "proposed", "stacked_on: 41"))},
			code:     CodeChangeReferenceDangling,
			severity: domain.SeverityError,
			field:    "stacked_on",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name: "related names no supplied change — associative, so a warning",
			docs: []InputDocument{record(t, KindChange, LocationActive, activePath,
				minimalChange(42, "widget", "proposed", "related: [41]"))},
			code:     CodeChangeReferenceDangling,
			severity: domain.SeverityWarning,
			field:    "related",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name: "discovered_from names no supplied change",
			docs: []InputDocument{record(t, KindChange, LocationActive, activePath,
				minimalChange(42, "widget", "proposed", "discovered_from: [41]"))},
			code:     CodeChangeReferenceDangling,
			severity: domain.SeverityWarning,
			field:    "discovered_from",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name: "adrs names no supplied ADR",
			docs: []InputDocument{record(t, KindChange, LocationActive, activePath,
				minimalChange(42, "widget", "proposed", "adrs: [9]"))},
			code:     CodeChangeReferenceDangling,
			severity: domain.SeverityWarning,
			field:    "adrs",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name: "a resolved dependency is not a finding",
			docs: []InputDocument{
				record(t, KindChange, LocationActive, activePath, minimalChange(42, "widget", "proposed", "depends_on: [41]")),
				record(t, KindChange, LocationActive, "docs/changes/active/0041-gadget.md", minimalChange(41, "gadget", "proposed")),
			},
			code:   CodeChangeReferenceDangling,
			absent: true,
		},
		{
			name: "dependency cycle names every member",
			docs: []InputDocument{
				record(t, KindChange, LocationActive, activePath, minimalChange(42, "widget", "proposed", "depends_on: [41]")),
				record(t, KindChange, LocationActive, "docs/changes/active/0041-gadget.md", minimalChange(41, "gadget", "proposed", "depends_on: [42]")),
			},
			code:     CodeChangeDependencyCycle,
			severity: domain.SeverityError,
			field:    "depends_on",
			entity:   domain.EntityRef{Kind: domain.EntityChange, ID: 41},
		},
		{
			name: "stack cycle names every member",
			docs: []InputDocument{
				record(t, KindChange, LocationActive, activePath, minimalChange(42, "widget", "proposed", "stacked_on: 41")),
				record(t, KindChange, LocationActive, "docs/changes/active/0041-gadget.md", minimalChange(41, "gadget", "proposed", "stacked_on: 42")),
			},
			code:     CodeChangeStackCycle,
			severity: domain.SeverityError,
			field:    "stacked_on",
			entity:   domain.EntityRef{Kind: domain.EntityChange, ID: 41},
		},
		{
			name: "ADR graph findings are merged in",
			docs: []InputDocument{record(t, KindADR, LocationLedger, "docs/adrs/0007-choice.md",
				minimalADR(7, "choice", "Superseded by ADR-0009", "supersedes: []", "reverses: []", "relates_to: []"))},
			code:     domain.CodeADRDanglingReference,
			severity: domain.SeverityError,
			field:    "status",
			entity:   domain.EntityRef{Kind: domain.EntityADR, ID: 7},
		},
		{
			name: "ADR filename disagrees with its identity",
			docs: []InputDocument{record(t, KindADR, LocationLedger, "docs/adrs/0008-choice.md",
				minimalADR(7, "choice", "Accepted"))},
			code:     CodeADRFilenameMismatch,
			severity: domain.SeverityError,
			field:    "path",
			entity:   domain.EntityRef{Kind: domain.EntityADR, ID: 7, Slug: "choice", Path: "docs/adrs/0008-choice.md"},
		},
		{
			name: "ADR filename slug is a bare prefix of its frontmatter slug",
			docs: []InputDocument{record(t, KindADR, LocationLedger, "docs/adrs/0007-cho.md",
				minimalADR(7, "choice", "Accepted"))},
			code:     CodeADRFilenameMismatch,
			severity: domain.SeverityError,
			field:    "path",
			entity:   domain.EntityRef{Kind: domain.EntityADR, ID: 7, Slug: "choice", Path: "docs/adrs/0007-cho.md"},
		},
		{
			name: "ADR filename carries no slug at all",
			docs: []InputDocument{record(t, KindADR, LocationLedger, "docs/adrs/0007-.md",
				minimalADR(7, "choice", "Accepted"))},
			code:     CodeADRFilenameMismatch,
			severity: domain.SeverityError,
			field:    "path",
			entity:   domain.EntityRef{Kind: domain.EntityADR, ID: 7, Slug: "choice", Path: "docs/adrs/0007-.md"},
		},
		{
			name: "memory topic outside the token grammar",
			docs: []InputDocument{record(t, KindMemory, LocationLedger, "docs/changes/memory/a-lesson.md",
				strings.Replace(minimalMemory("a-lesson"), "topics: [process]", "topics: ['Not A Topic']", 1))},
			code:     CodeMemoryTopicInvalid,
			severity: domain.SeverityError,
			field:    "topics",
			entity:   domain.EntityRef{Kind: domain.EntityMemory, Slug: "a-lesson", Path: "docs/changes/memory/a-lesson.md"},
		},
		{
			name: "promoted memory naming no destination",
			docs: []InputDocument{record(t, KindMemory, LocationLedger, "docs/changes/memory/a-lesson.md",
				strings.Replace(minimalMemory("a-lesson"), "promotion_state: retained", "promotion_state: promoted", 1))},
			code:     CodeMemoryPromotionDestination,
			severity: domain.SeverityError,
			field:    "promoted_to",
			entity:   domain.EntityRef{Kind: domain.EntityMemory, Slug: "a-lesson", Path: "docs/changes/memory/a-lesson.md"},
		},
		{
			name: "memory filename disagrees with its slug",
			docs: []InputDocument{record(t, KindMemory, LocationLedger, "docs/changes/memory/other.md",
				minimalMemory("a-lesson"))},
			code:     CodeMemoryFilenameMismatch,
			severity: domain.SeverityError,
			field:    "path",
			entity:   domain.EntityRef{Kind: domain.EntityMemory, Slug: "a-lesson", Path: "docs/changes/memory/other.md"},
		},
		{
			name: "memory changes reference no supplied change",
			docs: []InputDocument{record(t, KindMemory, LocationLedger, "docs/changes/memory/a-lesson.md",
				strings.Replace(minimalMemory("a-lesson"), "changes: []", "changes: [12]", 1))},
			code:     CodeMemoryReferenceDangling,
			severity: domain.SeverityWarning,
			field:    "changes",
			entity:   domain.EntityRef{Kind: domain.EntityMemory, Slug: "a-lesson", Path: "docs/changes/memory/a-lesson.md"},
		},
		{
			name: "artifact reference supplied as a derived view",
			docs: []InputDocument{
				record(t, KindChange, LocationActive, activePath,
					minimalChange(42, "widget", "proposed", "spec: docs/changes/BOARD.md")),
				record(t, KindDerived, LocationDerived, "docs/changes/BOARD.md", "# Board\n"),
			},
			code:     CodeArtifactReferenceKindMismatch,
			severity: domain.SeverityError,
			field:    "spec",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name: "artifact reference nobody supplied is not a finding",
			docs: []InputDocument{record(t, KindChange, LocationActive, activePath,
				minimalChange(42, "widget", "proposed", "spec: docs/specs/design.md"))},
			code:   CodeArtifactReferenceKindMismatch,
			absent: true,
		},
		{
			name: "a supplied artifact nothing references is accounted, not flagged",
			docs: []InputDocument{
				record(t, KindChange, LocationActive, activePath, minimalChange(42, "widget", "proposed")),
				record(t, KindArtifact, LocationArtifact, "docs/specs/design.md", "# Design\n"),
			},
			code:   CodeArtifactReferenceKindMismatch,
			absent: true,
		},
		{
			name: "two changes claiming one slug",
			docs: []InputDocument{
				record(t, KindChange, LocationActive, activePath, minimalChange(42, "widget", "proposed")),
				record(t, KindChange, LocationActive, "docs/changes/active/0041-widget.md", minimalChange(41, "widget", "proposed")),
			},
			code:     CodeChangeSlugDuplicate,
			severity: domain.SeverityError,
			field:    "slug",
			entity:   changeEntity(42, "widget", activePath),
		},
		{
			name: "two ADRs claiming one id",
			docs: []InputDocument{
				record(t, KindADR, LocationLedger, "docs/adrs/0007-choice.md", minimalADR(7, "choice", "Accepted")),
				record(t, KindADR, LocationLedger, "docs/adrs/0007-other.md", minimalADR(7, "other", "Accepted")),
			},
			code:     CodeADRIDDuplicate,
			severity: domain.SeverityError,
			field:    "id",
			entity:   domain.EntityRef{Kind: domain.EntityADR, ID: 7, Slug: "choice", Path: "docs/adrs/0007-choice.md"},
		},
		{
			name: "two memories claiming one slug",
			docs: []InputDocument{
				record(t, KindMemory, LocationLedger, "docs/changes/memory/a-lesson.md", minimalMemory("a-lesson")),
				record(t, KindMemory, LocationLedger, "docs/changes/memory/copy.md", minimalMemory("a-lesson")),
			},
			code:     CodeMemorySlugDuplicate,
			severity: domain.SeverityError,
			field:    "slug",
			entity:   domain.EntityRef{Kind: domain.EntityMemory, Slug: "a-lesson", Path: "docs/changes/memory/a-lesson.md"},
		},
		{
			name: "duplicate paths are reported once per claimant",
			docs: []InputDocument{
				record(t, KindChange, LocationActive, activePath, minimalChange(42, "widget", "proposed")),
				record(t, KindChange, LocationActive, activePath, minimalChange(42, "widget", "proposed")),
			},
			code:     CodeRecordPathDuplicate,
			severity: domain.SeverityError,
			field:    "path",
			entity:   domain.EntityRef{Kind: domain.EntityChange, Path: activePath},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			findings := buildRecords(t, tc.docs...).Report.Findings()
			if tc.absent {
				for _, f := range findings {
					if f.Code == tc.code {
						t.Fatalf("unexpected %s on %+v", f.Code, f.Entity)
					}
				}
				return
			}
			for _, f := range findings {
				if f.Code == tc.code && f.Field == tc.field && f.Entity == tc.entity {
					if f.Severity != tc.severity {
						t.Fatalf("severity = %q, want %q", f.Severity, tc.severity)
					}
					return
				}
			}
			t.Fatalf("no %s/%s finding on %+v; got %v", tc.code, tc.field, tc.entity, findings)
		})
	}
}

func TestValidateCycleFindingNamesEveryMember(t *testing.T) {
	result := buildRecords(t,
		record(t, KindChange, LocationActive, "docs/changes/active/0042-widget.md",
			minimalChange(42, "widget", "proposed", "depends_on: [41]")),
		record(t, KindChange, LocationActive, "docs/changes/active/0041-gadget.md",
			minimalChange(41, "gadget", "proposed", "depends_on: [40]")),
		record(t, KindChange, LocationActive, "docs/changes/active/0040-sprocket.md",
			minimalChange(40, "sprocket", "proposed", "depends_on: [42]")),
	)
	for _, f := range result.Report.Findings() {
		if f.Code != CodeChangeDependencyCycle {
			continue
		}
		if got := f.Detail["members"]; got != "0040,0042,0041" {
			t.Errorf("members detail = %q", got)
		}
		if len(f.Related) != 3 {
			t.Errorf("Related = %v, want three members", f.Related)
		}
		return
	}
	t.Fatalf("no %s finding: %v", CodeChangeDependencyCycle, findingCodes(result.Report.Findings()))
}

// TestValidatePriorityFindingCarriesStatus pins the additive status Detail
// the plain-language remedy reads: a proposed change can take the typed
// groom revise, any other status only a hand edit.
func TestValidatePriorityFindingCarriesStatus(t *testing.T) {
	for _, status := range []string{"proposed", "in-progress"} {
		src := strings.Replace(minimalChange(42, "widget", status, "branch: feat/widget", "claimed_at: 2026-08-01T10:00:00Z"), "priority: medium", "priority: urgent", 1)
		found := false
		for _, f := range buildRecords(t, record(t, KindChange, LocationActive, "docs/changes/active/0042-widget.md", src)).Report.Findings() {
			if f.Code != CodeChangePriorityUnknown {
				continue
			}
			found = true
			if f.Detail["status"] != status || f.Detail["raw"] != "urgent" {
				t.Errorf("%s: Detail = %v, want status %q and raw urgent", status, f.Detail, status)
			}
		}
		if !found {
			t.Errorf("%s: no %s finding", status, CodeChangePriorityUnknown)
		}
	}
}

func TestValidateReportIsDeterministic(t *testing.T) {
	docs := []InputDocument{
		record(t, KindChange, LocationActive, "docs/changes/active/0042-widget.md",
			minimalChange(42, "widget", "shipped", "related: [41]")),
		record(t, KindADR, LocationLedger, "docs/adrs/0007-choice.md",
			minimalADR(7, "choice", "Superseded by ADR-0009")),
	}
	first := buildRecords(t, docs...).Report.Findings()
	second := buildRecords(t, docs[1], docs[0]).Report.Findings()
	if len(first) != len(second) {
		t.Fatalf("report lengths differ: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if first[i].Code != second[i].Code || first[i].Entity != second[i].Entity {
			t.Fatalf("report order differs at %d: %v vs %v", i, first[i], second[i])
		}
	}
}

// TestFinalLifecycleFindingSpellings pins ADR-0129 row 59 (change 0474).
func TestFinalLifecycleFindingSpellings(t *testing.T) {
	if got := string(CodeADRUpdateAfterFinal); got != "adr-update-after-final" {
		t.Errorf("CodeADRUpdateAfterFinal = %q", got)
	}
}

// TestChangeIdentityDeliverableUnknown pins the unknown-deliverable warning:
// only an unknown stored value is flagged; absent, empty, and known values
// are silent.
func TestChangeIdentityDeliverableUnknown(t *testing.T) {
	const path = "docs/changes/active/0042-widget.md"
	for _, line := range []string{"", "deliverable: ''", "deliverable: pr", "deliverable: results-artifact", "deliverable: external"} {
		var extra []string
		if line != "" {
			extra = append(extra, line)
		}
		for _, f := range buildRecords(t, record(t, KindChange, LocationActive, path, minimalChange(42, "widget", "proposed", extra...))).Report.Findings() {
			if f.Code == CodeChangeDeliverableUnknown {
				t.Errorf("%q: unexpected %s finding", line, f.Code)
			}
		}
	}
	var got []domain.Finding
	for _, f := range buildRecords(t, record(t, KindChange, LocationActive, path, minimalChange(42, "widget", "proposed", "deliverable: research"))).Report.Findings() {
		if f.Code == CodeChangeDeliverableUnknown {
			got = append(got, f)
		}
	}
	if len(got) != 1 {
		t.Fatalf("want exactly one %s finding, got %d", CodeChangeDeliverableUnknown, len(got))
	}
	f := got[0]
	if f.Severity != domain.SeverityWarning || f.Field != "deliverable" || f.Detail["raw"] != "research" || f.Detail["status"] != "proposed" {
		t.Errorf("finding = %+v, want warning on deliverable with raw research, status proposed", f)
	}
}

// TestInProgressWithoutClaimStampIsCoherent pins that an in-progress record
// needs only its branch: no claim stamp is a fact the state guarantees.
func TestInProgressWithoutClaimStampIsCoherent(t *testing.T) {
	const path = "docs/changes/active/0042-widget.md"
	findings := buildRecords(t, record(t, KindChange, LocationActive, path,
		minimalChange(42, "widget", "in-progress", "branch: 'feat/x'"))).Report.Findings()
	for _, f := range findings {
		if f.Code == CodeChangeStateIncoherent {
			t.Fatalf("unexpected %s/%s on %+v", f.Code, f.Field, f.Entity)
		}
	}
}

// TestArchivedFinalRecordWithClaimStampHasNoFinding pins that a leftover claim
// stamp on a closed record is not a finding: nothing reads it.
func TestArchivedFinalRecordWithClaimStampHasNoFinding(t *testing.T) {
	const path = "docs/changes/archive/2026-08-01-0042-widget.md"
	findings := buildRecords(t, record(t, KindChange, LocationArchive, path,
		minimalChange(42, "widget", "done", "claimed_at: '2026-05-20T10:00:00Z'"))).Report.Findings()
	for _, f := range findings {
		if f.Field == "claimed_at" {
			t.Fatalf("unexpected %s/%s on %+v", f.Code, f.Field, f.Entity)
		}
	}
}

// TestArchivedExternalRecordHasNoFinding: a change closed outside docket has no
// PR, results file, or branch, and none of them is missing.
func TestArchivedExternalRecordHasNoFinding(t *testing.T) {
	const path = "docs/changes/archive/2026-08-01-0042-widget.md"
	if findings := buildRecords(t, record(t, KindChange, LocationArchive, path,
		minimalChange(42, "widget", "done", "deliverable: external"))).Report.Findings(); len(findings) != 0 {
		t.Fatalf("findings = %+v, want none", findings)
	}
}

// TestMemoryWireValues pins the exact wire spelling of every memory validation
// and decode code and of the memory record and entity kinds.
func TestMemoryWireValues(t *testing.T) {
	codes := map[string]string{
		CodeMemoryPromotionUnknown:     "memory-promotion-unknown",
		CodeMemorySlugInvalid:          "memory-slug-invalid",
		CodeMemoryFilenameMismatch:     "memory-filename-mismatch",
		CodeMemorySlugDuplicate:        "memory-slug-duplicate",
		CodeMemoryTopicInvalid:         "memory-topic-invalid",
		CodeMemoryPromotionDestination: "memory-promotion-destination-invalid",
		CodeMemoryReferenceDangling:    "memory-reference-dangling",
	}
	for got, want := range codes {
		if got != want {
			t.Errorf("code = %q, want %q", got, want)
		}
	}
	if len(codes) != 7 {
		t.Errorf("memory codes collapsed to %d distinct values, want 7", len(codes))
	}
	if got := string(KindMemory); got != "memory" {
		t.Errorf("KindMemory = %q, want %q", got, "memory")
	}
	if got := string(domain.EntityMemory); got != "memory" {
		t.Errorf("EntityMemory = %q, want %q", got, "memory")
	}
}
