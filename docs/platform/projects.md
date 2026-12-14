---
title: Projects
description: What a project is in @Human.
---

# Projects

A **project** bundles related resources, such as a data model, pages,
automations, agents, chatbots, connections and the people who work on them,
into one governed unit that can be published. You find projects under
**Projects** in the menu.

## Approval gates

An **approval gate** is a sign-off a draft version needs before it can be
published. A version carries a set of gates, chosen in **Setup › Approval
Gates** through its companion, and **Publish** stays blocked until every one of
them is signed for the version as it stands.

A gate sits on a whole stage (Setup, Context, Build, Govern, Manage or Comply)
or on one section inside a stage, such as **Build › Data Layer**. A section
gate is signed in addition to its stage's gate, by its own roles where the
section names them and by its stage's otherwise. The Comply gate, the
conformity record, is in every set.

| Regime                    | Gates                                                                                    |
| ------------------------- | ---------------------------------------------------------------------------------------- |
| **Publication gate only** | Comply alone.                                                                            |
| **Category gates**        | Every stage.                                                                             |
| **High-risk, segregated** | Every stage, plus **Build › Data Layer**, **Build › Agents** and **Context › Policies**. |

A regime is a starting point: any stage but Comply can be switched off, and
any section switched on, before the set is saved.

| Gate               | Signed by                                                      |
| ------------------ | -------------------------------------------------------------- |
| Setup              | Executive authority, Governance owner                          |
| Context            | Governance owner, Data Protection Officer                      |
| Build              | Governance owner                                               |
| Govern             | Governance owner, Executive authority                          |
| Manage             | Governance owner                                               |
| Comply             | Executive authority, Governance owner, Data Protection Officer |
| Build › Data Layer | Data Protection Officer                                        |
| Build › Agents     | Governance owner                                               |
| Context › Policies | Executive authority                                            |

The set can instead name one project role that signs every gate. The other
settings are the quorum (all named roles, two of them, or any one), who may
ask for a sign-off, what the signer must record, and when a sign-off lapses.

### Where a gate is signed

- **A stage's gate** is in that stage's **Sign-off**, listed under **Before
  publishing** in the stage's menu. The Sign-off also lists the gates on the
  stage's sections, each linking to its section.
- **A section's gate** is in a band under the section's title, with its state
  and the actions open to you. Its state links to its full record in the
  stage's Sign-off.
- **Setup › Approval Gates** shows every gate of the version and opens each one
  where it is signed. The Service Desk's **Gate approvals** lists the requests
  across projects, and **Open gate** leads to the same place.

The step bar across the top shows only where you are in the six stages. A
gate's state shows on its stage's **Sign-off** entry and on a gated section's
row in the stage's menu.

### Who sees a gate, and who acts on it

A person sees the gates on the stages and sections their project role reads,
and every gate when their role reads **Setup › Approval Gates** or may ask for
or give a sign-off. Asking needs **Request approval**, or the one role the set
names to ask; signing needs one of the gate's roles and **Grant approval** on
the gate's stage or section. The person who asked for a sign-off never signs
it.

### When a sign-off lapses

With the default setting, a sign-off lapses when the part of the version its
gate covers changes. A stage's gate covers the stage and every section in it;
a section's gate covers that section and what belongs to the stage as a whole;
the Comply gate covers the whole version. A change to **Govern** leaves a
signed **Build** gate standing, and a change in **Build › Data Layer** lapses
both the Build gate and the Data Layer gate. The other settings lapse a
sign-off after 90 days, or never.

## Versions

A published version of a project is **live** and cannot be edited. Changes go
into a **draft**, which becomes the next version when it is published; the
version it replaces is archived. A project has at most one draft at a time.

To start the next version, open the live project and choose **New draft**,
either on the band that says the version is live or in the version
picker in the top bar. The draft opens on the section you were on. It starts
as a copy of the live version without its records; publishing carries the
live data over.

Records can be added and changed in the live version and in the draft. In a
version that a publish replaced, and in an archived project, they can be read
but not changed. A page that was opened before the publish refuses the save
and asks you to reload it and work in the current version.

The action is offered to people who may create a revision of the project, and
only while the project has no draft. Once a draft exists, the band offers
**Open draft v…** instead.

## Packages

A **package** is one version of a project that you can save and install
elsewhere. It lets you move a
project from a staging instance to production, hand it to another
organisation, or keep it as a starting point for new projects.

### What a package holds

- **The build**: the data model, pages, charts, workflows, automations,
  agents, chatbots, knowledge bases, applications, roles and their
  permissions, and labels.
- **Knowledge**: each knowledge base with its sources and the text indexed
  from them, so it answers as soon as it is installed. A web page travels as
  its address. An uploaded file travels when the package is saved as a
  bundle (see Exporting).
- **The governance registers**: policies, risk frameworks and scenarios,
  sensitive data, DPIA processes, AI systems, monitoring rules and runtime
  enforcement.
- **The project's configuration**: its approval gates, role capabilities and
  permitted AI providers.
- **User groups**: the project's own groups and the roles they give. A group
  arrives empty; the people in it stay where they are.
- **Translations** of the project's modules, fields, pages and charts.
- **Files shown on pages**: the files of a page's file block travel when the
  package is saved as a bundle.
- **The privacy notice** as it last stood.

A package never holds members, end users, requests, sign-offs or records, and
it never holds a credential: connection secrets, keys and chatbot widget keys
stay on the instance they were issued on, and so do the passwords, tokens and
secrets written into the steps of its workflows and TAQs. Installed as the
next version of a project, a workflow or TAQ gets back the ones that project
holds, step by step; installed as a project of its own, it has none until
you enter them.

### Exporting

Open the project, open the version picker and choose **Export v…**. A
bundle (`.zip`) is saved: the package of the version you are viewing, and
the files it reads. Exporting needs permission to update the project.

From the command line:

```sh
human projects export supplier_onboarding -o supplier-onboarding.zip
```

The output's name decides the form:

| Output                | What is written                                                                                                                                      |
| --------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| a name ending `.zip`  | A bundle in one file: the package, and the files it reads, each named by the hash of its content.                                                    |
| a folder              | The same bundle as a folder, which is easy to review and to keep under version control.                                                              |
| a name ending `.json` | The package document alone. Uploaded knowledge files and the files shown on pages are left out; the text indexed from knowledge files still travels. |

### Installing

On **Projects**, choose **Install a package** and pick the file, a bundle
(`.zip`) or a package document (`.json`). Before anything is created, @Human shows what the package holds and what it needs
from this instance:

| The package refers to                                         | What happens on install                                                                                                                                                                                                                                                                                                                                                                                                                        |
| ------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| An LLM provider                                               | Matched to a provider with the same handle. With no match, you choose one.                                                                                                                                                                                                                                                                                                                                                                     |
| A connector                                                   | Matched by handle. A connector this instance does not have stops the install; add it under **Global Admin › Connectors** first.                                                                                                                                                                                                                                                                                                                |
| A connection                                                  | Installed as a draft, without its credentials and its sign-in. Enter them, sign in and enable it after the install. As the next version of a live project, a connection with the same name and connector as an enabled connection of the live version stays as that connection is: its settings and its sign-in, enabled. Settings the package holds for it are left out; to change them, delete the connection in the draft and add it again. |
| A user (an owner, the DPO)                                    | Matched by email. With no account under that email, you stand in.                                                                                                                                                                                                                                                                                                                                                                              |
| The user a workflow runs as                                   | Matched by email. With no match it is left empty for you to set.                                                                                                                                                                                                                                                                                                                                                                               |
| An auth client                                                | Left empty. Choose one on the external form or progressive web app.                                                                                                                                                                                                                                                                                                                                                                            |
| A resource outside the project that a role has permissions on | An application is matched by name; a namespace by slug, and a module, page, chart, field or page layout in it by handle. A permission on one this instance does not have is left out, and the install result names it.                                                                                                                                                                                                                         |

A package always installs as a **draft**, so nothing goes live until you
publish it through the project's gates:

- **A project of its own** gives you a new draft project that you own. Its
  privacy notice arrives as a draft for you to review and publish.
- **Next version of** an existing project makes the package that project's
  next draft version. The project keeps its name, members and privacy
  notice, and the deployment plan shows what the package changes. The
  project must be live and have no draft open.

From the command line:

```sh
# Report what the package needs, and install nothing
human projects install supplier-onboarding.zip --check

# Install as a project of its own
human projects install supplier-onboarding.zip --owner ana@example.com

# Install as the next draft version of a live project
human projects install supplier-onboarding.zip --into supplier_onboarding
```

`--llm-provider ref=handle` chooses a provider for one the package names;
`--check` lists each with its `ref`.

The command takes a `.zip`, a folder or a `.json` document. A bundle is
checked against its manifest before anything is installed. When a knowledge
source arrives without its file, the install says so: the source keeps its
indexed text, and uploading the file again lets it be refreshed.
A page whose file did not arrive is named too, and its file block is left
empty.
