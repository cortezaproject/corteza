import { computed, inject, ref } from 'vue'

// What the signed-in person has closed on the home page (user.meta.onboarding),
// and closing more. The session's user does not carry it, so it is read from
// the person's own user record; each close saves the user and a failed save
// puts it back.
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
    const user = $Auth.user
    user.meta = user.meta || {}
    const was = { ...state.value }
    const at = new Date().toISOString()
    const next = { ...was }
    fields.forEach(f => (next[f] = next[f] || at))
    user.meta.onboarding = next
    state.value = next
    try {
      await $SystemAPI.userUpdate(user)
    } catch (error) {
      user.meta.onboarding = was
      state.value = was
      throw error
    }
  }

  return { onboarding, loaded, load, mark }
}
