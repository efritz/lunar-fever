# How to work in a worktree beside other agents

**Kind:** how-to guide

This guide shows you how to work in a git worktree of this repository, such as the one an
agent is given when several agents work at once, without losing time to the sandbox or to the
agents beside you. Read it before you start in a worktree, and before you hand work to one.

1. **Bring the worktree up to main first.** It may be cut from an older commit than `main`.
   Run `git merge --ff-only main`; every script says when the worktree is behind.
2. **Run one plain command at a time.** The sandbox of a worktree refuses a command that
   joins git, a heredoc, a pipe, or an interpreter with `&&` or `;` as too complex to verify.
   Split it into separate calls. Run `go` through `./scripts/go.sh`, which is one command.
3. **Write a file with the Edit or Write tool, not with `python`, `sed`, or a heredoc.**
   A script that is needed goes in a directory made for it with `mktemp -d`, and is run from
   there with `python3 -I`. The names under `/tmp` are shared by every agent on the machine,
   and a fixed one such as `/tmp/scale-out` is overwritten by the next agent that picks it.
4. **If you must edit in place with `sed`, remember that macOS `sed -i` needs an empty
   suffix:** `sed -i '' 's/a/b/' file`.
5. **Stage only your own files, and run formatters only over them.** Another agent's
   uncommitted work is in a different worktree, but a shared file such as a document that
   several plans touch conflicts at merge, so keep an edit to such a page small and local.
6. **Do not merge to main yourself** unless you were told to. Leave the branch clean and say
   which commits it holds.
