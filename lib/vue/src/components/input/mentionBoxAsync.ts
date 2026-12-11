import { defineAsyncComponent, nextTick } from 'vue'

// CMentionBox loaded on demand: it holds the rich text editor, which stays out
// of the app's entry. A box is drawn once its code has arrived, a moment
// after the first one is asked for.
const load = () => import('./CMentionBox.vue')

export const CMentionBoxAsync = defineAsyncComponent(load)

// Resolves once a box asked for is drawn, so it can take the caret.
export async function mentionBoxReady() {
  await load()
  await nextTick()
}
