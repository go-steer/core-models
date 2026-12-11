# core-models: one provider layer for mast and core-agent

**Status:** design, 2026-10-08; L0–L1 and L3'–L5 built by 2026-10-12, with
mast (#510, #521) and core-agent (#1294, #1296) running on the library, and
`adkv1` deprecated in v0.6.6 and since deleted. The decisions in [§2](#2-settled-decisions) were
settled with the maintainer on 2026-10-08. Everything else is the proposed shape,
and it changes as the open questions in [§13](#13-open-questions) are answered.
[§14](#14-road-to-v10) lists what v1.0 needs.

**Inputs:**
- [mast `docs/model-support-design.md`](https://github.com/go-steer/mast/blob/main/docs/model-support-design.md)
  (2026-08-18). That document's **requirements**, R1–R8 and the P0/P1/P2 target
  lists, carry over unchanged. Its §4 design is restated here at library scope,
  and its §9 ("which side of the fork") is answered by this document.
  That document's §10 (the `charmbracelet/fantasy` survey) is the reason this
  library exists rather than an import; see [§3.1](#31-prior-art-why-not-fantasy).
- [mast #312](https://github.com/go-steer/mast/issues/312) — "earn the plural":
  the third real provider backend, OpenAI-compatible first, post-v1.0. This
  library is how #312 gets done without doing it twice.
- Two inventories of the current provider layers, taken 2026-10-08 against mast
  `57ef9d8` and core-agent `9ad397d0`
  ([§12](#12-findings-from-the-inventory)).

---

## 1. Why a library

Today mast and core-agent each carry a copy of the Gemini and Anthropic
adapters. mast's copy was ported from core-agent `b8dd225` and now lives under
`internal/providers/`. Since then the two copies have drifted in both
directions, and `docs/sibling-sync.md` spends a large share of its length
reconciling them:

- **core-agent is ahead on Anthropic prompt caching.** It has rolling and
  1-hour-TTL caching, with the 1-hour share carried in its cache-write sidecar,
  and Gemini-specific retry handling: a token bucket, and a retry on a bare 400
  after an earlier call succeeded.
- **mast is ahead on the record shape.**
  - Its pointer-valued `usage.Detail` sidecar (#352) tells "not reported" apart
    from zero.
  - Its `modelretry` decorator (#452) applies one retry posture at `model.LLM`
    across both vendors.
  - Its adapters use option structs, have no registry, and import nothing else
    from mast except the usage sidecar's `pkg/budget` seam.
- **Each repo fixed a different half of the same problems.** Vertex cache
  eviction is one example: mast #325 and core-agent #902 fixed it in different
  places.

The requirement is OpenAI first-party, Vertex MaaS partner models, and
self-hosted vLLM, SGLang and Ollama. Building that twice, or building it once and
porting it through `sibling-sync.md`, would make the drift worse.

`core-models` owns the provider-intrinsic layer **once**. mast and core-agent
import it. Product policy stays in each product.

## 2. Settled decisions

| # | Decision | Rationale |
|---|---|---|
| D1 | **Repo `github.com/go-steer/core-models`** | Matches the `core-agent` / `core-tui` family and is neutral to both consumers. |
| D2 | **The core module depends on genai and vendor SDKs only, never ADK. Two nested shim modules, `adkv1` and `adkv2`, adapt it to each ADK major.** | mast is on `adk/v2` and core-agent is on `adk` v1.7. Their `model.LLM`, `LLMRequest` and `LLMResponse` are identical in fields but are distinct Go types. The shims are field copies. The `adkv1` shim is deleted whenever core-agent moves to ADK v2; that migration is a separate track and does not block this work. *core-agent moved to ADK v2 (core-agent #1291) and to `adkv2` (#1296); `adkv1` was deprecated in v0.6.6, its last release, and the directory has since been deleted. The decision stands: a future ADK major gets its own shim beside `adkv2`.* |
| D3 | **Pricing moves into the library, in a later phase (L6)** | The two catalogs diverged in opposite directions: mast keys rates by (backend, model), and core-agent has the 1-hour cache-write rate. They are merged once, after the adapters land. Until then each repo prices new providers through its own catalog's override layer. |
| D4 | **New providers first, then extract the existing ones** | New providers are the requirement. The contract is still designed against the existing Gemini and Anthropic adapters ([§4](#4-the-contract)), so extracting them later is a move, not a redesign. |
| D5 | **The library does not use ADK's `model/openaimodel`** *(amended in L1 and L2: both OpenAI dialects are written on net/http and their own wire types, not openai-go; see §7.1 and §7.2)* | It now speaks both Responses and Chat Completions, but it exists only in ADK v2, so core-agent cannot use it (D2). The plan was to write the OpenAI dialects on `openai-go/v3` directly. In the event neither uses it: pointer-typed wire structs keep an unreported count distinct from zero, servers add and omit fields an SDK's types fight, and no module enters the graph. |
| D6 | **No proxy as a required hop** | Carried over from mast model-support §4.7. LiteLLM or OpenRouter is reachable as an ordinary `openai-chat` profile; it is never in the path by default. |
| D7 | **The contract is genai-typed** *(decided 2026-10-20, [#69](https://github.com/go-steer/core-models/issues/69))* | `llm` mirrors ADK's model types field for field ([§4](#4-the-contract)), so genai types are part of core-models' public API: `llm.Request` and `llm.Response` carry them, and so do a few signatures in `toolwire`, `dialect/gemini` and `vertexcache`. The [modules page](./site/src/content/docs/reference/modules.md#genai-types-in-the-contract) lists them. Both products are built on ADK, whose model types are genai's; that is what keeps `adkv2` a field-for-field shim. Our own types at the boundary (option b in #69) were considered and rejected: they add a conversion in every adapter and in `adkv2`, to insulate core-models from genai changes that ADK would force on the products anyway. **The rule:** a genai major, or a breaking change to a listed genai type (including the types it is built from), is a core-models major; before 1.0, a minor with an **API Change** entry. `llm` keeps tracking ADK's model types as ADK adds fields; an added field is additive, so a minor. The exposure is bounded by house rule #10: a genai raise is picked up in core-agent's bump PR with its tests run on it (mast is no longer developed). |

## 3. Module layout

```
github.com/go-steer/core-models              # core module: genai + vendor SDKs, no ADK
  llm/            Request, Response, LLM interface (mirror of ADK's model types)
  profile/        Profile schema, built-in profiles, Open(ctx, Profile) → Provider
  auth/           credential sources: api_key(env), google_adc, bearer(env), oauth2_client_credentials, none
  usage/          Detail (normalized usage record) + metadata (de)serialization
  callctx/        shared context vocabulary (side call, opt-outs, prior success, retry key)
  retry/          HTTP-layer, header-aware retry + transient classification (core-agent retry.go, mast modelretry, fantasy retry.go)
  dialect/
    openaichat/   /v1/chat/completions   (L1)
    openairesp/   /v1/responses          (L2)
    anthropic/    Messages: first-party, Vertex, later Bedrock   (L4)
    gemini/       genai generateContent: API key, Vertex; + vertexcache  (L5)
  kvmetrics/      opt-in Prometheus scrape for self-hosted servers (L3)
  pricing/        Rates, catalog, LiteLLM regen keyed by (backend, model)  (L6)
  toolwire/       Wire + Verify invariant (from mast internal/toolcatalog/verify.go)
  conformance/    per-dialect recorded-turn corpus + replay harness
  adkv2/  (go.mod) google.golang.org/adk/v2     — Wrap(llm.LLM) model.LLM, grounding projection
```

**Nested modules, not subpackages.** If the core `go.mod` required both ADK
majors, both would land in every consumer's module graph. With nested modules,
mast and core-agent each require `core-models` + `core-models/adkv2`. (Until
core-agent moved to ADK v2, it required an `adkv1` module, a generated copy of
`adkv2`; that module is deleted, and its tags stay on the module proxy.) Tags
are per module (`v0.1.0`,
`adkv2/v0.1.0`). Local development across the three repos uses `go.work`.

### 3.1 Prior art: why not fantasy

[`charmbracelet/fantasy`](https://github.com/charmbracelet/fantasy) is already a
standalone Go multi-provider library, with both OpenAI dialects, openaicompat,
Azure, Bedrock, Google and Anthropic. mast model-support §10 measured it
(v0.43.0, 2026-09-13) and declined it as a runtime dependency. The reasons
carry over to `core-models` unchanged:

- **Its contract is its own `LanguageModel` and agent loop.** Both products'
  contract is ADK's `model.LLM` over genai, so fantasy adds a lossy middle hop.
- **`fantasy.Usage` holds plain `int64`s**, so "not reported" and zero look the
  same. That loses the distinction R3 depends on.
- **It forces dependency changes:**
  - It moves the genai and anthropic-sdk-go versions underneath the existing
    adapters.
  - It raises the Go floor to 1.27.
  - It adds a second JSON-schema library and a second YAML library.

`core-models` is the library fantasy would have been with an ADK/genai-shaped
contract. It lifts what §10.2 named, with Charm's copyright and `NOTICE`
carried on any derived file (§10.4):

- the `providertests/` shape: one suite run against every provider, recorded
  with VCR;
- `retry.go`'s header-aware backoff;
- `openaicompat`'s list of ways an "OpenAI-compatible" server differs from
  OpenAI.

That list is direct input to [§5](#5-profiles)'s capability vocabulary.

### 3.2 What stays in each product

**What stays in each product.** CLI flags and config-file discovery, the
auto-detect precedence, which models each tier promotes
(`taskclass.ModelForTier`), compaction thresholds, budget meters and usage
trackers, event-log rebuild, telemetry labels, test fakes (echo, toolactor,
scripted), and `RatePer1K`'s invented fallbacks. The last item should be deleted
rather than moved ([§9](#9-pricing-l6)).

## 4. The contract

```go
package llm

// LLM mirrors ADK's model.LLM field-for-field so the adk shims are copies.
type LLM interface {
    Name() string
    GenerateContent(ctx context.Context, req *Request, stream bool) iter.Seq2[*Response, error]
}

// Request mirrors model.LLMRequest minus Tools (map[string]any of ADK tool
// objects, which adapters never read: the wire tools come from Config.Tools)
// and minus ADK's context-cache fields (CacheConfig, CacheMetadata,
// PreviousPromptTokenCount), whose types are ADK's own.
type Request struct {
    Model    string
    Contents []*genai.Content
    Config   *genai.GenerateContentConfig
}

// Response mirrors model.LLMResponse minus CacheMetadata (an ADK type).
type Response struct { /* Content, UsageMetadata, CustomMetadata, ModelVersion,
    Partial, TurnComplete, FinishReason, ErrorCode, ErrorMessage, ... */ }
```

The genai types in these fields are part of the public API by decision ([D7](#2-settled-decisions)): a breaking change to one of them is a core-models major.

```go
package profile

type Provider interface {
    Name() string                 // profile name: "openai", "vertex-maas", "house-vllm"
    Backend() string              // pricing/identity key (D3, mast W10.0's backend names)
    Model(ctx context.Context, id string) (llm.LLM, error)
    DefaultSmallModel() string    // "" when the profile has no small tier
    Capabilities() Capabilities
    BuiltinToolNames() []string   // core-agent's BuiltinToolsReporter, generalized
}

func Open(ctx context.Context, p Profile, opts ...Option) (Provider, error)
```

Three properties are part of the contract rather than conventions:

1. **Unresolvable fails at construction** (R1). `Open` validates the profile:
   dialect known, auth resolvable, base URL well formed, model id listed or the
   profile is open-ended. The error names the profile.
   `Model(ctx, id)` refuses an id the profile cannot serve.
2. **`ModelVersion` is a key that resolves.** Every adapter stamps the served
   model if the server echoes one that the identity rule accepts; otherwise it
   stamps the requested id. This is the #210 / #829 rule generalized. The
   identity rule is per profile: a Vertex resource path, an Azure deployment
   name or a vLLM weights path is never stamped raw. The served string goes to
   `usage.Detail.ServedModel` instead, which closes mast model-support §3's
   tenth seam.
3. **genai `UsageMetadata` stays populated.** Every existing consumer path keeps
   working unchanged. The richer record rides beside it ([§6](#6-usage-one-normalized-record)).

The `adkvN` shims provide `Wrap(llm.LLM) model.LLM`, `WrapProvider`, and the ADK
pieces that cannot live in the core. The main such piece today is the Gemini
`GroundingProjection`, which builds `session.Event`s, and `session.NewEvent`'s
signature differs between v1 and v2.

## 5. Profiles

A profile is a declared record of endpoint, credential, dialect, capabilities
and models. **The library owns the schema and the built-in profiles. Each
product decides where operator profiles are read from.** mast's OQ-1 was
`.agents/providers.yaml` versus `config.json`; that choice becomes a per-product
config-layout decision over a shared schema.

```yaml
name: house-vllm
dialect: openai-chat            # openai-chat | openai-responses | anthropic | gemini
base_url: http://vllm.infra.svc:8000/v1
auth: {kind: none}              # api_key{env} | google_adc | bearer{env} | oauth2_client_credentials | none
backend: house-vllm             # defaults to name
open_models: true               # self-hosted: the operator names the model
capabilities:
  response_schema: true         # honors response_format json_schema
  reasoning_echo: false
  parallel_tool_calls: true
  server_tools: false
usage: {cached_tokens: unreliable}   # suppress a known-bad field (vLLM V1 bug)
metrics_url: http://vllm.infra.svc:8000/metrics   # opt-in, §8
models:
  - {id: Qwen/Qwen3-Coder-Next, tier: mid, context_window: 262144}
tiers: {mid: Qwen/Qwen3-Coder-Next}
```

**As built in L0** (`profile/`), with four refinements to the sketch above:

- `extends: <built-in>` starts a profile from a template.
- `base_url` takes `{param}` placeholders filled from `params`, whose
  values may be `${VAR}` or `${VAR:-default}`.
- Capabilities are tri-state (`*bool`), so an operator can override a
  template's `true` with `false`.
- Per-model `rates:` (since v0.5.0) feed the price catalog's lowest layer through
  `pricing.DeclaredFromProfiles` (L6, [§9](#9-pricing-l6)).
- `auth.kind: oauth2_client_credentials` (#81) is the credential of a model
  behind an authenticating gateway (Apigee, Azure API Management with Entra
  ID, Kong, Okta, SAP AI Core). `token_url` (which may use `${VAR}`),
  `client_id_env` and `client_secret_env` name the token endpoint and the
  variables holding the client id and secret; `scopes`, `audience` and
  `client_auth` (`basic` or `post`) are optional. The first token is
  fetched at `Resolve`, so a wrong secret fails at construction (R1). The
  token is cached and refreshed in the background a little before
  `expires_in` (a minute, or a tenth of a short lifetime), so a slow token
  endpoint delays no request while the token is still good; a failed
  refresh backs off for 5 s. Concurrent callers share one fetch. A 401
  drops the refused token and resends the request once with a new one,
  unless the token is under 10 s old (then the server is refusing the
  client, not the token's age). A token endpoint's 4xx refusal marks its
  error permanent, and `retry` does not resend on a permanent error. The exchange is hand-written rather than taken from
  `golang.org/x/oauth2`, which is not in the core's dependency graph
  (rule #10). The `gemini` dialect refuses it; the OpenAI dialects and
  `anthropic` send the token as a bearer.
- `headers:` (#82) adds non-credential headers to every model request, for a
  gateway that needs one (SAP AI Core's `AI-Resource-Group`, an API-management
  subscription key). Values expand like `params`; an empty one is not sent.
  Credentials and the headers dialects set are refused, so auth stays in
  `auth`. `Open` puts them under each dialect's credential and retry layers,
  so every attempt carries them; a redirect to another host gets none, and a
  value the request already carries wins. A host building a dialect itself
  wraps its client with `Resolved.HeaderTransport`. `kvmetrics` forwards them
  only to a same-origin `metrics_url`. Values read from the environment are
  reachable only through `HeaderTransport`, so they never print.
- `platform: sap-orchestration` (#83) routes an `openai-chat` profile through
  SAP AI Core's orchestration service ([§7.1](#71-openai-chat-l1-the-leverage)),
  and the built-in `sap-ai-core` (#84) uses it. That built-in reads SAP's
  credentials in either shape SAP issues: the service key JSON in
  `AICORE_SERVICE_KEY` (bare, or nested under `credentials` as a Cloud Foundry
  binding holds it), or `AICORE_AUTH_URL`, `AICORE_CLIENT_ID`,
  `AICORE_CLIENT_SECRET` and `AICORE_BASE_URL`. A run that sets both is
  refused, naming the variables; LiteLLM silently takes the first source with
  any value, and a stale variable shadowing a fresh key is a costly mix-up.
  The key is read by an unexported hook on the built-in that serves the four
  `AICORE_*` values to `Resolve`, so the profile itself stays plain data and an
  operator can extend it like any other. `AICORE_RESOURCE_GROUP` (default
  `default`) is its `AI-Resource-Group` header and `AICORE_DEPLOYMENT_ID` its
  `deployment_id` param. An X.509 service key is refused with a message saying
  so; only client-secret keys are supported.

`Open` (profile to `Provider`) lands with the first dialect in L1. Until
then, `Resolve` is the construction-time check.

**Built-in profiles.** Each is shipped as Go data and pinned by tests.

| Profile | Dialect | Auth | Phase |
|---|---|---|---|
| `openai-compatible` (template) | openai-chat | api_key / bearer / none | L1 |
| `vertex-maas` | openai-chat; `base_url` templated on `{project}`/`{region}` | google_adc | L1 |
| `vllm`, `sglang`, `ollama` (templates; Ollama defaults to `http://localhost:11434/v1`) | openai-chat | none | L1 |
| `openai` | openai-responses | api_key `OPENAI_API_KEY` | L2 |
| `xai` | openai-chat (Responses opt-in) | api_key `XAI_API_KEY` | L2 |
| `anthropic`, `anthropic-vertex` | anthropic | api_key / google_adc | L4 |
| `gemini`, `vertex` | gemini | api_key / google_adc | L5 |
| `sap-ai-core` | openai-chat, `platform: sap-orchestration` | oauth2_client_credentials, from `AICORE_SERVICE_KEY` or `AICORE_*` | P1 (#83, #84) |

**Capabilities refuse at startup** (mast model-support §4.6). The library
exposes `Capabilities()`. A product that needs one, such as mast's `bounded`
shape needing `response_schema`, checks it at composition and refuses, naming
the profile and the capability.

**Environment detection is a helper, not a default.** `profile.Detect(env)`
returns the candidate built-in profiles the environment can satisfy, in a
documented order. core-agent's auto-detect and mast's `anthropicBackend` probe
become thin calls to it, with each product keeping its own precedence.

## 6. Usage: one normalized record

**The base is mast's shipped `internal/providers/usage.Detail`** (#352, M0,
2026-09-13). It uses pointer-valued counts with `omitempty`: a field the
provider never reported is omitted from the persisted event, and a reported
zero is written as zero. The library extends it with the fields #352 left out
on the grounds that no adapter could fill them yet. Each new field arrives with
the phase that first populates it.

```go
package usage

const MetadataKey = "core_models.usage"   // in llm.Response.CustomMetadata

type Detail struct {
    // As shipped in mast #352:
    CacheReadTokens   *int64 `json:"cache_read_tokens,omitempty"`
    CacheWriteTokens  *int64 `json:"cache_write_tokens,omitempty"`    // all TTLs
    ReasoningTokens   *int64 `json:"reasoning_tokens,omitempty"`
    ToolUseTokens     *int64 `json:"tool_use_tokens,omitempty"`
    ServedModel       string `json:"served_model,omitempty"`
    ProviderRequestID string `json:"provider_request_id,omitempty"`

    // Added by core-models, each with the phase that first fills it:
    CacheWrite1hTokens *int64 `json:"cache_write_1h_tokens,omitempty"` // L4, core-agent #770
    Backend            string `json:"backend,omitempty"`               // L1: the pricing key
    Region             string `json:"region,omitempty"`                // L1 (Vertex MaaS)
    CachedTokensSuppressed bool `json:"cached_tokens_suppressed,omitempty"` // L3, profile flag
}

func Attach(resp *llm.Response, d *Detail)
// FromMetadata accepts the typed value (live) or a map[string]any (decoded
// from an event log).
func FromMetadata(md map[string]any) (*Detail, bool)
```

**Consumers translate at their own seam, because the library cannot import
them.**

- **mast:** `pkg/budget` is frozen at v1.0 and must import nothing (#338). The
  meter reads `CustomMetadata["mast.usage_detail"].(budget.Detailer)`.
  - mast's `adkv2` glue therefore re-keys the library's record into mast's own
    `usage.Detail`, which keeps implementing `budget.Detailer`. That costs one
    decorator in `internal/compose` and changes nothing in budget.
  - `internal/providers/usage` stays as a thin alias plus the `Detailer`
    method.
- **core-agent:** `TurnUsageFromMetadata` reads `Detail` first, then falls back
  to the legacy sidecar keys (`cache_creation_input_tokens`,
  `cache_creation_1h_input_tokens`). Library adapters keep writing those keys
  until core-agent's reader has switched, so `usage.Rebuild` over old event
  logs keeps working.
- **Clamping stays in each product's meter.** That covers cached tokens
  exceeding prompt tokens and mast's `fitBucket`: a guard written once per
  meter, not per adapter.

## 7. Dialects

### 7.1 `openai-chat` (L1): the leverage

**As built** (`dialect/openaichat`, L1): on net/http and the package's own
wire types rather than openai-go. These servers are OpenAI-shaped, not
OpenAI, so the adapter does three things an SDK's types get in the way of:

- **Pointer fields** keep a usage count the server never sent distinct
  from a zero it did, which `usage.Detail` requires.
- **Non-standard fields** (`reasoning_content`, `reasoning`) are read and
  echoed natively.
- **No new module**, and so no Azure or AWS entries in `go.sum`.

fantasy needed around 600 lines of hooks to bend openai-go around the same
servers. openai-go remains the likely base for `openai-responses` (L2),
where the server is OpenAI.

The first live runs found one quirk the table below did not have. Ollama
0.9.6 puts a reasoning model's thinking inline as a leading
`<think>…</think>` block in `content`, so profiles gained
`reasoning_format: think_tags`. The built-in `ollama` profile sets it. The
adapter splits the block into a thought part, chunk-boundary safe.

One adapter reaches Vertex MaaS, xAI, vLLM, SGLang, Ollama, llama.cpp, NIM, the
managed long tail, and any LiteLLM or OpenRouter endpoint.

| Concern | Mapping |
|---|---|
| Tools | genai `FunctionDeclaration` becomes `tools[].function`. The schema comes from `ParametersJsonSchema` if set, otherwise from `Parameters` converted to JSON Schema. Both spellings are covered by `toolwire.Verify` from day one: the #154 lesson. |
| Tool calls | `tool_calls[]` (id, name, arguments JSON) ↔ `genai.FunctionCall{ID, Name, Args}`. `FunctionResponse` becomes a `role: tool` message with `tool_call_id`. Ids are synthesized if a server omits them, and stay stable within a turn. |
| Streaming | Requests `stream_options.include_usage`. Accumulates `tool_calls[i].function.arguments` deltas by index and emits partial text events only. The final event carries the full content, usage and finish reason. |
| Finish reasons | `stop`, `length` (becomes `MAX_TOKENS`), `tool_calls`, `content_filter` (becomes `SAFETY`). Unknown values map to `OTHER` and keep the raw string in `CustomMetadata`. |
| Structured output | Sends `response_format: {type: json_schema}` only if `capabilities.response_schema` is true; otherwise refuses ([§5](#5-profiles)). |
| System prompt | `SystemInstruction` becomes a leading `system` message. |
| Reasoning | Reads `reasoning_content` (vLLM, DeepSeek, SGLang), surfaced as `Part{Thought: true}`. It is **not** echoed back unless `reasoning_echo` is set; the Chat dialect drops reasoning silently, and the flag declares that. |
| Usage | `prompt_tokens`, `completion_tokens`, `prompt_tokens_details.cached_tokens`, `completion_tokens_details.reasoning_tokens`. Absent fields stay nil, and the profile's `usage:` overrides can force a field to "not reported". |
| Retry | `openai-go`'s own retries are turned **off** (`MaxRetries: 0`). The adapter instead runs the shared `retry` package at the HTTP layer, where `retry-after-ms` and `retry-after` are still visible; a `model.LLM` decorator can't see them, as mast's `modelretry` doc notes. Retries are recorded under `callctx.RetryMetadataKey`, which is core-agent #1206 generalized. Products keep their own outer posture (mast's `modelretry`, core-agent's `RetryPolicy`). [Q7](#13-open-questions) is whether those collapse into the library's. |
| Vertex MaaS | Base URL templated from project and region, an ADC token source as an `oauth2` transport, publisher-qualified ids (`deepseek-ai/…-maas`), and `Backend()` set to `vertex-maas` so prices can never fall through to first-party rows. |
| SAP AI Core | `platform: sap-orchestration` (#83): the same request and response mapping inside SAP's orchestration envelope. See below. |

**SAP AI Core orchestration (#83), as built.** One orchestration deployment
serves every model SAP offers; the model is named in the body
(`anthropic--claude-4.5-sonnet`, `gpt-5-mini`). The wire format follows SAP's
Orchestration v2 OpenAPI spec and SAP's Cloud SDK for AI
(`github.com/SAP/ai-sdk-js`), not LiteLLM's or kagent's implementations, and
has **not yet been recorded against a real tenant** (#83 stays open for that
corpus).

- **Deployment.** `Open` lists `{base_url}/lm/deployments?scenarioId=orchestration&status=RUNNING`
  (with the `AI-Resource-Group` header) and posts to the newest one's
  `{deploymentUrl}/v2/completion`, so a resource group without one fails at
  construction (R1). `deployment_id` pins one, which must be RUNNING. A 404
  finds the deployment again and resends once, at most once per 30 s, so a
  404 for another reason does not cost a list call per request. The lookup
  runs detached and each caller waits on it with its own context. A
  deployment URL on another
  host than the AI API's is refused, since the bearer token goes wherever it
  points.
- **Request.** The conversation goes to `messages_history`, which
  orchestration passes through as it stands, and only the newest message to
  `prompt_templating.prompt.template`, which it renders for `{{?name}}`
  placeholders. A template must hold a message, and `tools` and
  `response_format` live beside it. A literal `{{?` in the newest message
  (a tool result quoting an SAP template, say) is sent as the placeholder
  `{{?core_models_open}}` with `placeholder_values` mapping it back to
  `{{?`; refusing it would stall an agent on every retry. Whether
  orchestration renders a placeholder value without re-rendering it is
  one of the things a real tenant has to confirm. Sampling settings and
  `tool_choice` go to `model.params` (`tool_choice` is not in the template
  schema; SAP's SDK passes it the same way, and the model's provider honors it
  or not). Streaming sets `config.stream.enabled` and
  `stream_options.include_usage`.
- **Orchestration's modules** (filtering, masking, grounding, translation)
  are product policy (rule #12): `extra_body.modules` is merged into
  `config.modules` as written, and every other `extra_body` key goes to
  `model.params`. The adapter builds `prompt_templating` itself and refuses an
  `extra_body` that sets it.
- **Response.** `final_result` is a Chat Completion, or one chunk per stream
  event (`orchestration_result`, the v1 name, is read when it is all there
  is). Reasoning arrives as a list of `{content, signature}` blocks, joined
  into a thought part; reasoning echo sends the text back as one block, with
  no signature, so `reasoning_echo` stays off on the built-in. Images go as
  `image_url` parts, which the spec accepts on user messages.
- **Usage.** `prompt_tokens`, `completion_tokens`, `cached_tokens`,
  `cache_creation_tokens` (and its 1-hour share) and `reasoning_tokens`, each
  only when sent (rule #11). The provider request id is orchestration's
  `request_id`, the one SAP support asks for.
- **Errors.** `{"error": {code, message, location}}`, or a list of them (one
  per module configuration tried), over HTTP or as a stream event. `Code` is
  the numeric code and `Type` the failing module.
- **Pricing.** `Backend` is `sap-ai-core`, with `pricing: isolated`, and
  core-models ships no `sap-ai-core/…` rows: SAP bills in its capacity
  units. An isolated backend is priced only from `<backend>/<model>` rows
  (§9), so no SAP model inherits a first-party list price, `gemini-2.5-pro`
  included. An operator who wants their contract rate declares
  `models[].rates`.

### 7.2 `openai-responses` (L2)

Used for OpenAI first-party, and for xAI as an opt-in. Requests are sent with
`store: false` and `include: ["reasoning.encrypted_content"]`. Encrypted
reasoning round-trips through `genai.Part.ThoughtSignature`, mirroring how the
Anthropic adapter carries thinking signatures, so a tool loop does not lose its
reasoning. Usage maps `input_tokens_details.cached_tokens` and
`output_tokens_details.reasoning_tokens`.

**As built (2026-10-13), package `dialect/openairesp`:**
- **net/http and its own wire types,** like `openai-chat`, not openai-go (D5,
  amended). What the two OpenAI dialects do identically is shared, not
  copied: `internal/schemajson` (genai Schema → JSON Schema) and
  `internal/openaishared` (usage mapping, error parsing, tool-call ids).
- **Encrypted reasoning only where reasoning is replayed:** `include:
  ["reasoning.encrypted_content"]` is sent when the profile declares
  `capabilities.reasoning_echo` (the `openai` built-in does; `vllm` does
  not), and reasoning is replayed only then.
- **Self-correcting optional fields,** not a model list: OpenAI's
  non-reasoning models refuse `include`, and its reasoning models refuse
  `temperature` and `top_p`. A 400 that names one of those fields (by
  `param`, or in the message when there is no `param`), when the request
  carried it, is retried once without it, and the refusal is remembered per
  model for the Client's life. The response lists what was left off under
  `core_models.dropped_params`. A 400 about anything else is the caller's,
  so this cannot loop. The cost is one refused round trip per model per
  process. A list of which model takes what would go stale with every
  release, and the server's own refusal is the authority.
- **System prompt → `instructions`,** the API's own field for it, which keeps
  the input list to the conversation.
- **Turns → input items in part order:** user text and images as a `message`
  with `input_text`/`input_image`; model text as an assistant `message` with
  `output_text`; `FunctionCall` ↔ `function_call` and `FunctionResponse` →
  `function_call_output`, matched by `call_id`; function tools in the flat
  shape (`name`, `parameters` at the top).
- **Reasoning:** OpenAI's `summary_text` and vLLM's `reasoning_text` content
  both become `Part{Thought: true}`. The item's `id` and `encrypted_content`
  ride in `ThoughtSignature` as a small versioned envelope, because the API
  needs both to accept the item back. A thought without that envelope — vLLM's
  plain reasoning, or another provider's signature — is not replayed: with
  `store: false`, OpenAI accepts a reasoning item only with its encrypted
  content.
- **`reasoning`:** `ThinkingLevel` maps to `effort` directly, except
  `XHIGH` and `llm.ThinkingLevelMax`, which send `high`, the top effort
  every reasoning model takes (see "Thinking level" below). A
  `ThinkingBudget` is not mapped, not even zero: the API has no token budget,
  and the value that means "no reasoning" differs by model (`minimal`, `none`,
  or neither), so thinking off is expressible only as a `ThinkingLevel`.
  `IncludeThoughts` asks for summaries (`summary: auto`).
- **Tool choice keeps an allow-list:** one name forced is a named choice;
  several names, or names with mode auto, go in an `allowed_tools` choice
  (`mode: auto` or `required`).
- **Refused, not dropped:** every generation setting the API cannot carry,
  each named in the error: stop sequences, seed, penalties, top_k, logprobs,
  safety settings, a cached-content reference, non-text response modalities,
  speech, audio timestamps, image config, media resolution, routing, labels,
  service tier, Model Armor, civic answers, and a response MIME type other
  than text or JSON; and provider built-ins. Since v0.13.0 `openai-chat`
  refuses the same list (#47), except stop sequences, seed and penalties,
  which Chat Completions carries; both use
  `internal/openaishared.UnsupportedConfig`. Thinking settings are left out
  of both lists on purpose: products pass them generically, and Chat
  Completions servers take thinking per model through `extra_body`.
- **Refusals** stream as text partials, as `openai-chat` surfaces them, and
  the final response carries `core_models.refusal`.
- **Streaming:** text and reasoning deltas become partials; the final response
  is decoded from `response.completed` (or `response.incomplete`), which
  carries the whole response, so a streamed and an unstreamed call cannot
  disagree. It is the call's one `TurnComplete`.
- **Status:** `incomplete` with `max_output_tokens` → `MAX_TOKENS`,
  `content_filter` → `SAFETY`; `failed` and an SSE `error` event → `APIError`.
- **Usage:** reasoning counts inside `output_tokens`, as in Chat Completions,
  so it is subtracted from candidates. vLLM's
  `input_tokens_details.cache_write_tokens` maps to `CacheWriteTokens`.
- **Profiles:** built-in `openai` (Responses) and `xai` (Chat Completions;
  extend it with `dialect: openai-responses` to opt in), with backends named
  `openai` and `xai`, so a derived profile prices under the vendor. Any profile can set
  that dialect: vLLM serves `/v1/responses`, and the conformance corpus
  records Gemma 4 on our vLLM through it.
- **Live (2026-10-13).** The L2 exit criterion is met; all three are
  recorded in the conformance corpus and replay in presubmit:
  - **OpenAI `gpt-5-mini`** over Responses: the tool round trip replays the
    encrypted reasoning item (its id and about 2.8K characters of
    `encrypted_content`) before the function call it led to, and OpenAI
    accepts it.
  - **OpenAI `gpt-4.1-mini`** (no reasoning) accepted
    `include: ["reasoning.encrypted_content"]` with a 200. The
    self-correcting retry on a 400 naming `include` stays as a guard for
    models that do refuse it, but it didn't fire here.
  - **xAI `grok-4.20-0309-reasoning`** over Chat Completions and over
    Responses. xAI counts reasoning tokens *beside* completion/output
    tokens (prompt + output + reasoning = total), where OpenAI counts them
    inside. The shared usage mapping had assumed OpenAI's convention and
    subtracted reasoning from output, which zeroed or shrank an xAI
    answer's tokens. It now tells the conventions apart by `total_tokens`
    (v0.11.1).

### 7.3 `anthropic` (L4) and `gemini` (L5): extraction

The base is mast's API shape: option structs, no registry, and the
`usage.Detail` sidecar.

**Kept from mast:**
- the thinking-request shape chosen per model id (#369/#373: `adaptive` from
  the 4-6 generation on, and an unknown model takes the newer shape);
- the shared eviction verdict, `vertexcacheerr` (#325), with both the wrapper
  and the manager asking it;
- the per-backend built-in gating (#340).

**Ported onto it from core-agent:**
- **Anthropic:** rolling and TTL prompt caching (`cache.go`, `CacheOptions`),
  and the 1-hour cache-write share, written as `Detail.CacheWrite1hTokens`.
- **Gemini:**
  - setting `IncludeServerSideToolInvocations` from the backend automatically
    (this closes the mast finding in [§12](#12-findings-from-the-inventory));
  - the transient classification and bare-400 retry (#1247), which feed the
    shared `retry` package rather than a third policy.
- **vertexcache:** `IsBelowCacheMinimum` (#1067). `IsCachingUnsupported`
  followed (v0.13.4), for a model that takes no explicit cache at all
  (Gemini 4 Argon).
- **Both adapters:**
  - the positional schema normalizer (#532), which avoids mast's generic walk
    rewriting instance data;
  - the per-request opt-outs through `callctx`.

The `*config.Config` constructors become option structs. core-agent keeps a
small `pkg/models` facade that maps its `config.ModelConfig` onto profiles, so
its config surface does not change.

Claude on Bedrock rides on L4 through `anthropic-sdk-go/bedrock`, and Azure
OpenAI rides on L1 and L2 through `openai-go/azure`. Both are P1, after L5.

**As built (L4, 2026-10-10)**, in `dialect/anthropic`, where §3 places it:

- **Caching is core-agent's, and on by default through `Open`.**
  `coremodels.Options.PromptCache` nil means `DefaultCacheOptions` (system
  block plus rolling history, 5-minute TTL), as core-agent defaults it.
  mast's adapter only ever offered a system-block marker, off by default; a
  product that wants that keeps it by passing its own policy.
- **One usage record.** The adapter writes `usage.Detail` only, the
  one-hour share in `CacheWrite1hTokens`. It does not write core-agent's
  legacy `cache_creation_*` keys: a product that reads those bridges from
  the Detail, as core-agent's profile path already does (L3'), so
  `usage.Rebuild` over old logs is unaffected.
- **Retries move to `retry`.** The SDK's retries are off
  (`option.WithMaxRetries(0)`) and `retry.Transport` does the job, per Q7.
  Anthropic's 529 "overloaded", which the SDK retried, joins the
  transport's retryable statuses. core-agent's #935 reasoning against
  stacking two layers still holds; there is now one.
- **Vertex without the SDK's `vertex` package.** That package needs
  `golang.org/x/oauth2` and `google.golang.org/api`. The adapter does its
  URL and body rewrite as SDK middleware over `auth`'s ADC credential, and
  the `anthropic-vertex` profile's `base_url` is the publisher prefix, so a
  proxy in front of Vertex is an ordinary profile. Routing follows a new
  profile field, `platform: vertex`, never the credential or the backend
  name: a proxy may take a bearer token, and a backend may be renamed for
  pricing alone. Bedrock (P1) gets its own value.
- **Nothing reaches in from the environment.** `option.WithoutEnvironmentDefaults`
  keeps `ANTHROPIC_BASE_URL`, `ANTHROPIC_API_KEY` and SDK config profiles
  from overriding the profile.
- **Env chains are profile syntax.** Params accept nested defaults
  (`${ANTHROPIC_VERTEX_PROJECT_ID:-${GOOGLE_CLOUD_PROJECT}}`), which is how
  the built-in carries both products' project and region fallbacks.
- **Errors carry `HTTPStatus()`**, like `openaichat.APIError`, and still
  unwrap to the SDK's `*anthropic.Error`. An error event after the stream
  has started arrives on a 200; it reports the status its type stands for
  (`overloaded_error` is 529) and `MidStream()`, because no transport can
  replay a stream that has already delivered tokens.
- **Thinking requests are fitted to what the API accepts.** The shape
  follows the model's generation, parsed from either naming scheme, so
  claude-opus-4, opus-4-1, sonnet-4 and 3-7-sonnet get `enabled` (mast's
  list held only the 4-5 family); `budget_tokens` is kept within
  1024 ≤ budget < `max_tokens`; with thinking on, temperature other than 1
  and `top_k` are dropped and `top_p` raised to 0.95. Forced tool choice,
  also refused with thinking (and on Claude Opus 5.5 and Sonnet 5.5 for
  every request), is left for the API to report. Signed thinking blocks
  with empty text, what `display: omitted` returns, are replayed.
- **The 5.5 generation, measured 2026-11-25** (tables in `convert.go`).
  A zero budget sends `disabled` through the 5 generation,
  `between_tools` on Sonnet 5.5, and no thinking param with effort `low`
  on Opus 5.5, Fable and Mythos, which cannot turn thinking off. From the
  4-7 generation (and on Fable and Mythos), temperature other than 1,
  `top_p` and `top_k` are a 400 whatever the thinking setting and are
  dropped; the 4-5 and 4-6 generation refuse temperature and `top_p`
  together, so one is kept. An id the rules cannot place keeps its knobs
  and the older thinking-off shape: the server reports what it refuses.
  The tables were measured with anthropic-version 2023-06-01, which the
  SDK sends; Anthropic documents 2026-10-21 as refusing every knob.
  `TestLiveRequestShapes` checks every shape against the real API.
- **No default model and no tiers** in the library: which Claude a product
  defaults to is product policy.
- anthropic-sdk-go **v1.84.0** (rule 10; raised from v1.43.0 on
  2026-11-25). The adapter needs v1.76.0 or later for
  `thinking.type: between_tools`, Claude Sonnet 5.5's way to turn thinking
  off.

### Thinking level

*(Added 2026-11-25.)* `genai.ThinkingConfig.ThinkingLevel` is core-models'
provider-neutral thinking control. A product sets one level and each adapter
maps it onto what the model accepts, so a workload can name a level without
knowing the provider's shape for it. genai names `MINIMAL` to `XHIGH`;
`llm.ThinkingLevelMax` names the level above.

| Level | `anthropic` (`output_config.effort`) | `gemini`, Gemini 4 (`thinkingLevel`) | `openairesp` |
|---|---|---|---|
| `MINIMAL` | `low` | `LOW` (thinking cannot be turned off) | `minimal` |
| `LOW`, `MEDIUM`, `HIGH` | same | same | same |
| `XHIGH` | `xhigh` | `XHIGH`; `HIGH` on Carbon and Argon | `high` |
| `MAX` | `max` | the model's top level | `high` |

`openaichat` does not map a level: Chat Completions servers take thinking
per model through `extra_body`.

- **Fitted per model, measured.** A level the model lacks becomes the next
  lower one it has: on Claude, Opus 4.6 has no `xhigh` and Opus 4.5 neither
  `xhigh` nor `max`, and Haiku 4.5 and Sonnet 4.5 take no effort at all. The
  tables are in `claudeEffort` and `fitThinking`.
- **A level outranks a budget.** Claude's adaptive thinking and Gemini 4
  take no number. The one exception is the Claude 4-5 generation, whose
  thinking shape needs one: there a budget still sets it, beside the effort.
- **From Claude 4.6 on, a level turns adaptive thinking on.** Opus 4.7 and
  4.8 do not think unless asked. On earlier models a level sets effort where
  the model has one, and a budget is still what turns thinking on.
- **Levels are read case-insensitively; an unrecognised level is ignored**
  (the budget logic stays in charge). A Claude id the rules cannot place
  gets at most `high`, the bands every model with effort accepts.
- **Gemini 4 takes no budget at all** (any value is a 400). Gemini 4.x and
  later are assumed to behave the same. A budget alone
  becomes the nearest level: up to 4,096 tokens `LOW`, up to 16,384
  `MEDIUM`, above that `HIGH`, with zero read as `LOW` and a negative
  (dynamic) budget as the model's default. These cut points are approximate.
- **Other Gemini models pass through,** except `MAX`, which only core-models
  defines and which becomes `HIGH`.

`TestLiveRequestShapes` sends every level to each model and fails on any
error.

## 8. Self-hosted: tokens always, KV statistics opt-in (L3)

These are the minimum and the extra from the ask, unchanged from mast
model-support §4.4:

1. **Tokens come from the response** on every server, through `openai-chat`
   usage. When cached tokens are missing they render as *not reported*. A
   profile sets `usage.cached_tokens: unreliable` for vLLM V1 builds with the
   `prompt_tokens_details: null` bug.
2. **KV statistics come from `kvmetrics`.** It reads `metrics_url` in Prometheus
   text format. A `kvmetrics.Sampler` takes a snapshot at two points chosen by
   the caller and returns a `Window`: prefix-cache hits/queries and hit rate,
   plus peak KV utilization.
   - Built-in parsers: vLLM (`vllm:prefix_cache_{queries,hits}`,
     `vllm:kv_cache_usage_perc`), SGLang (`sglang_cache_hit_rate`, `hicache_*`)
     and llama.cpp.
   - The result is labeled **fleet-level and time-correlated**. It never enters
     a cost figure and is never attributed to a specialist.
   - Ollama has no per-request KV statistics. The docs say so; the library
     doesn't invent any.

The library provides the sampler and **each product decides when to sample**:
at session start and end for mast, and per `/stats` for core-agent. That answers
mast OQ-4 by splitting the work: a library embed has no Prometheus, and an
operator with Prometheus can ignore the sampler.

**As built.** Package `kvmetrics`:

- `New(Options)` or `FromProfile(resolved, model)`; `Snapshot` scrapes
  once; `Start(ctx, interval)`/`Run.Stop` brackets a window and polls in
  between when the interval is non-zero, which is what makes the peak
  utilization real. `Between(readings...)` serves a product that schedules
  its own scrapes.
- A profile names its server's vocabulary with a new `metrics` field
  (`vllm`, `sglang`, `llamacpp`, `none`); the `vllm`, `sglang` and `ollama`
  built-ins set it and an extending profile inherits it.
- vLLM is verified live on 0.31 (`prefix_cache_{queries,hits}_total`,
  `kv_cache_usage_perc`); SGLang and llama.cpp follow their docs.
  Counters sum across engines, utilization takes the busiest engine, and
  several models sum unless the caller names one.
- Counter increases are computed per series (full label set) and summed,
  as Prometheus's `increase()` does, so one engine restarting is counted
  right and flagged. A run folds readings incrementally (constant memory),
  and `Between` uses the same fold. Ollama gets `ErrNoMetrics` rather than
  a sampler that would report an idle cache.
- The profile's credential goes only to a same-origin metrics endpoint
  (and a Google ADC token only over https); `Window.HitRate` comes from
  counters only, with the server's gauge in `HitRateGauge`; a failed
  closing scrape returns the partial window with `EndFailed`.
- The Prometheus text parser is a small one of the library's own, so the
  core gains no dependency.

## 9. Pricing (L6)

The mechanics from mast model-support §4.5, merged once:

- mast's `LookupFor(backend, model)` and `builtinByBackend`, plus core-agent's
  `CacheCreation1hInputPerMTok` / `CostUSDWithCacheTTLs`.
- The LiteLLM regen, with the `/`-drop rule rehabilitated into a per-backend
  prefix table (`vertex_ai/`, `xai/`, `azure/`, …).
- `LongContext{ThresholdTokens, InputMult, OutputMult}` for OpenAI's 272K cliff.
- **Self-hosted is unpriced by default:** `$—`, never `0.001`. Declared `rates:`
  in a profile feed the operator-override layer and are labeled
  `operator declared`.

Products keep their file paths (`~/.mast` vs `~/.core-agent`), refresh policy,
and config-override wiring. `compose.RatePer1K`'s invented `default: 0.001` is
deleted in mast rather than moved.

**Before L6:** new providers are priced through each product's existing catalog
override, or are explicitly unpriced. A `max_cost_usd` ceiling on an unpriced
model fails at startup (R6) in both products.

**As built (L6 library half, 2026-10-13).** Package `pricing/`, merged from
mast's `internal/pricing` (go-steer/mast@020004fe) and core-agent's
`pkg/pricing` (go-steer/core-agent@57a1500f), which had drifted apart
from one origin. Every divergence, and which side won:

| Divergence | mast | core-agent | Here |
|---|---|---|---|
| Backend keying | `builtinByBackend`, `LookupFor`, `LookupForWithSource`, merged into the builtin layer | bare ids only | **mast's** |
| Declared rates | priced by compose's fallback when the catalog misses | `Options.Declared`, lowest layer, source `profile-declared` | **core-agent's**, plus `DeclaredFromProfiles` |
| Refresh body cap | 8 MiB, a package variable | 32 MiB, a constant | **32 MiB**, now `RefreshOptions.MaxBodyBytes` |
| Profile backends in the regen | vertex-maas | none | **mast's**, plus `openai` and `xai` (L2's profiles) |
| `--check --report` drift itemization | yes | `--check` only | **mast's** |
| 1-hour write rate, `CostUSDWithCacheTTLs` | yes (ported from core-agent) | yes | identical; core-agent's comment kept |
| Introductory-rates test | yes | no | **kept**: it asserts facts about the table, which moved here |
| Tier-default and model-tier coverage tests | `taskclass`, `modeltier` | the same | **stay in the products**: tier defaults are product policy (AGENTS.md rule 12); each checks `pricing.Builtin()` after adopting |

Choices the design left open:

- **Declared rates are the lowest layer**, not part of the operator-override
  layer the paragraph above names. Both products already behaved that way
  (mast's fallback, core-agent's layer), and it keeps a catalog's published
  price ahead of a profile's estimate for any model a catalog prices. They
  are keyed `<backend>/<model>` by `DeclaredFromProfiles`, so `LookupFor`
  scopes a declaration to the profile that made it. The source string is
  core-agent's existing `profile-declared`, not "operator declared", so its
  operators' greps keep working.
- **`LongContext` carries absolute rates, not multipliers.** LiteLLM
  publishes `<bucket>_above_<N>k_tokens` per bucket, and the buckets don't
  move together: gemini-2.5-pro's cache reads double above 200K while its
  output goes 1.5x, which no `{InputMult, OutputMult}` pair can say.
  `Rates.At(promptTokens)` returns the rates for a call, and every `Cost*`
  method applies it on the whole prompt (uncached + reads + writes), output
  included. A bucket the long row leaves unpublished scales with the input
  increase; output falls back to base. One threshold per model: LiteLLM
  publishes no model with two (checked 2026-10-13); if one appeared, the
  lowest wins. The service-tier variants (`_priority`, `_flex`,
  `_batches`) are not read. 57 builtin rows carry one.
- **Lookup order.** `LookupFor(backend, model)` runs two phases. Exact: for
  each layer in precedence order, the `<backend>/<model>` key, then the bare
  id. Prefix, only if every layer missed: for each layer in the same order,
  the longest key prefixing the qualified key (longer than `<backend>/`),
  then the longest prefixing the bare id. So layer precedence beats
  qualification (an operator's bare override beats a builtin qualified
  row), exactness beats both (a dated id with its own bare row never bills
  at a qualified family prefix), and qualified beats bare within a layer.
  mast's `LookupFor` resolved the qualified key through every layer,
  prefix included, before trying the bare id; with only the builtin layer
  wired in mast that changes no price for any id in today's table, but it inverts
  precedence as soon as an override layer is. The prefix search probes the
  layer map once per candidate length rather than scanning every key.
- **Isolated backends.** A profile with `pricing: isolated` (the built-in
  `sap-ai-core`) names a backend that bills in its own units. `LookupFor`
  skips every bare key for it, in both phases and every layer, so only
  `<backend>/<model>` rows price it: declared rates, or an operator's
  qualified row. Without it, the bare fallback billed a gateway's traffic at
  the first-party list price of any model it also offers. The catalog reads
  the built-in profiles' setting itself. Operator profiles reach it through
  `Options.Profiles`, which also carries their declared rates, so one input
  feeds both (a product passing only `Declared` would silently lose
  isolation). A passed profile can set a built-in's backend back to
  `shared`; two passed profiles on one backend that disagree are refused.
- **The regen's prefix table** is per backend: bare `claude-*` is
  `anthropic`, `vertex_ai/claude-*` is `anthropic-vertex`, `gemini/` is
  `gemini`, bare `gemini-*` is `vertex`, `vertex_ai/<publisher>/<model>-maas`
  is `vertex-maas`, unprefixed `litellm_provider: openai` is `openai`, and
  `xai/` is `xai`. `azure/` has no built-in profile yet and isn't emitted.
- **The generated table is diffable against mast's.** All 123 of mast's
  rows (regenerated 2026-10-12) come out with identical rates; the new rows
  are 75 `openai` and 26 `xai`.
- **Product policy stays out:** file locations, whether and when Refresh
  runs, and how a config file feeds `CfgOverride` are the products'.
  Nothing invents a default rate: a miss is a miss, and a product renders
  it "$—".

## 10. Testing

- **The conformance corpus is the gate** (R2/R8). Each dialect has recorded HTTP
  exchanges replayed through `httptest`, credential-free in presubmit. The
  corpus covers a tool call, parallel tool calls, a multi-turn tool loop, a
  reasoning round-trip, a refusal, a max-tokens stop, a cache hit, a
  missing-usage-field case, and a streaming interruption. The precedents are
  mast `pkg/attach/testdata/conformance` and the inline SSE fixtures in both
  repos' `llm_offline_test.go`.
- **`toolwire.Verify` moves into the library** (from mast
  `internal/toolcatalog/verify.go`, standard library only), along with the MCP
  stub. Each dialect has a toolwire test against a library-side catalog.
  **mast and core-agent each keep a downstream toolwire test** that drives their
  real catalog through the library adapters, because the catalog is captured
  from the product's own rigs and cannot move.
- **Shim tests:** each `adkvN` runs one ADK runner end to end over a recorded
  `openai-chat` turn, so a field missing from the copy cannot go unnoticed.
- **Live smoke:** behind build tags, per profile, run nightly where credentials
  exist. A provider is called **supported** only after a J-tier live run with
  tool-calling metrics at parity with the Claude baseline (mast #168–#172).
  Profiles without that run ship as *documented templates, explicitly
  unvalidated* (mast OQ-5).

## 11. Phases

| Phase | Work | Exit criterion |
|---|---|---|
| **L0** | Repo, CI, the `llm`/`usage`/`callctx`/`retry`/`auth`/`profile` skeleton, `adkv1` + `adkv2` shims, `toolwire`, a conformance harness | Both shims pass a round-trip test with a fake `llm.LLM`; mast and core-agent build against the library through `go.work` with no behavior change |
| **L1** | `openai-chat` and the profiles `openai-compatible`, `vertex-maas`, `vllm`, `sglang`, `ollama` | Conformance corpus green offline. **mast adopts it:** mast's M1 profile wiring resolves `--provider <profile>`, and a vLLM profile runs the triage bundle end to end with tokens per turn and `$—`. A live run against Vertex MaaS (gpt-oss-20b) and a local Ollama |
| **L2** | `openai-responses`, plus the `openai` and `xai` profiles | Encrypted-reasoning round-trip in the corpus; live tool loop against OpenAI and xAI. *Done 2026-10-13: recorded live from OpenAI (gpt-5-mini) and xAI (grok-4.20, Chat and Responses)* |
| **L3** | `kvmetrics` sampler with vLLM, SGLang and llama.cpp parsers; the `cached_tokens: unreliable` flag | mast `/usage` shows a session-scoped prefix-cache hit rate labeled fleet-level, against a real vLLM. *Done 2026-10-13: library v0.10.0; mast #543 reports last-turn and session windows in `/usage` and per incident on the judged board, live on our vLLM 0.31* |
| **L3'** | **core-agent adopts L1–L3** through `adkv1`: `models.Register` gains profile-backed providers, `config.json` gains a profile section, and `--provider` opens up | core-agent `--provider vllm --model …` drives a tool loop; existing Gemini and Anthropic paths unchanged. *Done 2026-10-10 (core-agent #1294), before L2 and L3 (both since built)* |
| **L4** | Extract Anthropic (first-party and Vertex), merging in core-agent's caching and sidecar; both products switch | Both products' toolwire and cache-accounting tests green on the library adapter, including mast's #352 measured-turn fixture and core-agent's 1-hour-TTL accounting; core-agent prompt caching available to mast. *Done 2026-10-12: library side 2026-10-10 (§7.3 "As built"); mast #521 and core-agent #1296 switched, with judged-eval and live parity* |
| **L5** | Extract Gemini and vertexcache, merging in core-agent's retry and cache handling; both products switch | mast's `IncludeServerSideToolInvocations` finding closed ([§12](#12-findings-from-the-inventory)); mast's #325 and core-agent's #902 eviction tests both green on the one verdict; core-agent's retry tests green on the library. *Done 2026-10-12 (mast #521, core-agent #1296)* |
| **L6** | Pricing merge ([§9](#9-pricing-l6)) | One catalog; mast's backend-shape tests and core-agent's 1-hour-TTL tests both pass against it. *Library half done 2026-10-13 (both test sets pass in `pricing/`); mast adopted it (mast #544) and core-agent adopted it (core-agent #1328, on v0.13.3 since #1330)* |
| **P1** | Bedrock Claude, Azure OpenAI, long-tail built-in profiles, NIM | Each has a tier map, catalog rows and a live smoke, or ships as an unvalidated template. *SAP AI Core: requested by the maintainer on 2026-10-19 (#81–#84) as a gateway provider; built 2026-10-20 (`platform: sap-orchestration`, built-in `sap-ai-core`) on the `oauth2_client_credentials` auth kind (#81) and profile headers (#82), tested against a fake tenant; it ships unvalidated until a corpus from a real tenant is recorded (#83)* |

**L5 status (2026-10-10).** The library half is done: package `dialect/gemini`
(Developer API and Vertex AI), `dialect/gemini/vertexcache`, the `gemini` and
`vertex` built-in profiles, and `retry.Policy.AfterSuccess` for core-agent's
bare-400 rule. mast's #325 and core-agent's #902 eviction tests pass on the
one verdict (`vertexcache.Gone`). Both products switched on 2026-10-12 (mast #521, core-agent #1296). What
landed differently from the plan:
- **The base model is ported, not wrapped.** Both products built on ADK's
  `model/gemini`, which the core cannot import (D2). `dialect/gemini/model.go` is
  that model on `llm` types, with ADK v2.5's stream aggregator. A response
  with no candidates is an empty response rather than ADK's non-streaming
  `"empty response"` error, so the products' string match on that error, and
  mast's `TolerateEmptyChunks` option, are gone.
- **core-agent's retry predicate became the transport's.** 429 and 503 are
  already retried by package `retry`, with Retry-After visible. The bare 400
  is `Policy.AfterSuccess`, consulted only when `callctx.PriorCallSucceeded`.
  core-agent's process-wide token bucket does not move: it is product policy
  over the transport, and the predicates stay exported (`gemini.IsTransient`,
  `gemini.IsBareInvalidArgument`) for it.
- **Grounding projection splits.** The ADK-free half,
  `gemini.GroundingEvidence`, is here; the `session.Service` wrapper that
  writes events stayed with the products at first, since session events
  are ADK's. *Since v0.7.0 it is `adkv2.GroundingProjection`, as this
  section planned; mast never wired its copy and deleted it, and
  core-agent switches to the shim.*
- **The positional schema normalizer (#532) is Anthropic-only** and moves
  with L4; Gemini sends genai's own schema types.

**Sync discipline from L0 on:** provider changes land in `core-models` and are
consumed by version bump. Neither product edits a vendored copy. mast's
`sibling-sync.md` gets one row per extracted package marking it
"owned by core-models"; the existing ledger rows for those packages are closed
out at that point.

## 12. Findings from the inventory

- **mast: the Gemini API-key backend never sets
  `IncludeServerSideToolInvocations`.** `internal/compose` calls
  `geminiprov.Wrap` without the option.
  - The adapter's own doc comment says Gemini 3+ rejects built-ins combined with
    function tools unless the flag is set. core-agent sets it from the backend.
  - Since #340 built-ins are off unless a bundle asks for them, so the failure
    needs a bundle that turns on `builtin_tools` and runs on the Developer API
    rather than Vertex.
  - Filed as [mast #505](https://github.com/go-steer/mast/issues/505); L5 closes it structurally.
  - **Closed in the library (L5).** `gemini.Client.Model` sets the flag from
    the backend; no caller passes it, so no caller can omit it. mast #505
    closes when mast switches to the library adapter.
- **mast model-support §4.1 and M3 are stale on ADK.** They describe
  `openaimodel` as Responses-only and propose wrapping it. ADK v2.5 has Chat
  Completions too, and D5 rules it out for the library either way.
- **Not findings, checked and set aside:**
  - mast's Vertex context-cache manager has no caller. That is deliberate and
    documented (`DESIGN.md`, and the docs site's "built, and nothing wires it").
  - The sibling-sync ledger rows for the provider packages were re-triaged
    upstream (#333, #453) after the snapshot that first suggested they were
    stale.

## 13. Open questions

- **Q1. Where each product reads operator profiles** (mast OQ-1). The schema is
  shared; mast's config-layout-design and core-agent's `config.json` each pick a
  location.
- **Q2. Do profile-declared tiers outrank the products' Go tier tables, or only
  extend them** (mast OQ-2)? This is product policy, but both products should
  answer the same way.
- **Q3. How much long-context, regional and batch price modeling** (mast OQ-3).
  It needs an answer before L6.
- **Q4. First real self-hosted target** (mast OQ-6). This design assumes vLLM;
  if the first deployment is SGLang, the corpus's validation weights follow it.
- **Q5. When core-agent moves to ADK v2.** *Answered: core-agent moved
  (core-agent #1291, #1296), and `adkv1` is deleted. Reconsidering whether the
  library wraps ADK's Gemini model is still open.*
- **Q6. Release cadence and governance:** the repo is public like its siblings.
  CODEOWNERS and the release cadence relative to the two products are still
  open.
- **Q7. One retry posture or three.** mast's `modelretry` (one retry after 2s,
  process-wide cooldown) and core-agent's `RetryPolicy` (token bucket, burst 3)
  are both product-level today. Once the dialects retry at the HTTP layer,
  should those outer policies shrink to "what to do after the library gave up",
  or stay as they are?
- **Q8. mast's v1.0 freeze (#300) and a v0.x dependency.** `internal/providers`
  is outside the frozen surface, so importing a pre-1.0 `core-models` does not
  break the promise. Should mast still require core-models v1 before mast v1.x
  names it in any exported type? This design assumes no exported mast type ever
  mentions a core-models type.

## 14. Road to v1.0

*Proposed 2026-10-15. Each criterion is tracked by an issue in the
[v1.0 milestone](https://github.com/go-steer/core-models/milestone/1), and
the maintainer decides each one. The API surface inventory these criteria rest
on is on the docs site's
[API surface](https://go-steer.github.io/core-models/reference/api-surface/)
page.*

**Why and when v1.0 matters.** By [Q8](#13-open-questions), no exported mast
type names a core-models type, so mast can freeze its own v1 surface while it
imports a v0 core-models. v1.0 matters when either of these happens:
- someone outside the two products imports the library;
- the products want a promise that a bump never breaks them.

Until then, a minor release may break the API, and the CHANGELOG says so under
**API Change**.

| # | Criterion | Exit condition | Issue |
|---|---|---|---|
| 1 | **A deliberate public API.** Every package is classified stable, experimental or internal, and the flagged names are resolved | Every exported name has a stated status. CI blocks an unlabelled breaking change to a stable package (`gorelease`/`apidiff`) | [#68](https://github.com/go-steer/core-models/issues/68) |
| 2 | **The genai/ADK type coupling is decided.** `llm` carries genai types, as do `toolwire` and parts of `dialect/gemini` | A recorded decision in [§2](#2-settled-decisions): either a genai breaking change means a core-models major, or the boundary gets its own types. *Decided 2026-10-20: the coupling is accepted ([D7](#2-settled-decisions)); the genai types in the contract are listed on the modules page* | [#69](https://github.com/go-steer/core-models/issues/69) |
| 3 | **One typed error contract.** Every dialect's errors answer one classification from a dependency-free package | Neither product matches on a core-models error's text | [#70](https://github.com/go-steer/core-models/issues/70) |
| 4 | **A versioning rule for price data** | A documented rule that the weekly regen applies without a human classifying each PR | [#71](https://github.com/go-steer/core-models/issues/71) |
| 5 | **The open questions that shape the API are answered:** [Q2](#13-open-questions) (tiers), Q3 (price dimensions), Q6 (governance, cadence, deprecation, Go versions) and Q7 (retry posture) | Each is marked answered in §13 and reflected in the API | [#72](https://github.com/go-steer/core-models/issues/72), [#73](https://github.com/go-steer/core-models/issues/73), [#74](https://github.com/go-steer/core-models/issues/74), [#75](https://github.com/go-steer/core-models/issues/75) |
| 6 | **A public conformance kit** *(optional for v1)* | A `conformance` package the repo's own tests use, or a decision to defer it to v1.x | [#76](https://github.com/go-steer/core-models/issues/76) |
| 7 | **A stability soak** | Six consecutive weeks with no **API Change** release, both products on the latest release within a week of each tag, the live canary green on every run, and every weekly regen merged without a hand edit | [#77](https://github.com/go-steer/core-models/issues/77) |

**Not gating.** The P1 providers ([§11](#11-phases): Bedrock Claude, Azure
OpenAI, the long-tail profiles, NIM) are additive and can land in v1.x. Q1 and
Q4 are product or deployment choices that don't change the API. Q8 is answered
above.

**Proposed price-data rule** (criterion 4, for decision):
- **Patch:**
  - a rate value changes;
  - a row or context window is added;
  - a regen with no code change.
- **Minor before v1, major after, with a "Pricing behavior" CHANGELOG section:**
  - a row or context window is removed;
  - lookup precedence or layer order changes;
  - the key format changes;
  - `SchemaVersion` or `ExternalFormat` changes;
  - `Refresh` semantics change;
  - the generator's eligibility rules change.

v0.13.1–v0.13.3 were all in the second category.
