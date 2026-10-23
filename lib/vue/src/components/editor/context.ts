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
  // A palette hue the icon tile is filled with.
  hue?: string
  el: Ref<HTMLElement | null>
}

// A rail entry that opens its own view in place of the sections.
export interface EditorSectionsView {
  id: string
  title: string
  icon?: string
}

export interface EditorSectionsContext {
  register: (entry: EditorSectionEntry) => void
  unregister: (id: string) => void
  // The section marked current in the rail; null while no rail shows.
  currentID: Readonly<Ref<string | null>>
  // The hue of a section that names none of its own: the edited kind's.
  hue: Readonly<Ref<string>>
}

export const editorSectionsKey: InjectionKey<EditorSectionsContext> = Symbol('editorSections')

// Lists the element in the rail of the enclosing CEditorSections, if any, for
// as long as the calling component is mounted, and says whether it is the
// section the rail marks current.
export function useEditorSection(
  props: { id: string; title: string; icon?: string; hue?: string },
  el: Ref<HTMLElement | null>,
) {
  const ctx = inject(editorSectionsKey, null)
  if (!ctx) return computed(() => false)

  const register = () =>
    ctx.register({
      id: props.id,
      title: props.title,
      icon: props.icon || undefined,
      hue: props.hue || undefined,
      el,
    })

  onMounted(register)
  watch(() => [props.title, props.icon, props.hue], register)
  onBeforeUnmount(() => ctx.unregister(props.id))

  return computed(() => ctx.currentID.value === props.id)
}
