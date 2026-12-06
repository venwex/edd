# ScamShield

**Check. Understand. Learn.**

ScamShield is an educational website that helps people recognise warning signs in suspicious links and understand common online scam techniques. It combines a link checker with simple explanations, short lessons and interactive practice.

The project was developed for the **Ethical Digital Design** assignment as a prototype of a potential **Digital Public Good**. Its central question is:

> How can we help people make more informed decisions online without collecting unnecessary data, excluding users or creating a false sense of safety?

## The problem

A message may look like it comes from a bank, a delivery service or someone we know. It may ask us to verify an account, claim a reward or act immediately. A familiar logo, a convincing design or an HTTPS address can make the request seem trustworthy, even when further checking is needed. These are common features of phishing and impersonation described by the [FTC](https://consumer.ftc.gov/articles/how-recognize-avoid-phishing-scams) and the [FBI](https://www.fbi.gov/how-we-can-help-you/common-frauds-and-scams/spoofing-and-phishing).

For a user, the difficulty is not only noticing something suspicious. It is also understanding **why it deserves attention and what to do next**. A warning without an explanation may leave the person confused, while a simple “safe” label may encourage too much trust.

ScamShield addresses this educational need. Its goal is to help users pause, examine warning signs and practise making informed choices. It does not promise to detect every scam or prevent every loss.

## Where the idea came from

The course assignment asks teams to design a Digital Public Good connected to a UN Sustainable Development Goal and show how ethical principles affect real design decisions.

ScamShield applies that brief to an everyday situation: **receiving a link and being unsure whether to trust it**. The concept combines two activities that support each other:

- **Check:** examine the text of a link and explain the warning signs found.
- **Learn:** use short lessons and fictional scenarios to understand those signs beyond a single check.

The main design constraint is privacy: users should not have to create an account or give up a history of their browsing concerns to access basic safety education. This shaped the choice to process links locally, avoid tracking and make learning available without registration.

### What the initial survey told us

The initial project survey contained **9 responses**. Three findings helped shape the prototype:

| Initial finding | Design decision |
|---|---|
| 6 of 9 respondents selected a link risk checker as a useful feature. | Make link checking a main action on the home screen. |
| 8 of 9 selected clear explanations of results as a reason to trust the platform. | Explain each detected signal instead of showing only a score. |
| 5 of 9 identified realistic-looking fake websites as their main difficulty. | Include lessons and practice about why appearance and HTTPS do not prove trustworthiness. |

These are early design inputs from a small sample, not evidence that the product is effective or that the findings represent all users. The website does not inspect the visual appearance of other websites. No completed interviews or additional research results are claimed here. More research and usability testing are still needed.

## Who it is for

ScamShield is intended for students and everyday internet users who encounter unfamiliar links in messages or on social platforms. Educators can also use it to demonstrate basic digital safety concepts.

The design also considers people who may be excluded by a more technical interface: users with limited digital experience, people who need larger text, and those who prefer a different language. The interface and learning materials are available in **English, Russian and Kazakh**.

## Connection to SDG 4

The project's main connection is **SDG 4: Quality Education**, specifically **Target 4.4**, which concerns relevant skills for young people and adults. Its indicator includes information and communications technology skills. See the [UN description of SDG 4](https://sdgs.un.org/goals/goal4).

ScamShield aims to contribute through accessible digital safety education: understanding suspicious requests, reading addresses carefully and knowing when to verify information independently. The [ITU's Facts and Figures 2025](https://www.itu.int/en/mediacentre/Pages/PR-2025-11-17-Facts-and-Figures.aspx) also highlights the importance of digital skills for meaningful participation online.

This is a proposed contribution, not a measured impact. Future evaluation should examine whether users understand the explanations, improve their answers in practice and recognise that a low score is not a safety guarantee.

## What users can do

1. **Get started:** choose a language and read how the application handles data.
2. **Check a link:** give consent for that check and receive an explanation of the signals found.
3. **Understand the result:** see why each signal matters, its limitations and suggested next steps.
4. **Learn and practise:** explore three short lessons and six interactive questions with feedback.
5. **Stay in control:** adjust text size, optionally save learning progress or delete local data.
6. **Find guidance:** read what to do after a suspected scam and how to seek help through verified channels.
7. **Reuse the materials:** export educational content in all three languages as JSON, without personal data.

The application provides reporting guidance; it does not receive reports, contact authorities or recover money.

## How ethics shapes the design

Ethics is part of the user experience, not just a separate statement in the report.

| Principle | How it appears in ScamShield |
|---|---|
| Privacy | No accounts, tracking or saved link history. Submitted URLs are not shared with external scanning services. |
| Transparency | Explain the rules and their limitations. A score is not presented as a probability of fraud. |
| Autonomy and consent | Request consent for each check. Lessons remain available without it. |
| Inclusion | Offer three languages, adjustable text size, keyboard controls and plain-language explanations. |
| Safety | Never open a submitted link automatically or describe it as guaranteed safe. |
| Fairness | No paywalls or premium safety features. An unfamiliar language or international domain is not treated as proof of fraud. |

The project deliberately rejects **forced registration** as a dark pattern. Its ethical nudge is an optional invitation to practise after reading a result. Users can dismiss it or leave the quiz without penalties, countdowns or pressure to maintain a streak.

These choices relate to the assignment's discussion of privacy, non-discrimination, access to education and preventing harm. The fuller rights mapping, data map and risk assessment are in [Design and Ethics](docs/DESIGN-AND-ETHICS.md).

## Why a Digital Public Good?

ScamShield is designed around open access and reuse: the original code and learning materials use an open licence, the application runs in a browser, and educational content can be exported without user data. It does not depend on paid APIs or require an account.

The project uses the [Digital Public Goods Standard](https://www.digitalpublicgoods.net/standard) as a framework for self-assessment. **It is not a certified or officially recognised DPG.** Ownership, long-term maintenance, accessibility evaluation and privacy review still require further work.

For the course, this repository provides the working prototype and supporting design documentation. The group report, presentation, real research evidence and individual contribution records remain separate parts of the assignment.

## Current scope and limitations

This is an educational prototype. The checker examines **URL text only**, using transparent rules. It does not visit websites, inspect their content or guarantee that a link is safe. Even a score of **0** can occur for a harmful link, and legitimate links may trigger warnings.

The project's effect on learning or scam prevention has not been measured. Full accessibility conformance, native-language review and readiness for public deployment are not claimed. Build results, environment restrictions and unresolved development-dependency advisories are recorded in [Verification](docs/VERIFICATION.md).

## Run locally

The project uses **Go + Gin** for the backend and **React + TypeScript + Tailwind CSS** for the frontend.

With Docker Desktop running in Linux-container mode, open PowerShell in the project folder and run:

```powershell
docker compose up --build -d
```

Open **[http://localhost:3000](http://localhost:3000)**. Stop the application with:

```powershell
docker compose down
```

The first build needs internet access to download dependencies. The Compose configuration was validated, but container startup was not verified in the development environment. Instructions for running without Docker and troubleshooting are in the [technical guide](docs/TECHNICAL.md) (in Russian).

## AI assistance and licence

The code and documentation were prepared with substantial assistance from **OpenAI Codex**. The running application does not use AI services. The team must understand and verify the work, disclose the assistance in its submission and confirm its acceptable scope with the instructor.

The original code, SVG logo and educational text are available under the **[MIT Licence](LICENSE)**. Dependencies and linked external materials retain their own licences.
