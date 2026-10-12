import type { InjectionKey, Ref } from 'vue'

export interface EditorSectionEntry {
  id: string
  title: string
  icon?: string
  el: Ref<HTMLElement | null>
}

export interface EditorSectionsContext {
  register: (entry: EditorSectionEntry) => void
  unregister: (id: string) => void
}

export const editorSectionsKey: InjectionKey<EditorSectionsContext> = Symbol('editorSections')
