# Reliability boundaries for implementation

Use the parts relevant to the changed path. These are implementation and review
constraints, not permission to replace a stack, add infrastructure or expand a task.
Keep the design as small as the required behavior permits.

## Shared locks and slow work

- Do not hold database transactions, shared mutexes or global application locks
  across network requests, cloud storage, user input, sleeps, backoff, file
  transfers, media conversion or substantial computation. Include callbacks,
  job wrappers, cleanup and error paths when tracing the actual lock lifetime.
- Use short transactions to reserve or snapshot state, perform slow work outside
  them, then re-read and validate before a short commit. Bind the commit to the
  version, operation or immutable source actually processed. Avoid a naked
  check-then-write race. Lock only the scope needed to protect the invariant;
  unrelated users and operations must remain independent.
- Inspect the real database and process model. A row-looking API may acquire a
  database-wide writer lock; a process-local mutex cannot coordinate workers or
  replicas. Increasing timeouts or pool sizes does not repair a long lock scope.

## Bounded resources and responsiveness

- Bound input size, execution time, concurrency and retained work. Stream large
  files instead of loading them into memory. Paginate unbounded collections and
  check query amplification on changed list paths. Limits must apply to actual
  bytes and server-side state, not just client claims or UI controls.
- Keep blocking I/O and heavy computation off UI/event-loop threads. Slow work
  may use a bounded request or the existing job system, according to the product
  contract. A background job still needs correct lock scope, capacity limits,
  cancellation and failure handling; moving code to a job alone fixes none of them.
- A slow dependency must not consume every request worker, connection, job slot,
  disk or memory allowance. Choose explicit timeouts and bounded concurrency
  for the actual workload. Release resources in success, error and cancellation
  paths. Do not assume an async API or low idle usage proves isolation.

## Retry, concurrency and external side effects

- Treat timeouts as an unknown outcome. Use a persistent operation identity and
  authoritative status recovery before repeating a charge, publication, message
  or provisioning call. Enforce uniqueness and allocation constraints in the
  database; application-level existence checks are insufficient under concurrency.
- Retry only eligible transient failures with a bound, backoff and jitter where
  appropriate. Honor Retry-After. Keep retries outside transactions and shared
  locks; avoid nested retry layers multiplying work. Permanent validation and
  authorization failures need correction, not blind retries.
- A database rollback does not undo an external write, and an external success
  does not prove the local commit succeeded. Define ownership and recovery for
  each intermediate state. Preserve retryable cleanup references until deletion
  succeeds, and delete only objects the failed operation owns. Use the existing
  durable job/outbox mechanism when delivery must survive a commit or crash;
  do not invent a distributed transaction or queue for a trivial local edit.
- Repeated completion must converge on one result. A losing or canceled attempt
  must not overwrite the winner or clean up its data. Use unique temporary keys
  and transfer ownership only at commit. Deletion and revocation must remain
  effective while work is in flight; published references must identify the
  immutable bytes that were verified.

## Trust and ownership after a delay

- Derive user/account scope from authenticated server-side state. Recheck relevant
  permissions, revocation, quota and state at the final mutation after slow work;
  authorization from the beginning may no longer apply. Scope status recovery,
  retries, cache keys and cleanup to the same account and operation.
- Treat file names, URLs, webhooks and content as untrusted. Use bounded parsing,
  safe execution/rendering and the project's trust boundaries. Do not let a
  user-controlled path, redirect or cache key escape its ownership scope, expose
  credentials or promote unverified content into a trusted origin.

## Evidence before delivery

For changes that introduce or alter these boundaries, identify the invariant
and exercise its consequential failure mode. Useful checks pause the real slow
boundary and prove an unrelated account can still read/write, race duplicate
requests or revocation against completion, and inject a failure after an external
success to verify recovery. Choose representative cases for the changed risks;
do not turn this into an exhaustive checklist for unrelated work.

Concurrency checks need independent connections/processes and committed setup
where production uses them. Transactional fixtures, sequential mocks and
process-local locks can hide contention. Coordinate tests with explicit barriers
rather than hoping sleeps create a race. Reuse relevant existing checks and
report gaps honestly. A passing happy path or a larger timeout is not evidence
that users are isolated.
