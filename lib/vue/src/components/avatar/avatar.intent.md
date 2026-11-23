---
kind: folder
covers: recursive
owner: fe
depends-on:
  - lib/vue/src/utils/avatars.ts
  - lib/vue/src/stores/useUserStore.js
touched-by:
  - lib/vue/src/components/field/viewers/CFieldUserViewer.vue
  - lib/vue/src/components/input/CInputUser.vue
  - lib/vue/src/components/navigation/CTopbar.vue
tests:
  - lib/vue/src/components/avatar/CAvatarStack.test.ts
  - lib/vue/src/components/avatar/CTypingLine.test.ts
  - lib/vue/src/components/avatar/CUserAvatar.test.ts
  - lib/vue/src/utils/avatars.test.ts
---

# Avatars

## Intention

One way to picture a person anywhere in the console: their uploaded picture,
or their initials in the colours they picked, on a round avatar. Every screen
that shows a user — admin lists, record values, pickers, project cards, role
pills, comments, the topbar — draws it from here, never its own initials.

## Contract

- `CAvatar` — one person: `name` (for initials and screen readers), `src`
  (picture; initials when empty or failing to load), `color`/`bgColor`,
  `size` `xs` (24px with a thin border, a read receipt or the face in a quote), `sm` (in a stack, pill or option), `md` (34px, the height of a topbar
  control, which `CAvatarStack` forwards) or `lg` (beside a name in a list
  row), `tooltip` (the name unless given, shown after the 500 ms hover delay the
  console's hover-only labels share) and `lift` (rises among neighbours).
- `CAvatarStack` — `people` (`AvatarPerson`: id, name, tooltip, src, colours)
  as the first `max` avatars with initials no neighbour shares, then a count;
  `xs` and `sm` avatars overlap by 4px, larger ones by 8px. `plain` drops
  each avatar's tooltip and rise, for a stack its parent names as one.
- `CUserAvatar` — a system user: given a `user`, or looked up by `userID` in
  `useUserStore` and fetched when not cached; `name` stands in meanwhile.
  `size` is `CAvatar`'s.
  `CUserAvatar.gallery.ts` is its block gallery entry (`components/gallery.ts`).
  `with-name` writes the name beside the picture and shows `fallback` when
  there is no user. It puts no white-space rule on the name: the cell around
  it decides whether the name wraps or stays on one line.
- `CTypingLine` — who else is writing here (`people`, as `useTyping` gives
  them): small avatars, "Ana is typing", "Ana and Bo are typing" or "Ana, Bo
  and 2 others are typing", and three pulsing dots (still under reduced
  motion). It keeps its height when nobody is, so nothing around it moves.

## When changing this

- A new place that shows a user uses `CUserAvatar`; a new way to compute a
  picture URL, colours or a display name goes in `utils/avatars.ts`.
- A picture still loading is cancelled on unmount (see `dev/gotchas/frontend.md`,
  Chrome keeps loading a removed `<img>`); keep that when restructuring.
