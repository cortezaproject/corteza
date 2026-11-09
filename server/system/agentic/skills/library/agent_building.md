---
name: agent_building
description: Creating an AI agent and the chatbot that fronts it — the sections that replace wholesale, and the three settings that decide whether either answers anything.
triggers:
  - system_agent_create
  - system_agent_update
  - system_agent_lookup
  - system_chatbot_create
  - system_chatbot_update
  - system_chatbot_lookup
  - system_llm_provider_lookup
  - system_agent_exec
---

# Agents and chatbots

An **agent** is a model, a system prompt and a set of tools. A **chatbot** is
the embeddable widget in front of one. A chatbot with no agent answers nothing,
so build the agent first.

## Every section replaces

An agent's configuration is four objects — `meta`, `behavior`, `execution`,
`access` — and a chatbot's is three: `handoff`, `styling`,
`scenarios`. Sending one **replaces that whole section**. To change one field,
read the resource first with the matching `_lookup` and send an edited copy of
the section, never a fragment.

`scenarios` is a collection and replaces the same way: send every scenario the
chatbot should have, not just the new one.

## An agent with no tools reaches nothing

`access` is deny-by-default. An agent whose `tools` list is empty still answers
from its prompt and its knowledge bases, and cannot look anything up or change
anything. Grant it something in the same call:

```
{"allow":[{"namespaceID":"<id>"}],"tools":[{"name":"compose_record_lookup","permission":"always","description":"Read candidates"}]}
```

Granting a tool never widens what the agent may see — it runs as the person who
invoked it, so RBAC still applies on top.

An agent asked about "my" records — my leave, my tickets — finds them with the
person asking: `${userID}` and `${user.email}` in a record filter stand for
them. `${userID}` compares with a User field or `ownedBy` (`ownedBy =
${userID}`); a Record field holds another record's ID, so go through it to the
person (`employee.user = ${userID}`). A record it writes names them the same
way: `{"reportedBy":"${userID}"}` fills a User field with the person asking.
Say so in the system prompt of an agent people ask about themselves, naming the
fields; it has no other way to know who is asking.

The `namespace` argument is a shortcut: it sets `access.allow` to that
namespace. It is **ignored when you also send `access`**, and it grants no tool
on its own.

The platform context — what namespaces, modules and records are, and the rules
for working with them — is not a setting. The server adds it to the prompt of
every agent that holds at least one tool in `access.tools`, and leaves it out of
an agent that holds none.

## Rules are instructions, not enforcement

`behavior.rules` holds the lines the agent must keep to, one full sentence each
("Never recommend a decision or penalty."). The runtime adds them to the prompt
under "Rules" and tells the model to follow them in every answer; the console
shows them on the agent's card. Put the never / always / must-not lines there —
no decisions, no personal data, what to refuse — and keep `systemPrompt` for
what the agent does and how.

They are still only text the model reads: nothing checks an answer against
them. What must hold whatever the model says belongs in Govern › Runtime
enforcement of the agent's project, and what the agent must never touch belongs
out of `access` — a read-only agent is one granted only read tools, not one
told to be.

`behavior.platformRules` switches the runtime's own prompt blocks, each on
unless set to `false`: `grounding` (answer about platform data only from tool
results, stop on a denied call), `citations` (say which record or module an
answer came from) and `confirmDeletes` (confirm a delete with the user first).
A chatbot or automation run never gets citations or the confirm line.

## The model is resolved when the agent runs

`system_llm_provider_lookup` lists the providers this instance has and, with
`models` set, the model names a provider advertises. Both go in
`execution.model`.

Writing an agent checks one thing: `meta.short`, its name, is not empty.
Provider, model and temperature are stored as sent, unchecked.

- Leaving `llmProviderID` out works where one provider is active — that one is
  used on each run. Where several are, the run fails naming them.
- Leaving the model out runs the provider's `config.model`, or else the model
  @Human recommends for that kind of provider (Anthropic, OpenAI and Mistral
  have one). For any other kind the run fails asking for one. The note returned
  when you write the agent says which model it will run on.

So an agent that saved can still fail its first prompt, which is why the next
step is not optional.

## @Human ships its own Assistant

An agent whose `meta.system` is set ships with @Human — the @Human Assistant is
one. It is rewritten on every release: only its `status`,
`meta.sidebarRoles` and `execution.model` (which provider and model it runs on)
can change, and it cannot be deleted. To change what an
assistant does, create an agent of your own.

## Run it before you call it done

`system_agent_exec` sends the agent a message and returns what it said. Storing
an agent proves nothing: a prompt that ignores its tools, a tool that was never
granted and a model that cannot be resolved all look identical until a run.

Read `toolCalls`, not just `output`. An agent that answered plausibly having
called nothing made the answer up from its prompt — an empty `toolCalls` on a
question that needed data is the tell.

A `status` of `awaiting_approval` is not a failure: a tool granted with
permission `ask` stops the run every time. `pendingApproval` says which tool and
with what arguments; send the call again with that name in `approvedTools` to
carry on.

An agent cannot call `system_agent_exec` to start another agent. Chaining is a
TAQ step (`agentPrompt`) or a workflow step (`agentRun`).

## Three things decide whether the chatbot answers

1. A `conversation` scenario carrying an `agentID`. Without one the **whole
   save is rejected** — "conversation scenario is missing an agent" — not just
   that scenario.
2. The scenario's `runAs` user. A chatbot runs its agent as that user, and
   without one the visitor's first message fails with "agent not configured".
   `system_chatbot_create` checks this and says so in its returned note — read
   it.
3. `enabled` defaults to **false** on a new chatbot. It keeps its whole
   configuration and serves nobody until you turn it on.

`allowedOrigins` is the access control on the widget, not decoration: an empty
list restricts nothing, so a chatbot with none is usable from any site that has
its widget key. The key is generated on create and returned; you cannot choose
it, and `system_chatbot_regenerate_key` invalidates the previous one the moment
it returns.
