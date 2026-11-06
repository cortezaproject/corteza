import { computed, inject, ref } from 'vue'

// What the signed-in person has closed on the home page (user.meta.onboarding),
// and closing more. Each close saves the user; a failed save puts it back.
export function useOnboarding() {
  const $Auth = inject('$Auth')
  const $SystemAPI = inject('$SystemAPI')

  // A copy the page reacts to; $Auth.user is not reactive.
  const state = ref({ ...($Auth?.user?.meta?.onboarding || {}) })
  const onboarding = computed(() => state.value)

  async function mark(...fields) {
    const user = $Auth.user
    user.meta = user.meta || {}
    const was = user.meta.onboarding
    const at = new Date().toISOString()
    const next = { ...(was || {}) }
    fields.forEach(f => (next[f] = next[f] || at))
    user.meta.onboarding = next
    state.value = next
    try {
      await $SystemAPI.userUpdate(user)
    } catch (error) {
      user.meta.onboarding = was
      state.value = { ...(was || {}) }
      throw error
    }
  }

  return { onboarding, mark }
}
