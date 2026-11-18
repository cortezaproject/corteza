---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/js/src/cast.ts
  - lib/js/src/guards.ts
touched-by:
  - lib/vue
  - client/web/unify
tests:
  - lib/js/src/system/events.test.ts
---

# System resource classes

## Intention

Client-side model layer for the system subsystem: one class per resource
(`User`, `Role`, `UserGroup`, `Application`, `AuthClient`, `Template`,
`Reminder`, `DalConnection`, `Connection`, `Notification`, `Sink`,
`LlmProvider`, `Agent`, `Chatbot`/session types, `Project`/`ProjectMember`/
`ProjectAiSystem`, …) plus system event constructors (`events.ts`) for the
eventbus.

## Contract (what apps may rely on)

- Every class constructs from a partial/raw API payload via `Apply`: IDs cast to strings (`NoID = '0'`), timestamps to `Date`, and unknown keys ignored — apps can pass API responses straight to constructors.
- `User.meta` carries UI-relevant preferences (preferredLanguage, avatar fields, theme, security policy, `mentionEmailsOff`) — the shape is shared with the auth/profile screens.
- A `Notification` keeps its config's `chat` part (`roomID`, `messageID`, `seq`) as `chat`, beside the kind's own config: a Messaging mention's bell is a `simple` notification with it.
- A `record` `Notification`'s config may carry `pageID` (the page to open) and `commentID` (the comment to show there); a mention notification on a page that is not a record page has `pageID` and no record.
- `User.kind` is the server's user kind, `'sys'` for the platform's own service accounts; the user editor reads it to withhold Set password.
- `Application.meta.description` is the app's own blurb, the same `meta.description` every other described system resource carries. `unify` stays what it always was: how the app presents in the shell (display name, URL, listed flag, logo) — plus `unify.kind`, `'custom'` for an application that is its own HTML page. `unify.sourceMaxSize` is that page's size limit in KB, absent for the server default. `User.meta.onboarding` holds when the user dismissed the home page welcome, closed the setup wizard, hid the setup checklist and decided to keep sign-up open (ISO times, each absent until then). `sourceMeta` describes that page without carrying it, and `ownerID` is an ID string like every other ID.
- Classes are plain data holders + `toJSON`; no API calls happen in here.
- `events.ts` is the one exception: `TriggerSystemServerScriptOnManual(api)` forwards a manual server-script event to the endpoint of its resource — `system:user` → `userTriggerScript`, `system:role` → `roleTriggerScript`, anything else → `automationTriggerScript` — reading the subject off the event's args, so an event without one still routes.

## When changing this

- These classes are the deserialization boundary for every system API response in the apps; adding a field means casting it here, not patching consumers.
- Some admin views intentionally use raw API objects instead (SensitivityLevel, Queue, ApiGateway) — don't assume every system resource has a class here.
