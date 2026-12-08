# Agentic gotchas

Traps in agents, agent tools, chatbots and @Human's own MCP server.

## An agent runs as the identity it is handed and reaches only the tools it is granted

`IdentityWithAgent` (`pkg/auth/identity.go`) keeps that identity's ID and roles and adds `agentID`, so RBAC always bounds an agent — but the identity is not always the person chatting. The sidebar and `exec` run as the invoker; a chatbot scenario, in the widget and in the preview alike, runs as its `runAs` user, and a workflow's `agentRun` or a TAQ's `agentPrompt` step as the workflow's or TAQ's `runAs`. So whatever shapes such a run takes impersonate on that user: setting the `runAs`, opening a preview, and changing the agent's behaviour, execution or access (`agent.checkRunAs`; name and description stay free). Steps name an agent by ID or by handle and handles are not unique, so taking a handle a run-as workflow or TAQ names — renaming, creating or restoring an agent — takes the same impersonate. A chatbot hook runs its TAQ as the TAQ's run-as user, invoked as the scenario's; with neither it does not run (`ChatbotSessionErrHookWithoutRunAs`), and saving such a hook is refused. Access is deny-by-default: an empty `access.tools` grants no tool, though the agent still answers from its prompt. A grant names one tool, or a `group` (`usage`, `configuring`) up to a `maxRisk` (default `read`), never both; a named grant beats the group that covers it. The `namespace` argument of `system_agent_create` seeds `access.allow` and grants nothing.

## `access.allow` narrows compose resources only

`checkAllow` (`system/agentic/policy/policy.go`) narrows on `{namespaceID, moduleIDs}`, and an empty `moduleIDs` (or empty `allow`) means "not narrowed", not denied — prefer it, since an enumerated list hides modules added later. Only `compose_record_*`, `compose_module_*` and `compose_namespace_*` map to a resource; every other tool ignores `allow`, so being granted is the whole check. Test enforcement with a "relay, never refuse" agent handed raw IDs and look for `resource not in allow-list`; a model refusing proves nothing.

## `ask` suspends the run

A grant's empty `permission` resolves from risk (read → `always`, writes → `ask`); a `taq_<id>` / `workflow_<id>` tool writes, so it asks, as does any tool the registry does not classify as read. On `ask` every call in the batch gets "did not run" and the run answers `status: "awaiting_approval"` with empty `output` — never render that as the reply. The caller resends with `approvedTools`; approvals ride the request, never the database. An `Unattended` run (chatbot, automation) turns `ask` into a denial.

## A TAQ or workflow is an `access.tools` entry named `taq_<id>` / `workflow_<id>`

The runtime mints each such entry into a tool of that name (`runtime/automation_tools.go`): title from the TAQ's `meta.short` / the workflow's `meta.name`, else the handle; input from the TAQ's onAgentic trigger `inputSchema`, else its `scope`, and from the workflow's `scope` plus `meta.input`; the entry's `context.overrides` leave the schema and replace what the model sends. It dispatches to `automation_taq_exec` (from the onAgentic trigger) / `automation_workflow_exec`. Group grants expand from the registry, so none ever covers a minted name: only the named entry grants it. The generic `automation_taq_exec` / `automation_workflow_exec` need their own grant and run only a TAQ or workflow the agent also holds by name, under that entry's overrides and the stricter of the two permissions. A deleted TAQ or workflow leaves the entry granted but mints no tool.

## Model and limit defaults

An agent with no `llmProviderID` fails when it runs, however many providers there are: the provider with `config.default` is written onto a new agent at create (where its project permits it), never resolved at run time, and marking one default also pins shipped agents (`meta.system`) still naming none. A deleted provider is refused at run time, since `LookupLlmProviderByID` returns deleted rows. With no `execution.model.model` and no provider `config.model`, `llm.RecommendedModel` picks one for known kinds. `limits.budget` is a cumulative, cost-weighted token budget for the conversation (the model profile's `outputWeight`, `cacheReadWeight`, `cacheWriteWeight` — Claude output ×5, Opus 5.5 reads ×0.05), not the model's window; `usage.contextWindow` in a run's response is the spend counted against it (per call in `decisions`, the conversation's running total at the top level), and the profile's `contextWindow` is the model's own window. An empty `limits.timeout` gives a run no deadline of its own.

## Each turn stores a context message, and requests only grow at the end

A new turn appends a `context` message (current time, plus the scoped, sanitized `ExecContext` the caller sent) before the user's message, and it is stored and replayed. Providers get it as the user's; chat views hide the `context` role. Skills ride on the first successful tool result that needs them, not the system prompt, and the canary is per conversation; a skill whose body a `system_skill_lookup` result already carries counts as attached (`lookedUpSkills`). A folder skill (`library/<name>/SKILL.md`) attaches only its SKILL.md; its references are read with `system_skill_lookup {skill, file}`, and arrive inline only for an agent not granted that tool. The starter tools carry one record pair, picked from the conversation's first `context` message (`routeParams.projectId` → the project pair), so a conversation begun elsewhere loads the project pair through tool search. The compiled prompt (canary removed) is returned as `systemPrompt` on every turn and stored on the conversation; it is not a message. Anything that edits earlier messages, reorders tools or changes the system prompt mid-conversation voids the provider's prompt cache (a tool loaded through `load_tools` rewrites it once, since tools come first) — `TestRun_RequestsOnlyGrowAtTheEnd` and `llm.TestRequestsOnlyGrowAtTheEnd` catch it.

## The chat streams through its own raw route, and the run outlives it

`POST /system/agents/{id}/exec-stream` (raw, `rest/agent_stream.go`) starts `Runtime.Run` on a context detached from the request (`startRun`) and answers with SSE: `conversation` first, `delta`, `tool` (start/end, each end before the next start), then `done` (the exec response), `error` or `stopped`. Closing the connection does not stop the run: only `POST /system/ai-conversations/{id}/stop` does, and a second run on a conversation with one going gets 409. The runs going on live in `service.DefaultAgentRuns` (in-process, by conversation, for the person who started them): `GET /ai-conversations/running` lists yours, `GET /ai-conversations/{id}/stream` replays a run from its first event and then follows it, and the websocket sends `agentRun` (`started`/`finished`) to the person's sessions. The browser reads both streams with fetch (`postEventStream`/`getEventStream`, lib/js: EventSource cannot POST or send Authorization). Deltas pass through `screenDeltas`, which holds back anything that could be the start of the canary token. Check it with `curl -N` and a `token.sh` token.

## The @Human Assistant is provisioned on every boot

`systemagents.Provision` (called from `service.Initialize` after roles) upserts the catalogue by handle (`human_assistant`, project 0), rewriting name, prompt, platform rules, tools and `meta.system` but keeping `status`, `meta.offer`, labels, `behavior.rules`, `behavior.knowledgeBases` and all of `execution`; an unchanged one is not rewritten. Only when it creates the agent does it set `meta.offer.everyone` and grant the authenticated role `read` and `run` on it and `ai-conversation.create` (where no rule exists), so later revokes stand; an Assistant created before `run` existed needs Run granted by hand. A global agent of someone else's with the same handle is left alone and the boot logs an error. The service keeps only what `lockedUpdate` copies (status, offer, the In chat switches, labels, rules, knowledge bases, execution) and refuses deletion (`beforeDelete`); `apply` in `provision.go` must keep the same admin-owned fields or a boot wipes them. The Assistant's admin-level tools are named `permission: "deny"` entries (`AssistantDenied`): a denied tool is never looked up or offered (`getAvailableTools`) and skips the unknown-name check, because any other named tool the registry does not know stops the whole agent (`mcpkit` `Select`). `assistant_test.go` checks each denied name is still in a granted group.

## Screens describe themselves to the Assistant

A view calls `useAgentScreen(() => ({ kind, ...ids and names }))`; the shell sends every registration as `context.screen.open` with `screen.title`. Keep descriptions small (no record lists). A unit test that mocks `@planetcrust/human-vue` must add `useAgentScreen: () => {}` or the view fails to mount. `agent-screen.test.js` lists the editors that must register.

## Compaction stores a summary message

Past 75% of the profile's `contextWindow` (per call input), the runtime asks the model for a summary and stores it as a `summary` message; adapters send history from the latest summary on, and skills attached before it are attached again (`skillsIn` reads from it). Profiles with `nativeCompaction` (current Claude) send `context_management` instead and the compaction block rides in `Native`. Test it live by setting a small `config.profile.contextWindow` on a provider.

## Past a profile's upfront limit, tools are deferred

`llm.ResolveProfile` (provider kind + model prefix, overridden by `config.profile`) decides the API, caching, thinking and `upfrontTools` (20). Beyond that, Anthropic models get every tool with `defer_loading` and the API's own tool search; other providers get only `load_tools`, whose description lists every deferred name, and loaded tools are appended and rebuilt from history next turn. A tool called without loading still runs if granted.

So on Mistral a deferred tool is a bare name, and a starter tool whose description seems to answer the question wins: asked "What is the status of the Supplier Onboarding project?", the Assistant answered from `system_project_lookup`'s revision `status` in 6 of 6 runs and never called `system_project_status`. Once the lookup's description said its `status` is only the version and sent a status question on to `system_project_status`, all 6 runs called it, with no load. Point the starter tool at the deferred one before reaching for `starterTools`, which every conversation pays for.

## Agents have no invocation switches

No `invocation` object: the drawer, Assistant app and Home offer follows `meta.offer` (a chat block's own agent list bypasses it), and every run, whoever starts it, needs `run` on the agent (`runtime.Run`, `SetRunAccess`): workflow `agentRun` runs as the workflow's runAs, and a chatbot scenario carries `runAs`, so those accounts need it too; `agentLookup` takes the first match on a shared handle.

## Record MCP tools differ from REST

`server/compose/agentic/`: lookup and report return a `refs` dictionary labelling every Record/User value; `compose_record_update` patches onto the stored record (REST replaces, clearing unnamed fields) unless `replace: true`; the report applies `sort` and `limit` to computed groups and returns every group without `limit`.

## The input guard skips bare role delimiters on purpose

`pkg/inputguard` blocks `<|im_start|>`/`<|im_end|>` but not bare `<|system|>`, because `|>` is a pipe operator in several languages; the override phrase still blocks. Do not add a `<\|[a-z]+\|>` pattern as a fix. `system/agentic/guard` tests repeat the package's marker cases.

## A project session renames the tools it shows

In a project session every description, `human_tool_load`/`human_tool_search` result, skill body and hint names the `system_project_*` tool instead of the generic one (`Registry.SetGroupToolNames`); data in results is never rewritten. Write descriptions with generic names and check with `mcp.py --group project schema <tool>`. Skills (`system/agentic/skills/library/*.md`, or `<name>/SKILL.md` with reference files beside it) have strict frontmatter checked by `server/tests/mcp`, and `TestLibraryDisclosesProgressively` holds a skill's own text to 500 lines and 20 KB.

## A new project tool trips four registry tests

A new `system_project_*` tool needs, besides its handler: its risk in `TestProjectHandlerRegistersTools` (`system/agentic/project_handler_test.go`); for a `*_lookup`, `limit` and `pageCursor` with `nextPageCursor` in the result (`TestLookupContract`, `tests/mcp`); a trigger in a skill's front matter, usually `project_setup` (`TestEveryProjectGovernanceToolLoadsASkill`); and its family's console section in `system/service/mcp_tool_sections.go`, or a place in `McpToolsWithoutSection` (`TestEveryProjectToolHasAHistorySection`). Then regenerate `TOOLS.md` (`-run TestToolsMatrix -update`) and `mcp-tools.gen.md` (`make docs-reference`).

## A connection's tools take settings; its guide and `conn_` steps follow the connector

`system_configured_connection_*` is written once (`configured_connection_handler.go`) and the project variants are generated from it (`project_build.go`); the handler reads the project off `projectlink.From(ctx)`, stamps it on a create and narrows a lookup to it. `settingParams` refuses any name in the connector's `CredentialParams()`, and a result names stored secrets under `secretsSet` without their values: a credential is entered by a person at the result's `url`. A connector's `conn_<id>_<op>` functions and its `corteza::system:connection-webhook/<id>` triggers are in the construct library only while the connector has an active connection, so a test of the guide's refs against the library needs one enabled. The guide's `providerSetup.credentials` and `.webhooks` are sections of the connector's README, sent by the app store as `setup`; the dev server reads the deployed app store (`APPSTORE_URL`), so text added in `human-appstore-api` shows only against one run locally (`API_KEY=… HTTP_ADDR=:18080 go run ./cmd/server`, the worktree's `server/.env` pointed at it, then `system_connection_resync`).

## MCP History records at the server's outermost middleware

`pkg/mcpkit/record.go` sits outside `errorsAsResults`, so it reads a refusal (`forbidden`, `risk_capped`, `unauthenticated` → denied) and any other error (→ failed) from the result the client gets. A call is recorded only with a transport session and a valid identity; the stdio dev server has neither. Each call runs under its session's action-log trace, which is what a session's "what changed" and the event log's `traceID` filter read; a test that builds an `MCPServer` without `SetRecorder` records nothing and changes no trace.

## A tool call's args carry the IDs the policy check resolved

In `executeTools`, `policy.MapValues(call.Args)` is the same map, not a copy, so the `namespaceID`/`moduleID` the compose check resolves land in `call.Args` — and in `ToolCallInfo.Args`, the pending approval's args and the exec response's `toolCalls`. Something that needs what the model itself sent reads the `sent` clone taken before the check.

## The provider guard is picked once at boot and fails open

`findGuardProvider` (`system/service/service.go`) reads the LLM providers with an enabled `config.guard` of kind `llama-guard` at startup; changing one needs a restart. The guard posts to the chosen provider's own `promptURL`, so a guard block on a chat provider (Mistral, Anthropic) points it at an API that does not serve `llama-guard3:8b`; a provider whose `config.model` is the guard model wins, others are logged as ignored. A failed guard call lets the input through with a warning in the server log, never a 503. A provider's status comes from listing its models: `unauthorized` is a 401/403 or a hosted kind with no key, `unreachable` any other failure. Only kind `other` may have no key, and then no `Authorization` header is sent. A dedicated guard provider (`IsDedicatedGuard`) is left out of `llm.ChatProviders`, so it never becomes an agent's sole active provider, and the REST payload's `isGuard` keeps it out of the model pickers.

## A shipped agent's tools are re-validated on every admin update

`systemagents/catalogue.go` grants the @Human Assistant tool groups, and an admin's update (`service/agent.go` `onUpdate`) puts the release's tools back with `lockedUpdate` and then runs `ValidateAgentAccess` on them. A group the catalogue grants must therefore be in `agentGrantGroups` (`service/agent_access.go`), or switching the assistant off fails with `group "…" is not one of`. The `project` group is separate from `configuring`: `system_project_create`, lookup, status and every governance register sit only there. `server/tests/mcp/assistant_test.go` checks that every tool and skill a shipped agent's prompt names is one its grants reach.

## The console link is the result's `url`, and it overwrites a field of that name

`toolkit.JSONResultWith(v, links)` sets each link as a top-level key of `v`'s JSON, after it, so a link named `url` (the convention: `weburl.<Kind>(id)`) silently replaces a resource's own `url` field — a single-form result showed the console link where the form's address should be. A kind with an address of its own returns it under another name (`formURL` in `project_external_form_handler.go`).

## An LLM provider's timeout is a silence timeout, and a slow stub tests it live

`config.timeout` on a provider is how long the vendor may send nothing — before the headers or between streamed chunks (`llm/sse.go` watchdog); a stream that keeps arriving is bounded only by the caller's deadline (the agent's `execution.limits.timeout`) or 10 minutes. `http.Client.Timeout` counts the body read, so it must not come back on `postStream`: a long streamed answer would be cut mid-token with `Client.Timeout … while reading body`. To exercise it end to end, point a kind `other` provider at a local Python SSE stub on `127.0.0.1` (link-local restriction lets loopback through); the stub must answer `GET /v1/models` or the provider stays `unreachable` and no agent runs on it.

## Kind `anthropic` with a known Claude model never sends a temperature

`llm/profile.go` gives every current Claude ID a profile with `SendTemperature: false`, so on kind `anthropic` an agent's temperature is dropped even when its toggle is on, and a live run cannot show a "temperature is not supported" error. It reaches the wire on kind `other`/`openai` and on IDs no rule names (`us.anthropic.…`, aliases), which fall to `anthropicLegacy`. To reproduce it live, set the provider's `config.profile` to `{"sendTemperature": true}` through `PUT /system/llm-providers/{id}` (omitting `apiKey` keeps the credential); Opus 5.5 then answers `temperature may only be set to 1 when thinking is enabled or in adaptive mode`.

## Measuring an agent's cost: per-call usage, or the stored calls

An exec response's `usage` sums every call of the run, but `usage.contextWindow` also carries the conversation's earlier spend, and the final summarising call and compaction are not in `decisions`. The stored calls are the complete record: `GET /system/agents/{id}/token-usage` sums `llm_usages`. Each `decisions[].usage` is consistent: `inputTokens` includes cached tokens, and `contextWindow` is that call's cost-weighted spend (uncached + the profile's weights × read, write and output), which is what the conversation budget adds up. An approval pause returns the waiting call in `toolCalls` and the resumed run returns it again, so count calls per conversation from `/system/ai-conversations/{id}`. To replay how console.8 and earlier spent tokens (every granted tool sent in full, no caching), give the provider `config.profile` `{"nativeToolSearch": false, "upfrontTools": 0, "caching": "", "thinking": "", "nativeCompaction": false, "fallbacks": ""}`.

**`Usage.ContextWindow` is weighted spend, not how full the context is.** `llm.Service.Chat` sets it to `spend(usage, profile)`, and a run's total starts from `conversation.TokenCount`, so the run-level figure is the conversation's budget use so far. `Usage.InputTokens` already includes cache reads and writes; the uncached part is input − read − write, which is what `llm_usages.input_tokens` stores. Rows are written by the runtime's `UsageRecorder`, one per turn, compaction and guard call.

### A reasoning model spends the output cap before it answers

The default Mistral provider here answers as `zai-glm-5-3`, which reasons before it writes, and the reasoning counts against `LLMConfig.OutputTokens`. The triage advisor's one-object JSON answer took 517 to 1244 output tokens; with a cap of 800 one answer was cut off and read as unusable, its `llm_usages.output_tokens` exactly 800. A usage row at exactly the cap is the sign. Give a short structured answer room (the advisor uses 2000).

### A runtime enforcement's meta is rebuilt from REST params on every save

`server/system/rest/project_runtime_enforcement.go` `beforeCreate`/`beforeUpdate` build `res.Meta` from the request's `genHook` params, and the service stores that blob wholesale. A meta field that exists only on the type and the MCP tools (patterns, detectors, classifier) is wiped by the next webapp save. A new field needs its param under both `create` and `update` in `rest.yaml`, both hooks, and `make codegen`; `TestProjectRuntimeEnforcementHooksCarryEveryKind` fails otherwise. `stage` and `kind` are plain params the generated handler copies.

### The stored Claude key answers 401; Mistral runs agents here

Every checkout's `claude` LLM provider carries the same credential, and Anthropic refuses it (`invalid x-api-key`). A live agent run that needs a model works on the Mistral provider: permit it on the project (`PUT /system/projects/{id}/ai-providers`) and point the agent's `execution.model` at it.

### An e2e spec answers an agent run itself, without a model

The agent chat runs a turn through `POST /api/system/agents/<id>/exec-stream`, and the reply is the `done` event's data: the same response the plain `exec` route returns. A spec that checks how a reply is shown (sources, markers, notices) fulfils that route with `event: done\ndata: <response JSON>\n\n` and `Content-Type: text/event-stream`, and the plain route with `{ response }` for a client without streaming (`e2e/sections/agentic/knowledge.spec.ts`). No model is called, so the spec does not depend on a provider's key or its wording.

## @Human in a Messaging room runs off the request, called by a chip or a reply to its answer

`chat.askAssistant` (`system/service/chat_assistant.go`) answers a message whose body holds the chip `data-id="human"` on a `<span data-type="mention">` (plain "@Human" is text, and so is a span posted through the API without `data-type`, which is stored as sent and never answered), or one that replies to an assistant's answer (`chatAnswer`; an edit of either never asks twice): it posts a message with `createdBy` 0 and `meta.assistant`, then runs the agent in a goroutine, `Unattended`, as `messaging.assistant.runAs` when set and as the asker otherwise, one run per room at a time. Each tool event rewrites the message and sends `chatMessageChanged`; the run's AI conversation is deleted at the end. The runs going on are in memory, so a card still `working` after a restart reads as failed (`settled`), and a Go edit in a worktree, which restarts its server, cuts a live run the same way. A shipped assistant with no provider fails as "could not answer": marking a provider default pins it onto `execution.model.llmProviderID`, and unmarking does not unpin it. An e2e that needs an answer points a kind `other` provider at a stub in the spec (`e2e/sections/messaging/assistant.spec.ts`), never at a real model. The run is not given `system_chat_message_create`, `_update` or `_delete` (`chatAnswerWithholds` in `runtime/executor.go`): holding them, a model replied by posting, which an unattended run refuses as needing approval, and the refusal became the card's text.

### A Messaging answer reads the room's earlier answers, so a repeated ask copies the first

The assistant is given the room's earlier messages (`messaging.assistant.contextMessages`, default 20), its own answers included. Asking the same question again in one room gets the earlier answer back in about 2 seconds with no tool calls, whatever the code under test now does. One person may ask 10 times in 10 minutes (`chatAssistantAskerAsks`); past that the card fails as busy, and an e2e spec run as the same admin right after a batch of live asks fails the same way, so wait the window out before blaming the change. Each live run of a before/after comparison gets a fresh room (`POST /system/chat/rooms`, leave it with `DELETE …/members/<you>` afterwards). The model has no screen in Messaging either: what a link points at reaches it only as `chatAssistantLinks` writes it into the line.

## An agent's offer is read in three places, and the webapp drops keys it does not know

Who sees an agent in Home's Ask and the Assistant is `meta.offer` (`everyone`, `roles`, `users`, and `notIn`, the places it is left out of), generated from `server/system/agent.cue`. The webapp reads it through lib/js's `Agent` (`lib/js/src/system/types/agent.ts`), whose constructor rebuilds `offer` from the keys it names: a key added to the cue alone round-trips through the API and is gone in the agent editor, which then saves without it. Add it there too. Which agent a place starts with is not on the agent: it is the instance's `assistant.home` / `assistant.chat`, which the shell hands to the agent chat store (`setPlaces`) at boot, so a change on Admin › Assistant shows after a reload. Home and the top bar's assistant button both read the agent list on boot, so a menu built from it (Home's agent chip) redraws once; an e2e pick from it retries until it lands (`assistant-settings.spec.ts`).

## A big tool result is cut for the model, whole for people

The model reads at most a 32nd of its context window of one tool result, never under 32 KiB (`resultLimitFor`; about 125 KB on a 1M-window Claude). Over that, the result's longest list keeps its first whole items, `nextPageCursor` is dropped (it would page past what was left out) and a `[PARTIAL DATA: … returned N items; only the first K are below …]` note leads; a result with no list is cut on a whole character. The run's `toolCalls` keep the full result. A skill attached to that result comes after the cut, so the stored text can exceed the limit.

## MCP answers an unknown tool name as a failed call

Over `/api/mcp` a call to a name the server lacks never reaches mcp-go's "tool not found": a before-call hook runs an old name (`ToolAliases`) as its current tool and sends any other name to the unlisted `_unknown_tool`, which answers `{"error":{"code":"unknown_tool", …"did you mean"…}}`. `dev/agent/mcp.py` shows it as `TOOL ERROR`, not an rpc error.

## A skill lookup returns a skill the conversation holds as a stub

`system_skill_lookup` through the agent runtime gives a skill whose text is already in view (attached, or returned by an earlier lookup) as `{"name":…,"note":"Already in this conversation…"}` with no `body` (`stubHeldSkills`); after a summary the next lookup carries it in full. The run's `toolCalls[].result` shows the lookup as the tool returned it, full text included, so check what the model saw in the stored conversation: `api.sh GET /system/ai-conversations/<id>`, the `toolResults` of the lookup's `callID`. MCP clients get the full text every time.

## "Can't run" comes from the provider's model list, cached

An agent's `problems` (agent read and list; the list's "Can't run" pill and the editor notice) are `service.agentProblems`. A pinned model counts as unavailable when the provider's `/models` list lacks it, where an undated name matches a dated release (Anthropic lists only dated IDs). Lists are cached 10 min per provider (keyed on its `updatedAt`), a failed fetch is remembered for a minute and skips the check, and a viewer who may not read the provider gets no model check. The dev database flags most of its old test agents (retired `mistral-medium-25xx` pins, no provider, deleted namespaces); that is real, not a false positive.

### A chat's messages are replaced wholesale after every run

`refreshConversation` (`useAgentChatStore.ts`) and `CAgentChat`'s `refreshActiveConversation` swap a conversation's whole `messages` array for the stored one once a run settles, so new message objects or a changed first message do not mean another conversation was opened. `CChatMessages` tells an open from an update by `conversationKey`, the tab's `agentID:id`, which also outlives the first reply's stored ID arriving. To check where a chat lands live, measure the scroller with a playwright `page.evaluate` (`dev_ui_verify` only screenshots), in a short window (~560px): at 900px most stored replies fit, and the bottom and the newest message's start are the same place.

## Watching a live run in the browser takes a poll, not a screenshot

What the chat shows mid-run can last a fraction of a second (text written before a tool call streamed and was replaced within 0.2 s on Mistral), so one `dev_ui_verify` shot misses it. A `drive.mjs` check that sends a prompt and polls `[data-test-id=chat-live]` every 150 ms catches it; asking the Assistant to "tell me in one sentence what you are about to do before each tool call" makes the Mistral provider write that text on demand.

## A stored tool result can carry a skill after its JSON

The first result that needs a skill gets it appended after the result (`attachSkills`, `"\n\n## SKILL: <name>\n\n<body>"`), and the runtime may put bracketed note lines in front (`[NO DATA …]`, `[PARTIAL DATA …]`, `[SHOWN …]`). The stream's `tool` end event carries the result from before the skill, the stored conversation the one after it, so anything that parses a stored result reads the leading JSON object (`resultOf` in `chat-views/toolResult.ts`); a plain `JSON.parse` works live and fails after the run settles.

## Views are drawn only in the webapp's chat and Messaging answers

A run draws its results as views, gets the `[SHOWN …]` note on them and is given `system_view_show` only when `AgentRequest.Webapp` or `ChatRoomID` is set and its agent does not hide views (`withViews` in `runtime/executor.go`). A Messaging answer keeps each drawn result on the message (`meta.assistant.views`, from the tool end event's `View` and `Result`), since its run's conversation is deleted, and is also asked for a sentence under its views (`chatViewsLine`): the conversation list and quotes show only text. Chatbots, workflow and TAQ agent steps and `system_agent_exec` get none. In-product, a tool has a view only when its UI page is marked `Chat` and its handler attached view data (`ExecuteToolWithView`), so a lookup with no records has none. A turn the model ends empty after a view stores no closing assistant message and is not asked to summarise; the chat makes a reply of those views (`toChatMessages`), and the next turn follows the tool results directly.

## Mistral retells a drawn view unless the last thing it reads says what to write

A `[SHOWN …]` line in front of the result alone did not stop the Mistral provider listing every record under a table or numbering a run's steps: it writes after reading the whole result, and `human.md` tells it to "always finish with a message saying what was done". A run that draws views gets the "Results the person sees" section (`viewsSection` in `runtime/executor.go`), and each drawn result ends with `shownEnd`. A record card was still linked: a lookup marks its `links` `WithViewOnly`, so a drawn result reaches the model without them (the view has its own).

Even with all three, `mistral-medium-latest` wrote out a record card's field values in 6 of 6 runs and a project status card's stages and gaps in 5 of 5. What stopped it (0 of 6, 0 of 5) was a note from the chat sent last, after the drawn results, giving the reply it should write ("Here it is."): `withReplyNotes` adds `replyNote` as a context message (sent as the user's) to what the model reads and never stores it. Each card's `Shown` text also says what a reply under it may say. Mistral takes a user message straight after a tool result.

Any rule about tool names in the system prompt made Mistral pick the wrong tool first: asked about a TAQ by handle, it looped through `system_project_taq_lookup` in 9 of 12 runs with a project example in the rule and 2 of 4 without, against 1 of 7 on unchanged code. "Name no tool" therefore lives only in what the model reads after a tool ran: the `[SHOWN …]` note, and `plainReplyNote` after every round of results that drew nothing (no numeric IDs either, where a person reads the reply: not a TAQ or workflow step, whose reply may feed a Record field). A note goes after every round, not the last alone: one sent only last is gone from the next call, which then no longer extends the previous one (`TestRun_RequestsOnlyGrowAtTheEnd`, the provider's cache). The note could not beat a refusal that names an entry: told "grant it as an access.tools entry named taq*…", Mistral passed the name on (or invented `taq*<handle>`) in 5 of 6 runs under two wordings of the note. A run's model reads a denial as the policy's `Plain`(the console's words);`Reason`keeps the names for the audit log and MCP builders. Measure several runs on unchanged code beside any prompt edit before blaming or crediting it. The views section is in every webapp and Messaging run, so Mistral took a result that draws nothing (`system_project_lookup`) for a drawn one: it opened 6 of 6 "List my projects" replies with its own `[SHOWN a table of your projects]`and listed none.`plainReplyNote`saying nothing above is drawn, to write out a list asked for and never to write a`[SHOWN …]` note took that to 0 of 6; a count the result gives (`count`) beat Mistral counting the list itself (18 for 19 in 3 of 6).`dev/agent/api.sh`stops after 30 s; pass`-m 240`after the body for an agent turn. The server's watcher rebuilds on a`.go`write, so a change to the embedded`human.md` alone is not served.

## A lookup's "can" comes from the registry, through the result's Go value

`toolkit.JSONResult` records every value in the result that names an RBAC resource (`RbacResource()`, or a summary's `ItemSource()`) with its JSON path in `_meta`; the registry's wrapper (`pkg/mcpkit/access.go`) adds `"can"`/`"locked"` to those objects for `*_lookup` tools and drops the record for every other tool. So a lookup handler that hand-builds its JSON or marshals into a `map[string]any` loses its items: give a list summary a `src toolkit.Resource` set where it is built plus `ItemSource()` (`tests/mcp/lookup_items_test.go` fails a new `*Item`/`*Detail`/`*Summary`/`*Brief`/`*View` type without one, or without a reason in `notItems`), and wrap a map-shaped single result with `toolkit.AsItem(res, src)`. A test calling a handler from a `toolCapture` bypasses the registry and sees no `can`; use `hmcp.NewRegistry()` with `SetItemAccess(sysAgentic.ItemAccess)` and `ExecuteTool`.

## A report's date buckets are not all dates, and non-number aggregates read 0

`compose_record_report` grouped by `WEEK(f)` or `QUARTER(f)` returns the week or quarter number (`31`, `3`), with no year; `DATE`, `MONTH` and `YEAR` return a date (`2026-08-01`). Anything that puts groups on a time axis or sorts them as text gets weeks wrong (`isTimeAxis`, `byBucket` in `chat-views/recordReport.ts`). SUM, AVG, MIN or MAX of a field that is not a Number (a String, DateTime or Select) comes back from the store as `0`, not an error; `validateMetrics` refuses one on a module field, and so does one over a record's own column (`MAX(createdAt)`), which reads 0 the same way.

## An approval's preview runs the tool's own handler

When a run stops to ask, the runtime calls `Preview` on the registry (`pkg/mcpkit/preview.go`) and puts what it returns on `pendingApproval.preview`; the approval card draws it. Only a tool registered with `hmcp.WithPreview()` is called, with a context `hmcp.IsPreview` reports true for, and its handler must return before it writes (`compose_record_update` returns `recordChangeView` as view data). A project variant gets the option through the source's register options and runs its project checks before the source handler, so it previews too. A preview that errors leaves the card as it was, and it is computed even for an agent that hides views. A new `*View` type in a handler also needs a `notItems` line in `tests/mcp/lookup_items_test.go`.

## A chat view on a tool whose result a public page cannot draw needs its own URI

A UI resource is public or private by URI, and `/api/mcp` offers a public one's page to claude.ai for every tool that links it. So drawing a second tool's result with an existing public view (`compose_chart_lookup` through the record report) means a new private, Chat-only URI (`ui://human/compose/chart`), mapped to the same component in `chatViews.ts`/`CChatView.vue`; its `HTML` can be the other page's bundle until the MCP Apps rework gives it its own, since no client is offered it. The chart's figures are labelled rows (`chartReportsRows`), which the report view draws unchanged: `groupLabel` falls back to the value when no option matches.

## The assistant's "needs an AI provider" notice comes from a cached agent list

Each agent `agentList` returns carries `setup` (`no_provider` / `provider_not_chosen`), computed per request (`server/system/rest/agent.go` `payloadOf`). The drawer, its topbar button and Home keep that list in `useAgentChatStore` for the session; `CAgentChat` reads it again on mount only while an agent in it still has a `setup`, so a drawer already open when a provider is added keeps the notice until it is reopened. Creating a provider gives it to agents naming none; deleting it leaves them naming the deleted ID, with no `setup` at all. To reproduce `no_provider` in a worktree, delete the providers and set the agent's `execution.model.llmProviderID` to `"0"`.

## A stub model reads the runtime's notes as the person's messages

Context messages (`roleContext`: the turn's date and screen, the note after each round of tool results from `withReplyNotes`, the wind-down and summarise requests) go to every provider with the `user` role (`llm/adapter.go`). A stub model in an e2e that branches on "the last user message" therefore sees `replyNote` or `plainReplyNote` on every call after a tool ran, not the person's question; find the person's message by its text instead (`e2e/sections/messaging/assistant.spec.ts`).

## A Messaging answer leaves no conversation, and a local exec is cut at 30 seconds

A room ask deletes its `AiConversation` once the answer lands (`chat_assistant.go`, "the answer is the record"), so what the model sent is gone; the card keeps only each step's tool and status. Replay the room's input through `/system/agents/{id}/exec` to keep a conversation, but the plain exec reply is cut at about 30 s locally and the run dies with it: use `exec-stream` (`curl -N`) for anything longer. Mistral large models read "your answer is posted there" as a task to find the room and post, so a room run withholds the message tools, refuses a call to them by name (`toolSet.withholds`) and says why, and `load_tools` stops after `loadsLimit` calls a run.
