<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="auth-policy">
    <CCardGrid v-if="loading" :max-columns="1" loading :skeletons="3" data-test-id="auth-loading" />

    <CEmptyState v-else-if="failed" data-test-id="auth-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <PanelBody v-else class="flex flex-col gap-3 lg:gap-4">
      <section :class="CARD" data-test-id="auth-signIn">
        <header :class="HEAD">
          <CIconTile icon="pi pi-key" hue="blue" tile="soft" size="sm" />
          <h3 class="flex-1 min-w-0 text-item-title">{{ $t(`${BASE}.signIn.title`) }}</h3>
          <span class="text-caption" data-test-id="auth-signIn-count">
            {{ $t(`${BASE}.signIn.count`, { count: methodsOn(policy) }, methodsOn(policy)) }}
          </span>
        </header>
        <div
          v-for="m in methods"
          :key="m.key"
          class="flex items-start gap-3 px-4 py-3 border-b border-surface last:border-b-0"
          :data-test-id="`auth-signIn-${m.key}`"
        >
          <CIconTile :icon="m.icon" :hue="m.on ? 'blue' : 'gray'" tile="soft" size="sm" />
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2 flex-wrap">
              <span class="text-sm font-semibold">{{ $t(`${BASE}.signIn.${m.key}.label`) }}</span>
              <CPill v-if="m.tag" :tone="m.tagTone">{{ m.tag }}</CPill>
            </div>
            <p class="mt-0.5 text-description whitespace-normal break-words">{{ m.note }}</p>
          </div>
          <CPill
            :tone="m.on ? 'positive' : 'neutral'"
            class="shrink-0 mt-1"
            :data-test-id="`auth-signIn-${m.key}-state`"
          >
            {{ m.state }}
          </CPill>
        </div>
      </section>

      <section :class="CARD" data-test-id="auth-passwords">
        <header :class="HEAD">
          <CIconTile icon="pi pi-lock" hue="purple" tile="soft" size="sm" />
          <h3 class="flex-1 min-w-0 text-item-title">{{ $t(`${BASE}.passwords.title`) }}</h3>
          <CPill
            :tone="meetsBaseline(policy) ? 'positive' : 'attention'"
            data-test-id="auth-passwords-baseline"
          >
            {{ $t(`${BASE}.passwords.${meetsBaseline(policy) ? 'meets' : 'below'}`) }}
          </CPill>
        </header>
        <div class="flex flex-col gap-4 p-4">
          <div class="flex flex-col gap-1.5" data-test-id="auth-passwords-minLength">
            <span :class="LABEL">{{ $t(`${BASE}.passwords.minLength.label`) }}</span>
            <CPill class="self-start" variant="outline">{{ minLength }}</CPill>
            <span class="text-caption whitespace-normal break-words">
              {{ $t(`${BASE}.passwords.minLength.hint`) }}
            </span>
          </div>
          <div class="flex flex-col gap-2 pt-4 border-t border-surface">
            <div
              v-for="r in rules"
              :key="r.key"
              class="flex items-start gap-2.5 p-3 rounded-lg border"
              :class="
                r.on ? 'border-blue-200 dark:border-blue-800/60 bg-emphasis' : 'border-surface'
              "
              :data-test-id="`auth-passwords-${r.key}`"
            >
              <i
                class="pi mt-0.5 text-sm"
                :class="
                  r.on
                    ? 'pi-check-square text-blue-600 dark:text-blue-400'
                    : 'pi-stop text-muted-color'
                "
                aria-hidden="true"
              />
              <div class="flex-1 min-w-0">
                <span class="block text-sm font-semibold">
                  {{ $t(`${BASE}.passwords.${r.key}.label`) }}
                </span>
                <span class="block mt-0.5 text-description whitespace-normal break-words">
                  {{ r.note }}
                </span>
              </div>
              <CPill :tone="r.on ? 'positive' : 'neutral'" class="shrink-0">{{ r.state }}</CPill>
            </div>
          </div>
        </div>
      </section>

      <section :class="CARD" data-test-id="auth-session">
        <header :class="HEAD">
          <CIconTile icon="pi pi-clock" hue="amber" tile="soft" size="sm" />
          <h3 class="flex-1 min-w-0 text-item-title">{{ $t(`${BASE}.session.title`) }}</h3>
        </header>
        <div class="flex flex-col gap-1.5 p-4" data-test-id="auth-session-idle">
          <span :class="LABEL">{{ $t(`${BASE}.session.idle.label`) }}</span>
          <CPill class="self-start" variant="outline">{{ idle }}</CPill>
          <span class="text-caption whitespace-normal break-words">
            {{ $t(`${BASE}.session.idle.hint`) }}
          </span>
        </div>
      </section>

      <div
        class="flex items-start gap-2.5 p-3 rounded-lg border border-surface bg-emphasis flex-wrap sm:flex-nowrap"
        data-test-id="auth-inherit"
      >
        <span
          class="w-6 h-6 shrink-0 grid place-items-center rounded-md bg-surface border border-surface text-muted-color"
        >
          <i class="pi pi-info-circle text-xs" aria-hidden="true" />
        </span>
        <span class="flex-1 min-w-0 text-description whitespace-normal break-words">
          {{ $t(`${BASE}.inherit`) }}
        </span>
        <Button
          v-if="canManage"
          as="router-link"
          :to="{ name: 'system.settings' }"
          :label="$t(`${BASE}.change`)"
          icon="pi pi-cog"
          severity="secondary"
          outlined
          size="small"
          class="shrink-0"
          data-test-id="auth-admin-link"
        />
      </div>
    </PanelBody>
  </div>
</template>

<script setup>
import { components, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  authPolicy,
  CLASSES,
  FACTORS,
  idlePeriod,
  meetsBaseline,
  methodsOn,
} from '../../config/authPolicy'
import PanelBody from '../shared/PanelBody.vue'

// Setup › Authentication and Passwords: the organisation's sign-in policy as
// it applies to the project — the sign-in methods, the password policy and
// how long an idle session lasts. It is read here and set in Admin ›
// Settings, which whoever may manage settings is linked to.
defineProps({
  project: { type: Object, required: true },
})

defineOptions({ inheritAttrs: false })

const { CCardGrid, CEmptyState, CIconTile, CPill } = components

const BASE = 'project.console.auth'
const CARD = 'bg-surface border border-surface rounded-xl shadow-sm overflow-hidden'
const HEAD = 'flex items-center gap-2.5 px-4 py-3 border-b border-surface'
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

const onOff = on => t(`${BASE}.signIn.${on ? 'on' : 'off'}`)

const methods = computed(() => {
  const p = policy.value
  const sso = p.providers.length > 0
  const offered = FACTORS.filter(k => p.factors[k] !== 'off')
    .map(k => t(`${BASE}.signIn.mfa.factor.${k}`))
    .join(t(`${BASE}.signIn.mfa.or`))
  return [
    {
      key: 'password',
      icon: 'pi pi-shield',
      on: p.password,
      state: onOff(p.password),
      note: t(`${BASE}.signIn.password.note`),
    },
    {
      key: 'sso',
      icon: 'pi pi-building',
      on: sso,
      state: onOff(sso),
      tag: t(`${BASE}.signIn.sso.tag`),
      tagTone: 'neutral',
      note: [
        t(`${BASE}.signIn.sso.note`),
        sso
          ? t(`${BASE}.signIn.sso.through`, { providers: p.providers.join(', ') })
          : t(`${BASE}.signIn.sso.noProvider`),
      ].join(' '),
    },
    {
      key: 'mfa',
      icon: 'pi pi-mobile',
      on: p.secondFactor === 'required',
      state: t(`${BASE}.signIn.mfa.standing.${p.secondFactor}`),
      tag: t(`${BASE}.signIn.mfa.tag`),
      tagTone: 'negative',
      note: t(`${BASE}.signIn.mfa.${p.secondFactor}`, { factors: offered }),
    },
  ]
})

const minLength = computed(() => {
  const n = policy.value.rules.minLength
  return n ? t(`${BASE}.passwords.minLength.value`, { count: n }, n) : t(`${BASE}.none`)
})

const rules = computed(() => {
  const r = policy.value.rules
  const classes = CLASSES.filter(k => r[k]).map(k =>
    t(`${BASE}.passwords.classes.${k}`, { count: r[k] }, r[k]),
  )
  return [
    {
      key: 'enforced',
      on: r.enforced,
      state: t(`${BASE}.passwords.enforced.${r.enforced ? 'checked' : 'unchecked'}`),
      note: t(`${BASE}.passwords.enforced.${r.enforced ? 'on' : 'off'}`),
    },
    {
      key: 'classes',
      on: classes.length > 0,
      state: t(`${BASE}.passwords.classes.${classes.length ? 'required' : 'notRequired'}`),
      note: classes.length
        ? t(`${BASE}.passwords.classes.some`, { classes: classes.join(', ') })
        : t(`${BASE}.passwords.classes.none`),
    },
  ]
})

const idle = computed(() => {
  const s = policy.value.idleSeconds
  if (!s) return t(`${BASE}.session.idle.never`)
  const { unit, count } = idlePeriod(s)
  return t(`${BASE}.session.after.${unit}`, { count }, count)
})
</script>
