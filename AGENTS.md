# Agent Rules

## Never publish credentials

Credentials, secrets, and private configuration must never be committed or pushed to GitHub in plaintext — including temporary commits, test fixtures, workflow logs, documentation, screenshots, or submodule repositories.

This applies to every repository in the a3s project: `a3s`, `a3s-orchestrator`, `a3s-agent`, and any future repositories.

- Never stage or commit API keys, tokens, passwords, private keys, session cookies, `.env` files, Docker auth/config containing credentials, cloud credentials, or other secret material.
- Prefer keeping secrets out of Git entirely. Use local environment files or a deployment secret store, and commit only placeholder examples.
- If a sensitive file must be tracked and the repository already uses `git-crypt`:
  - add or verify the `.gitattributes` encryption rule before staging the file;
  - verify the staged blob is encrypted (for example, `git show :<path>` starts with the `GITCRYPT` header and contains no plaintext) before committing;
  - never commit the plaintext first and encrypt it later.
- If the repository does not use `git-crypt`, do not initialize it automatically and do not stage or commit the sensitive file. Leave it untracked and tell the user.
- Before every commit or push, inspect staged files and diffs for accidental secrets, including inside submodules. Do not use `git add -A` blindly when secrets may be present. Never bypass hooks or rewrite history to hide a leak.
- Do not print secret values in command output, logs, issues, pull requests, screenshots, or documentation.
- If a secret is accidentally staged, committed, or pushed: stop immediately. If it has not been pushed, unstage/rewrite locally before pushing. If it has been pushed, assume it is compromised, rotate it, and notify the user.
