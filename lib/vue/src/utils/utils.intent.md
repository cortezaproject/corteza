---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on: []
touched-by:
  - lib/vue/src/composables/useInternalLink.ts
  - client/web/unify/src
tests:
  - lib/vue/src/utils/mentions.test.ts
  - lib/vue/src/utils/emoji.test.ts
  - lib/vue/src/utils/links.test.ts
---

# Utils

## Intention

Small framework-free helpers backing the unified-shell navigation model, app
branding and user avatars, kept dependency-light so both lib components and
host apps can import them.

## Map

- appIcons.ts — `resolveAppLogoUrl`: application logo/icon → URL (bundled icon map from host, API-relative paths, absolute URLs; host supplies the iconMap so the lib stays asset-free).
- appUrl.ts — `resolveAppUrl` + `isAppUrlLocal`: a registry application's `unify.url` → the href to link it by, and whether that url is a path this shell serves at all.
- avatars.ts — the one rule for how a user is pictured: `initialsOf`, `avatarStack` (first N people with distinct initials, then a count), `userAvatarSrc` (the uploaded picture's URL, or '' for an initials user), `userAvatarColors`, `userDisplayName` (name → handle → email → ID) and `userAvatarPerson` (a user as a stack entry carrying all of these).
- hues.ts — the console's palette: `HUES` (each hue's class set), `HUE_NAMES` (the pickable ones), `CONCERN_HUES` (the colour key, one hue per concern), `hue` / `tile`, and `hueForName` (a hue fixed to a name, for a thing with no colour of its own, never a state's or a neutral).
- resourceSubject.ts — `resourceSubjectKey`: an RBAC resource path → the i18n key naming its kind (`general.editor.conflict.subject.<kind>`), for the live-change strip and the presence tooltips.
- emoji.ts — emoji in plain text: `emojiQueryAt` (the ":word" of two to thirty characters the caret ends, at a word's start, so "10:30" is not one), `matchEmoji` (shortcodes starting with it, then a shortcode word, then the name, then a tag; eight at most), `insertEmoji` (in place of a range, a space after it unless one follows), `isEmojiOnly` (one to three emoji and spaces, counted as graphemes so a skin tone, flag or family is one).
- mentions.ts — a `@mention` chip's avatar for display: `mentionIDs` (the users a rich-text value mentions), `mentionAvatarOf` (a user's picture or initials and colours, built on avatars.ts) and `decorateMentions` (prepends `.mention-avatar` to each chip of a copy of the markup; only values built here go in — initials are escaped by the DOM, a colour must be a hex literal, the picture is the system API's URL). The stored chip is the server's allow-listed span and is never changed. For plain-text boxes: `mentionQueryAt` (the "@word" the caret ends), `insertMention`, `matchMentions` (a word of the name or handle), `linkMentions` (each picked "@Name" still in escaped text made that chip, the longest name first and only at a word's end, so a name changed after it was picked is text again), `mentionChip` and `mentionPicks` (a message's chips back as picks). `EVERYONE` ("0", written @room) is the mention of everyone a message reaches. `ASSISTANT` ("human", written @Human) is the mention the server answers with an agent, `ASSISTANT_PICK` the pick that writes it; `linkMentions` makes its chip as it does a person's.
- files.ts — a file's type tag (`fileType`), its size in the reader's notation (`fileSize`), and its look (`fileLook`): PDF red, documents blue, sheets green, slides orange, archives amber, videos and pictures gray, anything else the attachment kind; `isPDFFile` (by type or name) and `isPictureFile` (a type a browser draws, or the name when the type is not known).
- resourceKinds.ts — the look of each kind of resource (`resourceKind`, by RBAC type), and `plainKeys`: text as a screen prints it, every resource key in it without its `corteza::` prefix. A key is never shown with the prefix.
- links.ts — links in a message: `linkifyEscaped` (each web address in escaped text made a link, the punctuation after it left out and an escaped angle bracket or quote ending it), `internalPath` (a link's path when it is on the webapp's origin), `internalLinks` (the links into @Human a rich-text value holds, written addresses included, each once), `decorateLinks` (a copy of the markup with every address a link, each opening in a new tab, and each link into @Human its `LinkPreview` names drawn as a chip: the kind's tile and glyph from resourceKinds.ts, its name, where it lives and, for a kind that has one, its status (a record's first Select field) as a pill, or for something the reader may not read only its kind, muted; text goes in through the DOM and classes come from the kind table, never from the preview), `linkWords` (a preview's label and place as words) and `linkKindKey` (the message key naming a kind).
- slideEnd.ts — `afterSlide`: resolves once a just-inserted element is at rest, after the two frames a Vue `<Transition>` takes to start and every animation then running on it; a panel placed beside a drawer measures the drawer after it, never mid-slide.
- internalNav.ts — `resolveInternalPath` + `handleInternalAnchorClick`: decide whether a link target is a route the shell's router hosts (client-side push) or external (native navigation).

## When changing this

- internalNav treats a catch-all `:pathMatch` match or a redirect to a
  different path as "not ours" — that fallback is what keeps not-yet-merged
  apps working via full page loads. Modified clicks (ctrl/meta/middle) must
  always stay native.
- resolveAppUrl reads a dot in the url's first segment as "this is a host,
  not a path" — that is what tells `www.google.com` from `admin/system/labels`,
  and a bare host without a scheme links as a relative path. `isAppUrlLocal` is
  the same rule, and is what the shell's app menu asks before trying to resolve
  a url to one of its sections.
- resolveAppLogoUrl's API-path branch strips the `/api/system` suffix from the
  base URL — it assumes the system API lives under `<host>/api/system`.
