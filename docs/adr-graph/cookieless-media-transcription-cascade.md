# Cookie-Less Tiered Media and Video Transcription Cascade

> Upward: `ARCHITECTURE.md` · Scope: governance for deterministic, zero-cookie transcription of public videos, technical talks, and local audio artifacts resilient to YouTube `timedtext` HTTP 429 rate limits and zero-OPSEC-leak constraints.

Date: 2026-12-26 | Status: Accepted

## 1. Y-Statement Executive Summary

In the context of extracting verifiable transcripts from technical videos, lectures, and media artifacts during agentic research across mobile Termux and Linux VPS hosts, facing `HTTP 429`/`403` blocks on unauthenticated YouTube endpoints and severe session-hijacking risks from browser cookie exports, we will adopt **a Cookie-Less Tiered Transcription Cascade combining sanctioned zero-cookie official APIs (Google Gemini API Video Understanding or Supadata REST) for remote YouTube URLs with local offline `ggml-org/whisper.cpp` (`whisper-cli`) + `ffmpeg` STT for local or downloadable audio** and neglect both raw `timedtext` scraping ($H_0$) and browser-cookie extraction workflows, to achieve reliable, OPSEC-safe, reproducible transcription with zero anti-bot evasion, accepting one-time quantized model storage (`57 MB` `base.en-q5_1`) and local CPU inference latency (`~1.5x` real-time on Termux ARM).

## 2. Context & Drivers

- `[OBSERVED]` Live empirical probing (2026-12-26) against public video `bAnwMdfcMVw` confirmed: (a) unauthenticated `timedtext` captions returned `HTTP 429` on Termux and `NO_TRACKS` on the datacenter host; (b) `yt-dlp --no-cookies --js-runtimes node` without anti-bot JS-challenge solving exhibited intermittent `HTTP 403 Forbidden` on stream `140-20`; and (c) Google's YouTube Data API v3 `captions.download` requires channel-owner OAuth (`403 Forbidden` on third-party public videos).
- `[OBSERVED]` Live offline basal proof on Termux (`2026-12-26`) verified `/data/data/com.termux/files/usr/bin/whisper-cli` (`ggml-org/whisper.cpp`) + `ffmpeg` using `ggml-base.en-q5_1.bin` (`57 MB`, SHA-256 `4baf70dd0d7c4247ba2b81fafd9c01005ac77c2f9ef064e00dcf195d0e2fdd2f`) on the official MIT `jfk.wav` (`11.0s`) fixture: completed in `16.76s` (`4` threads, `0` cookies, `0` cloud keys) producing verbatim `jfk-transcript.txt` (SHA-256 `044267656cd78db47edd50fead3ae70f8f7240f3c1f3523cc53b94594de5ecfa`).
- `[OBSERVED]` Exporting browser `cookies.txt` into CLI/agent workspaces exposes live Google account session credentials to disk inspection, accidental Git staging, and prompt-injection exfiltration.
- **Ranked Drivers:** (1) Strict zero-cookie OPSEC posture and sanctioned-path compliance (zero browser cookie exports, zero CAPTCHA or anti-bot JS-challenge evasion); (2) Empirically verified offline transcription for local/downloadable media files; (3) Reliable sanctioned API path for remote YouTube URLs when captions or streams enforce rate limits.
- **Decision Class:** `type_2_high_cost` (establishes standard media ingestion toolchain, local model caching, and fail-closed epistemic labeling across research workflows).
- **Named Decision Maker:** Principal Systems Architect (`einstenchagasdev`).

## 3. Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Unauthenticated `timedtext` / `yt-dlp --no-cookies` YouTube Scraping Only):**
  - *Good, because* it requires zero model weights and zero API keys when an IP is unthrottled.
  - *Bad, because* live 2026-12-26 tests proved `timedtext` hits `HTTP 429`/`NO_TRACKS` and unauthenticated audio streams hit intermittent `HTTP 403` without anti-bot challenge solving. Defeated by reliability and compliance drivers.
- **Option 1 (Browser Cookie Export — `yt-dlp --cookies-from-browser` / `cookies.txt`):**
  - *Good, because* authenticated browser sessions reduce unauthenticated throttling on personal hosts.
  - *Bad, because* persisting live browser cookies inside agent-accessible environments creates an unacceptable session-hijacking blast radius and violates least-privilege OPSEC boundaries.
- **Option 2 (Cloud-Only Third-Party Transcript APIs — Supadata / Gemini API Video Understanding Only):**
  - *Good, because* Google's official Gemini API Video Understanding natively accepts public YouTube URLs with zero cookies, and Supadata (`GET /v1/transcript`) returns structured transcripts via scoped `x-api-key`.
  - *Bad, because* cloud-only tools fail offline, cannot process private local audio without external upload, and fail when env API keys are unset (`GEMINI_API_KEY`, `SUPADATA_API_KEY` observed `UNSET`).
- **Option 3 (Chosen — Cookie-Less Tiered Cascade: Sanctioned Remote APIs + Verified Local `whisper.cpp` Backbone):**
  - *Good, because* it enforces zero cookies and zero anti-bot evasion across every tier: Tier 1 handles remote public YouTube URLs reliably via official `GEMINI_API_KEY` (Video Understanding) or `SUPADATA_API_KEY` when configured in env; Tier 2 runs our live-proven offline `ffmpeg` (`16 kHz` mono WAV) + `whisper-cli` (`ggml-base.en-q5_1.bin` on Termux ARM or `SYSTRAN/faster-whisper` INT8 on Linux VPS under `Nice 10` and `/dev/shm` staging) for any local or user-supplied media file; Tier 3 fails closed with `UNCERTIFIED: media_source_gated` whenever remote hosts enforce login, CAPTCHA, or JS anti-bot challenges.
  - *Bad, because* remote YouTube URLs without a configured Tier 1 API key require the operator to supply a local audio file, and local CPU STT adds `~1.5x` real-time latency on Termux ARM.

## 4. Decision Outcome & Optional Topological Delta

We will adopt **the Cookie-Less Tiered Media and Video Transcription Cascade** combining sanctioned zero-cookie APIs for remote YouTube URLs with empirically verified offline `whisper-cli` (`ggml-org/whisper.cpp`) + `ffmpeg` for local media. The tie-breaking driver is strict zero-cookie OPSEC and anti-bot compliance paired with proven local offline execution.

```text
Media / Public Video Input (ZERO browser cookies, ZERO anti-bot evasion)
├── Tier 1 [Remote YouTube URLs] : Sanctioned API key in env (never in Git)
│   ├── Google Gemini API Video Understanding (public YouTube URI)
│   └── Supadata REST (GET /v1/transcript, scoped x-api-key)
├── Tier 2 [Local / Offline STT] : Verified zero-cookie local pipeline
│   ├── Normalize : ffmpeg -nostdin -y -nostats -loglevel error -ar 16000 -ac 1
│   ├── Termux ARM: whisper-cli -m ~/.cache/whisper/ggml-base.en-q5_1.bin -t 4
│   └── Linux VPS : whisper-cli / faster-whisper (int8, Nice 10, /dev/shm)
└── Tier 3 [Fail-Closed Gate]    : Auth/CAPTCHA/403/429 -> emit UNCERTIFIED
```

## 5. Consequences, Negative Limits & Security Surface Delta

- **Positive:** Eliminates `cookies.txt` exposure completely; empirically proven offline transcription (`16.76s` on `11s` JFK speech clip, verbatim output persisted and SHA-256 verified) works with zero cloud or network dependency; keeps `yt-dlp` strictly compliant by halting rather than running anti-bot challenge solvers.
- **Negative Limits:** Without `GEMINI_API_KEY` or `SUPADATA_API_KEY`, YouTube videos gated by `429`/`403` cannot be fetched automatically and require user-provided local audio or pasted transcript excerpts; `base.en-q5_1` trades minor technical-jargon WER for compact `57 MB` footprint.
- **Security Surface Delta:** `Positive Hardening (Zero Browser Cookie Exposure & Anti-Bot Compliance)`. Prohibits browser cookie extraction, pins GGML model SHA-256 digests outside Git (`~/.cache/whisper/`), and enforces fail-closed `UNCERTIFIED` reporting on upstream access gates.

## 6. Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Confirmed on 2026-12-26 by live offline execution of `whisper-cli` + `ggml-base.en-q5_1.bin` (`4baf70dd...`) generating verbatim `jfk-transcript.txt` (`04426765...`, exit `0`), live negative-control observation of YouTube `429`/`403` fail-closed halt, OPSEC verification (`0` cookies/weights in Git), and Uranus Gate C audit (`verdict: pass`).
- **Reversal Path:** Supersede this ADR (`status: superseded`), remove cached weights from `~/.cache/whisper/`, and standardize on a single official API if workspace-wide unlimited multimodal API quotas eliminate offline STT needs.
- **Review Trigger:** Re-evaluate within 180 days or if YouTube introduces an official, cookie-less public caption endpoint in YouTube Data API v3.

## 7. Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`
- **Governed Specs & Skills:** `docs/spec-graph/distribution-and-ci.md`, `skills/infometry/adr/SKILL.md`
- **Sibling ADRs:** Complements `docs/adr-graph/quota-aware-multi-account-fallback-and-low-cost-test-cascade.md` and `docs/adr-graph/heuristic-compression-and-mature-proof-criterion.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-COOKIELESS-MEDIA-TRANSCRIPTION-CASCADE
title: "Cookie-Less Tiered Media and Video Transcription Cascade"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-26T14:16:00Z
updated_at_utc: 2026-12-26T14:38:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/quota-aware-multi-account-fallback-and-low-cost-test-cascade.md"
status: active
```
<!-- meta:end -->
