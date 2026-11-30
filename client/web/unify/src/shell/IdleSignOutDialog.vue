<template>
  <CDialog
    :visible="warning"
    :title="$t('general.idleSignOut.title')"
    size="sm"
    :closable="false"
    :close-on-escape="false"
    data-test-id="idle-sign-out"
  >
    <p class="m-0 whitespace-normal break-words">
      <i18n-t keypath="general.idleSignOut.message" tag="span">
        <template #period>{{ period }}</template>
        <template #countdown>
          <strong class="tabular-nums" data-test-id="idle-sign-out-countdown">
            {{ countdown }}
          </strong>
        </template>
      </i18n-t>
    </p>
    <template #footer>
      <div class="flex justify-end gap-2">
        <Button
          :label="$t('general.idleSignOut.signOut')"
          severity="secondary"
          outlined
          size="small"
          data-test-id="idle-sign-out-now"
          @click="signOut"
        />
        <Button
          :label="$t('general.idleSignOut.stay')"
          size="small"
          autofocus
          data-test-id="idle-sign-out-stay"
          @click="stay"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup>
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, idleTimeoutSeconds, useIdleSignOut } from '@planetcrust/human-vue'
import { idlePeriod } from '@/sections/project/config/authPolicy'

// The auto logout warning: once nobody has used any tab for the timeout set in
// Admin › Security, it counts down and signs the person out.
const { CDialog } = components

const $Auth = inject('$Auth')
const $Settings = inject('$Settings')
const { t } = useI18n()

const timeout = computed(() => idleTimeoutSeconds($Settings?.get('auth.autoLogout')))

const { warning, secondsLeft, stay, signOut } = useIdleSignOut({
  timeout,
  onSignOut: () => $Auth?.logout(),
})

const period = computed(() => {
  const { unit, count } = idlePeriod(timeout.value)
  return t(`general.idleSignOut.period.${unit}`, { count }, count)
})

const countdown = computed(() => {
  const s = Math.max(0, secondsLeft.value)
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
})
</script>
