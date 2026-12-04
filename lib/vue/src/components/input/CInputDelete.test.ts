import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import ConfirmationService from 'primevue/confirmationservice'
import Tooltip from 'primevue/tooltip'
import { createI18n } from 'vue-i18n'
import CInputDelete from './CInputDelete.vue'

describe('CInputDelete', () => {
  it('hands its attributes to the button it draws', () => {
    const w = mount(CInputDelete, {
      attrs: { 'aria-label': 'Delete user', 'data-test-id': 'editor-delete' },
      global: {
        plugins: [PrimeVue, ConfirmationService, createI18n({ legacy: false, locale: 'en' })],
        directives: { tooltip: Tooltip },
      },
    })
    const button = w.find('button')
    expect(button.attributes('aria-label')).toBe('Delete user')
    expect(button.attributes('data-test-id')).toBe('editor-delete')
  })
})
