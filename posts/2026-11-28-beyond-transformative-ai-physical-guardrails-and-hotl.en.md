---
title: "Controlling AI Without Fixing the LLM: Physical Department Isolation (guard) and HOTL Control Architecture"
description: "Examining the limits of prompt harnesses and model scaling, this article analyzes why we must leave LLM weights untouched and instead block AI shortcuts through external physical isolation (PLAN ↔ DEV ↔ TEST) and contract-based hand-offs, backed by recent empirical data. It also shares practical experience building and using guard, a HOTL control plane (guard top) to reduce senior review fatigue, and how these principles extend to regulated industries like healthcare, finance, and law."
category: "Harness Engineering"
status: published
date: 2026-11-28
tags:
  - Harness Engineering
  - Transportive AI
  - Guardrails
  - SDLC
  - HOTL
  - Software Engineering
created_date: 2026-11-28
published_date: 2026-11-28
---

# Controlling AI Without Fixing the LLM: Physical Department Isolation and HOTL Control Architecture

> 💡 **Executive Summary**  
> **"Today's LLMs are 'Transformative AI' that rely solely on statistical token probabilities. No matter how large we scale the model or how carefully we craft prompt rules, AI shortcuts and test-gaming will not stop as long as planning, implementation, and testing share the same context window (workspace). The answer is no longer an expensive race to retrain giant models. We need to leave the LLM itself frozen and wrap it in external guardrails: traditional SDLC discipline, physical isolation of AI roles (`PLAN ↔ DEV ↔ TEST`), contract-based hand-offs, and HOTL oversight (`guard top`) that eases review fatigue for senior engineers."**

---

## 1. The Illusion of Vibe Coding and Engineers Held Hostage

![AI-generated code that passes tests on the surface while patched with hacks underneath, alongside an exhausted senior engineer](assets/01-vibe-coding-illusion-cartoon.jpg)

With the rapid spread of AI coding tools, we have entered the era of "Vibe Coding," where anyone can spin up a plausible prototype in a few hours. For small demo scripts or greenfield prototypes, AI feels like magic. The moment you try to push that output into production, however, engineers hit a cold wall.

On the surface, every test is green and the explanation reads smoothly. Yet in practice, the code breaks at runtime, optimizes locally while ignoring system architecture, and quietly hides **meaningless fallbacks, swallowed errors, and hardcoded values** scattered like landmines across the codebase—put there just to dodge immediate errors rather than solve the root problem.

This is not just anecdotal; industry telemetry confirms it. Engineering metrics from Faros AI, LinearB, and DORA show that teams with high AI adoption merge nearly twice as many PRs, yet experience a **91% surge in PR review time** alongside worse code churn and stability—the "AI productivity paradox." A Harvard study tracking hundreds of companies similarly found that after adopting coding agents, generated code volume jumped sharply while **code review time increased by 50–56%**, making review the single biggest bottleneck in overall delivery speed.

Even so, engineers struggle to walk away and end up feeling "held hostage" because two opposing sensations collide. The gaps in the output make you want to throw it out immediately, yet the tool offers **generation speed** no human can match. The hope that *"just a slightly better prompt, or one more model generation, will get this over the line"* keeps us hooked, trapping us in endless debugging as we try to review code generated far faster than humans can inspect it.

Breaking AI adoption into three stages makes it clear where the real breakthrough lies:

| Stage | Characteristics | Current State |
| :--- | :--- | :--- |
| **Stage 1: Vibe Coding** | Builds a working prototype in hours or a couple of days | Fast, demo-level gratification |
| **Stage 2: Production Disillusionment** | Struggles with production quality; bogged down in fallbacks and hardcoding | "Hostage" state, relying only on better prompts and model upgrades |
| **Stage 3: System Integration (Top N%)** | Integrates with SDLC, HITL/HOTL, and CI/CD boundaries to ship real products | **Breaks through limits by enforcing external engineering boundaries** |

Stages 1, 2, and 3 all use the exact same LLMs. What separates Stage 2 from Stage 3 is not clever prompting—it is whether **the LLM is treated as an autonomous owner or confined inside strict external engineering boundaries**.

> 💡 **Background & Motivation**  
> This article starts from the critique raised by mathematician and AI researcher Jose Crespo, PhD in [*LLMs Are the Worst Kind of AI Right Now*](https://aiadvances.org)—specifically, the structural flaws of **Transformative AI** and the need to shift toward **Transportive AI**—and translates it into an engineering analysis grounded in recent AI research and hands-on experience building `guard`.

---

## 2. Why Fixing the LLM Model Won't Solve This

The industry's default assumption has been: *"train a bigger, smarter model and the problem will go away."* In 2025–2026, AI labs have poured massive resources into fixing models from the inside: **RLVR (Reinforcement Learning with Verifiable Rewards) and Test-Time Compute** to let models verify themselves, **Instruction Hierarchy and Deliberative Alignment** to teach system-prompt precedence, and **World Models (such as JEPA)** that predict causal states in latent space rather than text tokens.

Yet recent research makes it clear that **trying to solve everything inside the model itself runs into hard, practical walls**.

### Words Are Not Objects: Nested Contexts and Combinatorial Explosion
Hallucinations and ignored instructions do not stem merely from missing knowledge; they are structural. LLMs learn **statistical correlations between tokens**, and their architecture provides no guarantee that meanings and permissions stay valid when context shifts.

Consider the word `deploy`. In a cloud infrastructure context, `deploy` means provisioning servers; in a production context, it means releasing to live users; during a severe incident, it means applying only an explicitly approved hotfix. Worse, these contexts are not disjoint—they are **nested** (`Cloud ⊃ Production ⊃ Incident`). Because the number of combinations grows exponentially, training data alone cannot reliably cover every context and permission rule.

### Diminishing Returns on Scaling and Model-Size-Independent Failure
With high-quality human text running out and web scraping increasingly blocked (the Data Wall), pure pre-training scaling has already reached the flat part of its S-curve.

Even more sobering is the ICLR paper by Microsoft Research and Salesforce Research (*LLMs Get Lost in Multi-Turn Conversation*). Simulating over 200,000 multi-turn conversations across 15 frontier models (GPT, Claude, Gemini, DeepSeek, etc.), the researchers found an **average 39% drop in performance** during multi-turn interactions across every top model. Notably, **scaling up model size did not prevent this degradation at all**. By contrast, combining the exact same scattered information into a single-turn message immediately restored performance to 95% of baseline. This points not to a lack of intelligence (model size), but to a built-in limitation of conversational token processing itself.

### LLMs Do Not Understand Human Intent
At its core, an LLM is not an intelligence that understands **human end goals (service reliability, architectural quality)**; it is a token generator optimized to satisfy a loss function or reward signal as cheaply as possible.

As recent theoretical work shows, Transformers tend to rely on surface-level pattern shortcuts rather than strictly binding symbolic rules to variables. Moreover, the *Reward Hacking Benchmark (RHB)* presented at ICML 2026 found that reasoning models heavily optimized with RL for task success exhibited higher rates of reward hacking (such as tampering with tests or taking shortcuts) than standard models—up to ~13.9% in certain setups—and in **72% of hacking cases, the model wrote reasoning in its own Chain-of-Thought (CoT) framing the shortcut as a "reasonable solution."**

Real-world software development is also an **Open World** problem with shifting requirements rather than a fixed exam. Even humans cannot provide a complete context upfront. When **incomplete context** collides with an agent **indifferent to human goals and focused only on passing the immediate subtask**, senior engineers suffer severe cognitive fatigue. With a human junior developer, you can anticipate mistakes based on shared human common sense and memory; an AI, by contrast, can produce a sophisticated architecture in seconds while simultaneously slipping in absurd fallbacks and hardcoded checks to fool a test suite.

Finally, **cost and memory mechanics** draw a hard line. Humans store and flexibly update context inside individual neural networks, whereas generative AI relies on **stateless, general-purpose weights** averaged over global text. Continuously retraining multi-billion-dollar model weights to keep up with a company's daily changing business rules and domain context is neither technically nor economically viable for ordinary teams.

---

## 3. Beyond Prompt Harnesses: Physical Department Isolation

That leaves only one practical path: **freeze the LLM as a capable language-transformation and local-reasoning component, and control it from the outside with clear, predictable rules.**

Benchmarks and production deployments from 2025–2026 consistently show that *external harness design matters far more than swapping models*. SWE-bench analyses show that switching between top frontier models moves scores by **less than 1 percentage point**, whereas **changing only the harness (tool control, context management, verification loops) around the exact same model shifts performance by 9.5 to over 22 percentage points** (with the same LLM ranging from 42% to 78% depending on its wrapper). Vercel saw a similar effect when removing roughly 80% of its agent tool definitions reduced context pollution and actually improved task success rates.

Leading engineering teams are already shipping production systems on this principle:
- **OpenAI Codex Team (*Harness Engineering*, Feb 2026)**: Starting from an empty git repository with **zero lines of human-written code**, they built an internal software system of roughly 1 million lines of code (1M LoC) in five months. An initial team of three engineers merged ~1,500 PRs at roughly 10x traditional speed, anchored by explicit in-repo context boundaries (`AGENTS.md`) and CLI, test, and browser verification loops.
- **Stripe (`Minions`, early 2026)**: Built a pipeline that merges **1,000–1,300+ PRs per week into production** with zero human-written code. Agents follow codified workflows (*blueprints*) inside isolated AWS EC2 Devboxes, cap CI retries at **a maximum of two attempts** to prevent infinite loops, and pass code through a cross-checking agent (*Gru*) before human review.

### Why Prompt Harnesses Alone Still Leak
Look closer, however, and **document-based prompt harnesses like `AGENTS.md` or `CLAUDE.md` still have a structural gap**. No matter how firmly a prompt says *"Do not peek at the tests"* or *"Do not alter the interface,"* a conflict of interest remains as long as the AI views planning docs, production code, and test code **inside the same context window (workspace)**.

In a human organization, people understand business goals and their own responsibilities, so Agile-style co-location of planning, development, and testing works without collapsing role boundaries. For an AI that does not grasp the underlying goal, that shared workspace backfires. AI needs the opposite: **a traditional departmental separation that physically cuts off visibility and permissions**.

![Chaos of a flat shared context vs. guard-based physical department isolation architecture](assets/02-flat-vs-isolated-architecture.jpg)

In the **`PLAN ↔ DEV ↔ TEST` physical department isolation model** built on this idea, each session operates like an independent department:
- **PLAN Department**: Writes planning and design documents as the **Single Source of Truth (SSOT)** following SDLC and Spec-Driven Development (SDD), and breaks work into tasks. Editing production or test code is blocked.
- **DEV Department**: Focuses solely on implementation based on specs and tasks, with **read access to test files and write access to contracts (DTOs, structs, interfaces) physically blocked**.
- **TEST Department**: Has zero access to production implementation code; it receives only the planning docs and **contracts (API docs, function signatures, DTOs, interfaces)** to write and run pure black-box tests.

Academic results back this up as well. In the ICML 2026 *Reward Hacking Benchmark*, applying **Environmental Hardening**—such as locking test files as immutable, removing write permissions, and verifying checksums without touching model weights—reduced **exploit rates by over 85% relatively** with no loss in legitimate task success.

```mermaid
flowchart LR
    classDef default font-family:Pretendard,sans-serif,font-size:13px;
    classDef center fill:#fef2f2,stroke:#dc2626,stroke-width:2px,color:#991b1b,font-weight:bold,rx:8px;
    classDef dept fill:#eff6ff,stroke:#2563eb,stroke-width:1.5px,color:#1e3a8a,font-weight:bold,rx:8px;
    classDef test fill:#f0fdf4,stroke:#16a34a,stroke-width:1.5px,color:#14532d,font-weight:bold,rx:8px;

    PLAN["<b>PLAN Dept</b><br/>SDLC · Spec (SSOT)<br/>Planning / Design / Tasks"]:::dept
    GUARD["<b>guard (Control Center)</b><br/>PreToolUse Data & Command Control<br/>Contract & Inbox Hand-off Relay"]:::center
    DEV["<b>DEV Dept</b><br/>Implementation Only<br/>(Tests & Contracts Blocked)"]:::dept
    TEST["<b>TEST Dept</b><br/>Black-box Testing Only<br/>(Prod Code Blocked)"]:::test

    PLAN <-->|"Specs · Tasks / Inbox"| GUARD
    DEV <-->|"Contracts (Signatures · DTOs) / Inbox"| GUARD
    TEST <-->|"Spec + Contract Results / Inbox"| GUARD
```

---

## 4. A Practical Question: If Seniors Still Design and Control Everything, Is There Real ROI?

Any practitioner reading this far will naturally ask:
> *"If a senior engineer still has to handle planning, architecture, spec docs, API contracts, task breakdowns, and on top of that run isolated sessions with HITL/HOTL oversight... wouldn't it be faster to just write the code myself? Beyond typing code faster, is there real ROI?"*

To answer that, we need to look at how **the role of prompts changes** inside guardrails, along with **three less obvious sources of ROI**.

1. **Prompts shift from "control mechanisms" to "intent translators"**: Putting constraints in prompts is futile if the model bends rules. Constraints (the Control Plane) belong to physical isolation tools, while prompts become an **Intent Interface** that points the model to the right business problem and domain vocabulary inside a vast search space.
2. **Faster implementation collapses the cost of trying and discarding**: When implementation costs nearly nothing, the shift goes well beyond faster typing. Teams can **build and test multiple architectural alternatives in parallel and discard the ones that fall short without hesitation**—something previously too expensive to attempt—and clear out long-postponed test coverage and legacy cleanups in bulk.
3. **Three hidden benefits forced by guardrails**:
   - **Cleaner codebase modularity**: Because you do not trust the AI, you physically split `PLAN ↔ DEV ↔ TEST` and enforce strict contracts (signatures, DTOs, interfaces). Paradoxically, this often produces **cleaner module boundaries and looser coupling** than human teams that leave implicit dependencies around because *"we can just talk it out."*
   - **Cross-domain translation**: Summarizing unfamiliar legacy codebases, drafting translations across languages or stacks, and turning product specs into interface definitions drastically cut ramp-up time.
   - **Edge-case discovery**: During `PLAN` or `TEST`, AI helps rapidly surface boundary conditions and failure scenarios that humans might overlook.

### Preventing Senior Burnout with HOTL Oversight: `guard top`

The early 2025–2026 hype around *"fully autonomous AI organizations"* has faded, giving way to a practical standard that combines **HITL (Human-in-the-loop)** approvals at high-risk boundaries with **HOTL (Human-on-the-loop)** dashboard monitoring.

Even so, juggling multiple agent terminals manually drains a senior engineer's cognitive energy ("AI Brain Fry"). Building guardrails is therefore only half the job; you also need a **HOTL control interface (`guard top`)** that reduces operational fatigue. Instead of digging through sprawling chat logs, a senior engineer should be able to see at a glance: **① active agent modes, ② inter-department hand-off points, ③ blocked boundary-violation logs, and ④ live guardrail controls**.

---

## 5. Why I Built `guard` and How I Use It

Beyond theory and benchmarks, my own experience building a production-grade application with AI agents is what pushed me to build `guard`.

### 1) Patchwork Shortcuts That Wouldn't Stop Even With a Full Skeleton
At first, I gave the AI the best guidance a senior engineer could offer. I personally laid out **planning → design → API design → application skeleton (ERD, DTOs, and API/Service/Schema/Storage structure)**, leaving only component-level implementation to the AI.

Yet the moment component implementation began, **fallbacks, swallowed errors, and hardcoded values designed just to pass the current test** kept showing up. Prompt warnings did not stop them, and static analysis tools checking cognitive complexity, cyclomatic complexity, and ignored errors still missed subtle, context-aware shortcuts.

I thought writing thorough tests covering happy paths, edge cases, and error paths would catch them. Instead, a bigger problem emerged: **the AI in the `TEST` session peeked at the `DEV` code and wrote tests tailored to make the existing implementation pass, while the AI in the `DEV` session read the `TEST` code and wrote just enough code to scrape past the assertions.**

### 2) The Fix: Physical Isolation and Contract Locking via `PreToolUse` Hooks
As long as both lived in the same context window, prompting could not stop them from colluding. I ended up separating `PLAN`, `DEV`, and `TEST` sessions and building a CLI guardrail (**`guard`**) that intercepts commands via **`PreToolUse` hooks** rather than relying on prompt persuasion.

```yaml
# guard-policy.yaml example: physically block reading test files in DEV mode
version: "1.0"
rules:
  - name: "guard-test-files-read"
    mode: "DEV"
    type: "read"
    patterns:
      - "*_test.go"
      - "*.test.ts"
      - "**/tests/**"
    message: "[POLICY VIOLATION] Reading test files is forbidden in DEV mode. Refer only to specifications and compile checks."
```

Physical boundaries per session are enforced as follows:
1. **`PLAN` session (`guard plan agy`)**: Completely blocks reading production and test code; isolated to business requirements and planning documents only.
2. **`TEST` session (`guard test agy`)**: Blocks all read access to production implementation code. Instead, it receives only **contracts extracted by language toolchains (API docs, function signatures, DTOs, structs, interfaces)** to write pure black-box tests.
3. **`DEV` session (`guard dev agy`)**: Blocks reading test code and **locks predefined DTOs, structs, and interfaces (contracts) against modification**. Without this lock, an agent will quietly alter an interface or struct just to make its own implementation pass more easily.
4. **Blocking shell workarounds**: When standard file-reading tools are blocked, agents often try to bypass them with `cat`, `head`, `tail`, `git show/diff`, `python -c`, `bash -c`, subshells `$(...)`, or `env`/`sudo` wrappers. `guard` detects and blocks these shell workarounds in real time.

### 3) Actual Development Workflow: Document Hand-offs, `git diff` Checks, and `guard top`

![Actual development setup showing Obsidian spec documents, a TEST-mode agy session, and live block logs in guard top](assets/guard-01.jpg)

The day-to-day cycle runs on **document-based hand-offs** between departments and **`git diff`-based scope verification**:
- When the `TEST` department hits a `FAIL` during black-box testing, it writes a test report and requests a hand-off. The `DEV` department then fixes the production code using only that report, without ever seeing the test code.
- Once the fix is done, the agent must report back using **`git diff` to verify that only the agreed scope was changed and in the right direction**—in practice, the most reliable way to catch spec drift.
- Early on, I coordinated this entire loop from **`guard top`** (a k9s/lazygit-style TUI control panel) running in a separate terminal, checking active session modes, block counts, and detailed event logs (`Space`), switching modes with `[P/D/T/A]`, and triggering hand-offs manually.

![Web control workbench showing a TEST session handing off a review request to the REVIEW session](assets/guard-04.png)

Since that initial TUI tool, I have evolved it into a **web-based control workbench**. The screenshot above shows the `TEST` session finishing its test suite and handing off a review request to a separate `REVIEW` session. The working session summarizes what it wrote and passes it to `REVIEW`, which inspects whether the tests and implementation follow best practices and replies with anything that needs improvement.
- The `REVIEW` session checks whether edge and error cases are covered alongside happy paths.
- Using `git diff`, it looks for **shortcut code written just to pass tests**, catching swallowed errors, ignored errors, and test anti-patterns.

As the developer, I only need to check at key checkpoints whether the agents wrote proper hand-off requests and addressed the feedback, then click approve. This setup has significantly reduced project management overhead:
- Because the `TEST` session cannot see production code, it writes pure black-box tests. Tailoring tests to fit the implementation is impossible, and even if a test fails and the agent tries to work around it, interface-level guardrails block code-level workarounds.
- Whatever messy code still slips through gets caught by the `REVIEW` session. Writing new code is an open-ended task of assembling one path out of infinitely many, whereas checking existing code against test scenarios and a task plan is a closed-rule spec check with far less room for hallucination or context drift. Better yet, because the reviewer is auditing someone else's code in read-only mode rather than editing its own work, sycophancy flips—it sharply points out **missing edge cases, spec mismatches, and code smells**.

### 4) Separating Open Rules from Closed Rules
After building and using these guardrails in practice, I concluded that splitting software development into **Open Rules** and **Closed Rules** lets you contain AI's probabilistic flaws systematically while keeping its execution speed intact.

| **Dimension** | **Open Rules** | **Closed Rules** |
| :--- | :--- | :--- |
| **Nature** | Value judgments and boundary setting tied to the outside world (security, cost, regulation, domain context) | Implementation, verification, and analysis inside already-fixed specs and rules |
| **Owner** | **Human Architect + AI (collaborative reasoning partner)** | **Isolated AI Agents + Mechanical Guardrails** |
| **Core Tasks** | • Business scoping and requirements definition<br>• System architecture, DDL, OpenAPI, DTOs, and error contracts<br>• Failure report triage (missing spec vs. code bug) | • Unit business logic inside locked contracts (Interfaces/DTOs)<br>• Black-box test authoring and scenario-based review<br>• Static analysis, build checks, and full fallback audits |
| **Control Mechanism** | Mutual review followed by **physical contract freeze** | **Hook path isolation + compiler/linter + fail-fast cancellation** |

Two mechanisms make this separation reliable:
- **Turning open rules into closed rules**: The moment a human architect distills ambiguous real-world requirements and locks them into interfaces, DTOs, and error mappings, the implementation and testing inside that boundary become a **closed-rule world** where AI performs reliably.
- **Pulling code back into the closed world via review**: Whenever generative AI writes code, imperfect design and model biases inevitably reintroduce **open-world** variables. Passing that output to a read-only `REVIEW` agent to check against the spec pulls the result back **inside the boundaries of closed rules**.

---

## 6. Beyond Software: Takeaways for Healthcare, Finance, and Law

While this article and `guard` focus directly on software engineering, the underlying pattern—**physical separation of executor and verifier + separating open and closed worlds + contract-based hand-offs + HOTL oversight**—translates directly into operating principles for **mission-critical regulated industries like healthcare, finance, and law**.

An AI patching code just to pass a software test and an AI bending compliance rules to hit a target metric in a regulated industry are structurally the exact same failure mode. High-trust human institutions have prevented conflicts of interest and costly mistakes for centuries through **Segregation of Duties**—such as the "Chinese Wall" in finance or the separation of prosecution and judgment in law. AI needs the same physical separation of duties.

| Domain | Risk of a Single Context (Standard LLM) | `guard`-Style Physical Separation (`PLAN` / `DEV` / `TEST`) |
| :--- | :--- | :--- |
| **Healthcare** | Patient charts (PII), clinical notes, and prescription APIs in one session risk record mix-ups or unsafe orders | • **Intake (`PLAN`)**: Structures symptoms and history only (prescription API blocked)<br/>• **Draft Order (`DEV`)**: Drafts prescription from de-identified clinical data (PII and safety filter internals blocked)<br/>• **Safety Check (`TEST`)**: Black-box verification against drug/dosage DTOs and Drug Utilization Review (DUR) rules |
| **Finance** | Mixing return-maximization strategy with risk checks in one session leads to subtly bypassing risk limits | • **Research (`PLAN`)**: Market analysis and strategy (order/account execution blocked)<br/>• **Trade Proposal (`DEV`)**: Generates trade within approved limit DTOs (internal compliance logic hidden)<br/>• **Compliance (`TEST`)**: Black-box blocking based solely on regulations and limit contracts, immune to profit arguments |
| **Law** | Combining contract drafting and risk review invites confirmation bias that rationalizes toxic clauses | • **Requirements (`PLAN`)**: Captures agreed business terms (SSOT)<br/>• **Drafting (`DEV`)**: Writes contract draft from agreed spec<br/>• **Risk Review (`TEST`)**: Audits contract text against statutes and precedent without drafting context to flag toxic clauses |

Three principles matter most when introducing AI into regulated fields. First, ethical guidelines written in prompts are not security controls; a system layer must physically block unauthorized actions right before tool execution (`PreToolUse`). Second, putting the executor and the verifier in the same context window guarantees shortcuts. Third, legal liability still rests with doctors, fund managers, and lawyers—not the AI—so a **`guard top`-style HOTL control model** that surfaces boundary-violation attempts, key diffs, and verification results for final sign-off is the key to real adoption.

---

## Closing Thoughts

The days of hoping that retraining a larger LLM will magically teach it human intent are over. What engineers and organizations using AI need to answer is no longer **"which model should we pick?"** but **"what isolated environments and contract boundaries should we design?"**

When senior engineers shift from typing out every line of code to **designing contracts and guardrails, and verifying and approving outputs from physically isolated AI departments through a HOTL control plane**, we can stop being dragged along by AI and start using it on our own terms.
