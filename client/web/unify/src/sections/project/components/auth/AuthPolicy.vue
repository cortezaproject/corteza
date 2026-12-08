<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="auth-policy">
    <CCardGrid v-if="loading" :max-columns="1" loading :skeletons="3" data-test-id="auth-loading" />

    <CEmptyState v-else-if="failed" data-test-id="auth-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <PanelBody v-else class="flex flex-col gap-3 lg:gap-4">
      <CPanel
        :icon="AUTH.icon"
        :hue="AUTH.hue"
        :title="$t(`${BASE}.signIn.title`)"
        :description="$t(`${BASE}.signIn.lead`)"
        flush
        data-test-id="auth-signIn"
      >
        <template #actions>
          <span class="text-caption" data-test-id="auth-signIn-count">
            {{ $t(`${BASE}.signIn.count`, { count: methodsOn(policy) }, methodsOn(policy)) }}
          </span>
        </template>
        <LabelRow
          v-for="m in methods"
          :key="m.key"
          :label="$t(`${BASE}.signIn.${m.key}.label`)"
          :tag="m.tag"
          :tag-tone="m.tagTone"
          :text="m.note"
          :on="m.on"
          :state-id="`auth-signIn-${m.key}-state`"
          :data-test-id="`auth-signIn-${m.key}`"
        />
      </CPanel>

      <CPanel
        icon="pi pi-asterisk"
        hue="purple"
        :title="$t(`${BASE}.passwords.title`)"
        :description="$t(`${BASE}.passwords.lead`)"
        flush
        data-test-id="auth-passwords"
      >
        <template #actions>
          <CPill
            :tone="meetsBaseline(policy) ? 'positive' : 'attention'"
            data-test-id="auth-passwords-baseline"
          >
            {{ $t(`${BASE}.passwords.${meetsBaseline(policy) ? 'meets' : 'below'}`) }}
          </CPill>
        </template>
        <LabelRow
          v-for="c in constraints"
          :key="c.key"
          :label="c.label"
          :text="c.value"
          :note="c.note"
          :on="c.on"
          :state-id="`auth-passwords-${c.key}-state`"
          :data-test-id="`auth-passwords-${c.key}`"
        />
        <LabelRow
          :label="$t(`${BASE}.passwords.enforced.label`)"
          :text="$t(`${BASE}.passwords.enforced.${policy.rules.enforced ? 'on' : 'off'}`)"
          :on="policy.rules.enforced"
          state-id="auth-passwords-enforced-state"
          data-test-id="auth-passwords-enforced"
        />
      </CPanel>

      <CPanel
        :icon="USER.icon"
        :hue="USER.hue"
        :title="$t(`${BASE}.accounts.title`)"
        :description="$t(`${BASE}.accounts.lead`)"
        flush
        data-test-id="auth-accounts"
      >
        <LabelRow
          v-for="a in accounts"
          :key="a.key"
          :label="$t(`${BASE}.accounts.${a.key}.label`)"
          :text="a.note"
          :on="a.on"
          :state-id="`auth-accounts-${a.key}-state`"
          :data-test-id="`auth-accounts-${a.key}`"
        />
      </CPanel>

      <CPanel
        :icon="AUTH.icon"
        :hue="AUTH.hue"
        :title="$t(`${BASE}.session.title`)"
        :description="$t(`${BASE}.session.lead`)"
        flush
        data-test-id="auth-session"
      >
        <LabelRow
          :label="$t(`${BASE}.session.idle.label`)"
          :text="idle"
          :note="$t(`${BASE}.session.idle.hint`)"
          :on="!!policy.idleSeconds"
          state-id="auth-session-idle-state"
          data-test-id="auth-session-idle"
        />
      </CPanel>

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
          target="_blank"
          rel="noopener"
          class="shrink-0 c-new-tab"
          data-test-id="auth-admin-link"
        />
      </div>
    </PanelBody>
  </div>
</template>

<script setup>
import { components, resourceKind, useRBACStore } from '@planetcrust/human-vue'
import { computed, h, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { authPolicy, CLASSES, idlePeriod, meetsBaseline, methodsOn } from '../../config/authPolicy'
import PanelBody from '../shared/PanelBody.vue'

// Setup › Authentication and Passwords: the organisation's sign-in policy as
// it applies to the project — the sign-in methods and second factors, the
// password policy, what accounts may do and how long an idle session lasts.
// It is read here and set in Admin › Security, which whoever may manage
// settings is linked to.
defineProps({
  project: { type: Object, required: true },
})

defineOptions({ inheritAttrs: false })

const { CCardGrid, CEmptyState, CPanel, CPill } = components

const BASE = 'project.console.auth'
const AUTH = resourceKind('system:auth')
const USER = resourceKind('system:user')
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

// One setting as Encryption lays it out: its label in a column of its own,
// the text beside it with an optional note under it, and, given a `stateId`,
// a mark for whether it is on. Below the sm breakpoint the label sits above.
const LabelRow = props =>
  h(
    'div',
    {
      class:
        'flex items-start gap-3 px-4 py-3 border-b border-surface last:border-b-0 transition-colors hover:bg-emphasis',
    },
    [
      h(
        'div',
        { class: 'flex-1 min-w-0 flex flex-col sm:flex-row sm:items-start gap-1 sm:gap-3' },
        [
          h('div', { class: 'flex flex-wrap items-center gap-x-2 gap-y-1 sm:w-64 sm:shrink-0' }, [
            h('span', { class: LABEL }, props.label),
            props.tag ? h(CPill, { tone: props.tagTone }, () => props.tag) : null,
          ]),
          h('div', { class: 'flex-1 min-w-0' }, [
            h('span', { class: 'block text-body' }, props.text),
            props.note
              ? h(
                  'span',
                  { class: 'block mt-0.5 text-caption whitespace-normal break-words' },
                  props.note,
                )
              : null,
          ]),
        ],
      ),
      props.stateId ? h(StateMark, { on: props.on, 'data-test-id': props.stateId }) : null,
    ],
  )
LabelRow.props = {
  label: String,
  text: String,
  note: String,
  tag: String,
  tagTone: String,
  on: Boolean,
  stateId: String,
}

// A period in its largest whole unit.
const period = seconds => {
  const { unit, count } = idlePeriod(seconds)
  return t(`${BASE}.period.${unit}`, { count }, count)
}

const methods = computed(() => {
  const p = policy.value
  const sso = p.providers.length > 0
  const factor = (key, extra = {}) => ({
    key,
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
      on: p.password,
      note: t(`${BASE}.signIn.password.note`),
    },
    {
      key: 'sso',
      on: sso,
      tag: t(`${BASE}.signIn.sso.tag`),
      tagTone: 'info',
      note: [
        t(`${BASE}.signIn.sso.note`),
        sso
          ? t(`${BASE}.signIn.sso.through`, { providers: p.providers.join(', ') })
          : t(`${BASE}.signIn.sso.noProvider`),
      ].join(' '),
    },
    factor('totp'),
    factor('emailOTP', { valid: period(p.emailCodeSeconds) }),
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
      note: t(`${BASE}.passwords.minLength.hint`),
      on: !!r.minLength,
    },
    ...CLASSES.map(k => ({
      key: k,
      label: t(`${BASE}.passwords.${k}`),
      value: atLeast(r[k]),
      on: !!r[k],
    })),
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
