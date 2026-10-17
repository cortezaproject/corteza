import { onBeforeUnmount, onMounted, shallowReactive } from 'vue'

// What is open on screen, for the Assistant.
//
// A screen that shows something — a TAQ, a workflow, an agent, a project —
// describes it here while it is mounted: its kind, ID, name and the state that
// matters. The Assistant's context provider sends whatever is registered with
// each question, so "this" means what the person is looking at, whichever
// screen it is. A description is read when a question is asked, so it is always
// current; keep it small, identifying and free of bulk data.

export type ScreenDescription = Record<string, unknown> & { kind: string }

type Describe = () => ScreenDescription | null | undefined

const screens = shallowReactive(new Map<number, Describe>())
let nextID = 0

export function useAgentScreen(describe: Describe) {
  const id = ++nextID
  onMounted(() => screens.set(id, describe))
  onBeforeUnmount(() => screens.delete(id))
}

// agentScreen is every description registered now, oldest first. A screen whose
// describe throws is left out rather than costing the question its context.
export function agentScreen(): ScreenDescription[] {
  const out: ScreenDescription[] = []
  for (const describe of screens.values()) {
    try {
      const d = describe()
      if (d) out.push(d)
    } catch {
      // a half-loaded screen has nothing to say yet
    }
  }
  return out
}
