## Agent skills

### Issue tracker

Issues and specs are tracked as Markdown files under `.scratch/`. See `docs/agents/issue-tracker.md`.

### Triage labels

Use the five default triage labels. See `docs/agents/triage-labels.md`.

### Domain docs

This repo uses a single-context layout. See `docs/agents/domain.md`.

### Verification

Run and debug unit tests, local integration checks and cross-builds yourself.
Use the issue's acceptance criteria to decide when to stop. Reuse passing
results until a relevant change or new evidence invalidates them. If a failure
repeats without new information, stop that retry and change the diagnosis.
Record evidence and the next unfinished step in the issue before handoff.
Review progress with the user at milestones. Do not request per-test signoff.
Keep working on independent tasks while Windows verification is pending.
Batch VirtualBox-only checks into one host run via the shared folder. If the
user must launch it, provide one command that records the results for you.
Diagnose failures from those results before requesting a targeted rerun.
Track unverified host behavior explicitly. See `docs/agents/development.md`.
