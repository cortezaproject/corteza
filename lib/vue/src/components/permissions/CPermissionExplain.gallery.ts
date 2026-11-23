import { defineComponent, h, ref, resolveComponent } from 'vue'
import type { GalleryEntry } from '../gallery'
import CPermissionExplain from './CPermissionExplain.vue'

const res = 'corteza::compose:module/1/2'
const rule = (roleID: string, resource: string, access: string) => ({
  roleID,
  resource,
  operation: 'record.delete',
  access,
})

// A user denied by a module-level deny on one role, an allow on another role
// outranked by it, and the steps after the decision never reached
const denied = {
  resource: res,
  operation: 'record.delete',
  access: 'deny',
  steps: [
    {
      kind: 'common',
      outcome: 'deny',
      roles: [
        {
          roleID: 'Sales',
          status: 'decided',
          rule: rule('Sales', res, 'deny'),
          outranked: [rule('Sales', 'corteza::compose:module/1/*', 'allow')],
        },
        {
          roleID: 'Support',
          status: 'outranked',
          rule: rule('Support', 'corteza::compose:module/*/*', 'allow'),
        },
      ],
    },
    {
      kind: 'authenticated',
      outcome: 'not-reached',
      roles: [
        {
          roleID: 'Authenticated',
          status: 'not-reached',
          rule: rule('Authenticated', 'corteza::compose/', 'allow'),
        },
      ],
    },
    {
      kind: 'group',
      outcome: 'not-reached',
      groups: ['EMEA Sales'],
      roles: [
        {
          roleID: 'Regional manager',
          groupID: 'EMEA Sales',
          status: 'not-reached',
          rule: rule('Regional manager', 'corteza::compose:module/1/*', 'allow'),
        },
      ],
    },
  ],
}

const Open = defineComponent(() => {
  const open = ref(false)
  return () =>
    h('div', [
      h(resolveComponent('Button'), {
        label: 'Show what decided this',
        size: 'small',
        severity: 'secondary',
        onClick: () => (open.value = true),
      }),
      h(CPermissionExplain, {
        visible: open.value,
        'onUpdate:visible': (v: boolean) => (open.value = v),
        trace: denied,
        resource: res,
        operation: 'record.delete',
        operationLabel: 'Delete records',
        userID: '1',
        who: 'Mia Novak',
      }),
    ])
})

export default {
  name: 'CPermissionExplain',
  family: 'permissions',
  summary:
    'What decided one evaluated permission: who was checked, the roles each step weighed, the rule that counted for each, and the verdict.',
  variants: [{ name: 'A denied delete', render: () => h(Open) }],
} satisfies GalleryEntry
