import { describe, it, expect, beforeEach } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import {
  mountWithContext,
  makeUser,
  createMockSystemAPI,
  createTestPinia,
} from '@planetcrust/human-test-utils'
import { useUserStore } from '../../../stores/useUserStore'
import CFieldStringViewer from './CFieldStringViewer.vue'

const chip = (id: string, label: string) =>
  `<span data-type="mention" class="mention" data-id="${id}" data-label="${label}" data-mention-suggestion-char="@">@${label}</span>`

const field = {
  name: 'content',
  isSystem: false,
  isMulti: false,
  options: { useRichTextEditor: true },
}

describe('CFieldStringViewer mentions', () => {
  let api: ReturnType<typeof createMockSystemAPI> & { baseURL: string }

  beforeEach(() => {
    api = { ...createMockSystemAPI(), baseURL: '/api/system' }
    createTestPinia({ $SystemAPI: api })
  })

  const mountViewer = (html: string) =>
    mountWithContext(
      CFieldStringViewer,
      { systemAPI: api },
      { props: { field, record: { values: { content: html } } } },
    )

  it("shows a mentioned user's picture on their chip", async () => {
    useUserStore().storeUsers([
      {
        ...makeUser({ userID: '1', name: 'Ann Lee' }),
        meta: { avatarID: '42', avatarKind: 'avatar' },
      },
    ])
    const w = mountViewer(`<p>hi ${chip('1', 'Ann Lee')}</p>`)
    await flushPromises()
    expect(w.find('.mention img.mention-avatar').attributes('src')).toBe(
      '/api/system/attachment/avatar/42/original/profile-photo-avatar',
    )
    expect(w.find('.mention').text()).toBe('@Ann Lee')
  })

  it('asks for a mentioned user it does not know and draws their initials once they arrive', async () => {
    api.userList.mockResolvedValueOnce({ set: [makeUser({ userID: '7', name: 'Bo Kim' })] })
    const w = mountViewer(`<p>${chip('7', 'Bo Kim')}</p>`)
    await flushPromises()
    expect(api.userList).toHaveBeenCalledWith({ userID: ['7'] })
    expect(w.find('.mention span.mention-avatar').text()).toBe('BK')
  })
})
