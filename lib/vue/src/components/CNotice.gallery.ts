import { h, resolveComponent } from 'vue'
import type { GalleryEntry } from './gallery'
import CNotice, { type NoticeTone } from './CNotice.vue'

const notice = (tone: NoticeTone, text: string) => h(CNotice, { tone }, () => text)

export default {
  name: 'CNotice',
  family: 'components',
  summary:
    'A note inside a form, panel or dialog: a compact tinted box at the text size, toned by meaning.',
  variants: [
    {
      name: 'Meanings',
      render: () =>
        h('div', { class: 'flex flex-col gap-2' }, [
          notice(
            'info',
            'Automation is switched off on this instance, so the editor cannot be opened from here.',
          ),
          notice(
            'attention',
            'The system ignores password security constraints, which is insecure on a production deployment.',
          ),
          notice(
            'negative',
            'The connection could not be reached. Check its address and try again.',
          ),
          notice('positive', 'Every required field is filled in.'),
          notice('neutral', 'Changes here apply to new records only.'),
        ]),
    },
    {
      name: 'With an action',
      render: () =>
        h(
          CNotice,
          { tone: 'attention' },
          {
            default: () => 'This version is archived. New requests go to the current version.',
            action: () =>
              h(resolveComponent('Button'), { label: 'Open current', size: 'small', text: true }),
          },
        ),
    },
  ],
} satisfies GalleryEntry
