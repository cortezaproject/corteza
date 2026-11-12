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
import { useAreaCapability } from '../../composables/useAreaCapability'
import { endUsersOf } from '../../config/endUsers'
import { liveVersion, useConsoleStore, workingVersion } from '../../stores/console'
import SectionLead from '../shared/SectionLead.vue'
import PrivacyNoticeCard from './PrivacyNoticeCard.vue'
import PrivacyNoticePanel from './PrivacyNoticePanel.vue'

// Policies and Risk › Privacy Notice, and the same section in Govern: the
// notice the project's end-users accept, with its draft, history and
// versions open in the pane (`notice` in the query). The notice is shared by
// every version, managed on any version by whoever may manage the members of
// the project's end-user roles or edit a Privacy Notice section by the
// chain's live matrices.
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

const roles = computed(() => store.endUserRolesFor(props.project))

// The chain's live version, or its draft before the first publish: its
// matrices say who edits the notice.
const roleVersion = computed(() => {
  const versions = store.versionsFor(props.project)
  const v = liveVersion(versions) || workingVersion(versions)
  return v ? { projectID: v.id, rootProjectID: store.rootOf(props.project) } : props.project
})
const editsContext = useAreaCapability(roleVersion, 'context.privacyNotice', 'edit')
const editsGovern = useAreaCapability(roleVersion, 'govern.privacyNotice', 'edit')
const canManage = computed(
  () => editsContext.value || editsGovern.value || roles.value.some(r => r.canManageMembers),
)

const people = computed(() =>
  endUsersOf(roles.value, id => store.userById(id), store.privacyStatusFor(props.project)),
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
