import { computed, inject, toValue, watch, type MaybeRefOrGetter } from 'vue'
import { useUserStore } from '../stores/useUserStore'
import { decorateMentions, mentionAvatarOf, mentionIDs } from '../utils/mentions'

// Sanitised rich text with each @mention wearing its user's avatar. The users
// come from the user store, asked for when not cached, so chips fill in as
// the answers arrive; a user the store never gets keeps a plain chip. Text
// without a mention never touches the store.
export function useDecoratedMentions(html: MaybeRefOrGetter<string>) {
  const $SystemAPI = inject<{ baseURL?: string } | null>('$SystemAPI', null)
  let userStore: ReturnType<typeof useUserStore> | undefined
  const store = () => (userStore ??= useUserStore())

  const ids = computed(() => mentionIDs(toValue(html)))
  watch(
    ids,
    list => {
      if (list.length)
        store()
          .resolveUsers(list)
          .catch(() => {})
    },
    { immediate: true },
  )

  const personOf = (userID: string) => {
    const user = store().findByID(userID)
    return user ? mentionAvatarOf($SystemAPI?.baseURL || '', user) : null
  }

  return computed(() => decorateMentions(toValue(html), personOf))
}
