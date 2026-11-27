---
kind: file
covers: ErrorBoundary.vue
owner: fe
depends-on:
  - client/web/unify/src/plugins/errorReporting.js
touched-by:
  - client/web/unify/src/App.vue
  - client/web/unify/src/sections/compose/components/PageBlocks/Grid.vue
  - client/web/unify/src/sections/compose/components/PageBlocks/Blocks/TabsBlock.vue
tests:
  - client/web/unify/src/components/ErrorBoundary.test.js
---

# ErrorBoundary — a message in place of content that failed to draw

## Intention

Content that throws while being drawn must not leave an unexplained blank: the
boundary puts a message where the content was and keeps everything around it
working.

## Contract

- Only an error that leaves a child undrawn swaps the content for the message: one thrown from a component's setup or render (`stopsDrawing`, which knows Vue's name for each in a dev build and its error-reference link in a production one). Any other error — a click handler, a watcher, a lifecycle hook — leaves the content on screen and travels on to the handlers above.
- A caught error stops here: it is handed to `reportError` and logged to the console, and does not reach the app's error handler a second time.
- `scope="screen"` (the default) says the screen could not be shown and offers Try again and Reload the page; `scope="block"` says the block could not be shown and offers Try again alone. `framed` draws the message as the card the block would have been, with `title` in its corner; a title holding an expression (`${…}`) is left out, since only the content can resolve it.
- Try again draws the content afresh, as a new instance; so does a change of `resetOn`. Content that fails again shows the message again.
- With nothing failing the boundary adds no element: the content is its only root.
- The message never shows the error's own text.

## When changing this

- Wording is `general.drawFailed.*`.
- Widening `stopsDrawing` to errors that leave the content drawn would replace a working screen with the message over a failed click.
