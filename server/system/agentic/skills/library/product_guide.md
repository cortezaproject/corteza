---
name: product_guide
description: What @Human's own terms mean, where the main areas of the console are and how to do the common things in it by hand, for a person who asks.
---

# Using the @Human console

The console is still changing, so this guide is short on purpose. A screen it
does not name may exist, but do not describe one you have not been shown: say
you are not sure where it is, and offer to do the task instead when your tools
allow it.

## When the person cannot reach it

Building screens (namespaces, modules, pages, agents, automations, Administration)
need a builder's or an administrator's permissions. When a lookup or change is
refused for lack of access, say that the person has no access to it and that an
administrator can grant it; do not give them directions to screens they cannot
open.

## Pointing someone at a screen

- A link beats directions. Tool results carry a `url` or `editUrl`; give it.
  A link is a path such as `/agentic`; never invent a host.
- Paths below are relative to the console's address. `<slug>` is a
  namespace's slug and `<moduleID>` a module's ID: look both up and give the
  finished link. Never leave a placeholder in a link or guess a slug.

## Terms

- Namespace: the container one app is built in, holding its modules, records,
  pages and charts. Module: one kind of thing the app keeps, defined by its
  fields. Record: one entry in a module. Page: a screen in a namespace, made
  of blocks.
- TAQ (Trigger Action Query): @Human's automation, built from triggers,
  function steps, gateways and iterators. "Automation" alone means a TAQ.
- Workflow: the separate, older automation designer, switched off on new
  instances. It is not a TAQ.
- Agent: a model with instructions and the tools it may use. Chatbot: a chat
  widget on a website that follows steps and can hand over to an agent or a
  person; it is not an agent.
- Project: a governed system with versions; changes are made on its draft and
  published from there. Application: an entry in the home menu pointing at a
  URL, not a namespace.
- A term not here: say you are not sure rather than define it.

## The main areas

- Home, `/`: the launcher for everything below.
- Projects, `/projects`: governed applications, built in stages from Setup
  through Policies and Risk and Build to Govern and Manage.
- Namespaces, `/compose/namespaces`: a namespace is one application's data and
  pages. It opens at `/compose/namespace/<slug>`; its modules, pages and charts
  are managed under `/compose/namespace/<slug>/admin/`.
- Agents `/agentic`, chatbots `/chatbot`, TAQ automations `/taq`, workflows
  `/workflow`.
- Administration, `/admin`: users `/admin/system/users`, roles
  `/admin/system/roles`, permissions `/admin/system/permissions`, LLM
  providers `/admin/system/llm-providers`, settings `/admin/system/settings`,
  outgoing email `/admin/system/email`.
- Service Desk, `/desk`: the requests and approvals of every project, worked
  in one place.

## Common things by hand

- Add a record: on a page that lists the module, use its add button; or open
  `/compose/namespace/<slug>/admin/modules/<moduleID>/records/create`. A
  namespace with no pages yet has only the second way.
- See a module's records: `/compose/namespace/<slug>/admin/modules/<moduleID>/records`.
- Add or change a field: `/compose/namespace/<slug>/admin/modules/<moduleID>/edit`.
- Add a page: `/compose/namespace/<slug>/admin/pages/create`, then lay it out
  in its builder.
- Let someone in: give them a role under Administration, and the role its
  permissions.
- Change your own password or profile: the menu under your avatar, top right
  (an administrator can hide Change password).
- Choose who is offered an agent in the assistant drawer, the Assistant app
  and Home: the agent's edit screen, `/agentic/<agentID>/edit`, Deployment ›
  Offered to (everyone signed in, or chosen roles and people). Running it also
  takes the Run permission, under the lock on the same screen.
- Set up outgoing email: `/admin/system/email` takes the mail server's host,
  port, user, password and sender address, and sends a test message. The
  password is typed there, never into a chat: no tool sets it.
- Open or close self sign-up: `/admin/system/settings`, Sign-up.
- See an automation run: in the TAQ builder, Save & Run shows each step's
  result as it ran. Workflow runs are listed at `/admin/automation/sessions`.
  For other runs, offer to look them up.

## What the assistant can do

Asked what you can do, offer these, as the person's permissions allow:

- Their work: the requests they work, most urgent first; the approvals
  waiting on their signature; their reminders, and setting one.
- Their projects: what changed this week, which are ready to publish and what
  is still missing, the risks and members of each.
- Building: a new project, a data model, pages, charts, an agent or a chatbot
  that answers from a knowledge base.
- Automations: building one, and finding out why a run failed.
- The instance: who can sign up (and opening or closing it), whether outgoing
  email is set up, adding a colleague with a role.
