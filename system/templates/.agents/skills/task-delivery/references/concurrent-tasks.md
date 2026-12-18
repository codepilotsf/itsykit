# Concurrent task coordination

Read when authorized tasks overlap or share runtime resources. For a single
task, the ownership rules in task-delivery are sufficient.

## Concurrency and integration

- One editing agent owns each task worktree at a time. Agents collaborating on that task
  hand off sequentially. Review a settled diff with the writer paused; a reviewer sharing
  the worktree remains read-only. Different authorized feature tasks may run concurrently
  in different worktrees. Respect any project or user restriction on delegation.
- Plan overlap before delegating: identify shared APIs, schemas, dependencies and files.
  Assign a coordinator and integration order when tasks depend on or overlap each other.
  Keep dependent work sequential or based on an explicitly recorded prerequisite branch.
  Separate worktrees prevent overwriting working files; they do not prevent merge conflicts
  or incompatible behavior. Surface newly discovered overlap promptly.
- Give each task its own dev-server port, writable test data/database and build output
  paths when applicable. Do not share writable runtime state or restart another task's
  server. If a tool cannot isolate a resource, serialize that operation through the
  coordinator. Worktrees share Git objects, refs and usually configuration; coordinate
  repository-wide Git changes, and never modify another task's branch or worktree.
- Follow task-delivery for each independent change. Integrate sequentially.
  Before merging, inspect target changes since the recorded base. Reconcile
  overlap in the task worktree and rerun invalidated checks. Verify each rollout
  before deploying the next change to that target.
- Keep worktrees through review and delivery. Stop unneeded task servers and
  leave eligible cleanup to T3. Preserve dirty, untracked, ignored and unpushed
  work. Never force-remove worktrees or delete another task's branch.
