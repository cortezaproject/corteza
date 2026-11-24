---
title: Namespaces and data
description: Namespaces, modules and fields, records, pages and blocks, charts, and how people use an app built in @Human.
---

<script setup>
import DataModel from '../.vitepress/theme/components/diagrams/DataModel.vue'
</script>

# Namespaces and data

Apps in @Human are built in **namespaces**. A namespace holds one app's data
model, its records and the pages people use to work with them. You find them
under **Namespaces** in the menu.

<DataModel layouts />

## Namespaces

A namespace has a **Full namespace name**, which people see, and a **Short
name**, which becomes its address: `/compose/namespace/<short name>`. Opening a
namespace shows its pages in the sidebar.

Each namespace has two faces:

- **Its pages**, which is what end users see and work in.
- **Its admin panel**, where builders manage the namespace's **Modules**,
  **Pages** and **Charts**. The admin panel opens only for people allowed to
  manage the namespace. Being allowed to edit a single page or module is not
  enough on its own.

## Modules and fields

A **module** is one kind of thing the app keeps track of: a contact, a case, an
invoice. A module is defined by its **fields**. In the module editor each field
has a **Name** (used in filters and automations), a **Title** (shown in forms
and lists), a type, and whether it is **Multi** (holds several values) or
**Required**.

<Screenshot name="module-editor" alt="The module editor, listing the fields of a Deal module" />

| Field type            | Holds                                              |
| --------------------- | -------------------------------------------------- |
| **Text**              | Text, on one line, several lines, or as rich text. |
| **Number**            | A number.                                          |
| **Checkbox (Y/N)**    | Yes or no, shown as a checkbox or a switch.        |
| **Date and Time**     | A date, a time, or both.                           |
| **Select / Dropdown** | One of a list of options you define.               |
| **Email**             | An email address.                                  |
| **URL**               | A web address.                                     |
| **File**              | Uploaded files.                                    |
| **User**              | A person who can sign in to @Human.                |
| **Record**            | A link to a record in another module.              |
| **Location**          | A point on a map.                                  |

**Record** and **User** fields are how modules connect. A _Deal_ module with a
Record field pointing at _Company_ links every deal to its company; a User
field makes someone the deal's owner, so filters and permissions can follow
that person.

A module also has settings that apply to all of its records, among them
**Record Revisions** (keep a history of every change), **Unique values** (treat a
record as a duplicate when chosen fields match an existing one) and **Data store** (where the
records are kept: the built-in database or a data source an administrator has
connected). Permissions can be set on the module, on its records and on
individual fields.

## Records

A **record** is one entry in a module: one contact, one case. Records are
created, edited and deleted from pages, by TAQs, by agents and through the API,
and every one of those paths checks the same permissions. Deleted records can
be restored.

## Pages, layouts and blocks

<Screenshot name="page-builder" alt="The page builder, showing a dashboard of metrics and charts" />

A **page** is one screen in a namespace. Pages form a tree, which becomes the
navigation in the namespace's sidebar. There are two kinds:

- A **record page** belongs to a module and shows one record of it. The same
  page is used to view, create and edit a record.
- Every other page is free-form: a dashboard, a list, a landing page.

The module editor offers **Create record page** and **Create record list page**,
which generate a form for one record and a page listing them all, already
linked together.

Pages are designed in the **Page builder**. A page is laid out on a grid from
**blocks**, arranged in one or more **layouts**. Which layout a person sees,
and whether a given block is shown to them, can depend on conditions and on
their roles, so one page can serve different people differently.

| Block                | Shows                                                                           |
| -------------------- | ------------------------------------------------------------------------------- |
| **Record list**      | Records of a module in a table, with search, filters, sorting and bulk actions. |
| **Record organizer** | Records as cards in columns; moving a card updates the record's fields.         |
| **Record**           | The fields of the current record. Record pages only.                            |
| **Record revisions** | The change history of the current record. Record pages only.                    |
| **Chart**            | One of the namespace's charts.                                                  |
| **Metric**           | Headline numbers computed from records.                                         |
| **Progress bar**     | A value against a minimum and maximum, fixed or computed from records.          |
| **Calendar**         | Records with dates, on a calendar.                                              |
| **Map**              | Records with a location, on a map.                                              |
| **Content**          | Rich text you write.                                                            |
| **File**             | Files as a list or gallery, to preview or download.                             |
| **IFrame**           | Another web page, embedded.                                                     |
| **Navigation**       | Links to other pages or addresses.                                              |
| **Tabs**             | Other blocks, grouped into tabs.                                                |
| **Comments**         | Comments stored as records, with replies, reactions and attachments.            |
| **Automation**       | Buttons that run a TAQ.                                                         |
| **Agent Chat**       | A chat with chosen agents. See [Agents](./agents).                              |
| **Chatbot**          | An operator inbox for chatbot sessions. See [Chatbots](./chatbots).             |

Block titles, descriptions and many block settings can include values from the
current record or the current user, so a block on a record page can say, for
example, which customer it is about.

## Charts

A **chart** turns module data into a picture. Charts belong to the namespace,
are built in its admin panel, and are placed on pages with a **Chart** block.

**New Chart** offers four kinds: a generic chart, which draws as **Bar**,
**Line**, **Pie**, **Doughnut** or **Scatter**, and funnel, gauge and radar
charts. A chart reads one module, groups records by a dimension (a field, or a
date bucketed by week, month, quarter or year) and computes metrics such as the number of records
or the sum of a field. Clicking a data point can open the records behind it.

## Moving a namespace to another instance

A namespace that lives outside a project can be carried from one instance to
another as a file, for example from staging to production. A namespace that
belongs to a project travels with it, as a
[project package](./projects.md#packages); an import that would update one is
refused, in the console and on the server.

1. On the source instance, choose **Export** on the namespace, in its menu
   on **Namespaces** or in its settings. A module, a page and a chart have the
   same **Export** on their own screens.
2. The dialog shows what the file will hold before it is written:
   - **What is exported**. For a namespace: **Just the namespace** (its name
     and settings, nothing inside it), **The namespace and everything in it**
     (its modules, pages and charts), or **The namespace and what it is
     connected to** (also the workflows that run on its modules; the
     default). For a module, page or chart: only that resource, the resource
     **with what it needs** (the default), or **its whole namespace**;
   - **Resources in this export**: every resource, by kind and name. Untick one to
     leave it out;
   - **The target must already have**: what the file refers to and does not
     carry, including anything you left out;
   - **Also uses this**: what on this instance uses the chosen resources and
     is not in the file. Choose **Add** to take one in.
3. Choose **Export**. You get a `.zip` bundle named after what you chose,
   such as `namespace-crm.zip` or `module-crm-deal.zip`.
4. On the target instance, open **Namespaces**, choose **Import** and pick the
   file. Nothing is written yet. The dialog shows what the import will do:
   - **When something is already here**: **Update it**, **Leave it**, or
     **Add a copy**. One choice for the whole file;
   - each resource with what happens to it: **Create**, **Update**,
     **Leave as is** or **Refused**, with the reason for a refusal;
   - what is here and no longer in the file. These stay as they are unless
     you tick **Delete what this file no longer holds**. Removed modules,
     pages and charts are marked deleted and can be restored. A removed field
     cannot be brought back, and records no longer show its values;
   - what the file refers to that neither the file nor this instance holds,
     such as an agent a page's chat block names. Create it on the target under
     the same handle and pick the file again, or tick **Import anyway and
     keep these references as they are**;
   - **This instance must already have**: what the file named as required;
   - each resource found here by its name alone, with **Update it** and
     **Leave it** in place of what happens to it. Nothing is chosen at first.
5. Choose **Import**. It stays unavailable while anything is refused, and
   until every resource found by its name has a choice.

The same **Import** takes any file an export wrote: a bundle, a namespace
`.zip` from an earlier version, or resources as YAML.

Modules, pages and charts are matched by handle inside the namespace, so an
update keeps the target's records. One without a handle is matched by its
name (a record page by its module), and so is a namespace without a slug and
a role without a handle. A name says less than a handle: two resources can
share one and be different things. So the import asks for each of these
whether it is the same thing, and runs only once every one is answered. Two
on either side that share a name cannot be told apart, and the import is
refused until they have handles. Agents and chatbots are not part of the
file: a block that shows one finds it on the target by its handle.

Updating a namespace needs permission to update it, and removing what the file
left out needs permission to delete it. An instance that only allows governed
projects has no namespace import; move the project as a package there.

On the server, `human export compose-namespace` and `human import` do the same
from the command line. `human import` lists what the file left out and removes
it only with `--prune`. Workflows have their own file; see
[Moving workflows to another instance](./automation.md#moving-workflows-to-another-instance).

### Exporting a whole instance

To promote everything from one instance to another, for example from staging
to production, export it in one go on the server:

```sh
human export instance -o release/      # a folder
human export instance -o release.zip   # the same, as one file
```

Either way the export is a **bundle**:

- `manifest.json`: what the bundle holds, each file with its size and hash,
  and the projects that were left out with the reason. A project that was
  never published has no live version.
- `resources/instance.yaml`: everything outside a project. Every namespace
  with its modules, pages and charts, their permissions and translations,
  every workflow with its triggers and every TAQ (disabled ones too), every
  role but the built-in ones, every application and template, and the
  instance-wide settings that may travel.
- `projects/<handle>/package.json`: one
  [project package](./projects.md#packages) per project, of its live version.
  A draft is not exported.
- `files/`: the files those projects read, such as the documents of a
  knowledge base. Each is stored once, named by the hash of its content.

A folder is easy to review and to keep under version control; a `.zip` is
easy to hand over. The folder has to be empty or not exist yet.

There is no depth to choose: the export holds everything outside a project
and the live version of every project. `human projects export` writes one
project's package the same way, whole.

Some things never leave the source instance:

- Users. A role comes without its members, and a TAQ or workflow that runs
  as someone names that user as something the target must already have.
- The built-in roles: Super admin, Authenticated, Anonymous, and the
  [automatic and bypass roles](./administration.md#roles) the instance is
  configured with. Every instance has its own, so they are never exported,
  and an import never changes them.
- Who an application is shared with and its public key. An application that
  is new on the target starts unshared; one that is already there keeps how
  it is shared.
- Credentials written into the steps of a workflow or TAQ: the bearer token,
  password and authorisation headers of an HTTP request, the secret a JWT is
  signed with and an OAuth2 client secret. A workflow or TAQ the import
  updates keeps the ones the target has; a new one, a copy included, needs
  them filled in. A step that reads one from a variable or a setting keeps
  that expression. A file written by hand that holds a credential imports it
  as it is.
- Agents, connections and connectors a TAQ names. They are listed as what the
  target must already have, under the same handle or name.

On the target, load the folder or the `.zip`:

```sh
human import release.zip --check   # what it would do; writes nothing
human import release.zip
```

Every file is first checked against the hash its manifest gives, and a bundle
that does not match is refused.
Everything is checked first, and nothing is written when anything is refused.
Then `resources/instance.yaml` is imported, and each package is installed as a draft for
someone to review and publish:

- A project the target does not have arrives as a new project, under the
  handle it has on the source.
- A project the target has, found by that handle, gets the package as its
  next draft version.
- A project that already has an open draft on the target, or that is there but
  was never published, is refused and named. Publish or discard the draft,
  then run the import again.

`--prune` removes what the updated namespaces hold beyond the file,
`--allow-unresolved` keeps references the target cannot resolve, and `--owner`
names who owns the projects that are new. The file and each package are
written separately: if a package fails after the check, the command says what
was already written.

`human import` runs in its own process, so the server that is already running
does not see the workflows and TAQs it wrote: they fire once that server
restarts. Workflows and TAQs imported in the console or over the API fire at
once.

### One import command

`human import` reads whatever an export wrote: a bundle as a folder or a
`.zip`, a project package document (`.json`), a namespace export from the
console (a `.zip` of YAML), a workflow file, or plain YAML files and folders.

With `--check` it prints the plan and writes nothing. The plan has one line
for each namespace, module, page, chart, workflow, TAQ, role, application,
template and project in the import:

```
  update namespace crm
  update module crm/deal
  create chart crm/deal_chart
  copy taq notify_owner_copy: next to notify_owner
  create role sales
  skip role super-admin: built in; this instance keeps its own
  create project desk: new project, as a draft
  REFUSED project billing: the project has an open draft
```

- `create`: the target does not have it yet.
- `update`: the target has it, found by its handle, and it is brought in line
  with the import. For a project this is its next draft version.
- `skip`: the target has it and it is left as it is.
- `copy`: a workflow or TAQ the target has is imported next to it under a
  free handle, such as `notify_owner_copy`.
- `REFUSED`: the import cannot run as things stand; the reason follows.

What happens to things the target already has is one choice for the whole
import: `--on-existing update` (the default), `--on-existing skip`, or
`--on-existing copy`, which copies workflows and TAQs and updates everything
else. `--prune`, `--allow-unresolved` and `--owner` work as described above.

A namespace without a slug, a role without a handle, and a module, chart or
page without one is found by its name when nothing else finds it. The plan
marks each of these, and the import is refused, naming them, until
`--name-matches update` or `--name-matches skip` says what happens to all of
them.

The target finds what it already has among the resources outside its
projects: a role, a template, a workflow and a TAQ by handle, an application
by name. A template's handle is unique across the instance, so a file whose
template has the handle of one a project holds is refused, and the reason
names it.

`human import instance` is the same command under its earlier name.

Over the API the same import is a session of three calls:

1. `POST /api/system/import/` with the file as `upload` opens the session and
   returns its `sessionID` and, for a bundle, the manifest.
2. `POST /api/system/import/{sessionID}/plan` returns the plan: `items` with
   the action for each resource and project, `refusals` when it cannot run,
   `leftovers`, and what a bundle of chosen resources `requires`. Nothing is
   written. A plan refused only for references nothing holds still lists its
   `items`. `leftoversCompared` is false for a bundle of chosen resources,
   and `leftoversComparedIn` names the namespaces it carries whole: only
   there is what this instance holds beyond the bundle compared, and only
   there can it prune. A bundle with no namespace carried whole cannot prune.
3. `POST /api/system/import/{sessionID}/apply` runs it and closes the session.

Plan and apply take `onExisting` (`update`, `skip` or `copy`), `prune` and
`allowUnresolved`. A plan item found by its name alone has `matchedByName`,
the `matched` resource here (its name, its namespace, when it was created and,
for a role, how many members it has) and a `ref`. Plan and apply take
`nameMatches`, a list of `ref=update` or `ref=skip`, in a JSON body; an apply
that leaves one unanswered is refused, naming it. A session belongs to whoever opened it and lasts an hour;
`DELETE /api/system/import/{sessionID}` closes it early.

An import over the API writes only what the person could have written by
hand, and is refused otherwise:

- a new namespace needs permission to create namespaces; one that is already
  there needs permission to update it, and to delete it for `prune`;
- a module, page or chart arriving without its namespace needs permission to
  update the namespace it lands in;
- a new workflow needs permission to create workflows; one that is already
  there needs permission to update it, and to manage its triggers when the
  import carries triggers for it. A workflow that runs as someone other than
  the person importing needs permission to impersonate that user;
- a new TAQ needs permission to create TAQs, and one that is already there
  permission to update it. A TAQ that runs as someone other than the person
  importing needs permission to impersonate that user;
- a new role, application or template needs permission to create one of its
  kind, and one that is already there permission to update it. An
  application that brings its own page also needs permission to manage that
  page's source;
- settings need permission to manage settings;
- permission rules need permission to grant, and may only be on resources the
  import itself carries;
- a project package needs permission to create projects, or to start a new
  version of the project it updates.

A project package names its LLM providers by handle. One without a handle is
found by its name, when exactly one provider outside projects has it, and is
asked about like any other match by name: its ref is `llmProvider:<ref>`, the
ref the package gives it. `llmProviders`, a list of `<ref>=<handle or ID>`,
names a provider of this instance to stand in for one the package names.

Plan and apply take `diff`. With it, each `update` item carries `changes`:
every field the import changes, as `field`, its value `here` and as the
import writes it (`file`); a module's fields are listed by name, such as
`fields.title.label`. A plan tries the import and rolls it back to find them,
which needs a database that can undo a write; on SQLite a plan with `diff` is
refused.

### Moving a release between instances

One instance can give another a release without the file passing through
anyone's hands, for example from staging to production:

1. On staging, `POST /api/system/export/link` writes an export as the
   caller and returns its `url`, valid for 15 minutes and good for one
   download. Without `select` it is the whole instance, as `human export
instance` writes it; with `select`, `depth` and `without` (in a JSON body)
   it is what the namespace bundle export would write. `select` also takes
   `project:<handle>`: that project's live version travels as its package,
   as in a whole-instance export, and arrives as a draft. A whole instance needs
   permission to read everything it holds, and the refusal names what the
   caller may not read; permission rules and settings are left out for a
   caller who may not read them.
2. On production, `POST /api/system/import/fetch` with that `url` fetches the
   export and opens an import session on it, as an upload does. Plan it, with
   `diff` to see what changes, and apply it.

Production fetches only from a host its `promotion.fetch-hosts` setting
names, as `staging.example.com` or `host:port`, over https. A host written
with `http://`, such as `http://localhost:1443`, may also be fetched over
plain http. While the setting is empty nothing is fetched. A fetch follows no
redirect, and an export over 1 GiB is refused. The link itself is the only
credential: whoever holds it can download the export once, so it is passed
only to the instance meant to import it.

### Exporting one thing

A release is often one module or one page, not the whole instance. On the
server, name a namespace, module, page, chart, workflow, TAQ, role,
application or template that lives outside a project, and export it as a
bundle:

```sh
human export module crm/deal -o deal.zip               # with what it refers to
human export module crm/deal --alone -o deal.zip       # just the module
human export module crm/deal --everything -o crm.zip   # its whole namespace
human export namespace crm -o crm/                     # the namespace and what it is connected to
human export namespace crm --alone -o crm.zip          # just the namespace
human export workflow notify_owner -o notify.zip
human export taq notify_owner -o notify.zip
human export role sales -o sales.zip
human export application "Sales desk" -o desk.zip
human export template invoice -o invoice.zip
```

A module, page or chart is named by its namespace's short name, a slash and
its own handle; a page without a handle by its ID. A TAQ, a role and a
template are named by their handle, an application by its name. A built-in
role cannot be exported.

The console has the same export. **Export** is in the menu of each TAQ on
**TAQ Automations**, and in the menu of each role, application and template
under **Admin**, as well as on their own screens. Each of those lists also
has **Import**, which opens the same import as **Namespaces**. A TAQ, role,
application or template that belongs to a project has no **Export**: it
travels in the project's package.

How much comes along is the **depth**. The three choices mean the same for
every kind:

- **With what it refers to**, the default. The resource, the parts that cannot
  exist without it, and everything it refers to, followed until nothing new is
  found. A module brings its fields, the modules its record fields point at
  and its record pages. A page brings its layouts and child pages, and the
  modules and charts its blocks show. A chart brings the modules it reports
  on. A workflow brings its triggers and the modules and namespaces its steps
  name. A namespace brings everything in it and the workflows that work on it.
  A TAQ brings its triggers and the namespaces, modules and workflows its
  steps and triggers name. An application brings the namespace and modules
  its page reads. A template brings the header and footer templates it is
  laid out with. A role brings its permission rules on what the bundle holds,
  and nothing else.
- **`--alone`**. The resource and the parts that cannot exist without it,
  nothing else. What it refers to stays behind, and the target has to hold it
  already. A module alone still has its fields, a page its layouts and the
  pages under it, a TAQ its triggers. A namespace alone is just the
  namespace: its name and settings, with nothing inside it.
- **`--everything`**. The whole namespace the resource is in, and what that
  is connected to. For a namespace this is the same as the default. A
  workflow, TAQ, role, application or template is in no namespace, so for
  them it is the same as the default too.

A namespace with everything in it but without the workflows that run on it,
the middle choice, is **The namespace and everything in it** in the console's
**Export**. On the command line, take the default and leave the workflows out
with `--without workflow:<handle>`.

References are followed one way: a module brings what it points at, not
everything that points at it. `--without module:crm/account` leaves something
out even when it is referred to; it becomes something the target has to hold.

The command lists, and `manifest.json` records under `resources/selection.yaml`:

- `holds`: what the bundle carries;
- `requires`: what it refers to and does not carry. The target has to hold
  these under the same handles, and the import is refused when it does not;
- `usedBy`: what on the source uses these resources and was left out, such as
  a page that lists the module's records. Export those too if they changed.

Permissions and translations of what the bundle holds come with it. Records
do not, and neither does what the list under
[Exporting a whole instance](#exporting-a-whole-instance) says never leaves
the source.

When a TAQ step holds an ID that cannot be written as a handle or a name, the
bundle keeps the ID, and the console's **Export** shows a warning naming
each one. Another instance refuses such a TAQ unless it has a resource with
that ID.

`human import deal.zip --check`, then without `--check`, loads it on
the target. Only what the bundle holds is created or updated; everything else
in the namespace stays as it is.

A namespace exported **whole** is the exception: one chosen as
`namespace:<slug>` at any depth but `--alone`, or the namespace of anything
exported with `--everything`, as long as `--without` leaves nothing inside it
out. The bundle carries everything that namespace holds, so the import lists
what the target holds there beyond it, as for a whole instance, and
`--prune` removes it. A namespace the bundle carries only because something
refers to it is not compared, and a bundle with no namespace exported whole
refuses `--prune`. The command lists the namespaces exported whole, and
`manifest.json` names them under `whole`.

`human export project helpdesk -o helpdesk.zip` writes the live version of
one project as its package, as an instance export carries it; the target
installs it as a draft. A namespace that belongs to a project is not exported
on its own: the refusal names the project to export instead.

Over the API, `GET /api/compose/namespace/export/bundle.zip` returns the same
`.zip`. `select` names what to export, as `module:crm/deal`, `namespace:crm`,
`workflow:notify_owner`, `taq:notify_owner`, `role:sales`,
`application:Sales desk` or `template:invoice`, and may be repeated. `depth`
is `bare` (what `--alone` exports), `alone` (for a namespace, everything in it
without what it is connected to; for any other kind the same as `bare`),
`related` (the default) or `everything`. `without` is written as `select` is. The file is named after what was chosen.
`GET /api/compose/namespace/export/bundle` takes the same parameters and lists
what the file would hold, without writing it. Both need
permission to export each namespace a resource comes from and to read each
workflow, TAQ, role, application and template; the file carries permissions
only for someone who may grant them. The listing also has `unportable`: the
IDs a TAQ holds that could not be written by handle or name.

## How people use an app

An end user never sees modules or the page builder. They open the app from the
menu or from **Namespaces**, move between its pages in the sidebar, and work
with records:

- In a **Record list** they search, filter and sort records, open one, and,
  where the page allows it, select several to edit or delete together, import
  records from a file, or export them.
- On a **record page** they view a record, switch to editing it, and save.
  Links to related records open those records.
- Buttons in **Automation** blocks and on record lists run TAQs on the records
  in front of them.

What each person can see and change, down to single fields, is decided by their
roles. The [compose permissions reference](/reference/permissions/compose) lists
every operation on namespaces, modules, records, pages and charts.

<Screenshot name="record-list" alt="A list page of deals, as people using the app see it" />

<Screenshot name="record-page" alt="A deal's record page, with a related list of the company's other deals" />

## Where to go next

- [Automation (TAQ)](./automation): act on records when they change.
- [Agents](./agents): let an agent read and update records for people.
- [Core concepts](/get-started/concepts): the vocabulary in one page.
