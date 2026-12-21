---
name: task-delivery
description: Shared workflow for requested development and explicit undo through verified integration and deployment. Apply the owner's delivery instructions first.
---

# Task delivery

## Scope and ownership

Sean's personal task-delivery skill selects his integration route and overrides
the shared PR/MR steps below. Use the owner's instructions and project rules
to determine authority, checks and requested stops. Before acting, identify the
first step that would cross a review or deployment boundary. Ask only for a
genuine unresolved decision or missing authority.

Inspect status, index, in-progress operations and affected paths. Preserve
unrelated edits, untracked and ignored files, credentials, local databases
and other valuable state. Keep routine local maintenance (including mechanical
syncs), read-only work and tasks without repo changes free of unnecessary
branches, publication and deployment.

For independent development, use one isolated task worktree, managed by T3
where available. Start from the current remote default branch unless a
different base is required. Without a remote use the local default. Reuse the
task branch and worktree for follow-ups when suitable. Keep other checkouts
stable. Do not create duplicate branches or worktrees.

Use existing host metadata. Add a coordination record only when concurrency or
runtime resources need one; a routine edit needs no new tracking system. Report
the path when it changes or is needed to open the editor/preview. Do not move
uncommitted work or copy another checkout's secrets/runtime state. An unborn
repository needs an authorized initial commit before normal worktrees.

One editing agent owns a worktree at a time. Reviewers are read-only on a settled
diff; pause its writer before review or handoff. Give delegated workers the exact
path, branch, base, scope and required checks; require them to verify their target.
Bind review evidence to the candidate commit or recorded working diff. If source
changes during review, pause the review and explicitly invalidate the affected
findings, captures and checks; restart that review on the settled replacement.
For overlapping tasks or shared runtime resources, read
[concurrent task coordination](references/concurrent-tasks.md).

## Choose proportionate verification

Define checks by changed behavior and failure impact, not file count or a fixed
ritual. Honor required repository checks and CI; these defaults do not weaken them.

- Prose, skill or configuration guidance with no runtime change: review accuracy,
  links, format and consistency. Do not run unrelated application suites.
- Isolated behavior changes: exercise the changed path and meaningful failure cases;
  use focused existing tests and add regression coverage when it proves useful behavior.
- Authentication, permissions, payments, data integrity, concurrency and shared
  infrastructure: include affected integration boundaries and required broader suites.
  Use browser checks for changed critical user journeys, not every internal edit.

For small projects, default to the happy path and consequential failures at the
observable contract, not a test for every private method. Avoid overlapping coverage
across layers unless each protects a distinct risk. Prefer representative boundary
cases to combinatorial permutations; reserve exhaustive coverage for justified
security, permissions, payments, data-integrity risks or complex invariants. For real
bugs, reproduce the failure before the fix and verify it afterward when feasible;
add regression coverage where it meaningfully protects against recurrence.

New tests, harnesses and mocks should resolve concrete uncertainty that affects an
implementation or acceptance decision. Keep fixtures and mocks proportionate; rethink
the design or test approach when scaffolding dwarfs the change. After repeated cycles
produce no useful new evidence, simplify the approach or escalate the unresolved
decision and expose any blocker instead of expanding the machinery. Verify the actual
user flow where relevant; passing mocks or emulators do not establish required
actual-device acceptance. Honor explicit user deadlines and report remaining gaps or
blocked required checks before the deadline; do not silently waive acceptance gates.

Judge existing suites by useful evidence and cost, not test or assertion counts.
A fast existing broad suite can be a sensible final or release check; that does not
justify creating redundant tests or repeatedly rerunning unchanged broad suites.

During iteration, run focused checks. Run the required broader set on the final
candidate. Reuse passing results while the code, target base, dependencies,
environment and assumptions they cover remain valid. Rerun affected checks if
any of those change or a specific evidence gap appears. Do not write tests that
merely mirror the code, add runtime suites for formatting-only edits, or repeat
another agent's checks without an evidence gap. Never delete tests, weaken
assertions, bypass protected components or silently reduce mandatory coverage
for speed. Report unverified boundaries plainly.

## Review and integrate

Finish implementation and affected documentation, run required checks and review
the final diff. Before handing a candidate to QA, the lead checks that evidence
demonstrates the consequential acceptance cases on the actual implementation.
For cross-cutting behavior, connect each invariant to its entry points and an
observed check: persisted state versus live readiness, stale/concurrent clients,
and saved decisions versus current preferences where relevant. Inspect the
rendered affected shell for UI claims; source rules alone do not prove computed
styles or interactions. Reuse the brief and existing evidence; routine edits
need no separate acceptance document. Test counts alone do not establish this.

Resolve material findings. Reuse observed evidence; advisory
reviewers grant no Git or external-action permission. Failed required checks
block readiness. When useful and authorized, an incomplete draft may expose the
blocker, but must not be called ready or complete.

When the change adds or restructures tables, routes, controllers, handlers or
background jobs, verify core's
[schema and surface discipline](../core/SKILL.md#schema-and-surface-discipline-anti-sprawl)
during diff review, including the >2 new tables stop-and-review gate and removal
of superseded tracks.

When the change affects persistence, external side effects or shared resources,
review the relevant [reliability boundaries](../core/references/reliability.md).
Trace the full transaction/lock and resource lifetime through callbacks, jobs,
retries and cleanup. Require evidence for the changed failure or concurrency
invariant; a single-user happy path does not establish isolation or safe recovery.

1. Inspect status and index. Stage only task-owned paths or hunks and review the
   entire staged diff before a scoped conventional commit. Do not commit or
   unstage unrelated work to make delivery convenient.
2. Inspect CI, deployment targets and push/merge effects before triggering them.
   Use the established workflow for the intended environment. Stop before
   destructive operations, irreversible data changes, unrelated production
   mutations, independent releases or other consequences outside authorization.
   Resolve genuine product, architecture, security and access decisions first.
3. Follow the owner's authorized integration route. For the shared remote
   workflow, push the task branch and open or update one focused PR or GitLab MR
   against the default branch. Include scope, checks and limits. Link it to the T3
   thread when supported and report linking failures. With no remote, integrate
   locally on a clean default branch, preferring fast-forward. Never invent
   a remote or bypass required review.
4. Resolve findings and failed checks. Follow pending CI and required reviews
   using host watches or completion notifications when available. Resume when
   they finish and avoid polling unchanged work. Never waive
   required tests, protections, objections or reviews. Merge the verified
   revision without another prompt. Integrate one change at a time, checking
   target movement before each merge. Reconcile overlap and rerun invalidated
   checks first. Confirm the result on the target branch.
5. When a deployment workflow exists, follow
   [deployment preparation](references/deployment-preparation.md) and deploy
   the integrated revision. Observe an automatic rollout instead of triggering
   it twice. Verify the running revision, health and affected functionality in
   the intended environment. A successful build alone leaves delivery unverified.
   If no workflow exists, report deployment as inapplicable. Investigate failures
   within scope and report any unresolved blocker without claiming completion.

## Rollback and corrections

Explicit rejection of completed work, saying an identified change is unwanted,
or asking to undo or roll it back authorizes its reversal and delivery. A
question or criticism alone does not. For a refinement or partial correction,
change only the requested part. Clarify an ambiguous target before reversal.

- Identify the actual integrated commits, later changes and live effects. For
  migrations, production data, payments, external side effects or potentially
  irreversible consequences, establish a safe recovery plan and obtain needed
  approvals before acting. A code revert cannot undo external effects.
- Prefer a scoped Git revert on the current target history. Use the integrated
  squash commit or verify the mainline parent for a merge. For mixed commits
  isolate the inverse hunks. Preserve subsequent changes and unrelated work.
  Never force-push, reset shared history or discard unrelated edits.
- For unmerged work, reverse only task-owned changes where they exist. Never
  merge rejected work just to revert it. For integrated work, run relevant
  checks (including restored behavior), review, commit and integrate using the
  same authorized route. Redeploy where applicable and verify restoration.

## Finish

Confirm Git status and finish task-owned operations. On failure preserve work,
diagnose the cause and check the actual remote state before retrying. Leave
no unnecessary pending merge, rebase, cherry-pick or revert. Keep worktrees
while needed. Stop unneeded task services and leave eligible cleanup to T3
after integration or explicit abandonment. Protect unpushed and local state.
Never force-remove worktrees or prune another task's branches.

Report concisely what changed, verification results, commit (original and
revert for rollback), any PR/MR link, integration and deployment status, and
outstanding issues. Distinguish blocked stages from completed or inapplicable ones.
