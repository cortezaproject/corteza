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
          class="flex items-start gap-3 px-4 py-3 border-b border-surface last:border-b-0 transition-colors hover:bg-emphasis"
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
          <StateMark :on="m.on" :data-test-id="`auth-signIn-${m.key}-state`" />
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
        <div class="flex flex-col gap-2 p-4">
          <div
            class="grid gap-4 [grid-template-columns:repeat(auto-fit,minmax(min(100%,160px),1fr))]"
          >
            <div
              v-for="c in constraints"
              :key="c.key"
              class="flex flex-col gap-1.5 min-w-0"
              :data-test-id="`auth-passwords-${c.key}`"
            >
              <span :class="LABEL">{{ c.label }}</span>
              <span class="text-item-title whitespace-normal break-words">{{ c.value }}</span>
            </div>
          </div>
          <span class="text-caption whitespace-normal break-words">
            {{ $t(`${BASE}.passwords.minLength.hint`) }}
          </span>
        </div>
        <div
          class="flex items-start gap-3 px-4 py-3 border-t border-surface transition-colors hover:bg-emphasis"
          data-test-id="auth-passwords-enforced"
        >
          <div class="flex-1 min-w-0">
            <span class="block text-sm font-semibold">
              {{ $t(`${BASE}.passwords.enforced.label`) }}
            </span>
            <span class="block mt-0.5 text-description whitespace-normal break-words">
              {{ $t(`${BASE}.passwords.enforced.${policy.rules.enforced ? 'on' : 'off'}`) }}
            </span>
          </div>
          <StateMark :on="policy.rules.enforced" data-test-id="auth-passwords-enforced-state" />
        </div>
      </section>

      <section :class="CARD" data-test-id="auth-accounts">
        <header :class="HEAD">
          <CIconTile icon="pi pi-users" hue="teal" tile="soft" size="sm" />
          <h3 class="flex-1 min-w-0 text-item-title">{{ $t(`${BASE}.accounts.title`) }}</h3>
        </header>
        <div
          v-for="a in accounts"
          :key="a.key"
          class="flex items-start gap-3 px-4 py-3 border-b border-surface last:border-b-0 transition-colors hover:bg-emphasis"
          :data-test-id="`auth-accounts-${a.key}`"
        >
          <div class="flex-1 min-w-0">
            <span class="block text-sm font-semibold">
              {{ $t(`${BASE}.accounts.${a.key}.label`) }}
            </span>
            <span class="block mt-0.5 text-description whitespace-normal break-words">
              {{ a.note }}
            </span>
          </div>
          <StateMark :on="a.on" :data-test-id="`auth-accounts-${a.key}-state`" />
        </div>
      </section>

      <section :class="CARD" data-test-id="auth-session">
        <header :class="HEAD">
          <CIconTile icon="pi pi-clock" hue="amber" tile="soft" size="sm" />
          <h3 class="flex-1 min-w-0 text-item-title">{{ $t(`${BASE}.session.title`) }}</h3>
        </header>
        <div class="flex flex-col gap-1.5 p-4" data-test-id="auth-session-idle">
          <span :class="LABEL">{{ $t(`${BASE}.session.idle.label`) }}</span>
          <span class="text-item-title whitespace-normal break-words">{{ idle }}</span>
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
import { computed, h, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { authPolicy, CLASSES, idlePeriod, meetsBaseline, methodsOn } from '../../config/authPolicy'
import PanelBody from '../shared/PanelBody.vue'

// Setup › Authentication and Passwords: the organisation's sign-in policy as
// it applies to the project — the sign-in methods and second factors, the
// password policy, what accounts may do and how long an idle session lasts.
// It is read here and set in Admin › Settings, which whoever may manage
// settings is linked to.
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

// Whether something is on: a green check or a muted cross, named for screen
// readers. Attributes fall through to it.
const StateMark = props =>
  h(
    'span',
    { class: 'shrink-0 self-center flex', title: t(`${BASE}.${props.on ? 'on' : 'off'}`) },
    [
      h('i', {
        class: [
          'pi text-xl leading-none',
          props.on
            ? 'pi-check-circle text-green-600 dark:text-green-400'
            : 'pi-times-circle text-muted-color',
        ],
        'aria-hidden': 'true',
      }),
      h('span', { class: 'sr-only' }, t(`${BASE}.${props.on ? 'on' : 'off'}`)),
    ],
  )
StateMark.props = { on: Boolean }

// A period in its largest whole unit.
const period = seconds => {
  const { unit, count } = idlePeriod(seconds)
  return t(`${BASE}.period.${unit}`, { count }, count)
}

const methods = computed(() => {
  const p = policy.value
  const sso = p.providers.length > 0
  const factor = (key, icon, extra = {}) => ({
    key,
    icon,
    on: p.factors[key] !== 'off',
    tag: p.factors[key] === 'off' ? '' : t(`${BASE}.signIn.${p.factors[key]}`),
    tagTone: p.factors[key] === 'required' ? 'positive' : 'neutral',
    note: [
      t(`${BASE}.signIn.${key}.note`, extra),
      t(`${BASE}.signIn.${key}.${p.factors[key]}`),
    ].join(' '),
  })
  return [
    {
      key: 'password',
      icon: 'pi pi-shield',
      on: p.password,
      note: t(`${BASE}.signIn.password.note`),
    },
    {
      key: 'sso',
      icon: 'pi pi-building',
      on: sso,
      tag: t(`${BASE}.signIn.sso.tag`),
      tagTone: 'neutral',
      note: [
        t(`${BASE}.signIn.sso.note`),
        sso
          ? t(`${BASE}.signIn.sso.through`, { providers: p.providers.join(', ') })
          : t(`${BASE}.signIn.sso.noProvider`),
      ].join(' '),
    },
    factor('totp', 'pi pi-mobile'),
    factor('emailOTP', 'pi pi-envelope', { valid: period(p.emailCodeSeconds) }),
  ]
})

const constraints = computed(() => {
  const r = policy.value.rules
  const atLeast = n => (n ? t(`${BASE}.passwords.atLeast`, { count: n }) : t(`${BASE}.none`))
  return [
    {
      key: 'minLength',
      label: t(`${BASE}.passwords.minLength.label`),
      value: r.minLength
        ? t(`${BASE}.passwords.minLength.value`, { count: r.minLength }, r.minLength)
        : t(`${BASE}.none`),
    },
    ...CLASSES.map(k => ({ key: k, label: t(`${BASE}.passwords.${k}`), value: atLeast(r[k]) })),
  ]
})

const accounts = computed(() => {
  const p = policy.value
  return Object.entries(p.accounts).map(([key, on]) => ({
    key,
    on,
    note: t(`${BASE}.accounts.${key}.${on ? 'on' : 'off'}`, {
      hours: t(`${BASE}.period.hours`, { count: p.inviteHours }, p.inviteHours),
    }),
  }))
})

const idle = computed(() => {
  const s = policy.value.idleSeconds
  return s ? period(s) : t(`${BASE}.session.idle.never`)
})
</script>
