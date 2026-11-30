@AGENTS.md

# Claude Code orchestration

The main session orchestrates: it plans, does small things directly, delegates,
integrates, runs the checks in `AGENTS.md`, and reports.

| Role          | Model  | Writes        | Use for                                               |
| ------------- | ------ | ------------- | ----------------------------------------------------- |
| `scout`       | haiku  | nothing       | Wide searches across files                            |
| `implementer` | sonnet | its own files | One lane of code and tests, with files no one shares  |
| `reviewer`    | opus   | nothing       | Independent review before a change counts as done     |

This project defines no agent files, so run each role as a general-purpose
agent with the model above and put the role's rules in its brief: the files it
owns, no commits, no new dependencies, no system settings, and a report of any
setup that looks wrong.

Brief the reviewer with the scope, the intent, and what done means, not the
author's reasoning. Fix its real findings before calling the work done.

Commits, pushes, installing cursors, and anything else that changes the user's
system stay with the main session, under `AGENTS.md` and the user's approval.
