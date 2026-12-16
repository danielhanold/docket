---
id: 166
slug: 'config-keys-may-be-renamed-behind-an-obsolete-tombstone'
title: 'Config keys may be renamed behind an obsolete tombstone'
status: 'Accepted'
date: '2026-12-16'
supersedes: []
reverses: []
relates_to: [129, 41]
change: 595
---

## Context

ADR-0129 Decision 9 says config keys, agent names and frontmatter fields are never renamed, because a renamed key would be silently ignored as unknown. Change 595 renames the learnings ledger to "docket memory" before two follow-up changes add more names. The owner prefers resetting names over pinning legacy ones when nothing depends on them, and leaving `learnings:` beside the new store name would keep a dead section name.

## Decision

Narrow ADR-0129 Decision 9 for config keys only. A config key MAY be renamed when the old key becomes a decode-only obsolete tombstone: a dispObsolete schema row plus a decodeLeaf case emitting CodeObsoleteSetting, whose warning names the new key, so the old key never silently disappears. The old value is dropped, not carried over; there is no migration code. Agent names and memory-file frontmatter fields stay unrenamed, as Decision 9 says.

First applied: `learnings.enabled` becomes `memory.enabled`, warning "`learnings.enabled` was renamed to `memory.enabled` and is ignored; docket memory is on unless you set `memory.enabled: false`". `learnings.cap` is tombstoned with no successor. The precedent shape is `finalize.skip_results_only_delta` / `reclaim.lease_ttl`.

## Consequences

A repo with `learnings.enabled: false` gets memory back on and is warned plainly. Each retired key costs one tombstone row kept indefinitely in Go. Tombstone literals cannot be sealed by the retired-vocabulary seal.

## Alternatives considered

Keep the old key pinned: rejected, it leaves a dead section name `learnings:` beside the new store name. Carry the old value through a migration: rejected as YAGNI; the metadata_branch migration precedent is not copied.
