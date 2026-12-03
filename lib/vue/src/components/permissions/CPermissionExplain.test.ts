import { describe, it, expect, vi, beforeAll, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import CPermissionExplain from './CPermissionExplain.vue'

beforeAll(() => {
  // @ts-expect-error assigning a stub over a property jsdom does not define
  window.matchMedia = (q: string) => ({
    matches: false,
    media: q,
    onchange: null,
    addEventListener() {},
    removeEventListener() {},
    addListener() {},
    removeListener() {},
    dispatchEvent: () => false,
  })
})

const res = 'corteza::compose:module/1/2'

// A user in a group whose role allows, their own role deciding nothing
const viaGroup = {
  resource: res,
  operation: 'record.read',
  access: 'allow',
  resolution: 'member-group',
  steps: [
    { kind: 'common', outcome: 'none', roles: [{ roleID: 'R1', status: 'no-rule' }] },
    {
      kind: 'group',
      outcome: 'allow',
      groups: ['G1'],
      roles: [
        {
          roleID: 'R2',
          groupID: 'G1',
          status: 'decided',
          rule: {
            roleID: 'R2',
            resource: 'corteza::compose:module/1/*',
            operation: 'record.read',
            access: 'allow',
          },
        },
      ],
    },
  ],
}

const $SystemAPI = {
  roleRead: vi.fn(async ({ roleID }: { roleID: string }) => ({
    name: { R1: 'Sales', R2: 'Regional manager' }[roleID],
    meta: roleID === 'R1' ? { icon: 'pi pi-star', color: 'teal' } : {},
  })),
  userGroupRead: vi.fn(async () => ({ name: 'EMEA Sales' })),
}

let wrapper: ReturnType<typeof mount> | null = null

function open(props: Record<string, unknown>) {
  wrapper = mount(CPermissionExplain, {
    props: {
      visible: true,
      resource: res,
      operation: 'record.read',
      who: 'Mia Novak',
      userID: 'U1',
      ...props,
    },
    global: {
      plugins: [createPinia()],
      provide: { $SystemAPI },
      stubs: {
        CUserAvatar: { props: ['userID'], template: '<span data-avatar :data-user="userID" />' },
      },
    },
    attachTo: document.body,
  })
  return flushPromises()
}

const q = (sel: string) => document.querySelector<HTMLElement>(sel)

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('CPermissionExplain', () => {
  it('reads the trace of the one operation for the user, and draws the group path that decided', async () => {
    const permissionsTrace = vi.fn(async () => [
      { resource: res, operation: 'record.update', access: 'deny' },
      viaGroup,
    ])
    await open({ api: { permissionsTrace } })

    expect(permissionsTrace).toHaveBeenCalledWith({
      resource: [res],
      roleID: undefined,
      userID: 'U1',
      explain: true,
    })
    expect(q('[data-explain-verdict]')?.dataset.access).toBe('allow')

    const decided = q('[data-explain-role="R2"]')
    expect(decided?.dataset.status).toBe('decided')
    expect(decided?.textContent).toContain('Regional manager')
    expect($SystemAPI.userGroupRead).toHaveBeenCalledWith({ userGroupID: 'G1' })
    expect(q('[data-explain-role="R1"]')?.dataset.status).toBe('no-rule')
    expect(q('[data-explain-rule="corteza::compose:module/1/*"]')?.dataset.status).toBe('decided')
  })

  it('traces a set of roles without a user, and says user groups are not weighed for it', async () => {
    const permissionsTrace = vi.fn(async () => [
      { ...viaGroup, access: 'inherit', resolution: 'no-match', steps: [] },
    ])
    await open({ api: { permissionsTrace }, userID: '', roleID: ['R1'] })

    expect(permissionsTrace).toHaveBeenCalledWith({
      resource: [res],
      roleID: ['R1'],
      userID: undefined,
      explain: true,
    })
    expect(q('[data-explain-verdict]')?.dataset.access).toBe('inherit')
    expect(q('[data-explain-notes]')?.textContent).toContain(
      'permissions.ui.explain.notes.roles-only',
    )
  })

  it('names each step it weighs when there are several', async () => {
    await open({ trace: viaGroup })

    const kinds = [...document.querySelectorAll('[data-permission-explain] .kind-title')]
    expect(kinds.map(k => k.textContent?.trim())).toEqual([
      'permissions.ui.explain.kinds.common',
      'permissions.ui.explain.kinds.group',
    ])
  })

  it('draws a single step without its name, and the role that matched no rule beside its note', async () => {
    await open({
      userID: '',
      roleID: ['R1'],
      trace: {
        resource: res,
        operation: 'record.read',
        access: 'inherit',
        resolution: 'no-match',
        steps: [viaGroup.steps[0]],
      },
    })

    expect(document.querySelectorAll('[data-permission-explain] .kind-title')).toHaveLength(0)
    expect(q('[data-explain-note]')?.dataset.explainNote).toBe('no-rule')
  })

  it("shows the user's avatar, and a role's own icon only where it set one", async () => {
    await open({ trace: viaGroup })

    expect(q('[data-permission-explain] [data-avatar]')?.dataset.user).toBe('U1')
    const tile = q('[data-explain-role="R1"] [data-explain-role-icon]')
    expect(tile?.querySelector('.pi-star')).not.toBeNull()
    expect(q('[data-explain-role="R2"] [data-explain-role-icon]')).toBeNull()
  })

  it('draws no avatar for a set of roles', async () => {
    await open({ trace: viaGroup, userID: '', roleID: ['R1'] })

    expect(q('[data-permission-explain] [data-avatar]')).toBeNull()
  })

  it('draws a given trace without reading one', async () => {
    const permissionsTrace = vi.fn()
    await open({ api: { permissionsTrace }, trace: viaGroup })

    expect(permissionsTrace).not.toHaveBeenCalled()
    expect(q('[data-explain-verdict]')?.dataset.access).toBe('allow')
  })
})
