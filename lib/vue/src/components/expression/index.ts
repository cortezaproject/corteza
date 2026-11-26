import { defineAsyncComponent } from 'vue'

// CodeMirror loads with the first expression input drawn, never with the app.
export const CInputExpression = defineAsyncComponent(() => import('./CInputExpression.vue'))
