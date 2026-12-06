# Design, ethics and assignment coverage

This is implementation evidence and a preparation aid, not the final group report. The supplied **Ethical Digital Design — DPG Project Instructions (Weeks 15)** requires a concept, research, a clickable prototype, a report and a pitch. The implemented website provides the prototype and engineering evidence. It does not complete the research, presentation or report by itself.

## Concept and users

Goal: help people interpret suspicious links and practise everyday digital safety without accounts, tracking or automatic link visits. Primary SDG: 4, target 4.4; digital skills relevance is supported by [UN SDG 4](https://sdgs.un.org/goals/goal4). Digital skills gaps motivate inclusive educational design ([ITU, 2025](https://www.itu.int/en/mediacentre/Pages/PR-2025-11-17-Facts-and-Figures.aspx)). These sources do not establish that ScamShield improves outcomes.

Primary users: students and everyday internet users. Secondary users: educators demonstrating scam literacy. Edge user: someone with low digital literacy or low vision using a small screen. Context: locally served browser application, EN/RU/KK, internet only for installation and voluntary external reading.

Two **design personas, not research participants**:

- Daniyar, 20, student: receives links in messaging apps, wants quick explanations, uses a phone and laptop. Needs a brief check and a clear next action.
- Aigul, 58, occasional internet user: wants plain language and larger text. Needs explicit controls, no time limits, no guilt or blame. Age does not imply a particular ability; this is a hypothesis to test.

Proposed evaluation indicators, **not measured results**: (1) at least 80% of a future consenting test sample completes the check-to-explanation flow unaided; (2) median score improvement of at least one question on a separate comparable pre/post literacy exercise; (3) at least 90% correctly state that 0 heuristic points is not a guarantee. The third measures avoided overconfidence. Do not automatically collect these metrics in the app; conduct a separately consented, minimal research exercise.

## Supplied survey and evidence boundaries

The supplied survey PDF shows 9 responses overall (8 for willingness to use), not 20 or a representative sample. Three aggregate design inputs from page 4 and page 3:

| Observed aggregate | Product response | Limit |
|---|---|---|
| 6/9 selected link risk checker | Prominent link-checking action on Home | Preference is not proven effectiveness |
| 8/9 selected clear explanation of results | Each signal has a plain-language explanation and weight | Comprehension still needs testing |
| 5/9 selected fake websites looking real as the main difficulty | Lesson and practice distinguish appearance, HTTPS and actual host | This MVP does not inspect webpage appearance |

No interview transcript, interview result or invented respondent is included. No raw/free-text survey responses are shipped in the public project. Further responses are not required for software development, but the assignment's 3+ interviews/expert talks remain a real research task. Research involving minors requires the assignment's guardian-consent safeguards; the code does not resolve missing research consent.

## User flow

```mermaid
flowchart TD
  A[Onboarding and language] --> B[Privacy information]
  A --> L[Learning center without consent]
  B --> H[Home]
  H --> C[Link checker]
  C --> D[Explicit consent for this check]
  D --> R[Risk signals and limitations]
  R --> L
  L --> Q[Optional quiz and explanations]
  H --> S[Settings and optional local persistence]
  S --> X[Confirm local deletion]
  X --> A
  H --> G[Scam reporting guidance]
```

The risk result is a distinct state of the Link Checker rather than a separately navigable URL. Submitted addresses never enter the browser address bar. Quiz exit is always available. Users may skip onboarding into lessons, and consent is not required for learning.

## Human rights and ethical decisions

| UDHR relation | Potential harm | Concrete mitigation |
|---|---|---|
| Article 2: non-discrimination | Excluding language groups; overflagging international domains | EN/RU/KK, weak IDN weight, explicit language-is-not-fraud explanation |
| Article 12: privacy | Sensitive tokens in submitted links | Local API, no logging/storage of URLs, explicit warning, per-check consent |
| Article 19: expression | Incorrectly labelling a legitimate domain as fraudulent | Signal-based wording, no deny list, no blocking, no definitive verdict |
| Article 26: education | Registration/paywall barriers | Free lessons and quiz without an account or consent to link processing |

| Principle | Implemented decision |
|---|---|
| Privacy | No tracking or URL history; settings persistence off by default |
| Transparency | Public rules, thresholds, weights and known false positives |
| Autonomy | Consent for each check; optional practice; visible exit |
| Inclusion | Three languages, scalable text, keyboard-native controls |
| Safety | No visit, fetch, DNS lookup, expansion or clickable result URL |
| Fairness | No premium feature gates; no language-based fraud verdict |
| Accountability | Source, tests, verification record and limitations included |
| Sustainability | Static local lessons, small API, no external inference calls |

**Nudge audit:** rejected dark pattern: forced registration or a prechecked consent box to access educational material. Ethical nudge: after a result, a plain invitation to practise; it has an equally visible “Not now” control, is dismissible for the current session and carries no reward pressure or penalty. No countdowns, streaks or misleading safety badges.

## Data map and privacy principles

| Data | Purpose | Location / who can access | Retention / control |
|---|---|---|---|
| URL typed by user | Text-only heuristic check | Current browser field, local API memory; anyone with access to that session/device | Field cleared after success/navigation; server references released after request; physical secure erasure not guaranteed |
| Per-check consent boolean | Require deliberate submission | Browser memory and request body | Reset on submission or navigation; not retained as a consent record |
| Signal codes/score | Explain rules | Browser memory | Cleared on navigation/new input; not logged/exported |
| Language, text size | Accessibility | Memory by default; optional localStorage on this browser | Until page close by default; until opt-out/clear if saved |
| Read lesson IDs | Progress display | Same optional localStorage key | Same retention; no quiz answer history |
| Connection metadata | HTTP transport | Local server/network stack | No application access logs; external OS/network tooling is outside app control |
| Exported educational content | Reuse without vendor lock-in | User's downloaded JSON | User manages the downloaded file; app deletion does not delete downloaded files |
| Name, email, telephone, payment details | Not needed | Not requested | No fields for these data |

Applied design intentions: minimisation, purpose limitation, transparency, short retention and user control. The consent checkbox is an interaction safeguard, not a legal conclusion or a compliance audit. Actual legal obligations depend on deployment, operators, jurisdiction and research practices. LocalStorage is not encrypted. Other people using the same browser profile can see saved preferences/progress. Revoking saving deletes persisted data but leaves current preferences in memory; Clear Local Data also resets in-memory application state.

## Accessibility and content

Implemented: semantic headings/main/nav, skip link, native buttons/labels/checkboxes/radio groups, visible focus ring, text labels with risk icons, live error and quiz feedback, focus on new screens and result heading, document `lang`, system fonts, relative text sizes, reduced-motion support. SVG decoration is hidden from assistive technology. Mobile navigation wraps to two rows rather than requiring a narrow horizontal scroller. Text, not colour alone, conveys risk.

Targets for review: WCAG 2.2 AA 1.4.3 contrast; 1.4.4 resize text; 1.4.10 reflow; 2.1.1 keyboard; 2.4.7 focus visible; 3.3.2 labels; 4.1.3 status messages. These are targets, **not a claim of full conformance**. Check the actual verification record. NVDA/screen-reader evaluation, low-vision participant testing and native Kazakh proofreading are outstanding. Some secondary labels are smaller than body text; essential prose remains scalable. Translation quality and user comprehension must be tested, not assumed.

## Personalisation and AI

Only the selected language, text size and optional read-state personalise the interface. There is no profiling, ranking, recommender, adaptive scoring or AI model in the running product. The risk function is deterministic and auditable. Users can disable persistence or clear it. Development assistance from Codex is disclosed in README; it must not be confused with autonomous AI risk analysis in the product.

## DPG self-check (nine assignment indicators)

Statuses are an internal prototype self-check, not DPGA recognition. “Met” below means implemented evidence for this package, not an external decision.

| Indicator | Status | Evidence / remaining work |
|---|---|---|
| SDG relevance | Met | Documented SDG 4.4 educational use; impact not measured |
| Open licensing | Met | MIT for original code/content/logo; dependency licences retained separately |
| Clear ownership | Planned | Generic contributor notice; real team owner, members and maintenance contact must be supplied before public release |
| Platform independence | Met | Browser client and open Go/Node toolchains; Docker optional |
| Documentation | Met | README, API, local startup, rules, limitations and verification |
| Non-personal data extraction | Met | Versioned JSON export of all original educational materials, explanations and rules |
| Privacy and applicable law | Planned | Data minimisation implemented; legal/deployment/research review not performed |
| Standards and best practices | Planned | HTTP/JSON, validation, tests and accessibility features; full accessibility/security audit outstanding |
| Do no harm | Planned | No URL visits/tracking, no certainty claim, recovery guidance and no public user content; residual harms need user testing |

The [DPGA standard](https://www.digitalpublicgoods.net/standard) distinguishes recognition from self-assessment. No registry listing or certification is claimed. MIT permits reuse and modification without a registration/payment barrier. Original educational content uses the same MIT licence for simple redistribution; linked source articles retain their owners' terms.

## Sustainability and governance proposal

No operational funding or maintenance organisation has been confirmed. Proposed owner: the actual student team, to be named by that team. Proposed maintenance: review dependencies and translations before each release; use fictional examples in bug reports; require tests for rule changes; explain weight changes in a changelog. Contributions can be submitted as patches after the team publishes an agreed repository; no repository URL or contact is invented here.

Environmental choices: local deterministic processing, no LLM calls, no web crawling, no remote fonts/video, static content bundled once. Energy savings have not been measured. Exit plan: keep a final source ZIP, MIT licence and learning JSON available; label the rules as no longer maintained; users can delete browser data without contacting a server. No account data needs migration. Downloaded files are under users' own control.

## Risk pre-mortem

| Harm | Mitigation | Residual risk / future check |
|---|---|---|
| False reassurance causes a user to trust a harmful link | Never say “safe”; explain 0 points; no click-through; independent verification advice | User may still interpret a low score as approval; test comprehension |
| Sensitive information is pasted into a URL field | Explicit warning, local-only processing, no logging/storage/echo, consent each time | Browser extensions/OS memory or a modified deployment can expose data; audit deployment |
| Exclusion or unfair suspicion of language groups | Three languages, large text, optional learning, IDN caveat and low weight | Native language QA, assistive-tech and diverse-participant testing remain necessary |

Tradeoff: privacy-preserving text-only checks cannot detect malicious page content or real redirects. Better detection via external reputation services would introduce data transfer and dependency costs; that is intentionally outside this version. International-domain detection is transparent but still imperfect; future evaluation may justify removing or changing its weight.

## Coverage of all 14 assignment components

| # | Component | Package evidence | Still required for academic submission |
|---|---|---|---|
| 1 | SDG and problem | SDG 4.4, UN/ITU/FTC/FBI references | Team's written problem argument and properly integrated citations |
| 2 | Goal and success | Goal and three proposed indicators | Real evaluation, not fabricated success numbers |
| 3 | Audience | Primary/secondary/edge users, two labelled personas | Validate/refine with research |
| 4 | Rights | Rights-risk-mitigation table | Integrate into report |
| 5 | Principles | Eight concrete design decisions | Team explanation and critical analysis |
| 6 | Ethical research | Supplied aggregate survey informs three choices | Real 3+ interviews/expert talks, consent evidence, limitations |
| 7 | Design/prototype | Working app with more than five screen states, onboarding and privacy | Demo link/record or local demonstration plan agreed with tutor |
| 8 | Accessibility | Implemented features and documented test targets | Full WCAG and participant checks, translation review |
| 9 | Behaviour | Refused forced registration; optional practice nudge | Incorporate nudge audit |
| 10 | Personalisation/AI | Deterministic rules, explicit settings, development-AI disclosure | Course Week 14 reflection if required |
| 11 | Data protection | Data map, consent and deletion UI | Deployment/legal review; do not claim certification |
| 12 | DPG | All nine statuses with evidence | Confirm ownership and remaining planned items |
| 13 | Sustainability | Honest proposal and exit plan | Team agreement on actual maintenance/funding |
| 14 | Risk pre-mortem | Three harms with mitigations and residual risk | Team's critical discussion |

The final report (suggested 20–25 pages), 10-minute pitch, team contribution table, at least four course readings and AI-use statement are separate deliverables. This package does not invent them, the students' personal contribution, or interview evidence. Confirm with the tutor how this AI-assisted implementation can be used under the supplied Level C rules.
