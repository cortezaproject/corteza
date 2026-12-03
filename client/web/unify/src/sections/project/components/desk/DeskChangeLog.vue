<template>
  <CEmptyState v-if="!store.deskChangeLog.length" data-test-id="desk-log-empty">
    {{ $t(`${S}.empty`) }}
  </CEmptyState>
  <CPanel v-else flush data-test-id="desk-log">
    <div class="divide-y divide-surface">
      <div
        v-for="(e, i) in store.deskChangeLog"
        :key="`${e.at}-${i}`"
        class="flex flex-col gap-2 px-4 py-3"
        :data-test-id="`desk-log-${i}`"
      >
        <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
          <CUserAvatar
            :userID="e.by"
            :name="userName(e.by)"
            :hidden="isHidden(e.by, store.userById)"
            with-name
          />
          <span class="text-caption" :title="formatDate(e.at, locale)">
            {{ relativeTime(e.at, locale) }}
          </span>
        </div>
        <ul class="m-0 ps-5 flex flex-col gap-0.5 text-sm">
          <li v-for="c in e.changes" :key="c.field" class="whitespace-normal break-words">
            {{ changeText(c) }}
          </li>
        </ul>
        <p
          class="m-0 text-body whitespace-normal break-words"
          :data-test-id="`desk-log-${i}-reason`"
        >
          {{ $t(`${S}.why`, { reason: e.reason }) }}
        </p>
      </div>
    </div>
  </CPanel>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { isHidden, listedName } from '../../config/people'
import { useConsoleStore } from '../../stores/console'
import { formatDate, relativeTime } from '../../utils/time'
import { useDeskChanges } from './useDeskChanges'

// Desk settings › Change log: every save of the desk's settings, newest
// first, with who made it, when, what it changed and why.
const { CEmptyState, CPanel, CUserAvatar } = components

const S = 'project.console.desk.settings.log'
const { t, locale } = useI18n()
const store = useConsoleStore()
const { changeText } = useDeskChanges()
const userName = id => listedName(id, store.userById, t('project.console.people.hidden'))
</script>
