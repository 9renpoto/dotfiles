---
name: sync-agents-md
description: Check a repository's root AGENTS.md against the shared AGENTS.md baseline and integrate missing or outdated guidance when requested. Use for initial adoption and repeat synchronization.
---

# Sync AGENTS.md

Read [the shared baseline](https://github.com/9renpoto/.59/blob/main/AGENTS.md) from `main` on each run. Use a GitHub connection or, when available, `gh api 'repos/9renpoto/.59/contents/AGENTS.md?ref=main' -H 'Accept: application/vnd.github.raw+json'`. If the baseline cannot be read, report the blocker and leave the target unchanged.

1. Identify the requested Git repository root and read its `AGENTS.md` and working diff, including staged changes. A request to check or compare is read-only. A request to sync or integrate authorizes a local edit to the root file.
2. Compare the baseline with the target, including both languages and the review rules. A managed block consists of these exact standalone lines surrounding the baseline body:

   ```markdown
   <!-- shared-agents:start -->
   <!-- shared-agents:end -->
   ```

   The body is the baseline with its opening document title removed. Preserve the English text and the matching Japanese translation, including the closed `<details>` block. Ignore line endings and surrounding blank lines when comparing the block.
3. On first integration, create the root file with an `# Agent Guidelines` title if needed, or place the block after the existing repository guidance. Consolidate fully superseded language rules without dropping repo-specific clauses. On later runs, replace only the managed block by default and check nearby rules for overlap introduced by the update. If the block matches and no overlap needs resolution, leave the file unchanged. If existing wording conflicts, a managed block contains local policy, or markers are malformed or duplicated, show the affected clauses and resolve ownership or precedence with the user before editing the affected text.
4. Review the resulting diff. Verify that there is one managed block, its body matches the fetched baseline, and repository-specific instructions and unrelated working changes are preserved. Keep the target self-contained and omit baseline repository identifiers and URLs from target files and outgoing GitHub text. Report whether the baseline already matched, what changed, or what remains unresolved.
