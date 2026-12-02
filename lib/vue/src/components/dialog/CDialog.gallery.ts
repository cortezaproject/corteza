import { defineComponent, h, ref, resolveComponent } from 'vue'
import type { GalleryEntry } from '../gallery'
import CDialog from './CDialog.vue'
import { DIALOG_WIDTHS, type DialogSize } from './dialogSizes'

const SIZES: DialogSize[] = [...(Object.keys(DIALOG_WIDTHS) as DialogSize[]), 'full', 'fit']

const widthOf = (size: DialogSize) =>
  size === 'full'
    ? '90vw × 90vh'
    : size === 'fit'
      ? 'as wide as its content, 32rem to 95% of the screen each way'
      : DIALOG_WIDTHS[size]

// One button per size, each opening a dialog of that size with the standard
// footer: cancel, then the primary action, both small.
const Sizes = defineComponent(() => {
  const open = ref<DialogSize | null>(null)
  return () => {
    const Button = resolveComponent('Button')
    return h('div', { class: 'flex flex-wrap gap-2' }, [
      ...SIZES.map(size =>
        h(Button, {
          label: size,
          size: 'small',
          severity: 'secondary',
          onClick: () => (open.value = size),
        }),
      ),
      ...SIZES.map(size =>
        h(
          CDialog,
          {
            visible: open.value === size,
            'onUpdate:visible': (v: boolean) => !v && (open.value = null),
            title: `A ${size} dialog`,
            size,
          },
          {
            default: () => h('p', `Width: ${widthOf(size)}, never wider than the screen.`),
            footer: () => [
              h(Button, {
                label: 'Cancel',
                size: 'small',
                severity: 'secondary',
                onClick: () => (open.value = null),
              }),
              h(Button, { label: 'Save', size: 'small', onClick: () => (open.value = null) }),
            ],
          },
        ),
      ),
    ])
  }
})

export default {
  name: 'CDialog',
  family: 'dialog',
  summary:
    'The dialog shell: a title, one of five widths or as wide as its content, and a footer of small buttons, cancel first.',
  variants: [{ name: 'Sizes', render: () => h(Sizes) }],
} satisfies GalleryEntry
