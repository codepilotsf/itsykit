---
name: design
description: Apply CodePilot design defaults to websites and product UI. Before editing requested or implied motion (slide down, open or close a sheet, drawer, dialog, dropdown or menu), read the matching Transitions.dev recipe. Covers browser review, focus and global Impeccable.
---

# CodePilot design guidance

For visual design workflows, use the runtime-discovered global Impeccable skill
and launcher, with the project as cwd. Never install, copy, vendor or link
Impeccable into a project. Keep project context and artifacts there. Preserve
the stack, product truth, approved brand, design system and security rules.
Do not add a framework or build step to follow toolkit examples, and do not
layer competing full-page design kits (such as
`design-taste-frontend`) on top of Impeccable and Prewind unless the user
explicitly asks for that standalone kit. If the toolkit is missing or cannot run,
report the limit and continue permitted work from existing context.

## Motion before editing

For UI work that explicitly requests or implies motion, load
[Transitions.dev](../transitions-dev/SKILL.md) and read the matching recipe before
editing. “Slide down” and requests to open or close a sheet, drawer, dialog,
dropdown or menu trigger this step even when the brief omits animation details.
Use the project-local skill when installed or the runtime-discovered copy.
Follow its adaptation, browser verification and handoff guidance.

## Transient interfaces

Apply these defaults when building or changing a dialog, lightbox, drawer,
menu, popover or transient panel.

- Use a brief, purposeful entrance and exit that match the interaction. For a
  form panel below its button, prefer a Svelte-style fly-in. Fade the whole
  panel in as it slides down from a short offset into place. Use the project's
  existing motion tokens and honor `prefers-reduced-motion`.
- Focus the first meaningful, visible, enabled form field as soon as the
  entrance finishes, or immediately with reduced motion.
  Respect focus the user has already moved. For other overlays, choose an
  initial focus target that suits the interaction. Cancel pending focus and
  transition cleanup when dismissal or reopening supersedes them.
- Escape requests dismissal of the topmost open surface, including during its
  entrance. Keep any existing unsaved-change confirmation on that path. When
  dismissal succeeds, restore focus to the opener or the next logical control
  if the opener is gone or unavailable. For pointer dismissal, respect focus
  the user moves to another control. Preserve keyboard focus through dismissal,
  including during the exit transition. Use native dialog and disclosure behavior
  where it fits. In projects that use ZJAX, use existing ZJAX actions or add
  actions for keyboard and focus behavior that needs scripting.
- Prefer native `:focus-visible` for restored focus. In the Preflight account
  menu, clicking to open and then pressing Escape can return focus to the account
  button and make it match `:focus-visible`. Use a restrained, high-contrast
  indicator from the project's design tokens, distinct from hover. Prefer an
  outline that stays visible in forced colors and causes no layout shift.
- Before calling the UI complete, verify pointer and keyboard opening, initial
  focus and respect for user-moved focus, Escape during and after entrance,
  rapid close and reopen, and reduced-motion behavior. Test click → Escape,
  keyboard open → Escape, and pointer dismissal. For each path, check where
  focus lands and how it looks on dismissal and on the next Tab press. Verify
  that Tab follows the expected focus order and that the keyboard focus
  indicator remains visible in forced colors. Where applicable, check stacked
  surfaces and unsaved-change confirmation.

## Set the content scope before redesigning an existing website

For an existing-site copy, rebuild or substantial redesign, read
[website messaging](../copywriting/references/website-messaging.md) before visual
research or direction selection. Inspect the source, then resolve one early
choice: redesign with its exact current copy, or rethink the message and content
organization around the visitor's needs and primary CTA while retaining its
substantive information. Ask when the brief leaves that choice open; do not
silently rewrite or assume a redesign requires frozen wording. Honor an explicit
choice or delegated judgment without asking again. Routine visual refinements
and technical migrations do not trigger a messaging workshop.

## Match the workflow to the request

- **Routine refinement:** inspect the affected UI and nearby patterns, preserve
  its identity and behavior, make the requested change, then verify its rendering
  and changed interactions. Use Impeccable's incumbent-refinement guidance. Do not
  start new-work, an interview, external research, a concept tournament or a
  separate comp approval just because a UI file changes. Run additional audit or
  polish workflows only when requested or needed for a concrete unresolved issue.
- **New surface or substantial redesign:** use the relevant Impeccable workflow.
  Resolve consequential open direction with visible options and honor choices
  already supplied; a fully specified brief needs no confirmation interview.
  For marketing sites and portfolios, read
  [website art direction](references/website-art-direction.md) before research
  and direction selection. Explore visually before building; carry the approved
  typography, graphics, composition and motion into the working site.
- **Explicit comp-led work:** when the user requests generated design exploration,
  measured comp fidelity, or the project already pins that path, follow the full
  upstream comp, asset, comparison and review gates. Keep an approved comp's
  authority; never silently downgrade it to bypass a failed gate.

For new work without an established build-path preference, default to `comp-led`
for Persuade/Experience surfaces (marketing, campaigns, portfolios and showcases)
when image generation is available; default to `code-led` for Operate/Read
surfaces (app screens, dashboards and documentation). Record the applicable
`buildPath` in the project's .impeccable/config.json before its direction round,
preserving other settings. Explicit user choices and existing project preferences
win; do not overwrite them or ask an extra execution-mode question. A saved
code-led preference stays binding even on a marketing page. Explain that it skips
the comp round when that tradeoff matters to the requested exploration.
Use the toolkit's supported board/toggle workflow for direction decisions. Without
a generator, use its visual code-led board and disclose that limitation; do not
skip direction selection or treat an empty CLI key probe as tool discovery.

## Present reviews in the owner's browser

Default to the owner's normal external browser for direction boards, concept
comps and final review artifacts. Honor an explicit browser/transport preference;
keep personal machine details in supported owner/environment configuration, not
shared skills or invented Impeccable config keys. T3 preview is for agent
inspection and does not establish access from the owner's device.

Before presenting any review, read [browser review](references/browser-review.md).
Track internal preview and owner review URLs separately. Remote loopback is never
an owner link without an established forwarding route. Reuse an existing reachable
route, provide a portable local-file ZIP for standalone concepts, and keep the
task-owned review available while an answer is pending. Apply the same destination
to inline board buttons, expanded images, mobile views and downloads.

## Model and effort

Use the lead model selected for the task. When choosing a model for substantial
Impeccable work or its text/code helpers, prefer GPT-6.1 Sol and high reasoning
or higher. Routine refinements use task-appropriate effort. Image-generation
tools use their own models.

Verify effective settings from runtime metadata when available. Higher effort
satisfies the minimum; unavailable metadata is a disclosed limit, not an automatic
stop. Do not claim settings were verified when they were not. Respect an explicit
user-selected model and report any concrete capability gap.

Never reconfigure the thread executing the current turn, even for a same-model
or reasoning-only change; it can interrupt the run. Do not require a new turn
merely to normalize suitable settings. Discover available IDs/options only when
needed for delegated child work and pass those choices explicitly. This skill
grants no Git or deployment permission.

## Research when direction needs evidence

Use supplied references and existing project evidence first. Seek external
examples when they resolve an actual open composition, UX or quality decision,
not as a prerequisite to every refinement. Reuse current inspected references.

For meaningful external research, inspect rendered pages or screens at the first
viewport, representative lower content and relevant interaction. Search snippets
alone are not visual evidence. When Mobbin fits and authorized access is available,
read its installed best-practices and search guidance. Use website sections for
marketing composition, screens for app UI and flows for journeys. Research the
open decisions rather than imposing a two-search limit on an entire site; stop
when the evidence supports distinct viable directions. The website reference
describes a bounded approach. Return actual inspected screen/section links with
the transferable decisions. If access is absent, disclose it and continue other
permitted design work with available evidence; never invent Mobbin findings or
silently substitute another source as Mobbin research.

Translate evidence into a short account of what the design must achieve. Borrow
principles rather than distinctive branding. Report inspection limits honestly.

## Craft and consultation

Make the product, its mechanism or the customer's result carry marketing work.
Use convincing product detail, useful demonstrations or appropriate real imagery;
a larger slogan and a generic feature grid do not resolve a generic composition.
Choose imagery, framing, type and contrast together, with a clear focal moment
and quieter supporting content. Use generated raster assets when they materially
improve the result; preserve identity, factual claims and asset provenance.
Read [art-direct](../art-direct/SKILL.md) when the image concept is unresolved,
and [photoreal-image](../photoreal-image/SKILL.md) for photographic execution,
when installed. Use the runtime's imagegen guidance for actual generation.

Give each section a purpose and composition appropriate to its content. Preserve
native conventions on task-focused screens. Do not turn one site's palette,
visual device or successful layout into a universal house style, or invent
capabilities, testimonials and commercial claims for visual richness.
An FAQ accordion needs actual visitor questions and a reason to hide the answers;
it is not a required closing section. Starter colors, fonts and component demos
are implementation defaults, not automatically an approved brand. Distinguish
them from an established identity before deciding what must be preserved.

Resolve palette relationships and roles before presenting a new visual direction.
Use the palette checks in the website reference for marketing/portfolio work;
for app or reading surfaces, use Impeccable's color guidance when colors change.
Contrast compliance alone does not establish that colors work together.

During a design interview, present rendered HTML or image comps with realistic
content, desktop/mobile views where useful and alternatives when directions
meaningfully differ. Agree on consequential direction before implementation;
revise the same artifacts after feedback. Honor delegated direction and explicit
instructions to proceed without pauses. Routine refinements need no extra approval.
External presentation preserves the consultation, question key and re-roll/update
flow. A standalone export asks for feedback in the conversation and records the
actual answer; opening or downloading never counts as approval. Unanswered required
choices remain pending, including when a toolkit timeout suggests proceeding.

## Verify and hand off

Compare the rendered build with approved references and any chosen comp at
comparable sizes. Check the opening, representative lower content, mobile layout
and the changed main action. Batch fixes and follow the upstream bounded review
workflow for the selected path; do not add an open-ended polishing loop.
For marketing and portfolio work, also judge whether the chosen composition,
font character, graphic assets, color relationships and promised motion survived
implementation. A passing detector or a color match on a generic layout is
insufficient. Fix material losses before calling the chosen direction delivered.

Determine that path's finishing obligations before implementation. Routine
incumbent refinements do not inherit new-work's roles merely because they change
UI. When new-work applies, its required finish reviewer, correction verdicts and
documenter remain required, including on the code-led path. Share the settled
candidate, acceptance evidence and captures with compatible behavioral review
where allowed; do not replace a mandated separate role with lead self-review or
merge roles the upstream workflow keeps separate. Any unavailable required
handoff follows the upstream disclosed fallback, not an implicit waiver.

User evidence of a material mismatch outranks an earlier automated pass. Preserve
what they liked and fix the underlying composition or product presentation.

Load [Prewind](../prewind/SKILL.md) only when the project uses it, and the relevant
authoring skill for forms, components, paths and runtime behavior. Resume the
active task after consultation unless a required answer is pending. Visual
approval does not authorize deployment. Deliver review links and offline artifacts
through the same [browser-review workflow](references/browser-review.md), with
client reachability limits and task-owned server lifecycle recorded.
