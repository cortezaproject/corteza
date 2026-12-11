---
title: Automation (TAQ)
description: What a TAQ is, the triggers that start it, the steps, branches and loops it is built from, and how it runs.
---

<script setup>
import TaqFlow from '../.vitepress/theme/components/diagrams/TaqFlow.vue'
</script>

# Automation (TAQ)

Automations in @Human are **TAQs**, short for **Trigger Action Query**. A TAQ is
a flow drawn on a canvas: one or more **triggers** start it, **steps** do the
work, and **branches** and **loops** decide which steps run and how often. You
build TAQs in the **Automation (TAQ)** application.

<TaqFlow />

## Anatomy of a TAQ

A TAQ has a **TAQ Name**, a **Description**, optional **Labels** for grouping,
and a **Run as** user (see [Who a TAQ runs as](#who-a-taq-runs-as)). The rest is
its flow.

<Screenshot name="taq-builder" alt="The TAQ builder: a record trigger, a First Match branch and a notification step, with the branch condition open" />

The builder lays the flow out automatically: you never position nodes by hand,
the shape follows from how the steps connect. Every connection carries a **+**
to insert a step at that point, and any node can be replaced by another of the
same sort. Selecting a node opens its configuration beside the canvas.

## Triggers

A trigger says what starts the TAQ. A TAQ can have several; any one of them
starts it.

| Trigger                                                                | Starts the TAQ when                                                                               |
| ---------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| Record events: Before/After Record Create, Update, Delete and Undelete | A record in a chosen module changes. _Before_ runs ahead of the change, _After_ once it is saved. |
| User events: Before/After User Create, Update, Delete and Suspend      | A user account changes.                                                                           |
| **Manual**                                                             | A person presses a button on a page, or someone runs it from the builder.                         |
| **Interval**                                                           | A schedule comes round. Pick a preset from **Every 30 minutes** to **Yearly**.                    |
| **Timestamp**                                                          | A chosen date and time is reached.                                                                |
| **Agent Invoked**                                                      | An agent that has been given this TAQ decides to run it.                                          |
| **Before Chatbot Step**, **After Chatbot Step**                        | A chatbot is about to run, or has finished, a step of its journey.                                |

A record trigger is narrowed to a namespace and a module, and can be narrowed
to a single record. A **Manual** trigger started from a page receives the
record, module, namespace and page it was started from and, from a record list,
the selected records and the list's current filter.

An **Agent Invoked** trigger can declare an input schema: named parameters, each
a string, number or boolean, that the agent must supply. They become values
later steps can use.

If a configured [connection](./administration#connections-and-data-sources)
defines webhooks, its events appear as triggers too.

## Steps

Steps are the actions. The step picker groups them:

| Group             | Steps                                                                                                                    |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------ |
| **Records**       | Find Record, Find Oldest Record, Find Newest Record, Create Record, Update Record, Clone Record, Delete Record           |
| **Users**         | Create User, Update User, Suspend User, Delete User                                                                      |
| **Notifications** | Send Notification, Send Record Notification (see [notifications](./home#notifications))                                  |
| **Agents**        | Prompt Agent, Continue Conversation                                                                                      |
| **Loops**         | Each Record, Count, While                                                                                                |
| **Branches**      | First Match, All Matches                                                                                                 |
| **Workflows**     | Run Workflow                                                                                                             |
| **Script**        | Run script; Run Corredor script, available only when [`CORREDOR_ENABLED`](/reference/environment#CORREDOR_ENABLED) is on |

A configured [connection](./administration#connections-and-data-sources) adds
its own operations as steps, grouped under the connection's name.

**Prompt Agent** sends a prompt to an agent and hands its answer, and the
conversation it started, to the next step. **Continue Conversation** sends a
follow-up into that same conversation. The agent does not need system
invocation for this: it runs as the TAQ does. See [Agents](./agents).

## Branches

A branch splits the flow into paths, each with a condition. Its **Branching
Mode** is one of two:

- **First Match** takes the first path whose condition is true.
- **All Matches** takes every path whose condition is true.

Paths are ordered and can be reordered. A condition compares a value with
**equals**, **not equals**, **less than**, **less or equal**, **greater than**,
**greater or equal**, **is empty** or **is not empty**, and conditions can be
combined into groups where all or any must match. A path with no condition is
the default.

## Loops

A loop repeats the steps in its body:

- **Each Record** runs once per record matching a filter in a module, with
  optional sort and limit. Each pass gets the record, its index and the total.
- **Count** runs from a first to a last number in steps.
- **While** runs as long as its condition, an
  [expression](/reference/expressions/), is true.

## Passing values between steps

Any step argument can be typed in, or bound to a value produced earlier in the
flow. Binding opens the **Step Results** panel, which lists what is available
at that point:

- **Invoker**, the user who triggered the TAQ, and **Runner**, the user it runs
  as.
- What the trigger carries. A record trigger, for example, provides the
  **Record**, the **OldRecord** (its values before the change), the **Module**
  and the **Namespace**.
- The outputs of each earlier step, such as the record a **Create Record** step
  made or the answer from **Prompt Agent**.

Records expand into their fields, so a step can use a single value from a
record found three steps earlier.

## Who a TAQ runs as

Every step runs with someone's permissions. By default a TAQ runs as whoever
triggered it, which the **Run as** setting shows as **Default (invoker)**. Set
**Run as** to a specific user, typically a service account, to run it with that
user's permissions instead. Either way, a TAQ can never do more than the user
it runs as is allowed to.

Some triggers have nobody behind them: **Interval**, **Timestamp**, and a
connection's events, whether @Human polls for them or the provider calls a
webhook. A TAQ with one of these triggers enabled must have **Run as** set to a
user. Until it has, the builder lists the problem, the TAQ does not fire, and a
run the system starts for it is refused with a message saying a **Run as** user
must be set.

A TAQ or workflow left on **Default (invoker)** runs with the permissions of
whoever triggers it, including an administrator who changes a record it
watches. Whoever may build automations in a namespace or project therefore
decides what runs with other people's permissions: give that right only to
people you would trust with them.

## Enabling and running

A TAQ runs only while it is **Enabled**. A disabled TAQ does not fire on its
triggers and refuses to be started by hand. A TAQ with no trigger, or with
unresolved problems in its configuration, does not fire on events either.

From the builder you can **Run** a TAQ on the spot. If there are unsaved
changes you are asked to save first. If the trigger expects input, such as a
record, you supply it before the run starts.

## The execution trace

A run started from the builder is traced on the canvas: it shows whether the
run completed or failed and how long it took. Nodes that ran are highlighted, along with the paths
taken, and selecting a node shows its **Input**, **Scope** and **Output** for
that run, including any error.

@Human has no screen that lists past executions. The trace is available for runs
started from the builder.

## Permissions

TAQs have their own permissions: who may read, update, delete, run and grant
permissions on each one, or on all of them. The
[automation permissions reference](/reference/permissions/automation) lists
them.

## Moving TAQs to another instance

A TAQ that lives outside a project can be carried from one instance to
another as a file. A project's TAQs travel with it, as a
[project package](./projects.md#packages), and have no **Export**.

1. On the source instance, open **TAQ Automations** and choose **Export** in
   the menu of a TAQ. **Only this TAQ** takes the TAQ with its triggers;
   **With what it needs**, the default, also takes the namespaces, modules
   and workflows its steps and triggers name. Agents, connections and the
   user it runs as are listed as what the target must already have.
   Credentials written into its steps, such as the token of an HTTP request,
   stay behind.
2. On the target instance, open **TAQ Automations**, choose **Import** and
   pick the file. **Update it** replaces a TAQ with the same handle,
   keeping the credentials it has; **Add a copy** adds it next to that one,
   with a handle ending in `_copy`.
3. Choose **Import**. A TAQ imported in the console or over the API fires at
   once; one imported with `human import` fires after the server restarts.

On the server, `human export taq <handle>` writes the same file. See
[Moving a namespace to another instance](./namespaces.md#exporting-one-thing)
for the depths, what never leaves the source, and the permissions an import
needs.

## Workflows

@Human also contains a separate designer, **Workflows**. It is switched off on
new instances, and these docs cover TAQs.

### Moving workflows to another instance

Workflows that live outside a project can be carried from one instance to
another as a file. A project's workflows travel with it, as a
[project package](./projects.md#packages), and the export refuses them.

1. On the source instance, open **Workflows** and choose **Export**, or
   **Export** on one workflow. The dialog lists what the file will hold: the
   workflows with their triggers and, **with what it needs**, the modules and
   namespaces their steps name. Untick what the target already has, then
   choose **Export**. You get a `.zip` bundle. Modules and namespaces are
   written by handle, so the file means the same on another instance.
   Credentials written into the steps, such as the token of an HTTP request,
   stay behind.
2. On the target instance, open **Workflows**, choose **Import** and pick the
   file. Nothing is written yet: the dialog lists each resource in the file
   and what the import does with it.
3. Under **When something is already here**, choose **Update it**, **Leave
   it** or **Add a copy**. The choice holds for the whole file. An update
   replaces a workflow's steps and its triggers with the file's, keeping the
   credentials its steps have here. A copy gets a handle ending in `_copy`
   and no credentials.
4. When a step or trigger names a module, namespace or user that neither the
   file nor this instance holds, create it on the target and pick the file
   again, or tick **Import anyway and keep these references as they are**.
5. Choose **Import**.

Importing needs permission to create workflows; updating one needs permission
to update it and to manage its triggers. A workflow that runs as someone
other than you also needs permission to impersonate that user. A JSON file exported by an earlier
version still imports, as new workflows only.

On the server, `human import` reads the same file. It updates workflows that
are already there; `--on-existing copy` imports them as copies instead.
Workflows imported this way fire after the server restarts; those imported in
the console or over the API fire at once.

## Where to go next

- [Agents](./agents): let an agent start TAQs, or prompt one from a TAQ.
- [Chatbots](./chatbots): run a TAQ before or after a chatbot step.
- [Namespaces and data](./namespaces): the records most TAQs act on.
