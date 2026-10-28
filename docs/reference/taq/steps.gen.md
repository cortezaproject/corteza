---
title: TAQ steps
description: Every step a TAQ can run, with the inputs it takes and the values it returns.
outline: [2, 3]
---

<!-- This file is auto-generated from the TAQ construct catalog (server/tests/automation/docs_catalog_test.go). -->

# TAQ steps

Steps do the work of a [TAQ](/platform/automation); branches and loops decide
which steps run and how often. These are the steps the builder offers on every
server, grouped as in the step picker. **Inputs** are what you set on the step;
**Outputs** are the values later steps can use. What starts a TAQ is in
[TAQ triggers](./triggers).

Steps marked **Needs Corredor** are listed on every server but can only be
added where Corredor is turned on. Operations that come from a connection
depend on the connections configured on your instance and are not listed here.

## Agents

### Prompt Agent {#agentPrompt}

<div class="env-meta">

`agentPrompt`

</div>

Send a prompt to an agent.

**Inputs**

| Input | Type | Required |
| --- | --- | --- |
| Agent | `ID` | Yes |
| Input | `String` | Yes |

**Outputs**

| Output | Type |
| --- | --- |
| `output` | `String` |
| `conversationID` | `ID` |

### Continue Conversation {#agentContinue}

<div class="env-meta">

`agentContinue`

</div>

Continue an existing agent conversation.

**Inputs**

| Input | Type | Required |
| --- | --- | --- |
| Conversation ID | `ID` | Yes |
| Input | `String` | Yes |

**Outputs**

| Output | Type |
| --- | --- |
| `output` | `String` |
| `conversationID` | `ID` |

## Attachments

### Create Attachment from Step {#attachmentCreateFromStep}

<div class="env-meta">

`attachmentCreateFromStep`

</div>

Turn an earlier step's content into an attachment.

**Inputs**

| Input | Type | Required |
| --- | --- | --- |
| Content | `String`, `Reader`, `Bytes` | Yes |
| Name | `String` | |

**Outputs**

| Output | Type |
| --- | --- |
| `attachment` | `Attachment` |

### Create Attachment from Upload {#attachmentCreate}

<div class="env-meta">

`attachmentCreate`

</div>

Upload a file and output it as an attachment.

**Inputs**

| Input | Type | Required |
| --- | --- | --- |
| File | `String` | Yes |

**Outputs**

| Output | Type |
| --- | --- |
| `attachment` | `Attachment` |

### Find Attachment {#attachmentLookup}

<div class="env-meta">

`attachmentLookup`

</div>

Find the attachment on a record's file field.

**Inputs**

| Input | Type | Required |
| --- | --- | --- |
| Namespace | `ID`, `ComposeNamespace` | Yes |
| Module | `ID`, `ComposeModule` | Yes |
| Record | `ID`, `ComposeRecord` | Yes |
| Field | `String` | Yes |

**Outputs**

| Output | Type |
| --- | --- |
| `attachment` | `Attachment` |

## Branches

### First Match {#first-match}

Takes the first path whose condition is true.

Each path out of the branch carries its own condition, an [expression](/reference/expressions/) that decides whether the path is taken.

### All Matches {#all-matches}

Takes every path whose condition is true.

Each path out of the branch carries its own condition, an [expression](/reference/expressions/) that decides whether the path is taken.

## Corredor

### Run Corredor script {#corredorExec}

<div class="env-meta">

`corredorExec` · Needs Corredor (`CORREDOR_ENABLED`)

</div>

Run a manual Corredor server script and return what it returns.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Script | `String` | Yes | Name of the server script to run, e.g. /server-scripts/hello.js:default. |
| Arguments | `Vars` | | Values the script receives as its arguments. |

**Outputs**

| Output | Type |
| --- | --- |
| `results` | `Vars` |

## Email

### Send Email {#ngEmailSend}

<div class="env-meta">

`ngEmailSend`

</div>

Send and configure an email message. Combines functionality of Message, Setting properties, and Sending.

**Inputs**

| Input | Type |
| --- | --- |
| To | `String` |
| CC | `String` |
| BCC | `String` |
| Reply-To | `String` |
| From | `String` |
| Subject | `String` |
| Custom Headers (KVV) | `KVV` |
| Body | `String` |
| Attach Files | `String`, `Attachment` |
| Attachment Content | `Reader`, `String` |
| Attachment Name | `String` |

### Send Email from Template {#ngEmailSendFromTemplate}

<div class="env-meta">

`ngEmailSendFromTemplate`

</div>

Send an email whose body is a rendered template — pick a template to render here with variables, or drag in a rendered result from an earlier step.

**Inputs**

| Input | Type | Description |
| --- | --- | --- |
| Template | `ID`, `Handle`, `RenderedDocument` | Pick a template, or drag in a rendered result from an earlier step. |
| Variables | `Vars`, `Any` | |
| To | `String` | |
| CC | `String` | |
| BCC | `String` | |
| Reply-To | `String` | |
| From | `String` | |
| Subject | `String` | |
| Attachment Content | `Reader`, `String` | |
| Attachment Name | `String` | |
| Attach Files | `String`, `Attachment` | |

## Loops

### Count {#loopSequence}

<div class="env-meta">

`loopSequence` · Loop

</div>

Iterate from first to last by step.

**Inputs**

| Input | Type | Required |
| --- | --- | --- |
| First | `Integer` | |
| Last | `Integer` | Yes |
| Step | `Integer` | |

**Outputs**

| Output | Type |
| --- | --- |
| `counter` | `Integer` |
| `isFirst` | `Boolean` |
| `isLast` | `Boolean` |

### Each Record {#composeRecordsEach}

<div class="env-meta">

`composeRecordsEach` · Loop

</div>

Iterate over records matching a query.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Namespace | `ID`, `Handle`, `ComposeNamespace` | Yes | |
| Module | `ID`, `Handle`, `ComposeModule` | Yes | Records are fetched from the specified module. |
| Query | `String` | | Optional filter string to match records. |
| Sort | `String` | | Sort expression (e.g. "createdAt DESC"). |
| Limit | `Integer` | | Maximum number of records to iterate. |

**Outputs**

| Output | Type |
| --- | --- |
| `record` | `ComposeRecord` |
| `index` | `Integer` |
| `total` | `Integer` |

### While {#loopDo}

<div class="env-meta">

`loopDo` · Loop

</div>

Iterate while condition is true.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| While | `String` | Yes | Boolean expression evaluated each iteration |

## Notifications

### Send Notification {#notificationSend}

<div class="env-meta">

`notificationSend`

</div>

Sends a simple notification with title and description to a user.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Recipient | `ID`, `Handle`, `String` | Yes | User to send the notification to. Can be an ID, handle, or email address. |
| Title | `String` | Yes | |
| Description | `String` | | |

### Send Record Notification {#notificationSendRecord}

<div class="env-meta">

`notificationSendRecord`

</div>

Sends a notification that links to a specific record.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Recipient | `ID`, `Handle`, `String` | Yes | User to send the notification to. Can be an ID, handle, or email address. |
| Title | `String` | Yes | |
| Description | `String` | | |
| Namespace | `ID`, `Handle`, `ComposeNamespace` | Yes | |
| Module | `ID`, `Handle`, `ComposeModule` | Yes | |
| Record | `ID`, `ComposeRecord` | | |
| Open Mode | `String` | | Options: Same Tab, New Tab, Modal. |
| Edit | `Boolean` | | |

## Records

### Attach File to Record {#composeRecordsAttachFile}

<div class="env-meta">

`composeRecordsAttachFile`

</div>

Put an attachment onto a record's file field.

**Inputs**

| Input | Type | Required |
| --- | --- | --- |
| Namespace | `ID`, `Handle`, `ComposeNamespace` | Yes |
| Module | `ID`, `Handle`, `ComposeModule` | Yes |
| Record | `ID`, `ComposeRecord` | Yes |
| Field | `String` | Yes |
| Attachment | `ID`, `Attachment` | Yes |

**Outputs**

| Output | Type |
| --- | --- |
| `record` | `ComposeRecord` |

### Clone Record {#composeRecordsClone}

<div class="env-meta">

`composeRecordsClone`

</div>

Creates a copy of an existing record.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Namespace | `ID`, `Handle`, `ComposeNamespace` | Yes | |
| Module | `ID`, `Handle`, `ComposeModule` | Yes | Even with unique record ID across all modules, module needs to be known before doing any record operations. Mainly because records of different modules can be located in different stores. |
| Record | `ID`, `ComposeRecord` | Yes | |
| Override Values | `KV`, `KVV`, `Any` | | |

**Outputs**

| Output | Type |
| --- | --- |
| `record` | `ComposeRecord` |

### Create Record {#composeRecordsCreate}

<div class="env-meta">

`composeRecordsCreate`

</div>

Add new record to module.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Namespace | `ID`, `Handle`, `ComposeNamespace` | Yes | |
| Module | `ID`, `Handle`, `ComposeModule` | Yes | Even with unique record ID across all modules, module needs to be known before doing any record operations. Mainly because records of different modules can be located in different stores. |
| Values | `KV`, `KVV`, `Any` | Yes | |

**Outputs**

| Output | Type |
| --- | --- |
| `record` | `ComposeRecord` |

### Delete Record {#composeRecordsDelete}

<div class="env-meta">

`composeRecordsDelete`

</div>

Delete a record by ID.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Namespace | `ID`, `Handle`, `ComposeNamespace` | | |
| Module | `ID`, `Handle`, `ComposeModule` | | Even with unique record ID across all modules, module needs to be known before doing any record operations. Mainly because records of different modules can be located in different stores. |
| Record | `ID`, `ComposeRecord` | Yes | |

### Find Newest Record {#composeRecordsLast}

<div class="env-meta">

`composeRecordsLast`

</div>

Find the newest record in a module.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Namespace | `ID`, `Handle`, `ComposeNamespace` | Yes | |
| Module | `ID`, `Handle`, `ComposeModule` | Yes | Even with unique record ID across all modules, module needs to be known before doing any record operations. Mainly because records of different modules can be located in different stores. |

**Outputs**

| Output | Type |
| --- | --- |
| `record` | `ComposeRecord` |

### Find Oldest Record {#composeRecordsFirst}

<div class="env-meta">

`composeRecordsFirst`

</div>

Find the oldest record in a module.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Namespace | `ID`, `Handle`, `ComposeNamespace` | Yes | |
| Module | `ID`, `Handle`, `ComposeModule` | Yes | Even with unique record ID across all modules, module needs to be known before doing any record operations. Mainly because records of different modules can be located in different stores. |

**Outputs**

| Output | Type |
| --- | --- |
| `record` | `ComposeRecord` |

### Find Record {#composeRecordsLookup}

<div class="env-meta">

`composeRecordsLookup`

</div>

Lookup record by ID.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Namespace | `ID`, `Handle`, `ComposeNamespace` | Yes | |
| Module | `ID`, `Handle`, `ComposeModule` | Yes | Even with unique record ID across all modules, module needs to be known before doing any record operations. Mainly because records of different modules can be located in different stores. |
| Record | `ID`, `ComposeRecord` | Yes | |

**Outputs**

| Output | Type |
| --- | --- |
| `record` | `ComposeRecord` |

### Update Record {#composeRecordsUpdate}

<div class="env-meta">

`composeRecordsUpdate`

</div>

Update an existing record.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Namespace | `ID`, `Handle`, `ComposeNamespace` | Yes | |
| Module | `ID`, `Handle`, `ComposeModule` | Yes | Even with unique record ID across all modules, module needs to be known before doing any record operations. Mainly because records of different modules can be located in different stores. |
| Record | `ID`, `ComposeRecord` | Yes | |
| Values | `KV`, `KVV`, `Any` | Yes | |

**Outputs**

| Output | Type |
| --- | --- |
| `record` | `ComposeRecord` |

## Script

### Run script {#scriptRun}

<div class="env-meta">

`scriptRun`

</div>

Run JavaScript in the server. The source defines async function exec(args, ctx): args holds the Arguments, what exec returns is the step's result, and every ctx.log.info/warn/error line is in its logs. The helpers on ctx return promises to await: ctx.Compose.findRecords(module, query?, { limit, sort }), findRecordByID(module, recordID), saveRecord(record) and deleteRecord(record), with records as plain objects ({ recordID, module, values: { field: value } }), and ctx.System.notify(user, { title, description, link }) for a user's ID, handle or email. In a project, modules are named by handle and only the project's own namespace is reachable; outside one, each call names its namespace: { namespace: 'crm' }. There is no require, network, file system or timers. The run stops at its timeout (5 seconds unless set, at most 30); its memory is not limited.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Script | `String` | Yes | JavaScript defining async function exec(args, ctx) { … }. |
| Arguments | `Vars` | | Values the script receives as args; a record arrives as { recordID, module, values }. |
| Timeout (seconds) | `Integer` | | Seconds the script may run, 5 when not set, at most 30. |

**Outputs**

| Output | Type | Description |
| --- | --- | --- |
| `result` | `Any` | What exec returned. |
| `logs` | `Array` | The lines the script logged with ctx.log. |

## Templates

### Find Template {#templatesLookup}

<div class="env-meta">

`templatesLookup`

</div>

Look up a template by ID or handle.

**Inputs**

| Input | Type | Required |
| --- | --- | --- |
| Template | `ID`, `Handle`, `Template` | Yes |

**Outputs**

| Output | Type |
| --- | --- |
| `template` | `Template` |

### Render Template {#templatesRender}

<div class="env-meta">

`templatesRender`

</div>

Render a template with given variables.

**Inputs**

| Input | Type | Required |
| --- | --- | --- |
| Template | `ID`, `Handle`, `Template` | Yes |
| Document Name | `String` | |
| Document Type | `String` | |
| Variables | `Vars`, `Any` | |
| Options | `RenderOptions`, `String`, `Any` | |

**Outputs**

| Output | Type |
| --- | --- |
| `content` | `String` |
| `document` | `RenderedDocument` |
| `variables` | `Vars` |
| `template` | `Template` |

## Users

### Create User {#usersCreate}

<div class="env-meta">

`usersCreate`

</div>

Create a new user account.

**Inputs**

| Input | Type | Required |
| --- | --- | --- |
| Email | `String` | Yes |
| Name | `String` | |
| Handle | `String` | |
| Username | `String` | |

**Outputs**

| Output | Type |
| --- | --- |
| `user` | `User` |

### Delete User {#usersDelete}

<div class="env-meta">

`usersDelete`

</div>

Delete a user account.

**Inputs**

| Input | Type | Required |
| --- | --- | --- |
| User | `ID`, `Handle`, `String`, `User` | Yes |

### Suspend User {#usersSuspend}

<div class="env-meta">

`usersSuspend`

</div>

Suspend a user account.

**Inputs**

| Input | Type | Required |
| --- | --- | --- |
| User | `ID`, `Handle`, `String`, `User` | Yes |

### Update User {#usersUpdate}

<div class="env-meta">

`usersUpdate`

</div>

Update an existing user account.

**Inputs**

| Input | Type | Required |
| --- | --- | --- |
| User | `ID`, `Handle`, `String`, `User` | Yes |
| Email | `String` | |
| Name | `String` | |
| Handle | `String` | |
| Username | `String` | |

**Outputs**

| Output | Type |
| --- | --- |
| `user` | `User` |

## Workflows

### Run Workflow {#workflowExec}

<div class="env-meta">

`workflowExec`

</div>

Run a workflow and return its results.

**Inputs**

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Workflow | `ID`, `Handle` | Yes | Workflow to run, referenced by ID or handle. |
| Input | `Vars`, `Any` | | Scope passed to the workflow as its input. |

**Outputs**

| Output | Type |
| --- | --- |
| `results` | `Vars` |
