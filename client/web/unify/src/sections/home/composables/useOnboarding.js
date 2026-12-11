import { computed, inject, ref } from 'vue'
import { saveOwnSettings } from '@planetcrust/human-vue'

// What the signed-in person has closed on the home page (user.meta.onboarding),
// and closing more. The session's user does not carry it, so it is read from
// the person's own user record; each close saves the moments it closes as the
// person's own settings, and a failed save puts them back.
export function useOnboarding() {
  const $Auth = inject('$Auth')
  const $SystemAPI = inject('$SystemAPI')

  const state = ref({})
  const loaded = ref(false)
  const onboarding = computed(() => state.value)

  async function load() {
    const userID = $Auth?.user?.userID
    try {
      if (userID) {
        const stored = await $SystemAPI.userRead({ userID })
        state.value = { ...(stored?.meta?.onboarding || {}) }
      }
    } catch {
      // Unreadable reads as nothing closed yet.
    } finally {
      loaded.value = true
    }
  }

  async function mark(...fields) {
    const was = { ...state.value }
    const at = new Date().toISOString()
    const closed = Object.fromEntries(fields.map(f => [f, at]))
    state.value = { ...was, ...closed }
    try {
      await saveOwnSettings($SystemAPI, $Auth.user.userID, { onboarding: closed })
    } catch (error) {
      state.value = was
      throw error
    }
  }

  return { onboarding, loaded, load, mark }
}
