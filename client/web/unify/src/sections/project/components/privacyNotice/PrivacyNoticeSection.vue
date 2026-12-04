<template>
  <CLoadingState v-if="noticeItem && loading" />
  <PrivacyNoticePanel
    v-else-if="noticeItem"
    :project="project"
    :item="noticeItem"
    :can-manage="canManage"
    @close="openNotice(null)"
    @open="openNotice"
  />

  <div v-else class="flex flex-col gap-3 lg:gap-4" data-test-id="pn-section">
    <SectionLead :text="lead" />
    <ReadOnlyNotice v-if="readOnly" data-test-id="pn-read-only">
      {{ $t('project.console.endUsers.notice.readOnly') }}
    </ReadOnlyNotice>
    <CLoadingState v-if="loading" />
    <PrivacyNoticeCard
      v-else-if="!failed"
      :project="project"
      :people="people"
      :can-manage="canManage"
    />
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import {
  useEditOrUpdate,
  useReadOnlyLine,
  useRoleVersion,
} from '../../composables/useAreaCapability'
import { useConsoleStore } from '../../stores/console'
import { withNames } from '../../config/people'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import SectionLead from '../shared/SectionLead.vue'
import PrivacyNoticeCard from './PrivacyNoticeCard.vue'
import PrivacyNoticePanel from './PrivacyNoticePanel.vue'

// Policies and Risk › Privacy Notice, and the same section in Govern: the
// notice the project's end-users accept, with its draft, history and
// versions open in the pane (`notice` in the query). The notice is shared by
// every version, managed on any version by whoever edits a Privacy Notice
// section by the chain's live matrices, or, outside the project, may update
// it.
const props = defineProps({
  project: { type: Object, required: true },
  lead: { type: String, default: '' },
})

defineOptions({ inheritAttrs: false })

const { CLoadingState } = components
const { t } = useI18n()
const $toast = inject('$toast', null)
const store = useConsoleStore()

const loading = ref(true)
const failed = ref(false)

const roleVersion = useRoleVersion(() => props.project)
// Either privacy notice section by the matrix, or update on the project.
const canManage = useEditOrUpdate(roleVersion, ['context.privacyNotice', 'govern.privacyNotice'])
const readOnly = useReadOnlyLine(roleVersion, true, canManage)

const people = computed(() =>
  withNames(store.endUsersFor(props.project), t('project.console.people.hidden')),
)

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    await store.loadEndUsers(props.project)
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t('project.console.endUsers.notice.loadFailed'))(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)

// A view of the notice open in the pane: `edit`, `history` or a version's id.
const route = useRoute()
const router = useRouter()
const noticeItem = computed(() => String(route.query.notice || ''))
const openNotice = item => {
  const { notice: _n, ...query } = route.query
  router.push({ query: item ? { ...query, notice: item } : query })
}
</script>
