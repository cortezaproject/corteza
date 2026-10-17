---
name: product_guide
description: Where the main areas of the Human console are and how to do the common things in it by hand, for answering a person who asks how or where.
---

# Using the Human console

The console is still changing, so this guide is short on purpose. A screen it
does not name may exist, but do not describe one you have not been shown: say
you are not sure where it is, and offer to do the task instead when your tools
allow it.

## Pointing someone at a screen

- A link beats directions. Tool results carry a `url` or `editUrl`; give it.
- Paths below are relative to the console's address. `<slug>` is a
  namespace's slug and `<moduleID>` a module's ID: look both up and give the
  finished link. Never leave a placeholder in a link or guess a slug.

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
  providers `/admin/system/llm-providers`, settings `/admin/system/settings`.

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
