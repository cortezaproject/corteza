import { inject, onBeforeUnmount, onMounted, watch, type InjectionKey, type Ref } from 'vue'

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

// Lists the element in the rail of the enclosing CEditorSections, if any, for
// as long as the calling component is mounted.
export function useEditorSection(
  props: { id: string; title: string; icon?: string },
  el: Ref<HTMLElement | null>,
) {
  const ctx = inject(editorSectionsKey, null)
  if (!ctx) return

  const register = () =>
    ctx.register({ id: props.id, title: props.title, icon: props.icon || undefined, el })

  onMounted(register)
  watch(() => [props.title, props.icon], register)
  onBeforeUnmount(() => ctx.unregister(props.id))
}
