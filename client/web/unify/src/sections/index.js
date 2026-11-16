// Section registry. Each section is a self-contained module that declares its
// routes (paths prefixed, names namespaced), an optional left-sidebar
// component, and per-section topbar overrides. Adding a section = drop a
// folder here and add it to this list.
import admin from './admin'
import agentic from './agentic'
import app from './app'
import assistant from './assistant'
import chatbot from './chatbot'
import compliance from './compliance'
import compose from './compose'
import desk from './desk'
import dev from './dev'
import home from './home'
import messaging from './messaging'
import one from './one'
import project from './project'
import taq from './taq'
import workflow from './workflow'

export const sections = [
  home,
  agentic,
  workflow,
  taq,
  admin,
  compose,
  chatbot,
  project,
  desk,
  compliance,
  assistant,
  messaging,
  app,
  one,
  // Developer tools; a production build drops the section and its views.
  ...(import.meta.env.DEV ? [dev] : []),
]

// Flattened route list for the merged router.
export const routes = sections.flatMap(section => section.routes)

export function sectionById(id) {
  return sections.find(section => section.id === id) || null
}
