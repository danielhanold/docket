package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danielhanold/docket/internal/app"
	"github.com/danielhanold/docket/internal/testsupport"
)

// runCLIStdin is runCLI with caller-supplied stdin, so a `--request -` command
// can be driven with an in-memory JSON body.
func runCLIStdin(t *testing.T, stdin string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errBuf bytes.Buffer
	code = Run(args, strings.NewReader(stdin), &out, &errBuf, devInfo(), hostFacts())
	return out.String(), errBuf.String(), code
}

// TestChangeCommandsRegistered is the registration assertion: `docket change`
// carries every settled authoring subcommand, each with a required --request
// flag and a --repo-dir flag, and the bare group reports a missing command.
func TestChangeCommandsRegistered(t *testing.T) {
	root := captureTree(t)
	for _, sub := range []string{"create", "groom", "block", "defer", "unblock", "revive", "kill", "complete", "close-external", "link-ticket"} {
		cmd, _, err := root.Find([]string{"change", sub})
		if err != nil || cmd == nil || cmd.Name() != sub {
			t.Fatalf("change %s not registered: cmd=%v err=%v", sub, cmd, err)
		}
		if cmd.Flags().Lookup("request") == nil {
			t.Errorf("change %s: missing --request flag", sub)
		}
		if cmd.Flags().Lookup("repo-dir") == nil {
			t.Errorf("change %s: missing --repo-dir flag", sub)
		}
	}
	// The group itself resolves to a command (not an unknown-command error).
	grp, _, err := root.Find([]string{"change"})
	if err != nil || grp == nil || grp.Name() != "change" {
		t.Fatalf("change group not registered: grp=%v err=%v", grp, err)
	}
}

// TestChangeRequestFlagRequired proves the --request flag is required: omitting
// it fails as an argument error (exit 2) that names the flag, before any
// operation runs.
func TestChangeRequestFlagRequired(t *testing.T) {
	_, errS, code := runCLI(t, "change", "create")
	if code != 2 || !strings.Contains(errS, "request") {
		t.Fatalf("err=%q code=%d", errS, code)
	}
}

// TestChangeCreateUnknownFieldRejected proves --request decodes with
// DisallowUnknownFields: an unknown JSON field is invalid input, exit 2, one
// document, and no engine is reached.
func TestChangeCreateUnknownFieldRejected(t *testing.T) {
	out, errS, code := runCLIStdin(t, `{"title":"x","bogus_field":1}`, "change", "create", "--request", "-", "--json")
	if code != 2 || errS != "" {
		t.Fatalf("out=%q err=%q code=%d", out, errS, code)
	}
	if !strings.Contains(out, `"result":"invalid-input"`) {
		t.Fatalf("stdout=%q", out)
	}
	if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
		t.Fatalf("must be one newline-terminated document, got %q", out)
	}
}

// TestChangeCommandsReachOperation is the wiring assertion for all five
// commands: a well-formed (if semantically empty) JSON request read from stdin
// decodes into the operation's own request struct and is handed to that
// operation, which returns exactly one protocol-v1 document naming it. A `{}`
// body fails each operation's up-front request-shape validation, so this reaches
// the operation without needing a live repository.
func TestChangeCommandsReachOperation(t *testing.T) {
	cases := []struct{ sub, op string }{
		{"create", "change.create"},
		{"groom", "change.groom"},
		{"block", "change.block"},
		{"defer", "change.defer"},
		{"unblock", "change.unblock"},
		{"revive", "change.revive"},
		{"kill", "change.kill"},
		{"complete", "change.complete"},
		{"close-external", "change.close-external"},
		{"link-ticket", "change.link-ticket"},
	}
	for _, c := range cases {
		out, errS, code := runCLIStdin(t, `{}`, "change", c.sub, "--request", "-", "--repo-dir", testsupport.TempDir(t), "--json")
		if errS != "" {
			t.Fatalf("%s: unexpected stderr %q (code=%d)", c.sub, errS, code)
		}
		if !strings.Contains(out, `"operation":"`+c.op+`"`) {
			t.Fatalf("%s: document did not name the operation: %q", c.sub, out)
		}
		if !strings.Contains(out, `"protocol_version":1`) {
			t.Fatalf("%s: missing protocol version: %q", c.sub, out)
		}
		if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
			t.Fatalf("%s: must be exactly one newline-terminated document, got %q", c.sub, out)
		}
	}
}

// TestChangeCloseExternalWithoutGitHubCLI: a missing gh is the operation's to
// report as a PR it could not read, so the command must not fail up front.
func TestChangeCloseExternalWithoutGitHubCLI(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not on PATH")
	}
	bin := testsupport.TempDir(t)
	if err := os.Symlink(git, filepath.Join(bin, "git")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	if _, err := exec.LookPath("gh"); err == nil {
		t.Fatal("gh is still on PATH")
	}
	out, errS, code := runCLIStdin(t, `{}`, "change", "close-external", "--request", "-", "--repo-dir", testsupport.TempDir(t), "--json")
	if errS != "" || code != 2 {
		t.Fatalf("out=%q err=%q code=%d", out, errS, code)
	}
	for _, want := range []string{`"operation":"change.close-external"`, `"result":"invalid-input"`, `"code":"invalid-change_id"`} {
		if !strings.Contains(out, want) {
			t.Errorf("document lacks %s: %s", want, out)
		}
	}
}

// TestChangeRequestFromFile proves the --request path form reads a JSON file
// (not only stdin) and reaches the operation.
func TestChangeRequestFromFile(t *testing.T) {
	dir := testsupport.TempDir(t)
	reqPath := filepath.Join(dir, "req.json")
	if err := os.WriteFile(reqPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out, errS, code := runCLI(t, "change", "create", "--request", reqPath, "--repo-dir", testsupport.TempDir(t), "--json")
	if errS != "" {
		t.Fatalf("out=%q err=%q code=%d", out, errS, code)
	}
	if !strings.Contains(out, `"operation":"change.create"`) {
		t.Fatalf("stdout=%q", out)
	}
}

// TestChangeRequestFileMissing proves an unreadable --request path is an
// argument error (exit 2) rather than a panic or a half-formed document.
func TestChangeRequestFileMissing(t *testing.T) {
	_, errS, code := runCLI(t, "change", "create", "--request", filepath.Join(testsupport.TempDir(t), "nope.json"))
	if code != 2 {
		t.Fatalf("err=%q code=%d", errS, code)
	}
	if !strings.Contains(errS, "request") {
		t.Fatalf("err=%q", errS)
	}
}

// TestChangeCommandsAssetIndependent guards the install.go registration: each
// change command must be in the asset-independent set (they read the repository,
// never installed assets), so they are not refused on a machine with no
// installation.
func TestChangeCommandsAssetIndependent(t *testing.T) {
	for _, key := range []string{"change", "change create", "change groom", "change block", "change defer", "change unblock", "change revive", "change kill", "change complete", "change close-external", "change link-ticket", "change claim", "change reconcile"} {
		if !assetIndependent[key] {
			t.Errorf("%q is not registered asset-independent", key)
		}
	}
}

// TestChangeClaimCommandsRegistered proves claim is wired as a change
// subcommand carrying the scalar --id/--revision flags (no --request: it
// carries no authored Markdown).
func TestChangeClaimCommandsRegistered(t *testing.T) {
	root := captureTree(t)
	for _, sub := range []string{"claim"} {
		cmd, _, err := root.Find([]string{"change", sub})
		if err != nil || cmd == nil || cmd.Name() != sub {
			t.Fatalf("change %s not registered: cmd=%v err=%v", sub, cmd, err)
		}
		if cmd.Flags().Lookup("id") == nil {
			t.Errorf("change %s: missing --id flag", sub)
		}
		if cmd.Flags().Lookup("revision") == nil {
			t.Errorf("change %s: missing --revision flag", sub)
		}
	}
}

// TestChangeClaimRunContextFlag: claim registers the optional --run-context
// flag.
func TestChangeClaimRunContextFlag(t *testing.T) {
	root := captureTree(t)
	claimCmd, _, err := root.Find([]string{"change", "claim"})
	if err != nil {
		t.Fatalf("find claim: %v", err)
	}
	if claimCmd.Flags().Lookup("run-context") == nil {
		t.Fatalf("change claim must register --run-context")
	}
}

// TestChangeRefreshClaimRetired pins the deletion of change.refresh-claim
// (change 0360): no command, no catalog entry, no schema binding — while
// change.claim stays, so the catalog probe is not vacuous. The lease is stamped
// only by claim, reconcile, and resume-halted.
func TestChangeRefreshClaimRetired(t *testing.T) {
	root := productionRootForTest(t)
	if c, _, err := root.Find([]string{"change", "refresh-claim"}); err == nil && c != nil && c.Name() == "refresh-claim" {
		t.Fatal("change refresh-claim is still registered")
	}
	entries, err := collectCapabilities(root)
	if err != nil {
		t.Fatalf("collectCapabilities: %v", err)
	}
	if _, ok := entryByID(entries, "change.refresh-claim"); ok {
		t.Fatal("catalog still lists change.refresh-claim")
	}
	if _, ok := entryByID(entries, "change.claim"); !ok {
		t.Fatal("non-vacuity: change.claim missing from catalog")
	}
	if _, ok, _ := app.SchemaFor("change.refresh-claim", []string{"write"}); ok {
		t.Fatal("schema registry still binds change.refresh-claim")
	}
	if _, ok, _ := app.SchemaFor("change.claim", []string{"write"}); !ok {
		t.Fatal("non-vacuity: schema registry lost change.claim")
	}
	if _, _, code := runCLI(t, "change", "refresh-claim", "--id", "1", "--revision", "x", "--json"); code != 2 {
		t.Fatalf("change refresh-claim exit = %d, want 2 (unknown command)", code)
	}
}

// TestChangeReclaimRetired pins the deletion of change.reclaim: no command, no
// catalog entry, no schema binding — while change.claim stays, so the catalog
// probe is not vacuous. Stranded-run recovery is resume by id.
func TestChangeReclaimRetired(t *testing.T) {
	root := productionRootForTest(t)
	if c, _, err := root.Find([]string{"change", "reclaim"}); err == nil && c != nil && c.Name() == "reclaim" {
		t.Fatal("change reclaim is still registered")
	}
	entries, err := collectCapabilities(root)
	if err != nil {
		t.Fatalf("collectCapabilities: %v", err)
	}
	if _, ok := entryByID(entries, "change.reclaim"); ok {
		t.Fatal("catalog still lists change.reclaim")
	}
	if _, ok := entryByID(entries, "change.claim"); !ok {
		t.Fatal("non-vacuity: change.claim missing from catalog")
	}
	if _, ok, _ := app.SchemaFor("change.reclaim", []string{"write"}); ok {
		t.Fatal("schema registry still binds change.reclaim")
	}
	if _, ok, _ := app.SchemaFor("change.claim", []string{"write"}); !ok {
		t.Fatal("non-vacuity: schema registry lost change.claim")
	}
	if _, _, code := runCLI(t, "change", "reclaim", "--id", "1", "--revision", "x", "--json"); code != 2 {
		t.Fatalf("change reclaim exit = %d, want 2 (unknown command)", code)
	}
}

// TestChangeReconcileRegistered proves reconcile is wired as a change subcommand
// carrying the scalar --input request-file flag (authored Markdown rides in the
// JSON body, never shell-escaped flags).
func TestChangeReconcileRegistered(t *testing.T) {
	root := captureTree(t)
	cmd, _, err := root.Find([]string{"change", "reconcile"})
	if err != nil || cmd == nil || cmd.Name() != "reconcile" {
		t.Fatalf("change reconcile not registered: cmd=%v err=%v", cmd, err)
	}
	if cmd.Flags().Lookup("input") == nil {
		t.Errorf("change reconcile: missing --input flag")
	}
	if cmd.Flags().Lookup("repo-dir") == nil {
		t.Errorf("change reconcile: missing --repo-dir flag")
	}
}

// TestChangeReconcileInputFlagRequired proves --input is required: omitting it is
// an argument error (exit 2) that names the flag, before any operation runs.
func TestChangeReconcileInputFlagRequired(t *testing.T) {
	_, errS, code := runCLI(t, "change", "reconcile")
	if code != 2 || !strings.Contains(errS, "input") {
		t.Fatalf("err=%q code=%d", errS, code)
	}
}

// TestChangeReconcileReachesOperation proves reconcile decodes its --input body
// and reaches the operation, which returns exactly one protocol-v1 document
// naming it. A `{}` body fails the up-front shape validation (missing revision /
// log entry), so this reaches the operation without a live repository.
func TestChangeReconcileReachesOperation(t *testing.T) {
	out, errS, code := runCLIStdin(t, `{}`, "change", "reconcile", "--input", "-", "--repo-dir", testsupport.TempDir(t), "--json")
	if errS != "" {
		t.Fatalf("unexpected stderr %q (code=%d)", errS, code)
	}
	if !strings.Contains(out, `"operation":"change.reconcile"`) {
		t.Fatalf("document did not name the operation: %q", out)
	}
	if !strings.Contains(out, `"protocol_version":1`) {
		t.Fatalf("missing protocol version: %q", out)
	}
	if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
		t.Fatalf("must be exactly one newline-terminated document, got %q", out)
	}
}

// TestChangeReconcileUnknownFieldRejected proves --input decodes with
// DisallowUnknownFields: an unknown JSON field is invalid input, exit 2.
func TestChangeReconcileUnknownFieldRejected(t *testing.T) {
	_, errS, code := runCLIStdin(t, `{"id":1,"nope":true}`, "change", "reconcile", "--input", "-", "--json")
	if code != 2 || errS != "" {
		t.Fatalf("err=%q code=%d", errS, code)
	}
}

// TestInputDecodeErrorNamesInputFlag proves a malformed --input body's error
// names the flag the caller actually passed, never --request. The message
// rides the JSON result document on stdout (--json mode), which is why the
// assertion reads stdout rather than stderr.
func TestInputDecodeErrorNamesInputFlag(t *testing.T) {
	out, _, code := runCLIStdin(t, `{not json`, "change", "reconcile", "--input", "-", "--json")
	if code != 2 {
		t.Fatalf("exit = %d, want 2 (stdout %q)", code, out)
	}
	if !strings.Contains(out, "--input") || strings.Contains(out, "--request") {
		t.Errorf("decode error must name --input and not --request: %q", out)
	}
}

// TestUnknownFieldErrorListsAcceptedKeys proves an unknown-field refusal
// teaches the caller the real key set instead of only naming the bad key.
func TestUnknownFieldErrorListsAcceptedKeys(t *testing.T) {
	out, _, code := runCLIStdin(t, `{"change_id":1}`, "change", "reconcile", "--input", "-", "--json")
	if code != 2 {
		t.Fatalf("exit = %d, want 2 (stdout %q)", code, out)
	}
	for _, key := range []string{"id", "revision", "sections", "spec_sections", "relations", "reconcile_log_entry"} {
		if !strings.Contains(out, key) {
			t.Errorf("unknown-field error must list accepted key %q: %q", key, out)
		}
	}
}

// TestChangeClaimFlagsRequired proves --id and --revision are required: omitting
// them is an argument error (exit 2) before any operation runs.
func TestChangeClaimFlagsRequired(t *testing.T) {
	_, errS, code := runCLI(t, "change", "claim")
	if code != 2 || (!strings.Contains(errS, "id") && !strings.Contains(errS, "revision")) {
		t.Fatalf("err=%q code=%d", errS, code)
	}
}

// TestChangeClaimCommandsReachOperation proves the claim command decodes its
// flags and reach the operation, which returns exactly one protocol-v1 document
// naming it. A bare tempdir is no docket repo, so the operation fails past its
// shape check — but only after naming itself.
func TestChangeClaimCommandsReachOperation(t *testing.T) {
	cases := []struct{ sub, op string }{
		{"claim", "change.claim"},
	}
	for _, c := range cases {
		out, errS, code := runCLI(t, "change", c.sub,
			"--id", "7", "--revision", "1234123412341234123412341234123412341234",
			"--repo-dir", testsupport.TempDir(t), "--json")
		_ = code
		if errS != "" {
			t.Fatalf("%s: unexpected stderr %q", c.sub, errS)
		}
		if !strings.Contains(out, `"operation":"`+c.op+`"`) {
			t.Fatalf("%s: document did not name the operation: %q", c.sub, out)
		}
		if !strings.Contains(out, `"protocol_version":1`) {
			t.Fatalf("%s: missing protocol version: %q", c.sub, out)
		}
		if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
			t.Fatalf("%s: must be exactly one newline-terminated document, got %q", c.sub, out)
		}
	}
}

// TestChangeAttachCommandsRegistered proves attach-plan and attach-results are
// wired as change subcommands carrying one shared flag set: the scalar
// --id/--revision/--path plus the --markdown body file (both artifacts are
// written on the metadata branch) and no --commit (the feature head is never
// part of an attach).
func TestChangeAttachCommandsRegistered(t *testing.T) {
	root := captureTree(t)
	cases := []struct {
		sub     string
		flags   []string
		without []string
	}{
		{"attach-plan", []string{"id", "revision", "path", "markdown", "repo-dir"}, []string{"commit"}},
		{"attach-results", []string{"id", "revision", "path", "markdown", "repo-dir"}, []string{"commit"}},
	}
	for _, c := range cases {
		cmd, _, err := root.Find([]string{"change", c.sub})
		if err != nil || cmd == nil || cmd.Name() != c.sub {
			t.Fatalf("change %s not registered: cmd=%v err=%v", c.sub, cmd, err)
		}
		for _, flag := range c.flags {
			if cmd.Flags().Lookup(flag) == nil {
				t.Errorf("change %s: missing --%s flag", c.sub, flag)
			}
		}
		for _, flag := range c.without {
			if cmd.Flags().Lookup(flag) != nil {
				t.Errorf("change %s: unexpected --%s flag", c.sub, flag)
			}
		}
		if !assetIndependent["change "+c.sub] {
			t.Errorf("change %s is not registered asset-independent", c.sub)
		}
	}
}

// TestChangeMarkImplementedRegistered proves mark-implemented is wired as a
// change subcommand carrying its scalar identities plus the --evidence file flag,
// and is registered asset-independent.
func TestChangeMarkImplementedRegistered(t *testing.T) {
	root := captureTree(t)
	cmd, _, err := root.Find([]string{"change", "mark-implemented"})
	if err != nil || cmd == nil || cmd.Name() != "mark-implemented" {
		t.Fatalf("change mark-implemented not registered: cmd=%v err=%v", cmd, err)
	}
	for _, flag := range []string{"id", "revision", "head", "pr", "evidence", "repo-dir"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("change mark-implemented: missing --%s flag", flag)
		}
	}
	if !assetIndependent["change mark-implemented"] {
		t.Errorf("change mark-implemented is not registered asset-independent")
	}
}

// TestChangeMarkImplementedFlagsRequired proves the identity/evidence flags are
// required: omitting them is an argument error (exit 2) before any operation runs.
func TestChangeMarkImplementedFlagsRequired(t *testing.T) {
	_, errS, code := runCLI(t, "change", "mark-implemented")
	if code != 2 || errS == "" {
		t.Fatalf("err=%q code=%d, want a required-flag argument error", errS, code)
	}
}

// TestChangeMarkImplementedReachesOperation proves the command decodes its flags
// and evidence file and reaches the operation, which returns exactly one
// protocol-v1 document naming it. A prose-only evidence file does not verify,
// which is still one well-formed document that names change.mark-implemented.
func TestChangeMarkImplementedReachesOperation(t *testing.T) {
	dir := testsupport.TempDir(t)
	evFile := filepath.Join(dir, "evidence.md")
	if err := os.WriteFile(evFile, []byte("# just prose, no block\n"), 0o644); err != nil {
		t.Fatalf("seed evidence: %v", err)
	}
	out, errS, _ := runCLI(t, "change", "mark-implemented",
		"--id", "7",
		"--revision", "1234123412341234123412341234123412341234",
		"--head", "1111111111111111111111111111111111111111",
		"--pr", "github.com/acme/widget#42",
		"--evidence", evFile,
		"--repo-dir", dir, "--json")
	if errS != "" {
		t.Fatalf("unexpected stderr %q", errS)
	}
	if !strings.Contains(out, `"operation":"change.mark-implemented"`) {
		t.Fatalf("document did not name the operation: %q", out)
	}
	if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
		t.Fatalf("must be exactly one newline-terminated document, got %q", out)
	}
}

// TestChangeAttachFlagsRequired proves the scalar flags and the artifact body
// are required on both attach verbs: omitting them is an argument error (exit 2)
// before any operation runs.
func TestChangeAttachFlagsRequired(t *testing.T) {
	for _, c := range []struct{ sub, path string }{
		{"attach-plan", "docs/superpowers/plans/x.md"},
		{"attach-results", "docs/results/x-results.md"},
	} {
		_, errS, code := runCLI(t, "change", c.sub)
		if code != 2 || errS == "" {
			t.Fatalf("%s: err=%q code=%d, want a required-flag argument error", c.sub, errS, code)
		}
		// The artifact body is required: every scalar present but no --markdown.
		_, errS, code = runCLI(t, "change", c.sub, "--id", "7",
			"--revision", "1234123412341234123412341234123412341234", "--path", c.path)
		if code != 2 || !strings.Contains(errS, "markdown") {
			t.Fatalf("%s: err=%q code=%d, want a required --markdown argument error", c.sub, errS, code)
		}
	}
}

// TestChangeAttachUnreadableMarkdownNamesFlag proves an unreadable artifact body
// is reported against the flag the caller passed (--markdown), never another
// command's flag name from the shared raw-file reader.
func TestChangeAttachUnreadableMarkdownNamesFlag(t *testing.T) {
	missing := filepath.Join(testsupport.TempDir(t), "absent.md")
	for _, sub := range []string{"attach-plan", "attach-results"} {
		_, errS, code := runCLI(t, "change", sub, "--id", "7",
			"--revision", "1234123412341234123412341234123412341234",
			"--path", "docs/x.md", "--markdown", missing)
		if code == 0 || !strings.Contains(errS, "reading --markdown") || strings.Contains(errS, "--record") {
			t.Fatalf("%s: err=%q code=%d, want a read error naming --markdown", sub, errS, code)
		}
	}
}

// TestChangeAttachCommandsReachOperation proves both attach commands decode their
// flags and reach the operation, which returns exactly one protocol-v1 document
// naming it. A bare tempdir is no docket repo, so the operation fails past its
// shape check — but only after naming itself.
func TestChangeAttachCommandsReachOperation(t *testing.T) {
	dir := testsupport.TempDir(t)
	planFile := filepath.Join(dir, "plan.md")
	if err := os.WriteFile(planFile, []byte("# Plan\n\n## Task 1\n\nDo it.\n"), 0o644); err != nil {
		t.Fatalf("seed plan: %v", err)
	}
	resultsFile := filepath.Join(dir, "results.md")
	if err := os.WriteFile(resultsFile, []byte("# Widget — Results\n\n## Outcome\n\nDelivered.\n"), 0o644); err != nil {
		t.Fatalf("seed results: %v", err)
	}
	cases := []struct {
		sub, op string
		args    []string
	}{
		{"attach-plan", "change.attach-plan", []string{"--path", "docs/superpowers/plans/x.md", "--markdown", planFile}},
		{"attach-results", "change.attach-results", []string{"--path", "docs/results/x-results.md", "--markdown", resultsFile}},
	}
	for _, c := range cases {
		args := append([]string{"change", c.sub, "--id", "7", "--revision", "1234123412341234123412341234123412341234"}, c.args...)
		args = append(args, "--repo-dir", testsupport.TempDir(t), "--json")
		out, errS, _ := runCLI(t, args...)
		if errS != "" {
			t.Fatalf("%s: unexpected stderr %q", c.sub, errS)
		}
		if !strings.Contains(out, `"operation":"`+c.op+`"`) {
			t.Fatalf("%s: document did not name the operation: %q", c.sub, out)
		}
		if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
			t.Fatalf("%s: must be exactly one newline-terminated document, got %q", c.sub, out)
		}
	}
}

// --- change halt / resume-halted -------------------------------------------

// TestChangeHaltRegistered proves `change halt` is wired with the scalar identity
// flags plus the --input request-file flag (the authored report rides in the
// file, never shell-escaped flags), and is asset-independent.
func TestChangeHaltRegistered(t *testing.T) {
	root := captureTree(t)
	cmd, _, err := root.Find([]string{"change", "halt"})
	if err != nil || cmd == nil || cmd.Name() != "halt" {
		t.Fatalf("change halt not registered: cmd=%v err=%v", cmd, err)
	}
	for _, flag := range []string{"id", "revision", "input", "repo-dir"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("change halt: missing --%s flag", flag)
		}
	}
	if !assetIndependent["change halt"] {
		t.Errorf("%q is not registered asset-independent", "change halt")
	}
}

// TestChangeHaltReachesOperation proves halt decodes its --input body and reaches
// the operation, which returns exactly one protocol-v1 document naming it. An
// empty report fails the up-front shape check, reaching the operation without a
// live repository.
func TestChangeHaltReachesOperation(t *testing.T) {
	out, errS, _ := runCLIStdin(t, `{}`, "change", "halt",
		"--id", "3", "--revision", "1234123412341234123412341234123412341234", "--input", "-", "--repo-dir", testsupport.TempDir(t), "--json")
	if errS != "" {
		t.Fatalf("unexpected stderr %q", errS)
	}
	if !strings.Contains(out, `"operation":"change.halt"`) {
		t.Fatalf("document did not name the operation: %q", out)
	}
	if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
		t.Fatalf("must be exactly one newline-terminated document, got %q", out)
	}
}

// TestChangeHaltRejectsStructuralReport proves the end-to-end diagnostic: a
// report body carrying its own structural "## " heading is refused as
// invalid-input with the invalid-section-markdown finding on field "report",
// before any repository work (the repo-dir is an empty temp dir), and the
// document never echoes the authored report bytes (change 0354).
func TestChangeHaltRejectsStructuralReport(t *testing.T) {
	out, errS, _ := runCLIStdin(t, `{"report":"## Run halted\n\nzz-authored-marker-zz\n"}`, "change", "halt",
		"--id", "3", "--revision", "1234123412341234123412341234123412341234",
		"--input", "-", "--repo-dir", testsupport.TempDir(t), "--json")
	if errS != "" {
		t.Fatalf("unexpected stderr %q", errS)
	}
	for _, want := range []string{`"result":"invalid-input"`, `"code":"invalid-section-markdown"`, `"field":"report"`} {
		if !strings.Contains(out, want) {
			t.Errorf("document missing %s: %q", want, out)
		}
	}
	if strings.Contains(out, "zz-authored-marker-zz") {
		t.Errorf("document echoes the authored report: %q", out)
	}
}

// TestChangeResumeHaltedRegistered proves `change resume-halted` is wired with the
// scalar identity flags and the --acknowledge-quiescent gate flag, and is
// asset-independent.
func TestChangeResumeHaltedRegistered(t *testing.T) {
	root := captureTree(t)
	cmd, _, err := root.Find([]string{"change", "resume-halted"})
	if err != nil || cmd == nil || cmd.Name() != "resume-halted" {
		t.Fatalf("change resume-halted not registered: cmd=%v err=%v", cmd, err)
	}
	for _, flag := range []string{"id", "revision", "acknowledge-quiescent", "repo-dir"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("change resume-halted: missing --%s flag", flag)
		}
	}
	if !assetIndependent["change resume-halted"] {
		t.Errorf("%q is not registered asset-independent", "change resume-halted")
	}
}

// TestChangeResumeHaltedReachesOperation proves resume-halted decodes its flags
// and reaches the operation. Without --acknowledge-quiescent the operation
// refuses before any effect, naming itself in one protocol-v1 document — so no
// live repository is consulted.
func TestChangeResumeHaltedReachesOperation(t *testing.T) {
	out, errS, _ := runCLI(t, "change", "resume-halted",
		"--id", "3", "--revision", "1234123412341234123412341234123412341234", "--repo-dir", testsupport.TempDir(t), "--json")
	if errS != "" {
		t.Fatalf("unexpected stderr %q", errS)
	}
	if !strings.Contains(out, `"operation":"change.resume-halted"`) {
		t.Fatalf("document did not name the operation: %q", out)
	}
	if !strings.Contains(out, `"reason":"quiescence-not-acknowledged"`) {
		t.Fatalf("resume without acknowledgement should refuse: %q", out)
	}
	if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
		t.Fatalf("must be exactly one newline-terminated document, got %q", out)
	}
}

// TestChangeRelinkRetiresRepairIdentity is the ADR-0129 row 70 hard cut: the
// catalog lists change.relink and no longer lists change.repair-identity, and the
// old verb is not a registered subcommand.
func TestChangeRelinkRetiresRepairIdentity(t *testing.T) {
	out, errS, code := runCLI(t, "capabilities", "--json")
	if code != 0 {
		t.Fatalf("capabilities exited %d: %s", code, errS)
	}
	if !strings.Contains(out, `"id":"change.relink"`) {
		t.Errorf("capability catalog lacks change.relink")
	}
	if strings.Contains(out, "repair-identity") {
		t.Errorf("capability catalog still names the retired repair-identity")
	}
	root := captureTree(t)
	if cmd, _, err := root.Find([]string{"change", "repair-identity"}); err == nil && cmd != nil && cmd.Name() == "repair-identity" {
		t.Errorf("change repair-identity is still a registered subcommand")
	}
}

// TestChangeRelinkRegistered proves relink is wired as a change
// subcommand carrying its scalar identity, revision pin, and the two mode/evidence
// flag sets (no --request: the op writes one frontmatter field, not authored
// Markdown), and is registered asset-independent.
func TestChangeRelinkRegistered(t *testing.T) {
	root := captureTree(t)
	cmd, _, err := root.Find([]string{"change", "relink"})
	if err != nil || cmd == nil || cmd.Name() != "relink" {
		t.Fatalf("change relink not registered: cmd=%v err=%v", cmd, err)
	}
	for _, flag := range []string{"id", "expect-revision", "adopt-pr-head", "expect-pr", "expect-head", "adopt-pr", "expect-branch", "repo-dir"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("change relink: missing --%s flag", flag)
		}
	}
	if !assetIndependent["change relink"] {
		t.Errorf("change relink is not registered asset-independent")
	}
}

// TestChangeRelinkFlagsRequired proves --id and --expect-revision are
// required: omitting them is an argument error (exit 2) before any operation runs.
func TestChangeRelinkFlagsRequired(t *testing.T) {
	_, errS, code := runCLI(t, "change", "relink")
	if code != 2 || (!strings.Contains(errS, "id") && !strings.Contains(errS, "expect-revision")) {
		t.Fatalf("err=%q code=%d, want a required-flag argument error", errS, code)
	}
}

// TestChangeRelinkReachesOperation proves the command decodes its flags
// and reaches the operation, which owns the mode/evidence validation: a request
// naming neither mode is refused as invalid-request in exactly one protocol-v1
// document naming the operation, before any repository is touched.
func TestChangeRelinkReachesOperation(t *testing.T) {
	out, errS, code := runCLI(t, "change", "relink",
		"--id", "3", "--expect-revision", "1234123412341234123412341234123412341234",
		"--repo-dir", testsupport.TempDir(t), "--json")
	if errS != "" {
		t.Fatalf("unexpected stderr %q (code=%d)", errS, code)
	}
	if !strings.Contains(out, `"operation":"change.relink"`) {
		t.Fatalf("document did not name the operation: %q", out)
	}
	if !strings.Contains(out, `"reason":"invalid-request"`) {
		t.Fatalf("neither-mode request was not refused as invalid-request: %q", out)
	}
	if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
		t.Fatalf("must be exactly one newline-terminated document, got %q", out)
	}
}

// TestChangeClaimSelectionFlagReachesRequest proves `change claim --selection`
// is copied into the request handed to the claim operation. Without it every
// claim records an unknown selection and every loop halt reads as unknown.
func TestChangeClaimSelectionFlagReachesRequest(t *testing.T) {
	old := changeClaimRunner
	t.Cleanup(func() { changeClaimRunner = old })
	var got app.ChangeClaimRequest
	called := false
	changeClaimRunner = func(ctx context.Context, deps app.PlanningDeps, repoDir string, req app.ChangeClaimRequest) app.ChangeClaimResult {
		called = true
		got = req
		return old(ctx, deps, repoDir, app.ChangeClaimRequest{})
	}
	_, errS, _ := runCLI(t, "change", "claim",
		"--id", "7", "--revision", "1234123412341234123412341234123412341234",
		"--selection", "queue",
		"--repo-dir", testsupport.TempDir(t), "--json")
	if errS != "" {
		t.Fatalf("unexpected stderr %q", errS)
	}
	if !called {
		t.Fatalf("change claim never reached the claim operation")
	}
	if got.Selection != app.ClaimSelectionQueue {
		t.Fatalf("request Selection = %q, want %q", got.Selection, app.ClaimSelectionQueue)
	}
	if got.ID != 7 {
		t.Fatalf("request ID = %d, want 7", got.ID)
	}
}
