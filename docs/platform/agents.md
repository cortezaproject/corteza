---
title: Agents
description: LLM providers, what an agent is made of, how tool access works, and everywhere an agent can run.
---

# Agents

An **agent** is a language model given a job: instructions, knowledge about
your domain and data, and a set of tools it may call to look things up or make
changes in @Human. People chat with agents, and TAQs and chatbots can run them.
You build agents in the **Agentic** application.

Whoever runs an agent, **it only ever does what that person is already allowed
to do**. Giving an agent a tool never widens anyone's access.

## LLM providers

Agents need a model to talk to. An **LLM provider** is a connection to a model
vendor, added once by an administrator under **Admin Area → System → LLM
Providers**. A provider has a name, a **Provider** type, a **Prompt URL** (the
API endpoint) and an **API Key**.

| Provider               | Connects to                               |
| ---------------------- | ----------------------------------------- |
| **Anthropic**          | Anthropic's API                           |
| **Mistral**            | Mistral's API                             |
| **Other (Custom URL)** | Any service with an OpenAI-compatible API |

The API key is write-only: once saved it is never shown again, only replaced
with **Update API Key**. Agents pick a provider and one of the models it offers.

People who can edit a provider also see its **Usage**: every call agents made
through it, counted in the tokens the provider reported, by model and by agent,
with a **Tokens, 30 days** column on the provider list.

## The @Human Assistant

@Human ships with one agent, the **@Human Assistant**, offered in the Assistant on
every screen. It can use every tool the person asking could use themselves:
reads run straight away, and anything that changes data asks first. Each
question carries what is open on screen — the record, page, TAQ, workflow,
agent, chatbot, project, user or role — so "this" means what the person is
looking at.

The @Human Assistant is updated with each release and cannot be edited or
deleted. An admin can switch it off with **Status**, choose where and to whom
it is offered under **Deployment**, and pick the **LLM Provider**, **Model**
and **Effort** it runs with — needed when there is more than one provider. To
change what it does, create your own agent.

Home's Ask and the Assistant each start with the @Human Assistant unless
**Admin › AI › Assistant** names another agent for them. That page also
switches the assistant off for everyone, and decides whether people offered
more than one agent may pick another: beside Ask on Home, and under
**New Chat** in the Assistant.

### The Assistant drawer

The drawer opens with your conversations listed beside it, with every agent
offered to you, newest first under Today, Yesterday and Earlier. The chevron
folds the list away, and ☰ brings it back; in a narrow window the list starts
folded. After its first reply, a conversation gets a short title written by
its agent's model, and the list and the drawer's header show that title. A
row's ⋯ menu holds **Delete**. **New Chat** asks which agent to talk to when
more than one is offered, the one a new chat starts with first and marked
**default**.

While an agent works, one line shows the step it is on and how long it has
taken; click it for each step and the agent's reasoning. Each reply's ⋯ menu
copies it, as written or as plain text. On the last reply, **Ask again** sends
the same question again below it.

A turn that does not finish says why where its reply would be, and stays in
the conversation on every screen. **Stop** leaves a short "Stopped before
finishing." line. Anything else is a card saying what happened (the agent ran
out of time or budget, the provider could not use its model, rejected its key,
was busy, or the conversation grew too long for the model), with **Try again**,
or **New chat** when the conversation itself is the problem. Someone who may
edit the agent also gets a link to the setting that fixes it. **Details**
shows the provider's own message. In the list, ⚠ marks a conversation whose
last turn did not finish.

## The agent editor

The editor lists its sections down the left in three groups: **Build**
(Instructions, Knowledge, Tools & access), **Run** (Model & limits, Safety,
Deployment) and **Operate** (Inspect, History, Usage), with a live chat beside them so
you can test the agent as you change it. The agent's **Name** and **Status**
sit above the sections; only active agents can be invoked.

<Screenshot name="agent-editor" alt="The agent editor with its sections and the test chat" />

### Instructions

- **Description**: shown to the people who use the agent.
- **System Prompt**: the instructions sent to the model at the start of every
  conversation. Who the agent is for, what it should do and what it must not.
- **Rules**: short lines added to the prompt that the agent is told to follow,
  such as "Stay on topic". They are instructions to the model, not
  enforcement: what must never happen also needs a check in Govern › Runtime
  enforcement.
- **Platform rules**: instructions @Human adds to every agent's prompt —
  ground answers in what tools returned, cite the record or passage an answer
  came from, and confirm deletes in the chat. Each is on unless you turn it off.
- **Handle** and **Labels**.

**Inspect › Prompt** shows exactly what the model was given on the latest
turn: your prompt and rules together with everything @Human adds. It is stored
with the conversation, so a conversation reopened from **History** shows the
prompt it ran with.

### Knowledge

**Topics** are what an agent answers from. The agent searches them for
passages that answer a question, and its prompt names each topic with its
**Description**, so the description should say what the topic covers and when
to search it. Topics are shared, so several agents can use the same one.

A topic searches three kinds of source, all managed in its dialog:

- **Files**: text, Markdown, CSV, HTML, Word (`.docx`) and PDF files, up to
  20 MB each. Each is split into passages, under its headings or pages.
- **Web pages**: a public `http` or `https` address, fetched when it is added
  and again with **Read it again**. Addresses on the instance's own restricted
  networks are refused.
- **Records**: under **Records**, the modules whose records the agent may
  search and, for each, the text fields it searches. A module with no fields
  chosen is not searched. Records are searched when the question is asked, as
  the person asking, so the agent finds only records and fields that person
  may read.

A file or page whose text cannot be read is kept with the status **Failed** and
the reason, so it can be fixed or removed. **Try a search** shows the passages
an agent would be given for a few words.

The agent searches with its **search knowledge** tool, which it always has
when it has a topic. With **Give the agent the best passages before it
answers** on, the three best passages for each message are also handed to the
agent before it starts, so it need not search first.

With the **Cite** platform rule on, the passages are numbered and the agent
marks each claim with the number of the passage it came from. The reply shows
those numbers, and the sources under it; a number opens its passage, and from
there the file, page or record. A reply that cites nothing lists what it was
given, under **Searched, not cited**. Replies in a chatbot and to automations
carry no numbers, since nothing there shows the sources. With the rule off,
replies carry no numbers and no sources.

### Tools & access

What the agent can reach and do.

- **Works in** confines every tool to one namespace. Left empty, a tool reaches
  whatever the person invoking the agent can reach.
- **Tools** are the operations the agent may call. See
  [Tools and their modes](#tools-and-their-modes).
- **TAQs and workflows** are granted in the tool dialog under **Actions**,
  which lists every TAQ and workflow you can read (an agent in a project is
  offered that project's). Each one the agent is given becomes a tool of its
  own that the agent calls by name, with a **Note for the model** saying when to
  use it. A TAQ is started through its **Agent Invoked** trigger, and the
  parameters that trigger declares are what the agent passes in; **Pin** fixes
  one of them to a value set here, which every run uses whatever the agent
  sends. See [Automation](./automation).

### Model & limits

The **LLM Provider**, **Model** and **Effort**, and the limits of a run:
**Temperature**, **Max Iterations** (how many think-and-act cycles it may take),
**Conversation budget** for the whole conversation, **Agent Response Limit**
for one reply, and a **Timeout**.

An agent you create needs a provider and a model; with no AI provider added
yet, the provider field says so and links to adding one. A shipped agent may
leave both empty: it is given the provider marked as the default once there is
one, and an empty model is the provider's default model, or else the one @Human
recommends for that kind of provider. With **Temperature** off the agent sends
none and the model's default applies; models that do not take a temperature
are sent none either way. The conversation budget counts what the conversation spends,
each token weighed by what it costs against a fresh input token on that model:
on Claude an output token counts five times, one read from the prompt cache a
tenth (a twentieth on Opus 5.5, a fortieth on Fable 5.1) and one written to it
a quarter more; OpenAI's reasoning models count output six times, Mistral three
times, and a provider @Human does not know four times. A provider's own weights can be set through
the API, in its `config.profile` (`outputWeight`, `cacheReadWeight`,
`cacheWriteWeight`).

**Effort** says how hard a reasoning model works on each answer: Quick is
fastest and cheapest, Thorough takes longer and costs more, and left unset the
model's own default applies. Models that do not reason ignore it.

A conversation that grows close to what the model can take in is summarised,
and continues from the summary. Some providers do this themselves; for the
rest @Human writes the summary.

### Safety

What checks the agent's turns, outside its prompt, read only:

- **Prompt-injection screen** — built in and always on. Every message the agent
  receives is screened for attempts to override its instructions.
- **Llama Guard input screen** — on when an LLM provider is set up as a Llama
  Guard; every message is then also judged by it.
- **Runtime enforcements in its project** — each with its state, the stage it
  checks, the kind of check and what happens on a hit, linked to its panel in
  Govern › Runtime Enforcement. A global agent belongs to no project, so only
  the two screens above apply.

#### Runtime enforcement

A runtime enforcement is set up in a project's Govern › Runtime Enforcement and
checks one agent or chatbot of an AI system, at one **stage** of its turns:

| Stage               | What is checked                                          |
| ------------------- | -------------------------------------------------------- |
| What the user sends | each message, before the agent or anything else keeps it |
| Tool calls          | the tool's name and every argument, before the call runs |
| What tools return   | each result, before the agent reads it                   |
| The agent's reply   | the finished reply, before it reaches the screen         |

It recognises what it is looking for with one **check**: terms (keywords and
phrases, on whole words, with or without their variants), patterns (RE2 regular
expressions), personal data (email addresses, phone numbers, IBANs and card
numbers, the last two checksum-validated) or a safety classifier (a Llama Guard
provider, counting the categories you tick, or any unsafe verdict).

On a hit it does one of four things:

- **Block** — what was checked goes no further and the user sees a notice.
- **Rephrase** — the agent gets one more attempt without what tripped; replies
  only.
- **Mask** — each match is replaced by a placeholder and the turn goes on. A
  masked message is what the model and the conversation keep. Not possible on
  a tool call or with a classifier.
- **Flag** — nothing is changed; the hit is logged for a monitoring rule to
  watch.

A classifier that cannot be reached blocks the turn when its enforcement
blocks, and lets it through otherwise. Every hit is logged under the
enforcement's title with what tripped, the stage and the action taken, never
the text itself.

### Deployment

- **Offered in** decides where people see the agent: **Home's Ask**, and
  **The Assistant and its drawer**. An agent left out of both is used only
  from page blocks, chatbots and automations.
- **Offered to** decides who sees it there: everyone signed in, or the roles
  and people chosen. This is about visibility only; it grants no access.
- A list of everything that uses the agent: sidebar roles, chatbots and their
  scenarios, workflows, TAQs and pages with a chat block, each linked to its
  editor. A change you save reaches all of them at once.

## Tools and their modes

The tools are the same operations @Human offers over MCP: finding and changing
records, reading and changing the data model, pages and charts, running TAQs,
managing users and roles, and more. They are grouped by subject:

| Subject                 | Covers                                                              |
| ----------------------- | ------------------------------------------------------------------- |
| **Records**             | The rows a module holds, and the aggregates over them.              |
| **Data model**          | The namespaces and modules that decide what a record is.            |
| **Pages and charts**    | The pages, layouts and charts a namespace is read through.          |
| **Automation**          | TAQs and workflows, the triggers that start them, and their runs.   |
| **Actions**             | Run a specific TAQ or workflow, each one its own tool.              |
| **People and access**   | Users, groups and roles, and the auth clients that connect as them. |
| **Agents and chatbots** | Other agents, and the chatbots that put them in front of visitors.  |
| **Reminders**           | Reminders, which are only ever the invoking person's own.           |
| **Workspace**           | The applications in the sidebar, and the theme.                     |

Each tool also has a risk level: it **Reads**, **Writes** or **Deletes**. For a
whole subject, or for a single tool, you choose a mode:

| Mode               | Means                                                                       |
| ------------------ | --------------------------------------------------------------------------- |
| **Always allow**   | The agent calls the tool without asking.                                    |
| **Needs approval** | The chat asks the person before the tool runs, every time or once per chat. |
| **Blocked**        | The agent cannot use the tool.                                              |

Access is deny by default: a tool the agent has not been given is blocked. An
action runs an automation, so it writes and needs approval unless you choose
otherwise, and only granting that TAQ or workflow by name gives it to the
agent. A
record or module tool can be narrowed further with **Limit to modules**, and any tool can carry a **Note for the model** saying when to use
it. An agent with no tools answers only from what it knows.

## Testing and inspecting

Once saved, an agent can be tested in the chat beside the editor.

- **Inspect** shows each run step by step under **Exchanges** — every tool
  call with its arguments and result, each call's input, cached and output
  tokens, and how much of the conversation budget the run used — and the full
  prompt the model was given under **Prompt**.
- **History** lists past conversations; opening one continues it.
- **Usage**, shown to people who can edit the agent, counts the tokens of every
  model call the agent made, guard checks and conversation titles included,
  over 7 days to a year:
  input, cache reads, cache writes and output, per day, by model and by
  conversation. Tokens are counted as the provider reported them; @Human shows
  no prices.

## Where agents run

| Where                   | How                                                                                                                                                                                                  |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **The Assistant**       | The middle column of the [home screen](./home), and the agent panel in the top bar elsewhere. Needs user chat invocation and a sidebar role the person holds.                                        |
| **An Agent Chat block** | A chat with chosen agents on any page. Needs user chat invocation. See [Namespaces and data](./namespaces#pages-layouts-and-blocks).                                                                 |
| **A TAQ**               | The **Prompt Agent** step runs an agent and passes its answer on. It runs as the TAQ does and does not need system invocation.                                                                       |
| **A chatbot**           | A **Conversation** step in a chatbot's journey. Needs system invocation and a service account. See [Chatbots](./chatbots).                                                                           |
| **A conversation**      | Tagging **@Human** in a Messaging room or private conversation. The answer shows there for everyone in it, as a card with the agent's steps. See [@Human in conversations](#human-in-conversations). |
| **An MCP client**       | A client connected to [@Human's MCP server](#human-as-an-mcp-server) can run an agent as the signed-in user. Needs user chat invocation.                                                             |

In each case the agent acts with the permissions of whoever invoked it: the
person chatting, the user the TAQ runs as, or the chatbot agent's service
account. An agent cannot start another agent directly; to chain agents, use
**Prompt Agent** steps in a TAQ.

### @Human in conversations

In Messaging, typing `@` in a room or a private conversation offers **@Human**.
A message that tags it is answered in the conversation: a tinted card appears
at once, lists each step the agent takes, and then holds the answer, with the
steps folded behind how long it took. Records, reports and figures the agent
looked up are drawn in the card as tables, charts, maps and record cards, with
a sentence under them, as in the Assistant; an agent with **Show views in chat** off
answers in text alone. Everyone in the conversation sees it.
When the answer arrives it counts as a new message: anyone who had already
read past the card sees the conversation as unread again, and members who
hear every message of the conversation get a bell.

**Admin › Interfaces › Messaging** sets what answers:

- **@Human answers in conversations** switches it on or off for the instance.
- **Default assistant** is the agent that answers; unless you pick one, it is
  the @Human Assistant. Its instructions, tools and model are the agent's own.
- **Answers with the access of** names one person whose permissions every
  answer is read with. Left empty, each answer is read with the permissions of
  whoever asked. Either way the answer is shown to the whole conversation, so
  choose with that in mind. Picking someone other than yourself takes the
  right to impersonate them, and so does changing an agent that answers as
  them. Whoever asks must still be allowed to run the assistant themselves.
- **Earlier messages it is given** is how much of the conversation the agent
  is given to start with: 20 by default, 0 for the question alone. A
  question that replies to a message is also given that message, however far
  back it is, or told it was deleted. Files are never sent. An agent that
  holds a tool for reading conversations can still look up more.

Answers are given one at a time in each conversation. A conversation holds
at most three questions waiting, and one person asks at most ten times in ten
minutes; a question beyond that is answered at once with a card saying to ask
again later.

A room can have its own assistant and its own number of earlier messages, set
under **@Human in this room** in Room details by an owner of the room, once
**Rooms choose their own assistant** is on under **What rooms may change**. It
is off until you turn it on, and while it is off every room answers with the
default. While answers use one person's access, only an owner who is that
person, or may impersonate them, can choose the room's assistant; any owner
can still set the number of earlier messages. A private conversation always
uses the default.

Nobody is there to approve anything in a conversation, so a tool set to ask
first is refused there. A tool the agent runs without asking still runs, and
can change data, with the access the answer is read with. The card shows the agent's
tool steps unless the agent hides its tool usage, and never its reasoning. A
run leaves nothing in anyone's Assistant history; the answer in the
conversation is the record, and the event log and token usage still count
the run.

## @Human as an MCP server

@Human is also an MCP (Model Context Protocol) server. An AI client that speaks
MCP can connect to @Human, sign in as a @Human user and use the same tools agents
use, under that user's permissions. Nothing an MCP client does goes around
@Human's permission checks.

## Permissions

Agents, LLM providers and chatbots have their own permissions: who may read,
change, delete and use each one. The
[system permissions reference](/reference/permissions/system) lists them.
