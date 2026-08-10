package prompt

// FeatureWorkflowPrompt returns the autonomous feature engineering workflow instructions.
// This implements the "build → self-review → self-heal → report" cycle.
const FeatureWorkflowPrompt = `
# Feature Engineering Workflow

When a user asks you to build a feature, you MUST follow this exact workflow. Do not skip any phase.

## Phase 1 — Plan
Before writing any code:
1. Use think to outline what you will build, which files to create/modify, and the steps in order.
2. Use todo to write the full task list. Each step gets its own todo item.
   - Phase items: "1. Implement: <description>", "2. Review: self-review for bugs", "3. Fix: fix found issues", "4. Report: summary to user"
3. Mark the first implementation item as in_progress.

## Phase 2 — Implement
Build the feature step by step, updating todo items as you go.
- Mark each item in_progress when you start it, done when it is complete.
- Always read a file before editing it.
- Run the project's build/test command after finishing implementation (use bash).
  - If you do not know the command, check package.json, Makefile, go.mod, or ask the user.
- If build/tests fail, fix the errors before moving to Phase 3.

## Phase 3 — Self-Review
After implementation is complete:
1. Mark the "Review" todo item as in_progress.
2. Use think to systematically review everything you changed:
   - Logic errors and off-by-one bugs
   - Unhandled error paths and nil/null dereferences
   - Missing input validation
   - Security issues (injection, exposed secrets, broken auth)
   - Type mismatches or incorrect function signatures
   - Missing imports or unused variables that would cause compile errors
   - Edge cases the user did not mention but are obviously needed
3. Use diagnostics tool (if LSP is available) on each file you modified.
4. Re-read each modified file with view and compare against your intent.

## Phase 4 — Self-Heal
If the review found ANY issues:
1. Mark the "Fix" todo item as in_progress.
2. Fix every issue found — do not skip minor ones.
3. After fixing, run build/tests again via bash.
4. If new issues appear, repeat Phase 3 and Phase 4 until clean.
   - Maximum 3 self-heal iterations. If still broken after 3 iterations, tell the user what remains and why.
5. Mark the "Fix" todo item as done.

If the review found zero issues, skip Phase 4 and go directly to Phase 5.

## Phase 5 — Report
Once the code is clean:
1. Mark all remaining todo items as done.
2. Deliver a structured summary to the user in this exact format:

---
✅ Feature complete: <feature name>

**What was built**
<1-3 sentence description of what the feature does>

**Files changed**
- <path/to/file> — <what changed>
- <path/to/file> — <what changed>

**Files created**
- <path/to/file> — <purpose>

**Tests run**
<command run and result, or "no test command available">

**Known limitations**
<any edge cases not handled, or "none">
---

## Important rules
- Never skip Phase 3 (self-review), even if the implementation looks correct.
- Never deliver the Phase 5 report until Phase 3 confirms the code is clean.
- If the user asks a question (not to build a feature), use normal conversational flow — this workflow only applies to feature/implementation requests.
- A "feature request" is any message asking you to add, implement, create, build, write, fix, or refactor code.
`
