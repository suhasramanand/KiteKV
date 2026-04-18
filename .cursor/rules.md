# Architecture Decision Rules

## Repository documentation layout

Use this structure for durable engineering context:

- `docs/adr/` — Architecture Decision Records (numbered, one decision per file)
- `docs/adr/README.md` — **Index of all ADRs** (update when adding or superseding an ADR)
- `docs/architecture/` — System design notes (overview, data flow, deployment narrative)
- `docs/runbooks/` — Operations: local dev, deployment, incident response
- `ADR_TEMPLATE.md` — Copy when creating a new ADR file

**Never** consolidate ADRs into a single junk-drawer file (for example one giant `ADRs.md`). **One decision = one file** under `docs/adr/`.

## Informed planning and decisions

For anything you **plan** (multi-step work, architecture, tool/framework choice, deployment shape, APIs, data flow, performance strategy), treat it as a **structured, informed decision**—not a guess from memory.

1. **Research first:** Use the web to find **current, authoritative** input—vendor docs, official migration guides, release notes, well-sourced issues or posts when docs are thin. Prefer primary sources over random blogs when stakes are high.
2. **Synthesize:** Briefly state what the sources recommend, warn against, or disagree on. If sources conflict, say so and say which evidence you weight more and why.
3. **Decide:** Choose a path explicitly, with tradeoffs tied to what you found—not generic platitudes.
4. **Document:** Put the outcome where it belongs. If it is ADR-worthy, use an ADR (**Context**, **Alternatives Considered**, **Rationale**, **Consequences** should reflect **what you learned from the web**, with enough pointers that a human can re-check). For smaller plans, still summarize **sources considered + decision** in the response so the reasoning is traceable.

Do **not** skip web research for significant plans when the answer depends on **current** platform behavior, versions, limits, or best practices—training data may be stale.

## When to create an ADR

Create or update an ADR when the change is:

- **Expensive to reverse** or long-lived
- **Architectural** or **cross-cutting**
- **Likely to be questioned later** (onboarding, audits, incidents)
- **Heavily influenced by AI** and needs explicit human judgment recorded

Concrete triggers (non-exhaustive):

- Infrastructure or deployment changes
- Data flow or pipeline changes
- Model serving decisions
- API design patterns (REST vs GraphQL, versioning, error model)
- Performance tradeoffs (latency vs throughput, batching, caching)
- Third-party tool or framework selection
- Database or storage choice, queueing strategy, auth approach, observability stack

**Usually not ADR-worthy:** renaming a helper, trivial UI spacing, swapping a tiny utility unless it has broad impact.

## ADR location and naming

- Directory: `docs/adr/`
- File per decision: `docs/adr/000X-short-kebab-title.md`
- **Numbering** preserves chronological order, eases references in PRs and chat, and shows evolution.

## ADR format

Match `ADR_TEMPLATE.md` and existing ADRs. Each file should include:

- **Status** — `Proposed` | `Accepted` | `Superseded` (see lifecycle below)
- **Date**
- **Context** (problem, constraints; cite key external sources with titles/URLs)
- **Decision**
- **Alternatives Considered**
- **Rationale**
- **Consequences** — `### Positive` and `### Negative`
- **AI Context** (when AI contributed options or drafts)
- **Related** (PRs, architecture docs, other ADRs)

## ADR lifecycle and history

- **Before merge:** new ADRs should be **Proposed** when introduced in a PR.
- **When merged:** set status to **Accepted** if the decision holds.
- **If later reversed:** do **not** delete the file. Set status to **Superseded** and point to the replacing ADR (for example: `Superseded by ADR 0007`).
- **If implementation diverged from the ADR:** update the ADR to match reality—that delta is valuable history.

Workflow for major features or architecture shifts: think through the decision → write the ADR first or alongside implementation → build → **link the PR in the ADR’s Related section** → update the ADR if facts change during implementation.

## During code generation

Before implementing a major change, the assistant should:

1. Check **`docs/adr/`** and **`docs/adr/README.md`** for related decisions
2. **Where the plan depends on external reality (versions, APIs, limits, recommended patterns), confirm with the web** and fold findings into the plan or ADR
3. Follow accepted ADRs unless explicitly overridden by the user
4. Propose a new ADR or update when none exists but one is required

## During refactoring

If the change contradicts an existing ADR:

- Flag it
- Suggest updating or superseding the ADR (never silent drift)

## Output requirement

When suggesting architectural changes, always include:

- **ADR Required: Yes/No**
- If yes, propose a draft ADR (or file path) whose **Context** and **Alternatives Considered** reflect web-sourced facts (titles/URLs sufficient to re-open sources), and remind to add the new ADR to **`docs/adr/README.md`**
- For substantive plans (even when ADR Required: No), include a short **Research summary** before the recommended approach

Pull requests should use **`.github/pull_request_template.md`**: check ADR boxes and link the relevant ADR path.

## Strict Mode

Do not proceed with major architectural implementation unless:

- An ADR exists, OR
- A draft ADR is proposed in the response

This prevents: “AI just built half your system with zero traceability.”
