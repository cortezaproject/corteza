import {
  computed,
  inject,
  onBeforeUnmount,
  onMounted,
  watch,
  type InjectionKey,
  type Ref,
} from 'vue'

export interface EditorSectionEntry {
  id: string
  title: string
  icon?: string
  // The rail heading the section is listed under; empty is Configure.
  group?: string
  // Something in the section needs fixing; the rail marks it.
  attention?: boolean
  el: Ref<HTMLElement | null>
}

// A rail entry that opens its own view in place of the sections.
export interface EditorSectionsView {
  id: string
  title: string
  icon?: string
  // One line under the title in the view's header, the way a section has one.
  description?: string
  // The body runs edge to edge, for a table, a trace or an inbox.
  flush?: boolean
  // The view draws its own cards (a list's header card and table card): no
  // panel around it and no header from here.
  bare?: boolean
}

export interface EditorSectionsContext {
  register: (entry: EditorSectionEntry) => void
  unregister: (id: string) => void
  // The section marked current in the rail; null while no rail shows.
  currentID: Readonly<Ref<string | null>>
}

export const editorSectionsKey: InjectionKey<EditorSectionsContext> = Symbol('editorSections')

// Lists the element in the rail of the enclosing CEditorSections, if any, for
// as long as the calling component is mounted, and says whether it is the
// section the rail marks current.
export function useEditorSection(
  props: { id: string; title: string; icon?: string; group?: string; attention?: boolean },
  el: Ref<HTMLElement | null>,
) {
  const ctx = inject(editorSectionsKey, null)
  if (!ctx) return computed(() => false)

  const register = () =>
    ctx.register({
      id: props.id,
      title: props.title,
      icon: props.icon || undefined,
      group: props.group || undefined,
      attention: props.attention || undefined,
      el,
    })

  onMounted(register)
  watch(() => [props.title, props.icon, props.group, props.attention], register)
  onBeforeUnmount(() => ctx.unregister(props.id))

  return computed(() => ctx.currentID.value === props.id)
}
