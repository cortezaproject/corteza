import { computed, inject, ref, watch, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'

// Fetches the upcoming events of the calendar selected in the current step as
// { label, value } items (value = event id). Re-fetches on change/refresh.
export function useCalendarEvents() {
  const $SystemAPI = inject<any>('$SystemAPI')
  const argumentsRef = inject<Ref<any[]>>('taq-arguments', ref([]))
  const refreshNonce = inject<Ref<number>>('taq-refresh-nonce', ref(0))
  const { t } = useI18n()

  const events = ref<Array<{ label: string; value: string }>>([])
  const loading = ref(false)
  const error = ref('')

  function argValue(name: string) {
    const arg = (argumentsRef.value || []).find((a: any) => a.argumentName === name)
    return arg?.value ?? null
  }

  const configID = computed(() => argValue('configurationID'))
  const calendarId = computed(() => argValue('calendarId'))

  async function load() {
    error.value = ''
    if (!configID.value || !calendarId.value) {
      events.value = []
      return
    }
    loading.value = true
    try {
      const { data } = await $SystemAPI
        .api()
        .get(`/configured-connections/${configID.value}/calendar-events`, {
          params: { calendarId: calendarId.value },
        })
      events.value = Array.isArray(data?.response) ? data.response : []
    } catch (e: any) {
      events.value = []
      error.value =
        e?.response?.data?.error?.message || e?.message || t('builder.calendarEvent.loadError')
    } finally {
      loading.value = false
    }
  }

  watch([configID, calendarId, refreshNonce], load, { immediate: true })

  return { events, loading, error }
}
