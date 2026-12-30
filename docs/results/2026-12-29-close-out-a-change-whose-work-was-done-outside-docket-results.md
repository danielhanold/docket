<!-- docket:backlink:start (generated — do not hand-edit) -->
> ↩ **[Change 0606 — Close out a change whose work was done outside docket](../changes/active/0606-close-out-a-change-whose-work-was-done-outside-docket.md)**
<!-- docket:backlink:end -->

# Close out a change whose work was done outside docket — Results

**Human action:** Assessment pending; the build is green and review is next.

## Outcome

A person can now have a `proposed` change closed as `done` when its work was finished outside docket, through `docket change close-external`. Docket reads the outside PR once, closes without asking when it can prove enough, and otherwise returns a warning a person must answer.

## Verification performed

- The whole test suite passed on the built code. The run printed only screening notes about slow files under parallel load, which need no action.

## Known issues and follow-ups

### The ticket-update skill does not list this ending

After an outside close, a person can ask for a ticket update, but the ticket skill's list of updates without a workflow event does not name this case. Confirmed by reading the skill; to be handled with the review findings.
