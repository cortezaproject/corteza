<template>
  <div
    v-if="impersonation"
    role="status"
    class="flex items-center gap-3 px-4 py-2 border-t-2 border-b bg-surface text-sm"
    :class="LINE"
    data-testid="impersonation-banner"
  >
    <span class="w-8 h-8 rounded-lg grid place-items-center shrink-0" :class="TILE">
      <i class="pi pi-user-edit text-sm" aria-hidden="true" />
    </span>
    <div class="flex-1 min-w-0 flex flex-col gap-0.5">
      <div class="flex items-center gap-2 flex-wrap">
        <span class="text-xs font-bold uppercase tracking-wider" :class="ACCENT">
          {{ $t('navigation.impersonation.label') }}
        </span>
        <CUserAvatar :userID="$Auth?.user?.userID" :name="userLabel" tooltip="" />
        <span class="font-semibold text-color whitespace-normal break-words">
          {{ userLabel }}
        </span>
      </div>
      <span class="text-xs text-muted-color whitespace-normal break-words">
        {{ $t('navigation.impersonation.recorded', { user: userLabel }) }}
        {{ $t('navigation.impersonation.endsAt', { time: endsAt }) }}
      </span>
    </div>
    <Button
      :label="$t('navigation.impersonation.end')"
      icon="pi pi-sign-out"
      severity="secondary"
      variant="outlined"
      size="small"
      class="shrink-0"
      data-testid="impersonation-end"
      @click="$Auth.logout()"
    />
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'

// Shown on every page of a tab that is acting as another user: a neutral bar
// under an amber line, naming the person acted as, what is recorded, when the
// session ends, and a way out.
const $Auth = inject('$Auth')

const { CUserAvatar } = components

const LINE = 'border-t-amber-500 dark:border-t-amber-400 border-b-surface'
const TILE = hue('amber').pill
const ACCENT = hue('amber').text

const impersonation = computed(() => $Auth?.impersonation)

const userLabel = computed(() => {
  const u = $Auth?.user
  return String(u?.name || u?.email || u?.handle || u?.userID || '')
})

const endsAt = computed(() =>
  new Date(impersonation.value?.expiresAt || 0).toLocaleTimeString([], {
    hour: '2-digit',
    minute: '2-digit',
  }),
)
</script>
