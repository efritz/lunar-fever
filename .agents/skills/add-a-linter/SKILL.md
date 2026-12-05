---
name: add-a-linter
description: Add or change a custom Go linter (a golangci-lint module plugin under dev/linters) or a depguard layer rule for Lunar Fever, with fixtures, and wire it in so that it actually runs. Use when a convention keeps being broken without anything failing, when asked to enforce a rule mechanically, or when a linter reports the wrong thing.
---

# Skill: add or change a linter

The steps are `docs/how-to/add-a-linter.md`, and the reference is `dev/linters/README.md`.
This is the judgment they leave out.

## Decide whether it should be a linter

Write one when all three hold:

- **It has happened more than once**, or once with a cost that was high. Check
  `./scripts/harness-lint.sh struggle-log` and `git log`. One slip is not a pattern.
- **It is silent.** The build and the tests pass with the mistake in. If a test already
  fails, the test is the guard.
- **It can be decided from the code.** If telling right from wrong takes judgment, the rule
  goes in `AGENTS.md` or a document under `docs`, and no linter.

Then use the cheapest tool that holds it, which the guide's first table lists, and follow
the rest of the guide. A finding in the third group of its triage is a reason to doubt the
rule, not to add more `//nolint`.
