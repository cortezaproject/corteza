<template>
  <Message
    v-if="impersonation"
    severity="warn"
    :closable="false"
    class="rounded-none"
    :pt="{ text: { class: 'flex-1 min-w-0' } }"
    data-testid="impersonation-banner"
  >
    <div class="flex w-full items-center gap-3">
      <span class="min-w-0 flex-1 whitespace-normal break-words">
        {{ $t('navigation.impersonation.actingAs', { user: userLabel }) }}
        {{ $t('navigation.impersonation.endsAt', { time: endsAt }) }}
      </span>
      <Button
        :label="$t('navigation.impersonation.end')"
        icon="pi pi-sign-out"
        severity="secondary"
        size="small"
        class="ml-auto shrink-0"
        data-testid="impersonation-end"
        @click="$Auth.logout()"
      />
    </div>
  </Message>
</template>

<script setup>
import { computed, inject } from 'vue'

// Shown on every page of a tab that is acting as another user
const $Auth = inject('$Auth')

const impersonation = computed(() => $Auth?.impersonation)

const userLabel = computed(() => {
  const u = $Auth?.user
  return u?.name || u?.email || u?.handle || u?.userID
})

const endsAt = computed(() =>
  new Date(impersonation.value?.expiresAt || 0).toLocaleTimeString([], {
    hour: '2-digit',
    minute: '2-digit',
  }),
)
</script>
