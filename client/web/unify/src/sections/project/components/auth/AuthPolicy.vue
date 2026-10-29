<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="auth-policy">
    <SectionLead>
      <Button
        v-if="canManage"
        as="router-link"
        :to="{ name: 'system.settings' }"
        :label="$t(`${BASE}.change`)"
        icon="pi pi-cog"
        severity="secondary"
        outlined
        size="small"
        data-test-id="auth-admin-link"
      />
    </SectionLead>

    <CCardGrid v-if="loading" :max-columns="2" loading :skeletons="4" data-test-id="auth-loading" />

    <CEmptyState v-else-if="failed" data-test-id="auth-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <PanelBody
      v-else
      class="grid gap-3 lg:gap-4 [grid-template-columns:repeat(auto-fit,minmax(min(100%,320px),1fr))]"
    >
      <CCard
        v-for="g in groups"
        :key="g.key"
        :title="$t(`${BASE}.${g.key}.title`)"
        :subtitle="$t(`${BASE}.${g.key}.lead`)"
        :data-test-id="`auth-${g.key}`"
      >
        <dl class="flex flex-col gap-3">
          <div
            v-for="r in g.rows"
            :key="r.key"
            class="flex flex-col gap-0.5 min-w-0"
            :data-test-id="`auth-${g.key}-${r.key}`"
          >
            <dt :class="LABEL">{{ $t(`${BASE}.${g.key}.${r.key}`) }}</dt>
            <dd class="text-item-title whitespace-normal break-words">{{ r.value }}</dd>
          </div>
        </dl>
      </CCard>
    </PanelBody>
  </div>
</template>

<script setup>
import { components, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { authPolicy, FACTORS, idlePeriod } from '../../config/authPolicy'
import PanelBody from '../shared/PanelBody.vue'
import SectionLead from '../shared/SectionLead.vue'

// Setup › Authentication and Passwords: the organisation's sign-in policy as
// it applies to the project — how people sign in, the password rules, the
// second factors and when an idle session ends. It is read here and set in
// Admin › Settings, which whoever may manage settings is linked to.
defineProps({
  project: { type: Object, required: true },
})

defineOptions({ inheritAttrs: false })

const { CCard, CCardGrid, CEmptyState } = components

const BASE = 'project.console.auth'
const LABEL = 'text-xs font-bold uppercase tracking-wide text-muted-color'

const $SystemAPI = inject('$SystemAPI')
const { t } = useI18n()
const rbac = useRBACStore()
const canManage = computed(() => rbac.can('system/', 'settings.manage'))

const policy = ref(null)
const loading = ref(true)
const failed = ref(false)

onMounted(async () => {
  try {
    policy.value = authPolicy(await $SystemAPI.settingsCurrent())
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
})

const count = (key, n) =>
  n ? t(`${BASE}.passwords.counts.${key}`, { count: n }, n) : t(`${BASE}.none`)

const groups = computed(() => {
  const p = policy.value
  if (!p) return []
  const idle = idlePeriod(p.idleSeconds)
  return [
    {
      key: 'signIn',
      rows: [
        { key: 'password', value: t(`${BASE}.signIn.${p.password ? 'on' : 'off'}`) },
        { key: 'providers', value: p.providers.join(', ') || t(`${BASE}.none`) },
      ],
    },
    {
      key: 'passwords',
      rows: [
        {
          key: 'enforced',
          value: t(`${BASE}.passwords.${p.rules.enforced ? 'enforced' : 'notEnforced'}`),
        },
        { key: 'minLength', value: count('characters', p.rules.minLength) },
        { key: 'minNumCount', value: count('digits', p.rules.minNumCount) },
        { key: 'minUpperCase', value: count('letters', p.rules.minUpperCase) },
        { key: 'minLowerCase', value: count('letters', p.rules.minLowerCase) },
        { key: 'minSpecialCount', value: count('characters', p.rules.minSpecialCount) },
      ],
    },
    {
      key: 'secondFactor',
      rows: [
        { key: 'who', value: t(`${BASE}.secondFactor.standing.${p.secondFactor}`) },
        ...FACTORS.map(k => ({
          key: k,
          value: t(`${BASE}.secondFactor.factor.${p.factors[k]}`),
        })),
      ],
    },
    {
      key: 'session',
      rows: [
        {
          key: 'idle',
          value: p.idleSeconds
            ? t(`${BASE}.session.after.${idle.unit}`, { count: idle.count }, idle.count)
            : t(`${BASE}.session.never`),
        },
      ],
    },
  ]
})
</script>
