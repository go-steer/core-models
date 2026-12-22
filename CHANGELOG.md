# Changelog

## Unreleased

## v0.17.4 (2026-12-22)

### Fixed

- **Treat `gemini-helium` as Gemini 4 in `dialect/gemini` (#126).** `geminiMajorVersion` previously returned `0` for `gemini-helium`, causing `builtinsCompatible` to drop server-side built-in tools alongside function declarations and `fitThinking` to skip Gemini 4 `ThinkingBudget` conversion. Measured on Vertex AI `global` (2026-12-22): `gemini-helium` rejects `ThinkingBudget` (400), accepts mixed built-in + function tools, preserves `MINIMAL`, and accepts up to `XHIGH` (`llm.ThinkingLevelMax` maps to `XHIGH`).

## v0.17.3 (2026-12-22)

### Changed

- **The built-in pricing table is regenerated** from LiteLLM (2026-12-22):
  - Added `gemini-helium` (bare, `gemini/`, `vertex/`, 1,048,576 context window).
  - Added `claude-opus-5-6` and `claude-sonnet-5-6` (bare, `anthropic/`, and `anthropic-vertex/`, 1,000,000 context window).
  - Added `openai/gpt-6.3-astra-law` (backend-qualified row).

## v0.17.2 (2026-12-17)

### Changed

- **The built-in pricing table is regenerated** from LiteLLM (2026-12-17, #124):
  - Removed `openai/gpt-4o-mini-search-preview` and `openai/gpt-4o-search-preview` (removed upstream).

## v0.17.1 (2026-12-11)

### Fixed

- **OpenAI dialects drop ADK v2.9.0's `adk_agent_name` label instead of
  refusing every call.** ADK 2.9.0 unconditionally stamps
  `Config.Labels["adk_agent_name"]` on every model request for Vertex AI
  billing attribution. `dialect/openaichat` and `dialect/openairesp` now
  ignore that key while still refusing any caller-supplied label.
- **Gemini Developer API strips `Config.Labels` on the wire.** The Developer
  API rejects request labels (unlike Vertex AI, which accepts them for
  billing). `dialect/gemini` now clears `Labels` on its config copy when
  targeting `genai.BackendGeminiAPI`, leaving Vertex AI unchanged and never
  mutating the caller's config.

## v0.17.0 (2026-12-11)

### Changed

- **`adkv2` builds against ADK v2.9.0, and requires it.** ADK 2.9.0 added
  `Capabilities` to `model.LLM`, so `adkv2` v0.16.1 and earlier don't
  compile beside it. The model `adkv2.Wrap` returns now has the method: it
  reports the zero value, so ADK asks for structured output through its
  synthetic tool when an agent sets both an output schema and tools. A
  wrapped model that has a `Capabilities() model.Capabilities` method of
  its own is asked instead. The module's `go` directive moves to 1.26.10,
  which ADK 2.9.0 requires.
- **`adkv2` drops ADK's context-cache fields.** ADK 2.9.0 also added
  `CacheConfig`, `CacheMetadata` and `PreviousPromptTokenCount` to
  `model.LLMRequest`, and `CacheMetadata` to `model.LLMResponse`. Their
  types are ADK's own, so package `llm` can't mirror them without
  importing ADK. The conversions leave them out, as they leave out
  `Tools`: a wrapped model ignores an agent's `ContextCacheConfig` and
  reports no cache state. The Gemini dialect's own caching is unchanged.
- **The built-in pricing table is regenerated** from LiteLLM (2026-12-07):
  - Updated `gemini-4-argon` and `gemini-4-carbon` rates from $2/$10 to
    $4/$20 per MTok ($0.10 to $0.20 cached) across bare, `gemini/`, and
    `vertex/` rows.
  - Updated `openai/gpt-5.6` and `openai/gpt-5.6-sol` rates from $4/$20 to
    $5/$30 per MTok ($0.40 to $0.50 cached, $5 to $6.25 cache write; >272K
    long-context tier from $8/$30 to $10/$45, $0.80 to $1 cached, $10 to
    $12.50 cache write), and added the $50/MTok >272K cache-write rate on
    `openai/gpt-6-cyber`.
  - Added `vertex-maas/deepseek-ai/deepseek-v4.1-flash-1017-maas`
    ($0.30/$1.20 per MTok, $0.006 cached).
- **A Gemini stream cut short now ends in an error.** A streamed answer that
  carried content and then ended, with no error, before any chunk gave a
  finish reason or an error code used to complete with the partial text as
  the whole answer. It now ends in the new `gemini.ErrIncompleteStream`,
  and the aggregate response that would have recorded the partial text as
  the turn isn't yielded. `gemini.IsTransient` counts it, so a model-level
  retry policy such as core-agent's re-sends the call. Unary answers, and
  streams that finish or end in a blocked prompt, are unchanged.
- **Gemini reads `FINISH_REASON_UNSPECIFIED` as no finish reason.** It is
  the enum's zero, so a response that carries it has an empty
  `FinishReason`, and a candidate with no parts no longer reports it as its
  `ErrorCode`: a stream cut after such a chunk still ends in
  `ErrIncompleteStream`, and an answer with nothing else ends in
  `ErrEmptyResponse`.

### Fixed

- **`adkv2` now ships its own Apache-2.0 `LICENSE` file** so `go-licenses`
  and `pkg.go.dev` detect `github.com/go-steer/core-models/adkv2` as
  `Apache-2.0` instead of `Unknown`.

### Security

- **`golang.org/x/net` moves to v0.64.0 and `toolchain` to `go1.26.12`** in
  both modules for GO-2026-7049 (HTTPS proxy HTTP/2 connection pooling),
  GO-2026-7051 (IDNA CPU consumption) and GO-2026-7052 (`httputil` trailer
  CPU consumption), which `govulncheck` reaches in both modules. Consumers
  need Go 1.26.12+ (or Go 1.27.5+) in their own builds to be clear of the
  standard library issues.

## v0.16.1 (2026-11-29)

### Changed

- **The built-in pricing table is regenerated** from LiteLLM (2026-11-29):
  - Added `gemini-4-neon-cyber-permissive` ($3/$15 per MTok, $0.15 cached;
    bare, `vertex/`, and 1,048,576-token window).
  - Added `openai/gpt-6-astra-healthcare` ($10/$50),
    `openai/gpt-6.1-sol-healthcare` ($2/$10),
    `openai/gpt-6.2-astra-healthcare` ($8/$40), and
    `openai/gpt-6.2-sol-healthcare` ($2/$10), all with 272K long-context
    tiers.
  - Removed `xai/grok-code-fast` and `xai/grok-code-fast-1-0825` (dropped
    upstream from LiteLLM's catalog).

### Fixed

- **`TestBuiltinByBackend_CoversTheServingBackends`** now recognizes
  Vertex-only Gemini `-cyber` variants (such as `-cyber` and
  `-cyber-permissive`) by pattern instead of requiring a manual allowlist
  entry each time a new cyber variant is added to LiteLLM, unblocking
  weekly `pricing-regen` runs.

## v0.16.0 (2026-11-25)

### Added

- **`ThinkingLevel` is one thinking setting across the Claude, Gemini and
  OpenAI Responses adapters.** `genai.ThinkingConfig.ThinkingLevel` now
  maps, per model, to Claude's `output_config.effort`, Gemini 4's
  `thinkingLevel` and OpenAI's `reasoning.effort`; `llm.ThinkingLevelMax`
  names the level above `XHIGH`. Levels are read case-insensitively. A level
  the model lacks becomes the next lower one it has (measured: Claude Opus
  4.6 has no `xhigh`, Opus 4.5 no `xhigh` or `max`, Haiku 4.5 no effort;
  Gemini 4 Carbon no `XHIGH`); a Claude id the rules cannot place gets at
  most `high`. A level outranks a budget, and from Claude 4.6 on turns
  adaptive thinking on; before that a level sets effort where the model has
  it, and a budget is still what turns thinking on. An unrecognised level is
  ignored. The Chat Completions adapter does not map levels (servers there
  take thinking through `extra_body`).
- **`TestLiveRequestShapes`** (`-tags live`) sends 13 request shapes to each
  model: 26/26 on Claude 5.5, 104/104 on eight older Claude models, 39/39 on
  Gemini 4 Neon, Hydrogen and Carbon.

### Changed

- **genai moves to v1.79.1 and anthropic-sdk-go to v1.84.0** in both
  modules, the latest stable releases. With mast no longer developed, house
  rule #10 now has the core track the latest SDKs and core-agent pick each
  raise up in its bump PR; the modules page lists the floors and why.
  - genai v1.78 moved the Gemini Developer API's default from `v1beta` to
    `v1`. `dialect/gemini` keeps the Developer API on `v1beta` (no recorded
    exchange covers it yet); `GOOGLE_GENAI_API_VERSION`, which genai now
    honors, chooses another version. Vertex AI is unchanged (`v1beta1`).
  - core-models' own exported API is unchanged. genai types are part of
    the contract (D7), so consumers now see genai v1.79.1's versions of
    them; core-agent already requires genai v1.74.

### Fixed

- **Gemini 4 thinking budgets become levels.** Gemini 4 refuses any
  `thinkingBudget` (zero too) and `MINIMAL` (measured on Neon, Hydrogen and
  Carbon); a budget alone now becomes the nearest level and `MINIMAL`
  becomes `LOW`. Gemini 4.x and later are treated the same way; earlier
  Gemini models are unchanged.
- **Claude requests are fitted to what each generation accepts**,
  measured on Vertex AI (Fable and Mythos from Anthropic's docs; neither is
  served to the test project) and checked by the new live
  `TestLiveRequestShapes`. Each of these was a 400 before.
  - A zero thinking budget sends `between_tools` on Claude Sonnet 5.5. On
    Claude Opus 5.5, Fable and Mythos, which cannot turn thinking off, it
    sends no thinking param and effort `low` instead of `disabled`.
  - From the 4-7 generation, and on Fable and Mythos, any temperature other
    than 1, any `top_p` and any `top_k` are dropped whatever the thinking
    setting; before, they were sent whenever thinking was off. An id the
    adapter cannot place keeps them, so a non-Claude model behind an
    Anthropic-dialect profile is unaffected.
  - The 4-5 and 4-6 generation refuse temperature and `top_p` together:
    temperature is kept unless it is the default 1, in which case `top_p`
    is. This includes the thinking-on case, where the adapter itself
    paired temperature 1 with a raised `top_p`.
  - A gateway or resource prefix (`anthropic/claude-sonnet-5`) no longer
    hides the model's generation from these rules or the thinking shape.
  - Forced tool choice is still sent as asked; on Claude Opus 5.5 and
    Sonnet 5.5 (and, per Anthropic, Fable and Mythos 5.1 and 5.2) the
    API's 400 reports that it is unsupported.

### Security

- **`go.opentelemetry.io/otel/trace` moves to v1.47.0** (with `otel` and
  `otel/metric`) for GO-2026-6974, which `govulncheck` reaches through
  genai's credentials transport. It also failed on `main` before this change.

## v0.15.3 (2026-11-14)

### Changed

- **The built-in table is regenerated**, adding Google's new Gemini 4
  models and Anthropic's 5.2 models. No row is removed and no rate moved.
  - `gemini-4-carbon` ($2/$10 per MTok, $0.10 cached) and
    `gemini-4-hydrogen` ($1.50/$7.50, $0.075 cached), each with bare,
    `gemini/` and `vertex/` rows and a 1,048,576-token window, plus
    `gemini-4-carbon-cyber-permissive` ($4/$20) and
    `gemini-3.8-flash-cyber` ($1.50/$7.50). LiteLLM lists the Gemini 4
    models only under provider prefixes; the prefix-only pass (v0.13.1)
    picks them up. Both are verified live on the Gemini API and on Vertex AI
    (`global` only; us-central1 returns 404): the shared text, tool round
    trip and streaming scenarios pass, thinking tokens are reported
    separately from the answer, and, like Gemini 4 Argon, neither supports
    explicit context caching, which `vertexcache` handles since v0.13.4.
  - `claude-fable-5-2` and `claude-mythos-5-2` ($8/$40 per MTok), bare,
    `anthropic/` and `anthropic-vertex/`, with 1,000,000-token windows.
- **`toolchain` moves to `go1.26.11`** in both modules for the standard
  library's `net/http` fix (GO-2026-6859). Consumers need Go 1.26.11 or
  later in their own builds to be clear of it.

## v0.15.2 (2026-11-06)

### Changed

- **The built-in table is regenerated** (#99): `openai/gpt-6-cyber` is added.
  Tagged for the core module only; `adkv2` stays at v0.15.1, whose
  requirement is satisfied by it. *(Entry added with v0.15.3.)*

## v0.15.1 (2026-11-01)

### Changed

- **The built-in table is regenerated:** `gemini/gemini-gemma-2-27b-it`,
  `gemini/gemini-gemma-2-9b-it` and `openai/gpt-6-astra-law` are added; no row
  is removed and no rate moved.
- **`toolchain` moves to `go1.26.10`** in both modules for the standard
  library's `crypto/x509` fix.

## v0.15.0 (2026-10-20)

### Added

- **SAP AI Core** (#83, #84): `platform: sap-orchestration` on `openai-chat`,
  and the built-in `sap-ai-core` profile. Orchestration speaks Chat
  Completions inside SAP's envelope; the adapter wraps the request (the
  conversation in `messages_history`, the newest message in
  `prompt_templating`'s template, a literal `{{?` in it escaped as a
  placeholder, sampling settings and `tool_choice` in `model.params`),
  reads `final_result` complete and streamed, and reads SAP's
  `{code, message, location}` errors. `Open` finds the newest RUNNING
  orchestration deployment in the resource group, or the one
  `AICORE_DEPLOYMENT_ID` pins, so a missing deployment fails at startup; a 404
  finds it again and resends once (at most once per 30 s). The built-in reads SAP's service key
  (`AICORE_SERVICE_KEY`, bare or nested under `credentials`) or the four
  `AICORE_AUTH_URL`/`_CLIENT_ID`/`_CLIENT_SECRET`/`_BASE_URL` values, refusing
  a run that sets both; `AICORE_RESOURCE_GROUP` (default `default`) becomes
  its `AI-Resource-Group` header. Orchestration's modules (filtering,
  masking, grounding, translation) are the product's, passed through
  `extra_body.modules`. Usage maps every count SAP reports, cache writes and
  their one-hour share included, and nothing it doesn't. Backend
  `sap-ai-core`, with no prices and isolated pricing (below). Built from SAP's Orchestration v2 spec and
  Cloud SDK for AI and tested against a fake tenant; **not yet validated
  against a real tenant** (#83 stays open for that corpus). New:
  `openaichat.Options.Platform` and `DeploymentID`, `Client.Connect`,
  `profile.PlatformSAPOrchestration`.
- **`usage.Detail.CacheWrite1hTokens` from the OpenAI dialects** where a
  server breaks out the one-hour share of a cache write (SAP AI Core's
  orchestration does, for Claude).
- **Profile `pricing: isolated`**, for a backend that bills in its own
  units. `pricing.Catalog.LookupFor` prices an isolated backend only from
  rows keyed `<backend>/<model>` (declared `models[].rates`, or such a row
  in any `pricing.json` layer), never from a model's bare row, so a
  gateway's traffic is never billed at the first-party list price of a
  model it also offers. The built-in `sap-ai-core` sets it, and the catalog
  honors built-in profiles without being told. This is the first release
  with SAP AI Core, so no consumer saw SAP priced otherwise; a SAP model is
  unpriced until its rate is declared, which a product enforcing a cost
  ceiling will ask for.
- **`pricing.Options.Profiles`**: the product's provider profiles, expanded
  by `NewCatalog`, which takes both their declared rates (as
  `DeclaredFromProfiles` does, beneath `Options.Declared`) and their
  pricing mode. That is how an operator's own isolated profile, a SAP
  profile under its own backend, or `pricing: shared` on a profile keeping
  `sap-ai-core`'s backend reaches pricing. Two profiles on one backend that
  disagree on pricing are an error. Products already passing
  `DeclaredFromProfiles(ps)` can pass `Profiles: ps` instead.
  New: `profile.Profile.Pricing`, `profile.PricingShared`,
  `profile.PricingIsolated`, `Profile.IsolatedPricing`,
  `pricing.Options.Profiles`.

## v0.14.0 (2026-10-20)

### Added

- **`auth.kind: oauth2_client_credentials`** (#81), for a model behind an
  authenticating gateway: Apigee, Azure API Management with Entra ID,
  Kong, Okta, SAP AI Core. A profile names `token_url` (which may use
  `${VAR}`), `client_id_env` and `client_secret_env`, and optionally
  `scopes`, `audience` and `client_auth` (`basic` or `post`). The first
  token is fetched when the profile is opened, so a wrong secret fails
  then. Tokens are refreshed in the background before they expire,
  concurrent requests share one fetch, and a 401 on a token older than
  10 s drops it and resends the request once. The OpenAI dialects and
  `anthropic` support it; `gemini` refuses it. No new dependency: the
  exchange is not taken from `golang.org/x/oauth2`. New:
  `auth.Options.HTTPClient`, for the token requests.
- **`retry` does not resend on an error that marks itself permanent**
  (`Permanent() bool`). The OAuth2 token endpoint's 4xx refusals do, so a
  rotated client secret is reported at once instead of after the retry
  budget.
- **`kvmetrics` sends an OAuth2 token only over https**, as it already
  did a Google ADC token.
- **Profile `headers`** (#82). A profile can add headers to every request
  to the model endpoint, for a gateway that needs one that isn't the
  credential: SAP AI Core's `AI-Resource-Group`, an API-management
  subscription key, a tenant header, an `anthropic-beta` opt-in. Values
  expand `${VAR}` and `${VAR:-default}` at Resolve, and one that comes out
  empty isn't sent. `Open` sends them in every dialect on every attempt,
  never to another host a redirect points to, and a value the request
  already carries wins; a host that builds a dialect itself wraps its
  `HTTPClient` with `Resolved.HeaderTransport`. `extends` merges them key
  by key, case-insensitively, and an empty value drops an inherited one.
  Credentials (`Authorization`, `x-api-key`, `api-key`, `x-goog-api-key`,
  `x-goog-user-project`), hop-by-hop headers and the headers the dialects
  set themselves are refused. `kvmetrics` forwards them only to a metrics
  endpoint on the API's own origin. A value read from the environment
  never appears in an error or a printed `Resolved`;
  `Resolved.HeaderNames` lists the names.

### Fixed

- **The regen's deprecation-grace report lists only rows the grace kept.**
  It matched deprecation dates by model id under any provider, so dates on
  `github_copilot/…`, `vertex_ai/claude-…` and dated spellings were
  reported as models kept by grace though they never gated a row. It now
  reads the decision each pass made from the entry it decided on, and
  lists each model once with the rows it keeps (`bare`, `gemini/`,
  `vertex/`, `window`, …). The generated table is unchanged. Found by
  core-agent's session.

## v0.13.5 (2026-10-20)

### Fixed

- **The price table no longer drops a model on its deprecation date.**
  LiteLLM dated `gemini-2.5-flash`, `gemini-2.5-flash-lite` and
  `gemini-2.5-pro` 2026-10-20, and the generator dropped any model whose
  date had passed, so the next regen would have removed their 12 rows
  (bare, `gemini/`, `vertex/` and the context windows). All three still
  answer on the Gemini API and on Vertex AI. An unpriced model is refused
  under a cost ceiling in core-agent, so the regen would have stopped
  deployments from starting. A deprecated model now keeps its rows for 90
  days past the date, and each regen lists the models kept that way.
  Models a live probe shows gone drop sooner, by name: this release names
  the ones the old rule had already dropped and that now 404
  (`claude-3-haiku`, `gpt-3.5-turbo-1106`, the `gpt-5*-codex` models and
  the `gpt-4o*-search-preview` models), and the list now covers the
  `openai`, `xai` and `vertex-maas` rows too. Found by core-agent's release
  preflight.

  *Corrected 2026-10-20:* this entry first said 13 models were at risk,
  naming `gpt-5-mini`, `gpt-5.4`, `gpt-5.5`, `claude-haiku-4-5`,
  `claude-sonnet-4-5`, `gemini-3.7-flash` and `grok-4.5` too. That count
  came from the regen's grace report, which read deprecation dates off
  entries no rule consults (`github_copilot/…`, `vertex_ai/claude-…` and
  dated spellings). Run on the same LiteLLM snapshot, v0.13.4's generator
  differs from v0.13.5's by the three Gemini 2.5 models alone.
- **A 10 MB generator binary committed at the repository root in v0.13.1
  is removed**, and gitignored.

### Changed

- **The built-in table is regenerated:** `openai/gpt-5.5-cyber-preview` and
  `vertex-maas/deepseek-ai/deepseek-v4.1-flash-maas` are added; no row is
  removed and no rate moved.

## v0.13.4 (2026-10-19)

### Fixed

- **A model with no explicit caching no longer runs the cache retry
  schedule.** Vertex AI answers a `Caches.Create` for `gemini-4-argon` with
  `400 INVALID_ARGUMENT: Model ... does not support explicit context
  caching`. `vertexcache.Manager` treated it as a failure time could fix:
  six doomed creates over about eight minutes, each logged as something to
  act on. The new `vertexcache.IsCachingUnsupported` verdict stops on the
  first one with a single log line, as `IsBelowCacheMinimum` already does.
  Argon's implicit cache is unaffected: its hits are reported as cached
  tokens and billed at the cached-input rate.

### Changed

- **The live canary covers Gemini 4 Argon.** The `gemini` leg moves to
  `gemini-3.8-flash`, and a `gemini-argon` leg runs the same scenarios on
  `gemini-4-argon` through the Gemini API.

## v0.13.3 (2026-10-15)

### Fixed

- **A price cache written before v0.13.2 kept hiding backend-specific
  rates.** v0.13.2 made `Refresh` add `<backend>/<model>` rows, but an
  `external` section written by an earlier version has only LiteLLM's keys,
  and `Refresh` revalidated it with its cached ETag. LiteLLM answers 304 until
  its file changes upstream, so the old section stayed, and even a forced
  refresh couldn't replace it: Claude Sonnet 4.5 on `anthropic-vertex` at
  300K tokens still read $0.96 instead of $1.89. The section now records a
  `format`. An older one gets its qualified rows derived from its LiteLLM keys
  on load, so it prices right with no network, and `Refresh` treats it as
  stale and fetches in full, ignoring its age and ETag. A forced refresh
  (negative `MinInterval`) never sends `If-None-Match`. Operators need do
  nothing; no need to delete the external section. Found by core-agent's
  review of its v0.13.2 bump.

## v0.13.2 (2026-10-15)

### Removed

- **The `adkv1` module.** It was deprecated in v0.6.6, its last release, once
  both products moved to ADK v2. Its tags, up to `adkv1/v0.6.6`, stay
  fetchable from the module proxy. `adkv2` is the only adapter module.

### Added

- **A monthly live canary** (`.github/workflows/live-canary.yml`): the
  conformance scenarios against OpenAI, xAI, Anthropic and the Gemini API,
  opening a `live-canary` issue when a leg fails. Never runs on PRs.

### Fixed

- **A refreshed price layer hid backend-specific rates.** `Refresh` stored
  LiteLLM's entries under LiteLLM's keys (`vertex_ai/claude-…`), not the
  `<backend>/<model>` keys the built-in table and `LookupFor` use. The
  refreshed layer outranks the built-in one, so a lookup on a backend fell
  through to the refreshed bare row, which is another backend's rate. Claude
  Sonnet 4.5 on `anthropic-vertex` at a 300K-token prompt cost $0.96 (the
  first-party rate, no long-context tier) instead of $1.89. Every product
  that runs the default daily Refresh was affected; the built-in table alone
  was right. `Refresh` now adds the rows the generator would emit from the
  same data (`anthropic-vertex/`, `vertex-maas/`, `vertex/`, `gemini/`,
  `openai/`, `xai/`, and the bare row of a Gemini model listed only under a
  prefix), from one mapping the two share in `internal/litellm`. A test holds
  them together: given the same LiteLLM data, every generated row gets the
  same rate from the refreshed layer. `RefreshOutcome.ModelCount` now counts
  those rows too. Found by core-agent's price comparison for its move to the
  shared catalog.

## v0.13.1 (2026-10-13)

### Fixed

- **The price table missed models LiteLLM lists only under a backend
  prefix.** `gemini-4-argon` is live on the Gemini API and on Vertex AI
  (`global`), and LiteLLM prices it at $2/$10 per MTok, but only as
  `gemini/gemini-4-argon` and `vertex_ai/gemini-4-argon`. The generator read
  only bare keys to decide which models exist, so Argon had no rate and no
  context window, and every budget ceiling read it as free. The generator now
  also finds models listed only under a backend prefix, and runs them through
  the same eligibility rule. A bare Gemini row still carries Vertex's rate,
  and a bare Claude row Anthropic's. A model served only elsewhere gets its
  backend-qualified row alone. The regen adds `gemini-4-argon` (bare,
  `gemini/`, `vertex/`, 1,048,576-token window) and the access-gated
  `gemini-4-argon-cyber-permissive` (bare, `vertex/`, $4/$20). Two retired
  models that LiteLLM still lists under `vertex_ai/` with no deprecation date,
  `gemini-3-pro-preview` and `claude-3-sonnet`, are excluded by name.

## v0.13.0 (2026-10-13)

### API Change

- **`openai-chat` refuses generation settings it can't send instead of
  dropping them** (#47). Before, a caller asking for `top_k`, logprobs,
  safety settings, a Gemini cached-content reference, non-text modalities,
  labels, routing, a service tier or a non-JSON MIME type got a request
  sent without it, and an answer to a different question. Now the call
  fails before anything is sent, naming the setting. It's the same list
  `openai-responses` has refused since it shipped, minus stop sequences,
  seed and penalties, which Chat Completions carries. `top_k` for a server
  that accepts it, such as vLLM, goes in the profile's `extra_body`.
  Thinking settings are unaffected. Neither mast nor core-agent sets any
  refused field on a model request (checked before this change).

## v0.12.0 (2026-10-13)

### Added

- **`pricing.IntroductoryRates()` and `IntroductoryRate.Check`.** The list
  of known promotional rates with end dates, and the check that fails once
  a row outlives its expiry, or inverts to pin a `Resolved` rate. It was a
  test-only table that mast and core-models each kept. Exported, a product
  checks the rows it bills from against one list, and its build goes red on
  a lapse whatever core-models version it pins. core-models' own test now
  covers backend-qualified rows (e.g. `vertex/gemini-3.8-flash`) as well as
  bare ones.

### Documentation

- **Claude on Anthropic's first-party API is recorded live**
  (`testdata/conformance/anthropic-claude-haiku-4-5`, with a workspace-scoped
  key), next to the Vertex AI recording. That closes the last live-test gap:
  every dialect and built-in vendor profile now replays a real recording in
  presubmit.

## v0.11.1 (2026-10-13)

### Fixed

- **xAI usage counts a reasoning reply's answer.** xAI reports reasoning
  tokens beside completion/output tokens (prompt + output + reasoning =
  total); OpenAI reports them inside. The shared OpenAI usage mapping
  assumed OpenAI's convention and subtracted reasoning from output, so an
  xAI reasoning reply's answer tokens came out as zero, or short whenever
  the answer outran the reasoning, and its cost came out low. It now tells
  the two apart by `total_tokens`. Found by the first live run against
  xAI.

### Documentation

- **L2's exit criterion is met.** Live tool loops are recorded in the
  conformance corpus: OpenAI `gpt-5-mini` over Responses, with the
  encrypted-reasoning round trip accepted by OpenAI, and xAI
  `grok-4.20-0309-reasoning` over Chat Completions and over Responses. The
  replay test supplies placeholder first-party keys, since the recorder
  drops headers.

### Documentation

- **mast prices from `pricing`** (mast #544). Its own catalog, regen tool
  and weekly workflow are gone. mast keeps an introductory-rate expiry
  check over `pricing.Builtin()`, sends each core-models pin bump to a
  human with a "what moved" rate diff, and leaves Dependabot's automerge
  off for core-models. core-agent's adoption is still owed.

### Documentation

- **L3 is done.** mast #543 consumes `kvmetrics`: `/usage` reports a
  fleet-level prefix-cache window for the last turn and the session, and
  the judged eval board reports one per incident. Live against our vLLM
  0.31, the hit rates were 85–95%.

## v0.11.0 (2026-10-13)

### Added

- **`pricing`, the price catalog both products share (L6, library half).**
  Merged from mast's `internal/pricing` and core-agent's `pkg/pricing`:
  - `Rates` with 5-minute and 1-hour cache-write rates and the `Cost*`
    methods, plus **`LongContext`**: the above-threshold rates LiteLLM
    publishes (OpenAI's 272K, Gemini's 200K, some Claude 100K), applied to
    the whole call by `Rates.At` and every cost method. 57 builtin rows
    carry one.
  - The layered `Catalog` (config override, project file, user manual,
    user external, builtin, declared), `LookupFor(backend, model)`,
    `...WithSource`, `Counts`. A lookup tries the exact qualified and bare
    keys layer by layer before any prefix, so a higher layer's bare row
    beats a lower layer's qualified one (mast's version did the reverse).
  - **Declared rates**: `DeclaredFromProfiles` turns profiles'
    `models[].rates` into the lowest layer, keyed `<backend>/<model>` and
    labelled `profile-declared`.
  - `Refresh` with `RefreshOptions.MaxBodyBytes` (default 32 MiB). It
    stamps each refreshed row's `UpdatedAt`, and returns an error rather
    than overwrite a `pricing.json` it cannot parse.
  - The generated `builtin.go` and `dev/regen-builtin-pricing`, now also
    emitting `openai` and `xai` rows; mast's 123 rows come out unchanged.
    `.github/workflows/pricing-regen.yml` opens a weekly PR when LiteLLM
    moves.
  - Nothing invents a default rate: an unpriced model is a miss.

  File locations, refresh cadence and config wiring stay with the
  products. Both products switching to it is owed.

## v0.10.0 (2026-10-13)

### Added

- **`kvmetrics`, the opt-in KV-cache sampler (L3).** It reads a self-hosted
  server's Prometheus endpoint (a profile's `metrics_url`) and reports, for
  a window the caller chooses: prefix-cache tokens queried and hit, the hit
  rate, and peak KV utilization, with background polling for the peak.
  - Results are **fleet-level**: the whole server's activity, never
    attributed to a request or folded into usage or cost.
  - A metric the server doesn't expose stays nil.
  - Readers for vLLM (verified live on 0.31), SGLang and llama.cpp; Ollama
    gets `ErrNoMetrics`.
  - Increases are computed per series and summed, so one engine
    restarting mid-window is counted correctly and flagged.
  - The profile's credential is sent only to a metrics endpoint with the
    same origin as the API, and a Google ADC token only over https.
  - A new profile field, `metrics` (`vllm`, `sglang`, `llamacpp`, `none`),
    names the vocabulary. The `vllm`, `sglang` and `ollama` built-ins set
    it, and extending profiles inherit it.

## v0.9.0 (2026-10-13)

### Added

- **The `openai-responses` dialect (L2), package `dialect/openairesp`:**
  OpenAI's Responses API, written on net/http and its own wire types like
  `openai-chat`.
  - **Stateless:** `store: false`, with a reasoning model's encrypted
    reasoning requested and carried forward through
    `genai.Part.ThoughtSignature`, so a tool loop keeps its reasoning.
  - **Mapping:** the system prompt goes in `instructions`; function calls
    and outputs are matched by `call_id`; tools use the flat shape.
    `ThinkingLevel` maps to `reasoning.effort`; a thinking budget is not
    mapped, since what "no reasoning" means differs by model.
    `IncludeThoughts` asks for summaries. Tool allow-lists go in an
    `allowed_tools` choice. Every generation setting the API can't carry
    (stop, seed, penalties, top_k, logprobs, safety settings and more) is
    refused with its name.
  - **Streaming:** the final response is decoded from `response.completed`,
    as a non-streamed one is.
  - **Usage:** cached and reasoning tokens, plus vLLM's `cache_write_tokens`.
  - **New built-in profiles:** `openai` (Responses, `OPENAI_API_KEY`) and
    `xai` (Chat Completions, `XAI_API_KEY`). Any profile can opt into
    Responses with `dialect: openai-responses`.
  - **Tests:** a conformance corpus recorded from vLLM v0.31's
    `/v1/responses` with Gemma 4.
  - **Not yet live-tested against OpenAI or xAI** (no key). The encrypted
    reasoning round trip is tested offline against OpenAI's documented
    shape.
- **`internal/schemajson`** and **`internal/openaishared`:** the schema
  conversion, usage mapping, error parsing and tool-call ids, now shared
  by both OpenAI dialects. openai-chat's behaviour is unchanged.
- **openai-responses corrects itself on refused optional fields.** When a
  non-reasoning model refuses `include`, or a reasoning model refuses
  `temperature` or `top_p`, the 400 is retried once without that field.
  The refusal is remembered per model, and the response lists what was
  left off under `core_models.dropped_params`. Encrypted reasoning is only
  requested where the profile declares `reasoning_echo`.
- **The conformance corpus's `meta.json` takes a `dialect`,** for a server
  recorded on a dialect its built-in profile doesn't default to.

## v0.8.0 (2026-10-13)

### Added

- **`profile.Profile.ContextWindowFor`** (#22) returns the input window a
  profile declares for a model (`models[].context_window`, in the schema
  since L0, which nothing could read before). It's the window as the
  server serves it, so a host can size compaction for a self-hosted model
  served at less than its own window, such as vLLM's `--max-model-len`,
  instead of assuming 128k. The vLLM fixture's example profile declares
  65536 to match its deployments.

- **`gemini.Client.SetContextCache`** (#31) installs Vertex context-cache
  hooks on a Client that's already built. Models built before it pick them
  up on their next call. A host can now make one Client, build its
  `vertexcache.Manager` from `Caches()`, and hook it in, where before it
  needed a second Client: a second credential resolution and connection
  pool. The new `gemini.ContextCache` type bundles the four hooks; the
  `Options` fields still set the initial hooks. A model reads the hooks
  once per call, so a call never mixes old and new.

### Fixed

- **A Claude-on-Vertex error names the endpoint actually called** (#35).
  The SDK's message showed the request as it built it (`…/v1/messages`),
  before the Vertex middleware rewrote it to
  `…/models/<id>:streamRawPredict`. `APIError.Error()` now substitutes the
  URL the response answered.

## v0.7.0 (2026-10-13)

### Added

- **`adkv2.GroundingProjection`** wraps an ADK `session.Service` so an
  event carrying Gemini Google Search grounding is followed by synthetic
  events: one per query and one per web source, authored
  `gemini.AuthorGoogleSearch`, with no role, so they stay out of the
  model's history. It is built on `gemini.GroundingEvidence` and passes
  the context to `session.NewEvent`, so ADK's replay providers name the
  events. Both products carried their own copy; this replaces them.

## v0.6.6 (2026-10-12)

### Deprecated

- **`adkv1`** is deprecated, and this is its last release. core-agent, its
  only user, moved to ADK v2 (go-steer/core-agent#1291) and to `adkv2`
  (#1296). The module's `go.mod` carries a `Deprecated:` comment, so
  `go get` and pkg.go.dev flag it. Projects on `google.golang.org/adk` v1
  should move to ADK v2 and `adkv2`. The directory goes in a later
  cleanup.

### Documentation

- **Roadmap and design status:** L1, L4 and L5 are done. Both mast (#510,
  #521) and core-agent (#1294, #1296) run on the library. L3 has its
  core-agent adoption done; its KV-cache sampler is still owed.

## v0.6.5 (2026-10-12)

### Fixed

- **`auth.ErrNoADC` survives `profile.Resolve` and `coremodels.Open`.**
  `profile.Resolve` wrapped the auth error with `%v`, so
  `errors.Is(err, auth.ErrNoADC)` was false on the path hosts actually
  call. Found by core-agent. Every error `profile.Resolve` passes through
  is now wrapped with `%w`; the messages are unchanged.

## v0.6.4 (2026-10-12)

### Fixed

All three were found by core-agent's review of its switch to the library
(go-steer/core-agent#1296).

- **A header timeout no longer reads as a cancel.** `ErrNoResponse` used to
  wrap the `context.Canceled` its own timer caused, so a host checking
  `errors.Is(err, context.Canceled)` reported a timeout as an operator
  stop. The cause is now kept as text only.
- **A non-streaming call is no longer capped at five minutes.** It gets no
  headers until the whole answer exists, so `HeaderTimeout` was really
  capping generation time. A large-context Gemini summary hit it. The
  Gemini and OpenAI-compatible adapters now mark non-streaming requests
  (`retry.MarkUnary`), and those wait the new
  `Policy.UnaryHeaderTimeout` (default ten minutes, the Anthropic SDK's
  own non-streaming default). The Anthropic adapter always streams on the
  wire, so it's unaffected. `retry.WithHeaderTimeout(ctx, d)` overrides
  the limit for one call. A `Policy` built by hand rather than from
  `Default()` leaves `UnaryHeaderTimeout` at zero, which means no limit.
- **Vertex requests send the quota project again.** genai's transport
  set `X-Goog-User-Project` from the ADC quota project (or
  `GOOGLE_CLOUD_QUOTA_PROJECT`), and core-models' `BearerTransport` didn't.
  A user credential with a quota project was billed and quota-checked
  against the wrong project. It is read once, as Google's transport
  does, and never overrides a header the caller set.

### Added

- **`auth.ErrNoADC`** (#30): missing Application Default Credentials can
  be detected with `errors.Is`. The message text is unchanged.

## v0.6.3 (2026-10-12)

### Added

- **Vertex express mode** (#29): Gemini on Vertex AI with an API key and
  no project. `dialect/gemini.New` takes an `APIKey` on the Vertex backend
  (alone; a project, location or credential beside it is refused), and an
  `api_key` profile with `platform: vertex` routes there. The new built-in
  `vertex-express` reads `GOOGLE_API_KEY` and prices as `vertex`. mast
  supported this through genai's environment selection and carried a
  bridge after switching to the library; that bridge can go.

## v0.6.2 (2026-10-11)

### Fixed

- **The `vertex` profile falls back to `GOOGLE_CLOUD_REGION`** when
  `GOOGLE_CLOUD_LOCATION` is unset, then to `global`. That is mast's
  location order; without it, mast had to patch the profile's params.

## v0.6.1 (2026-10-10)

### Fixed

- **A streamed Gemini call is marked complete once.** `dialect/gemini`
  set `TurnComplete` on the last streamed chunk and on the aggregate
  after it, so a consumer that commits usage on `TurnComplete` counted the
  call twice. core-agent's `usage.TurnTap` did: a live run showed about
  twice the tokens. Only the aggregate is marked now, as in the other
  dialects, and `llm.Response` documents the rule.

## v0.6.0 (2026-10-10)

### Added

- **Gemini adapter (L5).** Package `dialect/gemini` serves Gemini on the Developer
  API and on Vertex AI as `llm.LLM`, built on genai with no ADK. It is the
  extraction of mast's and core-agent's adapters:
  - built-ins (`web_search`, `url_context`, `code_execution`) are off unless
    asked for, and `include_server_side_tool_invocations` is set from the
    backend, which closes mast #505 in the library;
  - empty answers are retried once and then surface as an error wrapping
    the new `llm.ErrEmptyResponse`;
  - Vertex context caching is wired per model (`ContextCacheModel`) and
    used only by the agent's own turns: a side call, a request that opted
    out of built-ins or prompt caching, and a request carrying a tool
    config all run uncached;
  - a cached turn whose cache is gone is re-sent as a full uncached turn,
    built-ins included, and the manager is told which cache
    (`MarkEvictedName`), so a replacement cache is never discarded;
  - optional usage buckets Gemini omits (cache read, thinking, tool-use
    prompt) are left nil, not 0.
- **`dialect/gemini/vertexcache`:** the Vertex explicit-cache manager, with one
  eviction verdict (`Gone`) for the manager and the adapter (mast #325,
  core-agent #902), and core-agent's stop on content below the cache
  minimum (#1067).
- **Built-in profiles `gemini` and `vertex`.** `gemini` takes its key from
  `GOOGLE_API_KEY` or `GEMINI_API_KEY`; `vertex` uses ADC, with the region
  defaulting to `global`. Their backends are `gemini` and `vertex`, the
  names both products price by. `coremodels.Options` gains `BuiltinTools`
  and `Logf`.
- **`retry.Policy.AfterSuccess`** retries an ambiguous error response once
  for a session that has already been served; successful responses are
  never read. Gemini uses it for Vertex AI's bare
  400 `INVALID_ARGUMENT` (core-agent #898, #1247).
- **`auth.Config.AltEnv`:** further variables to try for a key that goes by
  more than one name.
- **The `anthropic` dialect: Claude on the first-party API and on Vertex
  AI** (`dialect/anthropic`, phase L4), with two built-in profiles,
  `anthropic` and `anthropic-vertex`. It merges mast's and core-agent's
  adapters: mast's shape and per-model thinking request, core-agent's
  rolling and one-hour prompt caching. Opening a profile turns caching on
  by default; `Options.PromptCache` changes the policy and
  `callctx.WithoutPromptCache` turns it off for one call. Cache writes,
  and their one-hour share, land in `usage.Detail`.
- `coremodels.Options.BuiltinTools` maps `web_search` for Claude; a name
  Claude has no tool for is an error. `Options.PromptCache` is new.
- **Nested defaults in profile params:** `${A:-${B:-x}}` reads as the first
  of `A` and `B` that is set, else `x`.
- **A Claude recording in the conformance corpus**
  (`anthropic-vertex-claude-haiku-4-5`).
- **`platform` in profiles.** `vertex` routes an `anthropic` profile the way
  Vertex AI serves Claude. `anthropic-vertex` sets it.

### Changed

- **The retry transport also retries 529**, Anthropic's "overloaded".


### Documentation

- ***Tested models* narrows the Gemma 4 vLLM gap to repeated calls.** Over
  half of vLLM's calls repeated an earlier one; on Vertex AI almost none
  did. Lowering the sampling temperature made it worse, so sampling
  defaults are ruled out.

### Fixed

- **The Gemma 4 GKE fixture now uses the model's own chat template.** The
  example template bundled with vLLM 0.31 predates Google's fixes for
  tool-calling loops. With the model's template, Gemma 4 made 382 model calls
  over the parity run instead of 851. *Tested models* has the new row. Vertex
  AI made 135, so part of the gap remains.

## v0.5.0 (2026-10-09)

### Documentation

- ***Tested models* now shows three-run spreads.** GLM 5.2 holds parity with
  Claude across all three runs. Kimi K2 Thinking is corrected from "at
  parity" to close, below parity, with a mean intent of 0.941.
- **Breadth is now two columns:** tool calls and distinct tools per
  incident. The single published column counted repeats as tools.
- **New self-hosted section:**
  - gpt-oss-120b on vLLM.
  - Gemma 4 on vLLM, with thinking off (it looped on 7 of 31 incidents)
    and on.
  - The same Gemma 4 weights on Vertex AI. They scored the same, but vLLM
    let the model repeat tools far more often, which is still unexplained.

### Added

- **Declared rates:** `models[].rates` in profiles, in USD per million
  tokens (input, output, cached input, cache write), read with
  `Profile.RatesFor(id)`. They're for a self-hosted server no published
  catalog prices.
  - Validation refuses negative rates, and refuses rates with no input or
    output price, since a free model makes a cost ceiling that never trips.
- **Conformance corpus:** Gemma 4 on vLLM and on Vertex AI, nine servers in
  all. A corpus `meta.json` may carry the `extra_body` its recording was
  made with.

## v0.4.0 (2026-10-09)

### Added

- **`extra_body` in profiles, per profile and per model.** These are vendor
  request fields the dialect doesn't model, merged into each request, such
  as `chat_template_kwargs: {enable_thinking: true}` for Gemma 4 on vLLM.
  A field the adapter sets itself is refused when the profile is validated,
  and again at request time. The example profile in `deploy/gke-vllm`
  enables Gemma 4's thinking, without which it looped on identical tool
  calls (go-steer/mast#514).

- **vLLM cache writes:** `created_cache_tokens`, the prompt tokens vLLM
  wrote to its prefix cache (reported with
  `--enable-prompt-tokens-details`), is recorded as
  `usage.Detail.CacheWriteTokens`.

## v0.3.0 (2026-10-09)

Self-hosting: the GKE vLLM fixture and a header timeout for servers that
never answer.

### Added

- **`deploy/gke-vllm`:** a fixture for vLLM on one GPU in GKE, published
  over Private Service Connect.
  - Model overlays for gpt-oss-120b, Qwen3-Coder-30B and Gemma 4 26B-A4B.
  - `psc.sh` sets up the producer subnet, the ServiceAttachment and the
    consumer endpoint.
  - A matching profile example.
  - It encodes the lessons from bringing it up: egress, PVC sizing,
    `enableServiceLinks`, the API-key newline, gpt-oss's `auto`-only tool
    choice, and `--enable-prompt-tokens-details`.
  - Documented on the new *Self-hosting on GKE* page.
- **Conformance corpus:** a recording from that deployment
  (`vllm-0.31-gpt-oss-120b`).
- **Live smoke:** `CORE_MODELS_LIVE_PROFILE_FILE` declares profiles for a
  server with its own URL and credential.

### Fixed

- **A server that never answers no longer holds the caller forever.**
  `retry.Policy.HeaderTimeout` (default five minutes) abandons an attempt
  with no response headers and retries it like a dropped connection. The
  final failure is `retry.ErrNoResponse`. The limit never applies to a
  response body, so a long stream is unaffected. Found when a Vertex AI
  request waited 28 minutes for headers and froze a judged eval run.

### Documentation

- **New *Tested models* page.** It explains what the conformance and
  tool-calling parity tests measure, and publishes the 2026-10-09 parity
  run against Claude: GLM 5.2 and Kimi K2 Thinking at parity on intent, and
  zero malformed calls in 858. Llama 4 Maverick on Vertex AI is documented
  as unsupported for tool use, with the reason.

## v0.2.0 (2026-10-09)

Fixes found by live runs against five Vertex AI partner models, before the
tool-calling parity run.

### Added

- **Per-model capabilities:** `models[].capabilities` overrides a profile's
  capabilities for one model, via `Profile.CapabilitiesFor(id)`. One
  profile serves models that differ: Kimi may need reasoning echoed back,
  and gpt-oss rejects a forced tool call.
- **`forced_tool_choice` capability:** declared false, a forced tool call
  (`required`, or one named tool) is sent as `auto` and the response is
  marked `core_models.tool_choice_downgraded`.
  - The built-in `vertex-maas` profile lists gpt-oss-20b and gpt-oss-120b
    with it, per Google's function-calling notes.
  - mast's final-report path forces a named `finish_task` call, which is
    the case this keeps working.
- **`openaichat.Client.ModelWith`:** builds a model with per-model options.
- **Conformance corpus:** grows to six servers, adding Kimi K2 Thinking,
  Qwen3 Coder 480B, GLM 5.2 and Llama 4 Maverick (`us-east5`) on Vertex AI.
  The existing recordings were re-recorded.

### Changed

- **`tool_choice: "auto"` default:** sent whenever tools are offered and the
  caller expressed no choice, instead of leaving it to the server. Qwen on
  Vertex AI documents worse tool calling when it is unset.

### Fixed

- **Vertex AI errors:** wrapped in a one-element JSON array, they are now
  parsed into `APIError` with a clean message instead of raw JSON.

## v0.1.0 (2026-10-09)

First release: the L0 foundation and the first dialect (L1, core-models half).
Modules: `github.com/go-steer/core-models` v0.1.0,
`github.com/go-steer/core-models/adkv1` v0.1.0 and
`github.com/go-steer/core-models/adkv2` v0.1.0. Pre-1.0: a minor version may
break the API.

### Security

- **`golang.org/x/net` v0.60.0** for GO-2026-6611, -6612 and -6617, and
  **`toolchain go1.26.9`** for the matching standard-library fixes.
  Importers need Go 1.26.9 or later in their own builds to be clear of the
  standard-library half.

### Added

- **`coremodels.Open`:** turns a profile into a `Provider` whose `Model(ctx,
  id)` is an `llm.LLM`. Unbuilt dialects and unserved models are refused
  before any request.
- **`dialect/openaichat`:** the OpenAI Chat Completions adapter, on net/http
  with its own wire types.
  - Handles tools in both genai schema spellings, tool-call id matching
    across providers, and streaming with tool-call fragments.
  - Reads reasoning from `reasoning_content` or `reasoning`, and splits
    inline `<think>` blocks.
  - Maps usage without inventing zeros, uses the requested id as the
    pricing key and keeps the served one, and returns typed `APIError`s.
- **`toolwire`:** the shared check that every declared tool reaches the wire
  with its whole schema. Ported from mast's `internal/toolcatalog`.
- **`profile`:** `reasoning_format: think_tags`, set on the built-in
  `ollama` profile.
- **Conformance corpus:** real exchanges from Ollama 0.9.6 (`qwen3:1.7b`)
  and Vertex AI partner models (`openai/gpt-oss-20b-maas`), replayed
  offline in presubmit. The live smoke (`-tags live`) records new ones.
- **`auth`:** resolves a profile's credential when the profile is opened:
  an API key or bearer token from a named variable, Google ADC, or none.
  `BearerTransport` fetches a fresh token per request. Secrets never appear
  in errors or `String()`.
- **`profile`:** the profile schema with `Validate`, which reports every
  problem at once, and `Resolve`, which fills `${VAR}` and `{param}`
  placeholders and finds credentials before any request.
  - `extends` starts a profile from a built-in.
  - `Find` looks up declared profiles before the built-ins.
  - `DecodeJSON` rejects unknown keys.
  - Built-ins: `vertex-maas`, `ollama`, and the `vllm`, `sglang` and
    `openai-compatible` templates.
- **`callctx`:** the per-call context markers adapters and products share:
  side call, no built-ins, no prompt cache, and the prior-success record.
  They come from core-agent's `pkg/models`, so its helpers can become
  aliases.
- **`retry`:** `Policy.Transport`, an `http.RoundTripper` that retries 408,
  429 and 5xx gateway errors, and any transport failure except a canceled
  context or a certificate error.
  - It honors `retry-after-ms`, `retry-after` (seconds or HTTP date) and
    `x-should-retry`.
  - It hands back, without waiting, a response whose server asks for longer
    than `MaxHeaderDelay`.
  - Each call's retries are recorded on a `Record` for the adapter to stamp
    onto the response.
- **`llm`:** the provider contract (`LLM`, `Request`, `Response`). It mirrors
  ADK's `model` package field for field and imports no ADK, so one core serves
  both ADK majors.
- **`usage`:** `Detail`, the normalized usage record adapters attach beside
  genai's usage metadata. Counts are pointers, so "not reported" stays distinct
  from zero. `FromMetadata` reads it live and after a JSON round trip.
- **`adkv1` and `adkv2` modules:** `Wrap` and `FromADK` adapt the contract to
  ADK v1 (core-agent) and ADK v2 (mast). Reflection tests fail the build if ADK
  adds a field the mirror lacks.
- **CI and tooling:**
  - presubmits for build, vet, gofmt, golangci-lint, `go mod tidy`,
    govulncheck, shell-lint and agent attribution;
  - two checks specific to this repo: the core module imports no ADK, and the
    two adapter modules stay in lockstep.
- **Docs site** under `docs/site`, deployed to
  <https://go-steer.github.io/core-models/>.
