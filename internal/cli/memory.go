package cli

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/danielhanold/docket/internal/app"
)

// This file is the `docket memory` command family: thin adapters that read a
// closed JSON request from a file or stdin and hand it to the matching
// internal/app memory operation over the real Git-backed seams,
// letting the presenter own the outcome. It reuses the shared request-file and
// dependency plumbing (changeSubcommand and newPlanningDeps in change.go,
// declareJSONFile in jsonfile.go) — the request-file conventions are identical
// across the whole planning command surface. Every policy question — slug shape, duplicate
// detection, the memory.enabled check — belongs to internal/app, so no body
// here branches on request content.

// newMemoryCommand builds the `memory` command group. setResult is the
// closure that hands a computed operation result back to Run's single
// presentation point, mirroring newChangeCommand.
func newMemoryCommand(setResult func(app.OperationResult)) *cobra.Command {
	memoryCmd := &cobra.Command{
		Use:   "memory",
		Short: "Record and update docket memories",
		// A command group resolves its subcommand before Args runs, so anything
		// reaching here named no subcommand; NoArgs names an offending token and
		// the bare `docket memory` falls through to RunE's missing-command error.
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return errors.New("missing command")
		},
	}

	record := changeSubcommand("memory", "record",
		"Record a new memory from a JSON request",
		func(c *cobra.Command, deps app.PlanningDeps, repoDir string, req app.MemoryRecordRequest) {
			setResult(app.MemoryRecordOp(c.Context(), deps, repoDir, req))
		}, EffectMetadataWrite)

	update := changeSubcommand("memory", "update",
		"Update an existing memory from a JSON request",
		func(c *cobra.Command, deps app.PlanningDeps, repoDir string, req app.MemoryUpdateRequest) {
			setResult(app.MemoryUpdate(c.Context(), deps, repoDir, req))
		}, EffectMetadataWrite)

	memoryCmd.AddCommand(record, update)
	return memoryCmd
}
