import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'

// Admin › Users › a user: Send invitation email shows only while password
// sign-in is on, since an invitation link sets a password.

const { slot } = vi.hoisted(() => ({
  slot: name => ({ name, template: '<div><slot /><slot name="toolbar" /></div>' }),
}))

vi.mock('@planetcrust/human-vue', async () => {
  const { ref } = await import('vue')
  const toolbar = {
    name: 'CEditorToolbar',
    template: '<div><slot name="status" /><slot /></div>',
  }
  return {
    components: {
      CAvatar: slot('CAvatar'),
      CEditorSection: slot('CEditorSection'),
      CEditorSections: slot('CEditorSections'),
      CEditorToolbar: toolbar,
      CInputLabel: slot('CInputLabel'),
      CInputUserGroup: slot('CInputUserGroup'),
      CLoadingState: slot('CLoadingState'),
      CManualScriptButtons: slot('CManualScriptButtons'),
      CNotice: slot('CNotice'),
      CPill: slot('CPill'),
      CSaveConflictDialog: slot('CSaveConflictDialog'),
      CViewContainer: slot('CViewContainer'),
    },
    resourceState: () => null,
    useDraftGuard: () => ({
      capture: () => {},
      adopt: () => {},
      markSaved: () => {},
      isDirty: () => false,
    }),
    useUserStore: () => ({}),
    useAgentScreen: () => {},
    useSaveConflict: () => ({ open: ref(false), conflict: ref(null), busy: ref(false) }),
    usePresence: () => {},
    userAvatarColors: () => ({}),
    userAvatarSrc: () => '',
    idleTimeoutSeconds: () => 0,
  }
})
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { userID: '42' }, query: {} }),
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))
vi.mock('@/utils/impersonate', () => ({ useImpersonate: () => ({}) }))
vi.mock('@/utils/useHandleFromName', () => ({ useHandleFromName: () => {} }))
vi.mock('@/sections/admin/components/User/UserSecurity.vue', () => ({
  default: slot('UserSecurity'),
}))
vi.mock('@/sections/admin/components/User/UserPasswordDialog.vue', () => ({
  default: slot('UserPasswordDialog'),
}))
vi.mock('@/sections/admin/components/User/UserRoles.vue', () => ({ default: slot('UserRoles') }))
vi.mock('@/sections/admin/components/User/UserAvatar.vue', () => ({ default: slot('UserAvatar') }))
vi.mock('@/sections/admin/components/User/UserExternalAuth.vue', () => ({
  default: slot('UserExternalAuth'),
}))

import Editor from './Editor.vue'

const USER = {
  userID: '42',
  email: 'pat@example.tld',
  name: 'Pat',
  kind: '',
  emailConfirmed: true,
  canUpdateUser: true,
  userGroupID: '0',
}

async function mountEditor(current) {
  const api = {
    baseURL: '',
    userRead: vi.fn(async () => ({ ...USER })),
    userMembershipList: vi.fn(async () => []),
    userGroupList: vi.fn(async () => ({ set: [] })),
    settingsCurrent: vi.fn(current),
  }
  const wrapper = mount(Editor, {
    global: {
      plugins: [[PrimeVue, { unstyled: true }]],
      provide: { $SystemAPI: api, $toast: {}, $Auth: { user: {} } },
      mocks: { $t: k => k },
      directives: { tooltip: {} },
      stubs: {
        Teleport: true,
        Form: { template: '<form><slot /></form>' },
        FormField: true,
        Button: {
          props: ['label'],
          template: '<button :data-testid="$attrs[\'data-testid\']">{{ label }}</button>',
        },
      },
    },
  })
  await flushPromises()
  return wrapper
}

const sendInvite = w => w.find('[data-testid="user-send-invite"]')

describe('Send invitation email', () => {
  it('shows while password sign-in is on', async () => {
    const w = await mountEditor(async () => ({ auth: { internal: { enabled: true } } }))

    expect(sendInvite(w).exists()).toBe(true)
  })

  it('is not shown while password sign-in is off', async () => {
    const w = await mountEditor(async () => ({ auth: { internal: { enabled: false } } }))

    expect(sendInvite(w).exists()).toBe(false)
  })

  it('shows when the settings cannot be read', async () => {
    const w = await mountEditor(async () => {
      throw new Error('unreachable')
    })

    expect(sendInvite(w).exists()).toBe(true)
  })
})
