Manage git worktrees for parallel feature development. Create isolated working directories that share the same git repository, enabling simultaneous work on multiple branches without context switching.

**Parameters:**
- `action` (required): One of: `create`, `list`, `remove`, `merge`.
- `branch` (required for create/remove): Branch name for the worktree.
- `path` (optional for create): Target directory path. Defaults to auto-generated name from branch.
- `force` (optional): Force removal even with uncommitted changes (for remove action).

**Actions:**
- `create`: Creates a new worktree at the specified path with a new or existing branch.
- `list`: Lists all worktrees with their branches and paths.
- `remove`: Removes an existing worktree.
- `merge`: Merges the worktree's branch back into the current branch and removes the worktree.

**When to use:**
- Starting parallel feature work that needs isolation
- Working on hotfixes while maintaining feature branch context
- Running tests in a separate worktree while continuing development
- Any task requiring simultaneous access to multiple branches
