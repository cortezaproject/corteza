---
name: site_promotion
description: Moving a release from one @Human instance to another, such as staging to production — which instance each step runs on, how the export link travels, what to ask the person before applying, and why promoted projects wait for their gates.
triggers:
  - system_export_link
  - system_import_fetch
  - system_import_plan
  - system_import_apply
  - system_import_prune
  - system_import_discard
  - system_project_publish
---

# Site promotion

A promotion takes what one instance holds — its namespaces, workflows, TAQs,
roles, applications, templates, settings and projects — to another. Call them
the **source** (often staging) and the **target** (often production). Each
instance serves these tools on its own `/api/mcp/site-promotion`, and every
step below runs on one of the two, through that instance's own connection. A
session connected to only one of them can do only its half: say so, and ask the
person to connect the other.

## The order

1. **Source: `system_export_link`.** Without `select` it exports the whole
   instance; with `select` (e.g. `["namespace:crm"]`) only what is chosen and,
   by default, what that refers to. `project:<handle>` chooses a project: its
   live version travels as its package and arrives as a draft, as in a
   whole-instance release, beside anything else chosen. It returns a `url` good for one download
   within 15 minutes, and what the export holds. The link is a credential:
   pass it only to the target's `system_import_fetch`, never into chat output
   the person did not ask for.
2. **Target: `system_import_fetch`** with that `url`. It opens an import
   session and writes nothing else. A refusal naming the host means the
   target's `promotion.fetch-hosts` setting does not list the source; adding it
   is an administrator's decision, not yours. A link already fetched, or
   expired, is refused: make a new one on the source.
3. **Target: `system_import_plan`** — the comparison. Show the person:
   - `counts`, and what is `created` and `changed` (each field, `here` and
     `file`); `unchanged` updates are only counted.
   - `nameMatches`: resources this instance found by their name alone. Nothing
     tells they are the same, so each needs the person's answer: `update`
     brings it in line with the release, `skip` leaves it.
   - `refusals`, with what each needs. A release refused for references
     nothing holds still lists every line, so show what it would do beside
     the refusal. An LLM provider without a handle found
     here by name appears as `llmProvider:<ref>` and is answered the same way;
     one the target lacks gets a stand-in through `llmProviders`
     (`system_llm_provider_lookup` lists the target's providers).
   - `projects`: each arrives as a draft, a new project or the next draft
     version of the one with its handle. A project that already has an open
     draft, or was never published here, is refused until that is settled.
   - `leftovers`: what the target holds beyond the release. Apply keeps them.
     A release made with `select` is compared for them only in the namespaces
     it carries whole (`namespace:<slug>` at any depth but bare, or anything at
     `everything`, with nothing in it left out by `without`).
     `leftoversNotCompared` names what was not compared, and the person then
     hears that what the target holds there is unknown, never that there is
     nothing. Only a whole-instance release, or a namespace carried whole,
     finds leftovers and can prune, and a namespace only where it is whole.
     Plan again with the answers until `refusals` is empty.
4. **Target: `system_import_apply`** with the same answers, once the person
   agreed. Everything is checked first; nothing is written if anything refuses.
   `system_import_prune` applies and also removes the leftovers — only when the
   person asked for the target to match the release exactly, after seeing them,
   since a removed module field takes its values in every record with it.
5. **Target: `system_project_publish`** for each installed draft, once the
   person says so. It is refused until every approval gate of the draft is
   signed, and a promoted draft arrives with none signed: its sign-offs belong
   to the source. People sign gates in the console; the refusal names each open
   gate and who signs it. Tell the person, and publish after they confirm the
   gates are signed.

`system_import_discard` closes a session the person decided against. A session
lasts an hour.

## Answers are the person's

Every answer the plan asks for — a match by name, a stand-in provider,
`allowUnresolved`, `onExisting`, pruning, publishing — changes what the target
holds. Ask, with what the plan showed, and pass exactly what the person chose.
Do not answer `update` for every match because it makes the refusal go away.

## Rights

Nothing here bypasses permissions. The source exports only what the caller
may read; a whole-instance link is refused naming what they may not. The target
writes only what the caller could write by hand, and refuses the rest by name.
A refusal for missing rights is the person's to resolve with an administrator.

## When things do not line up

- The second round of a promotion refuses projects that still have a draft
  from the first: publish (step 5) or discard those drafts on the target first.
- A plan on a database that cannot undo a trial import refuses `diff`; plan
  with `diff` false there and compare by the lines alone.
- A reference neither the release nor the target holds is refused; the person
  may choose `allowUnresolved`, which imports it pointing at nothing.
