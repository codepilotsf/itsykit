---
name: core
description: Shared continuity, decision and handoff practices for substantive implementation or multi-step work, or when the project requires them.
---

# Core working practices

Read each relevant skill once per task, including across follow-ups. Choose one
copy and open its references only when they apply. Reopen the needed section if
it changes or its context is lost.

## Choose the shortest sufficient workflow

For project questions, explanations, planning and read-only reviews, inspect the
existing checkout and answer. Do not create branches/worktrees or start
implementation in anticipation of possible edits. For requested development,
reuse the task worktree or isolate a new independent task per task-delivery.

For routine work, inspect the affected paths and closest existing pattern, make
the scoped change, review the diff, run relevant checks and finish. Batch
independent reads and keep output focused. Use completion notifications where
available and avoid repeatedly polling unchanged work.

Mechanical sync uses source validation once and checks each destination for
drift. Keep extra branches, review requests and housekeeping tied to actual
requirements or risks.

## Scope and continuity

Keep the active outcome and unresolved decisions in view. Follow-up corrections
and small edits steer that outcome unless the user cancels or replaces it.
Resume remaining work after an intermediate request; a plan, progress update,
saved draft or passing check alone does not finish the task.

Continue actionable work until the outcome is complete or a concrete decision
or blocker needs input. Do independent work while awaiting an answer. Honor
pauses, cancellations and scope limits; persistence grants no extra permission.

Preserve personal instructions and configuration. Do not rewrite global AGENTS.md,
settings or personal skills as a side effect of project work. Shared skills must
work without a sibling checkout or a particular developer's home directory.
Project requirements, security and permissions remain authoritative under the
runtime's instruction hierarchy.

## Decisions and conversation

Inspect the brief and existing patterns first. Ask one focused question before
an unresolved choice materially changes product experience, creative direction,
architecture, integration flow, recurring cost or data/security ownership.
Present concrete options, their practical tradeoff and a recommendation; wait
before dependent implementation. Silence is not approval.

Decide routine, reversible details within approved direction. Do not reopen
settled choices without material new evidence. When the user delegates a choice,
decide and state the assumption. Git permission does not delegate product direction.

- For sustained interviews, read [efficient-collaboration](../efficient-collaboration/SKILL.md).
  A clear implementation request needs no interview.
- Prefer one clickable multiple-choice question at a time, including Yes/No,
  unless personal preferences or the user say otherwise. Use free text when
  options would distort the decision; ask plainly if structured input is absent.
- Keep updates concise. Explain findings, decisions and what the next step resolves.
- Never use em dashes (U+2014) in authored prose or responses; use ` – ` instead.

## Engineering boundaries

Before building new reusable Go or Laravel Go functionality custom, check
[Spatie's Go packages](https://spatie.be/open-source/packages?language=Go#packages)
to see if a maintained package already fits the project's pinned framework
version and constraints; weigh adopting it against custom code.

When starting a Preflight Go dev server on a trusted local network, start it
with `preflight dev --lan` by default so any machine on the LAN can reach it
directly (use loopback-only `preflight dev` only when an untrusted network or
explicit request requires it).

For implementation involving persistence, external services, background work,
uploads or shared runtime resources, read [reliability boundaries](references/reliability.md)
and apply the relevant rules. Keep slow work outside database transactions and
shared locks; bound resource use and failure propagation. A one-user launch does
not justify an operation that can freeze unrelated requests. Verify the affected
failure boundary, not just the successful single-user flow. Ordinary prose and
mechanical edits do not need an architecture audit.

### Schema and surface discipline (anti-sprawl)

Apply these rules across all application stacks (Rails, Preflight, Laravel Go,
Preflight Go and any future stack) whenever adding or restructuring tables,
routes, controllers, handlers or background jobs:

1. **Default to columns, JSON or an existing table first.** Never create a new
   table for a boolean, status flag, timestamp, lease, confirmation or one-off
   workflow sub-step.
2. **Consolidate cross-cutting mechanics.** Shared concerns – audit/activity
   events, idempotency/webhook receipts, OTP/verification codes, invitations,
   attachments, outbound deliveries – belong in ONE shared typed or polymorphic
   table per concern, never cloned per feature (for example, no separate
   `signup_phone_sends`, `user_phone_sends`, `project_email_sends`, or four
   separate `*_webhook_receipts` tables).
3. **Use framework primitives before inventing state-machine tables.** Do not
   create custom lease, retry-sweep or step-tracking tables when the framework
   provides atomic locks, durable workflows, job debouncing/chains, encrypted
   columns or built-in search/storage.
4. **Justify every new table.** A new table must represent a real independent
   entity with its own lifecycle and 1:N or M:N cardinality. If a feature
   proposal introduces more than 2 new tables, stop and review whether it can be
   collapsed before writing migrations.
5. **Group cohesive actions.** Do not create single-field micro-controllers or
   handlers (for example, separate controllers for title, urgency, category,
   summary) or single-purpose recovery cron jobs when a resource handler or
   workflow/queue retry suffices.
6. **Prune superseded tracks.** When replacing a feature design or retiring a
   spike, remove the old tables, models, routes and jobs instead of layering
   parallel pipelines side by side.

## Browser cleanup

Reuse task-owned tabs. Close temporary inspection tabs through the normal tab
lifecycle after checks; stop task-owned recordings when finished. Preserve user
and other-task tabs, requested review previews and boards awaiting an answer.
Opening a preview without showing it still creates a page. Never terminate a
shared browser or close all tabs for routine cleanup. Report a cleanup failure.

## Evidence and delivery

For requested development or explicit undo, use the delivery route selected
by the owner's instructions. Sean uses his personal task-delivery skill when
installed. Other owners use [shared task-delivery](../task-delivery/SKILL.md)
with their project rules and authority. Local maintenance and read-only work
stay local.

Use structured input for required decisions and keep blocked work pending.
Report observed results and any missing checks or permissions.

## Shared-skill updates

In the canonical repository identified by sync/consumers.json, finish deliberate
skills/ changes and checks before consumer updates. Continue already-authorized
sync scope; otherwise offer the local workflow for the configured ItsyKit and
Preflight templates. Editing a shared skill does not authorize consumer changes.
Documentation-only edits, consumer-local changes and global Impeccable do not
trigger this offer. Generated sites/apps need separate enrollment and scope.

When sync is authorized, follow the repository's synchronization guide, use the
selected exact source commit and preserve drift checks. Standing commit permission
can supply a missing source commit; otherwise request only that authorization.
