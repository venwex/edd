# Verification record — 6 December 2026

## Build and automated tests

- Windows/amd64, Node.js 22.14.0, Go 1.26.11.
- Frontend: `npm test` — **11 tests passed**, final source after focus adjustment.
- Frontend: `npm run build` — **passed** (TypeScript and Vite 6.4.6).
- Production bundle: approximately 263.11 kB JS (82.65 kB gzip), 20.68 kB CSS (5.47 kB gzip).
- Backend: `go test -cover ./...` — **passed, 83.2% statement coverage**, with Gin 1.12.0 and x/net 0.63.0.
- Backend: `go vet ./...` — **passed**.
- Backend: Windows executable build — **passed**. Generated executable is not included in the source ZIP.
- Compose: `docker compose config --quiet` — **passed** after final configuration changes.
- Docker container build/run: **not verified**; Docker Engine access was denied in the execution environment. Do not interpret Compose syntax validation as an end-to-end Docker test.

## Covered behaviour

Backend tests cover ordinary URLs, HTTP, userinfo before @, IP/local addresses, IPv6, Unicode/punycode, exact shortener matching, URL parameters, domain complexity, invalid schemes/ports/hosts, malformed/oversized requests, unknown JSON fields, trailing JSON, consent and Content-Type. A local target server records zero visits when its URL is checked. Responses do not echo the input or a sentinel token. All API responses tested have `Cache-Control: no-store`.

Frontend tests cover learning without consent, no default persistence, consent before fetch, local request payload, clearing input/consent on success, honest offline errors, stale-response handling, app-scoped deletion, malformed saved preferences, EN/RU/KK switching, the entire quiz with scoring/restart, lesson progress and optional persistence, and three-language static export data.

Two defects were found and fixed: IPv6 was incorrectly sent through IDNA conversion; punycode's mandatory `xn--` hyphens were incorrectly counted as extra punctuation. Regression tests now pass. No live scam URLs were opened.

## Browser and layout

The integrated preview tool failed with an expired-session error. A separate headless Chrome check of the local Vite application succeeded. Desktop Home and Russian mobile Home screenshots were inspected. No browser JavaScript errors were recorded.

Recorded document width equalled viewport width in these checks (no horizontal overflow):

| Scenario | Width |
|---|---:|
| English Home | 1440 px |
| Russian Home | 390 px |
| Russian Settings, 125% text | 390 px |
| Russian Link Checker, 125% text | 390 px |
| Kazakh Link Checker, 125% text | 390 px |
| Kazakh Link Checker, 125% text | 320 px |
| Kazakh Settings, 125% text | 320 px |

After screenshot inspection, screen-change focus was adjusted to avoid scrolling the header out of view. The final source was rebuilt and unit-tested. The complete browser screenshot matrix was not repeated after that small focus-only change.

Not verified: NVDA/screen-reader operation, full WCAG AA conformance, native Kazakh proofreading, real-user usability, calibrated detection accuracy, exhaustive browser compatibility or a deployed/public service. Seed cases of the fuzz test ran as part of ordinary tests; no prolonged fuzz campaign or race-detector run is claimed.

## Dependency review

The earlier npm production-only audit reported **0 vulnerabilities**. Vite and PostCSS were updated to the patched versions suggested by the registry; Vitest was updated from 3.2.4 to 3.2.7.

The subsequent **full npm audit still reported 3 development-tool advisories** involving Vitest, `@vitest/mocker` and `tinypool` (1 moderate, 2 critical). The registry's remaining fix requires a major Vitest upgrade to 5.1.2. That migration was not completed before network access became unavailable. These are test-tool dependencies, not code bundled into the delivered application. This is a known unresolved development dependency issue, not a clean security-audit result. Do not expose testing/development servers publicly; upgrade the test stack and rerun tests before broader development or public deployment.

Go dependencies were upgraded to Gin 1.12.0 and x/net 0.63.0 and retested on Go 1.26.11. A full `govulncheck`, container image scan and external security audit were not performed. Docker base tags are versioned but not pinned by digest.

## Scope of confidence

The final native HTTP server process started and stayed running, but an independent live HTTP request was blocked by the execution environment with `connect EACCES 127.0.0.1:8080`. A live end-to-end API smoke test is therefore **not confirmed**. In-process Gin HTTP tests passed. This environment restriction is separate from an application response; do not count the blocked request as a successful demonstration.

The source builds and the described automated/UI checks pass. A successful build is not a guarantee that Docker Desktop is configured on another laptop. Follow README startup steps and confirm `/api/health` plus the fictional-example scenario before a classroom demonstration. No interview, survey expansion, effectiveness study, legal certification or DPG recognition is claimed.
