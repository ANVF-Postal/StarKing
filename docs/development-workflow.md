# Development Workflow — People, GitHub, and Optional Coding Agents

## Why this process

Star King is driven by player experience as much as technical correctness. The human designer decides whether the ship *feels* right. An agent is useful for focused code changes, tests, diagnostics, and routine refactors, but is not a replacement for feedback from the real Debian/PuTTY setup.

## Roles and ownership

- **Human designer/player:** chooses gameplay direction and visual priorities; tests on PuTTY; approves architecture and gameplay changes.
- **Coding assistant / Codex (optional):** implements scoped issues, runs tests in a separate workspace, documents behavior, opens reviewable changes.
- **GitHub:** source of truth for code, design documents, issues, pull requests, CI, and change history.
- **Debian host:** *manual deployment/test target only*, not an AI development machine. Its administrator keeps full control over accounts and permissions.

The repository does not require an AI to SSH to, install on, or modify the Debian server.

## Standard loop (recommended)

1. **Capture a small issue**: observed behavior, expected behavior, reproduction steps, files/components affected, priority, and measurable acceptance criteria.
2. **Create a feature/fix branch** off `main` (or use an isolated Codex task/worktree). Avoid direct-to-`main` pushes for feature development.
3. **Implement only the scope.** For gameplay features, separate authoritative simulation from rendering and controls. Respect `AGENTS.md`.
4. **Verify**: `gofmt` relevant files, `go test ./...`, `go vet ./...`, `go build ./cmd/starking`; use deterministic headless/snapshot checks and appropriate unit tests.
5. **Open a PR** with summary, testing, risks, visible before/after effect and exact PuTTY test instructions.
6. **Human review and visual test**: especially glyphs, orientation, responsiveness, controls, navigation, and fun. Accept/revise before merging.
7. **Merge only after success**, then manually `git pull`/build/run on the Debian test host. Keep a working revision available to revert.
8. **Update roadmap** milestone status/known issues and choose the next small issue.

For tiny documentation fixes, direct commits may be acceptable, but no step requires granting remote shell privileges to an agent.

## Minimal issue template (copy into a GitHub issue)

```md
## Goal
## Current behavior / reproduction
## Expected player experience
## Scope (in / out)
## Acceptance criteria
- [ ]
## Verification
- [ ] go test ./...
- [ ] go vet ./...
- [ ] go build ./cmd/starking
- [ ] PuTTY playtest (if relevant)
```

## Example of a bounded agent request

> In `internal/render/render.go`, fix the starfield so stars are distributed over a deterministic 360-degree celestial sphere rather than only positive-Z world space. Add tests sampling headings at 0, 90, 180 and 270 degrees. Keep the existing renderer API and UI behavior unchanged. Run the Go test suite and vet; make a PR. Do not access the Debian server or modify `README.md`.

Avoid broad tasks like "write the whole game," especially when the acceptance criteria are subjective.

## Safe development topology

```text
Human + agent (local machine OR isolated cloud task)
           |
        feature branch / PR
           |
      GitHub CI and review
           |
         main branch
           |
    Human manually pulls to Debian
           |
       PuTTY playtest feedback
```

**Recommended default:** Codex with a local repository on a computer you control, or Codex Cloud with GitHub repository access; neither needs an SSH account on the cousin's server. The server stays a test/deployment environment.

- Grant tools only the **least permission necessary**; use GitHub repository scope rather than server access.
- Do **not** give agents private SSH keys, root/sudo access, saved passwords, audio-server secrets, or production credentials.
- Do **not** expose the Debian host through a new inbound port, tunnel, or agent endpoint merely to automate testing.
- If automated integration tests become valuable, run them in GitHub Actions or a disposable environment. A self-hosted runner on the cousin's server should not be assumed safe or required.
- Review dependency installation commands, scripts, AI-generated code and GitHub Actions before running; repository write access and shell execution are meaningful trust boundaries.
- Have the human run the binary on PuTTY and report what actually happened; this preserves an independent test and the machine owner's comfort.

## Where ChatGPT fits

- **Chat:** design discussions, mechanics, balancing, milestone choices, explaining code, and review.
- **Codex:** coding agent best suited to working across a repo, using a local or isolated cloud environment, executing Go tests, making reviewable changes.
- **Work:** useful for broader multi-step research and document/project work; not necessary just to edit Go source.

Availability and UI may differ by device/plan. Do not assume the desktop or cloud workflow has been connected or granted file access until the human explicitly sets it up.

## Keep the design manageable

- The live roadmap is [roadmap.md](roadmap.md). [milestones.md](milestones.md) preserves the earlier broad breakdown.
- An idea is not a commitment. Write speculative features under **Deferred** until their milestone is reached.
- When a change touches ship simulation, define what will be tested without a terminal, and what must be confirmed by a player in PuTTY.
- Prefer a *vertical slice*: a complete small playable loop over a technically elegant but unplayable world.
