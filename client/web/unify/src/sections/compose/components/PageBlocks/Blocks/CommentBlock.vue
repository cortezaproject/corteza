<template>
  <PageBlock :block="block" :record="record" @refreshBlock="refresh">
    <!-- Not configured -->
    <div v-if="!isConfigured" class="flex items-center justify-center h-full">
      <p class="text-muted-color m-3">
        {{ $t('block.general.noConfiguration') }}
      </p>
    </div>

    <!-- Configured -->
    <template v-else-if="roModule">
      <div class="flex flex-col h-full">
        <!-- Loading -->
        <CLoadingState v-if="processing" size="sm" fill />

        <!-- Comments list -->
        <section
          v-else-if="comments.length"
          ref="chatContainer"
          class="flex-1 py-2 px-1 overflow-auto"
        >
          <!-- Load older (newest-first mode) -->
          <div v-if="showNewestFirst && hasNextPage" class="text-center mb-1">
            <Button
              :label="$t('block.comment.load.older')"
              :loading="loadingMore"
              size="small"
              severity="secondary"
              text
              @click="loadMoreMessages"
            />
          </div>

          <!-- Date groups -->
          <div v-for="dateGroup in comments" :key="dateGroup.date" class="flex flex-col gap-2 mt-2">
            <!-- Date separator -->
            <div
              v-if="comments.length > 1"
              class="flex items-center justify-center gap-3 mx-2 text-muted-color"
            >
              <Divider class="flex-1" />
              <span class="text-sm whitespace-nowrap">{{ dateGroup.date }}</span>
              <Divider class="flex-1" />
            </div>

            <!-- Message groups (by author) -->
            <div v-for="(messageGroup, mgi) in dateGroup.messages" :key="mgi">
              <CommentItem
                v-for="(comment, ci) in messageGroup.comments"
                :id="`comment-${comment.recordID}`"
                :key="comment.recordID"
                :comment="comment"
                :title-field="titleField"
                :content-field="contentField"
                :attachment-field="attachmentField"
                :reactions-field="reactionsField"
                :namespace="namespace"
                :show-header="ci === 0"
                :show-title="showTitle(comment)"
                :show-content="showContent(comment)"
                :highlighted="highlightedCommentId === comment.recordID"
                :flash="flashedCommentId === comment.recordID"
                :current-user-i-d="currentUserID"
                :find-user-by-i-d="findUserByID"
                :mention-source="mentionSource"
                class="mb-1"
                @reply="replyToComment(comment)"
                @edit="onEditComment(comment, $event)"
                @react="onReact(comment, $event)"
                @reply-click="handleReplyClick"
                @mouseleave="resetHighlightedComment(comment.recordID)"
              />
            </div>
          </div>

          <!-- Load newer (oldest-first mode) -->
          <div v-if="!showNewestFirst && hasNextPage" class="text-center mt-1">
            <Button
              :label="$t('block.comment.load.newer')"
              :loading="loadingMore"
              size="small"
              severity="secondary"
              text
              @click="loadMoreMessages"
            />
          </div>
        </section>

        <!-- No comments -->
        <div v-else class="flex items-center justify-center h-full">
          <p class="text-muted-color m-3">
            {{
              filterUnresolved
                ? $t('block.comment.noRecordContext')
                : $t('block.comment.noComments')
            }}
          </p>
        </div>

        <!-- Input section -->
        <section v-if="canAddRecord" class="flex flex-col bg-surface border-t">
          <!-- Reply preview -->
          <div v-if="newComment.replyTo" class="reply-to-container p-3">
            <p class="text-muted-color">
              {{ $t('block.comment.replyingTo') }}
            </p>

            <div class="relative">
              <div class="reply-to-close">
                <Button
                  icon="pi pi-times"
                  text
                  size="small"
                  severity="secondary"
                  @click="newComment.replyTo = null"
                />
              </div>

              <CommentReply
                :reply="newComment.replyTo"
                :title-field="titleField"
                :content-field="contentField"
                @click="handleReplyClick(newComment.replyTo.recordID)"
              />
            </div>
          </div>

          <!-- Title input -->
          <InputText
            v-if="titleField"
            v-model="newComment.title"
            :placeholder="$t('block.comment.title.placeholder')"
            class="w-full mb-2"
          />

          <!-- Content input -->
          <CRichTextInput
            ref="contentInput"
            :key="mentionSource ? 'mentions' : 'plain'"
            v-model="newComment.content"
            :placeholder="$t('block.comment.content.placeholder')"
            min-body-height="5.5rem"
            max-body-height="16rem"
            body-class="overflow-auto"
            borderless
            submit-on-enter
            :mention-source="mentionSource"
            @upload="handleFileUpload"
            @submit="onComposerSubmit"
          />

          <!-- Files waiting to be sent, by name, as the message box shows them -->
          <div v-if="attachmentField && pendingFiles.length" class="px-2 py-1">
            <CFileList :files="pendingFiles" :locale="locale" data-test-id="comment-pending-files">
              <template #actions="{ file }">
                <Button
                  icon="pi pi-times"
                  severity="secondary"
                  variant="text"
                  size="small"
                  class="!h-8 !w-8 shrink-0"
                  :aria-label="$t('block.comment.attachment.remove', { name: file.name })"
                  v-tooltip.top="{
                    value: $t('block.comment.attachment.remove', { name: file.name }),
                    showDelay: 500,
                  }"
                  @click="removeAttachment(file.key)"
                />
              </template>
            </CFileList>
          </div>

          <!-- Submit row, with who else is writing -->
          <div class="flex items-center justify-between m-2 gap-2">
            <CTypingLine :people="typingPeople" class="ms-1" />
            <div class="flex items-center gap-1 shrink-0">
              <Button
                v-if="attachmentField"
                v-tooltip.top="{ value: $t('block.comment.tooltip.attach'), showDelay: 300 }"
                icon="pi pi-paperclip"
                text
                severity="secondary"
                @click="openFileUpload"
              />

              <input
                v-if="attachmentField"
                ref="fileInput"
                type="file"
                :multiple="attachmentField.isMulti"
                class="hidden"
                @change="onFileSelected"
              />

              <Button
                :label="$t('block.comment.submit')"
                icon="pi pi-send"
                icon-pos="right"
                :disabled="!isValid || submitting"
                :loading="submitting"
                size="small"
                @click="submitComment"
              />
            </div>
          </div>
        </section>

        <!-- Reply modal for off-screen comments -->
        <CDialog
          v-model:visible="replyModal.show"
          :title="$t('block.comment.replyModalTitle')"
          size="lg"
        >
          <CLoadingState v-if="!replyModal.comment" size="sm" class="p-6" />

          <div v-else>
            <CommentItem
              :comment="replyModal.comment"
              :title-field="titleField"
              :content-field="contentField"
              :attachment-field="attachmentField"
              :namespace="namespace"
              :show-time-always="true"
              :show-title="showTitle(replyModal.comment)"
              :show-content="showContent(replyModal.comment)"
              :highlighted="false"
              :flash="flashedCommentId === replyModal.comment.recordID"
              :disable-hover="true"
              @reply="replyToComment(replyModal.comment)"
              @reply-click="openReplyInModal"
            />
          </div>
        </CDialog>
      </div>
    </template>
  </PageBlock>
</template>

<script setup>
import { ref, computed, watch, inject, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { compose } from '@planetcrust/human-js'
import { useModuleStore } from '@planetcrust/human-vue'
import { useUserStore } from '@planetcrust/human-vue'
import { useRecordStore } from '@planetcrust/human-vue'
import PageBlock from './PageBlock.vue'
import CommentItem from './Comment/CommentItem.vue'
import CommentReply from './Comment/CommentReply.vue'
import { components, usePresence, useTyping } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { evaluatePrefilter, getFieldFilter, usesRecordVariables } from '../../../lib/record-filter'
import { apiError, fieldLabeller, partitionSaveErrors } from '../../../lib/record-errors'
import { useBlockPreview } from '../preview'

const { CFileList, CLoadingState, CRichTextInput, CTypingLine } = components

const props = defineProps({
  block: { type: Object, required: true },
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
  record: { type: Object, default: undefined },
})

const $ComposeAPI = inject('$ComposeAPI')
const $Auth = inject('$Auth')
const $eventBus = inject('$eventBus', null)
const $toast = inject('$toast', null)
const { t, locale } = useI18n()
const route = useRoute()
const moduleStore = useModuleStore()
const userStore = useUserStore()
const recordStore = useRecordStore()

const chatContainer = ref(null)
const contentInput = ref(null)
const fileInput = ref(null)
const processing = ref(false)
const submitting = ref(false)
const loadingMore = ref(false)
const comments = ref([])
const highlightedCommentId = ref(null)
const flashedCommentId = ref(null)
const abortableRequests = ref([])

const filter = ref({
  limit: 50,
  nextPage: '',
})

const newComment = ref({
  title: '',
  content: '',
  replyTo: null,
  attachmentIDs: [],
})

const replyModal = ref({
  show: false,
  comment: null,
})

let refreshInterval = null
let autoFetching = false

const options = computed(() => props.block.options || {})
const showNewestFirst = computed(() => options.value.sortDirection === 'asc')
const hasNextPage = computed(() => !!filter.value.nextPage)

const currentUserID = computed(() => ($Auth?.user || {}).userID || '')

const roModule = computed(() => {
  if (!options.value.moduleID) return null
  return moduleStore.getByID(options.value.moduleID)
})

const titleField = computed(() => {
  if (!options.value.titleField || !roModule.value) return undefined
  return roModule.value.fields.find(f => f.name === options.value.titleField)
})

const contentField = computed(() => {
  if (!options.value.contentField || !roModule.value) return undefined
  return roModule.value.fields.find(f => f.name === options.value.contentField)
})

const referenceField = computed(() => {
  if (!options.value.referenceField || !roModule.value) return undefined
  return roModule.value.fields.find(f => f.name === options.value.referenceField)
})

const replyField = computed(() => {
  if (!options.value.replyField || !roModule.value) return undefined
  return roModule.value.fields.find(f => f.name === options.value.replyField)
})

const attachmentField = computed(() => {
  if (!options.value.attachmentField || !roModule.value) return undefined
  return roModule.value.fields.find(f => f.name === options.value.attachmentField)
})

const reactionsField = computed(() => {
  if (!options.value.reactionsField || !roModule.value) return undefined
  return roModule.value.fields.find(f => f.name === options.value.reactionsField)
})

// The builder's preview has no composer: posting writes a record.
const inPreview = useBlockPreview()
const canAddRecord = computed(() => !inPreview && !!roModule.value?.canCreateRecord)

const isValid = computed(
  () =>
    !!newComment.value.title ||
    !!newComment.value.content ||
    newComment.value.attachmentIDs.length > 0,
)

const isConfigured = computed(() => !!contentField.value)

// A prefilter reading the page record finds nothing where there is no record.
const filterUnresolved = computed(
  () => !props.record && usesRecordVariables(options.value.filter || ''),
)

const reference = computed(() => {
  if (props.record?.recordID && props.record.recordID !== '0') {
    return props.record.recordID
  }
  return '0'
})

// ---- Typing ----

// What the comments hang off: the record on a record page, else the page.
// The block declares it, so the server passes typing on to the others on it.
const threadAnchor = computed(() => {
  const nsID = props.namespace?.namespaceID
  if (!nsID) return ''
  if (reference.value !== '0') {
    const moduleID = props.record?.moduleID
    return moduleID ? `corteza::compose:record/${nsID}/${moduleID}/${reference.value}` : ''
  }
  return props.page?.pageID ? `corteza::compose:page/${nsID}/${props.page.pageID}` : ''
})

// The thread: this block's comment module, read by whoever may search it.
const thread = computed(() =>
  props.namespace?.namespaceID && options.value.moduleID
    ? `corteza::compose:module/${props.namespace.namespaceID}/${options.value.moduleID}`
    : '',
)

usePresence(() => (threadAnchor.value && canAddRecord.value ? [threadAnchor.value] : []))

const { people: typingPeople, typed, stopped: stoppedTyping } = useTyping(threadAnchor, thread)

watch(
  () => newComment.value.content,
  content => {
    if (
      String(content || '')
        .replace(/<[^>]*>/g, '')
        .trim()
    )
      typed()
    else stoppedTyping()
  },
)

// ---- Mentions ----

const mentionTarget = computed(() => {
  const pageID = props.page?.pageID
  const blockID = props.block?.blockID
  if (!options.value.mentions || !isSet(pageID) || !isSet(blockID)) return null

  return { namespaceID: props.namespace?.namespaceID, pageID, blockID }
})

function isSet(id) {
  return !!id && id !== '0'
}

// People who can read these comments, for the composer's `@` list.
const mentionSource = computed(() => {
  const target = mentionTarget.value
  if (!target || !$ComposeAPI) return undefined

  return async query => {
    const { set = [] } = await $ComposeAPI.notificationMentionUsers({
      ...target,
      referenceID: reference.value !== '0' ? reference.value : undefined,
      query,
    })

    return set.map(({ userID, name, handle }) => ({
      id: userID,
      label: name || handle || userID,
    }))
  }
})

function hasMention(html) {
  return typeof html === 'string' && html.includes('data-type="mention"')
}

// Notifies the people a saved comment mentions; the comment stands either way.
async function notifyMentions(recordID, content) {
  const target = mentionTarget.value
  if (!target || !isSet(recordID) || !hasMention(content)) return

  try {
    await $ComposeAPI.notificationMentionNotify({ ...target, recordID })
  } catch (e) {
    console.warn('Mentioned people not notified:', e)
    $toast?.toastWarning?.(t('block.comment.error.mentionNotifyFailed'))
  }
}

// ---- Date formatting ----

function getFormattedDate(timestamp) {
  const date = new Date(timestamp)
  const today = new Date()
  const yesterday = new Date()
  yesterday.setDate(yesterday.getDate() - 1)

  const cmp = d => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime()

  if (cmp(date) === cmp(today)) {
    return t('block.comment.today')
  } else if (cmp(date) === cmp(yesterday)) {
    return t('block.comment.yesterday')
  } else {
    return date.toLocaleDateString(undefined, { dateStyle: 'long' })
  }
}

// ---- Author helpers ----

function getAuthor(userID) {
  const user = userStore.findByID(userID)
  const name = user?.name || user?.handle || user?.email || ''

  let initials = '?'
  if (name) {
    const words = name.trim().split(/\s+/)
    initials =
      words.length === 1
        ? words[0].substring(0, 2).toUpperCase()
        : words
            .slice(0, 2)
            .map(w => w.charAt(0).toUpperCase())
            .join('')
  }

  return {
    userID,
    name,
    initials,
    isCurrentUser: Boolean($Auth?.user && $Auth.user.userID === userID),
  }
}

function findUserByID(userID) {
  return userStore.findByID(userID)
}

// ---- Fetch comments ----

async function fetchCommentRecords(query, useNextPage = true) {
  if (!roModule.value || !$ComposeAPI) return []

  const mod = roModule.value

  // Add reference filter
  if (referenceField.value && reference.value !== '0') {
    const refFilter = `${referenceField.value.name} = '${reference.value}'`
    query = query ? `${query} AND ${refFilter}` : refFilter
  }

  let sort = showNewestFirst.value ? 'createdAt DESC' : 'createdAt ASC'

  if (useNextPage && filter.value.nextPage) {
    sort = ''
  }

  const params = {
    namespaceID: props.namespace.namespaceID,
    moduleID: mod.moduleID,
    query,
    sort,
    limit: useNextPage ? filter.value.limit : 500,
    pageCursor: useNextPage ? filter.value.nextPage : '',
  }

  try {
    const { response, cancel } = $ComposeAPI.recordListCancellable(params)
    abortableRequests.value.push(cancel)

    const { set = [], filter: paging = {} } = await response()

    if (useNextPage) {
      filter.value.nextPage = paging.nextPage || ''
    }

    const records = set.map(r => new compose.Record(mod, r))

    // Resolve users for author info
    const userIDs = [...new Set(records.map(r => r.createdBy).filter(Boolean))]
    if (userIDs.length) {
      await userStore.resolveUsers(userIDs).catch(() => {})
    }

    // Resolve reply records
    await fetchReplyRecords(records)

    // Resolve reaction user IDs
    records.forEach(c => resolveReactionUsers(c))

    // Group by date then by author
    if (showNewestFirst.value) {
      records.reverse()
    }

    const groups = {}
    records.forEach(comment => {
      const date = getFormattedDate(comment.createdAt)
      const authorId = comment.createdBy
      comment.author = getAuthor(authorId)
      comment.reply = getReplyComment(comment)

      if (!groups[date]) {
        groups[date] = { date, messages: [] }
      }

      const lastMessage = groups[date].messages[groups[date].messages.length - 1]

      if (lastMessage && lastMessage.authorId === authorId) {
        lastMessage.comments.push(comment)
      } else {
        groups[date].messages.push({
          authorId,
          comments: [comment],
        })
      }
    })

    return Object.values(groups)
  } catch (e) {
    // Don't log cancelled requests
    if (e?.message !== 'canceled' && e?.code !== 'ERR_CANCELED') {
      console.error('Failed to fetch comments:', e)
    }
    return []
  }
}

// ---- Reply resolution ----

async function fetchReplyRecords(records) {
  if (!replyField.value || records.length === 0) return

  // Collect all reply record IDs
  const replyIDs = records
    .map(r => r.values[replyField.value.name])
    .filter(Boolean)
    .filter(id => id !== '0')

  if (replyIDs.length === 0) return

  const uniqueIDs = [...new Set(replyIDs)]

  // Fetch each reply record into the record store
  const mod = roModule.value
  const replies = await Promise.all(
    uniqueIDs.map(recordID =>
      recordStore
        .findByID({
          namespaceID: props.namespace.namespaceID,
          moduleID: mod.moduleID,
          recordID,
        })
        .catch(() => null),
    ),
  )

  // The replied-to comments' authors, for the quote's name
  const authorIDs = [...new Set(replies.map(r => r?.createdBy).filter(Boolean))]
  if (authorIDs.length) {
    await userStore.resolveUsers(authorIDs).catch(() => {})
  }
}

function getReplyComment(comment) {
  if (!replyField.value) return null

  const replyID = comment.values[replyField.value.name]
  if (!replyID || replyID === '0') return null

  let replyRecord = recordStore.getByID(replyID)
  if (!replyRecord) return null

  replyRecord = new compose.Record(roModule.value, replyRecord)
  replyRecord.author = getAuthor(replyRecord.createdBy)

  return replyRecord
}

function showTitle(comment) {
  return Boolean(
    titleField.value &&
    titleField.value.canReadRecordValue &&
    comment.values[titleField.value.name],
  )
}

function showContent(comment) {
  return Boolean(
    contentField.value &&
    contentField.value.canReadRecordValue &&
    comment.values[contentField.value.name],
  )
}

// ---- Merge message groups for auto-refresh ----

function mergeMessageGroups(existing, newGroups, append) {
  if (!existing.length || !newGroups.length) {
    return append ? [...existing, ...newGroups] : [...newGroups, ...existing]
  }

  const existingGroup = append ? existing[existing.length - 1] : existing[0]
  const newGroup = append ? newGroups[0] : newGroups[newGroups.length - 1]

  if (existingGroup.date === newGroup.date) {
    if (append) {
      newGroup.messages.forEach(newMessage => {
        const lastExisting = existingGroup.messages[existingGroup.messages.length - 1]
        if (lastExisting && lastExisting.authorId === newMessage.authorId) {
          lastExisting.comments = [...lastExisting.comments, ...newMessage.comments]
        } else {
          existingGroup.messages.push(newMessage)
        }
      })
      newGroups.shift()
    } else {
      existingGroup.messages = [...newGroup.messages, ...existingGroup.messages]
      newGroups.pop()
    }
  }

  return append ? [...existing, ...newGroups] : [...newGroups, ...existing]
}

// ---- Last comment timestamp for auto-refresh ----

const lastCommentTimestamp = computed(() => {
  if (!comments.value.length) return null
  const lastGroup = comments.value[comments.value.length - 1]
  if (!lastGroup?.messages?.length) return null
  const lastMsgGroup = lastGroup.messages[lastGroup.messages.length - 1]
  if (!lastMsgGroup?.comments?.length) return null
  return lastMsgGroup.comments[lastMsgGroup.comments.length - 1]?.createdAt || null
})

// ---- Load new comments (auto-refresh) ----

async function loadNewComments() {
  if (filterUnresolved.value) return

  const filter = [
    expandFilter(),
    lastCommentTimestamp.value
      ? `${getFieldFilter('createdAt', 'DateTime', lastCommentTimestamp.value, '>')}`
      : '',
  ]
    .filter(Boolean)
    .join(' AND ')

  const wasAtBottom = isScrollAtBottom()
  const newGroups = await fetchCommentRecords(filter, false)
  comments.value = mergeMessageGroups(comments.value, newGroups, true)

  if (wasAtBottom) {
    nextTick(() => scrollToLatest())
  }
}

// ---- Refresh ----

async function refresh() {
  if (!options.value.moduleID || !roModule.value || !contentField.value) return
  if (filterUnresolved.value) {
    comments.value = []
    return
  }

  const isInitialLoad = !comments.value.length
  if (isInitialLoad) {
    processing.value = true
  }
  filter.value.nextPage = ''

  try {
    comments.value = await fetchCommentRecords(expandFilter())
  } catch (e) {
    console.error('Comment refresh error:', e)
  } finally {
    if (isInitialLoad) {
      setTimeout(() => {
        processing.value = false
        nextTick(() => scrollToPosition())
      }, 300)
    }
  }
}

// ---- Load more (pagination) ----

async function loadMoreMessages() {
  loadingMore.value = true
  const container = chatContainer.value
  const prevScrollTop = container ? container.scrollTop : 0
  const prevScrollHeight = container ? container.scrollHeight : 0

  try {
    const newGroups = await fetchCommentRecords(expandFilter())
    comments.value = mergeMessageGroups(comments.value, newGroups, !showNewestFirst.value)
  } finally {
    nextTick(() => {
      if (container && showNewestFirst.value) {
        const heightDiff = container.scrollHeight - prevScrollHeight
        container.scrollTop = prevScrollTop + heightDiff
      }
    })
    loadingMore.value = false
  }
}

// ---- Submit ----

function onComposerSubmit() {
  if (submitting.value) return
  submitComment()
}

async function submitComment() {
  if (!isValid.value || !roModule.value || submitting.value) return

  submitting.value = true

  try {
    const record = new compose.Record(roModule.value)

    if (titleField.value) {
      record.values[titleField.value.name] = newComment.value.title
    }
    if (contentField.value) {
      record.values[contentField.value.name] = newComment.value.content
    }
    if (referenceField.value) {
      record.values[referenceField.value.name] = reference.value
    }
    if (replyField.value && newComment.value.replyTo) {
      record.values[replyField.value.name] = newComment.value.replyTo.recordID
    }
    if (attachmentField.value && newComment.value.attachmentIDs.length) {
      record.values[attachmentField.value.name] = attachmentField.value.isMulti
        ? newComment.value.attachmentIDs
        : newComment.value.attachmentIDs[0]
    }

    const created = await $ComposeAPI.recordCreate(record)
    notifyMentions(created?.recordID, record.values[contentField.value?.name])

    newComment.value.title = ''
    newComment.value.content = ''
    newComment.value.replyTo = null
    newComment.value.attachmentIDs = []
    contentInput.value?.clear()

    if (showNewestFirst.value) {
      await loadNewComments()
    } else {
      await refresh()
    }
  } catch (e) {
    console.error('Failed to submit comment:', e)
    reportCommentFailure(e, 'block.comment.error.postFailed')
  } finally {
    submitting.value = false
    nextTick(() => scrollToLatest())
  }
}

/**
 * Say what went wrong with a comment.
 *
 * A comment is composed in a title and a content box, not a field form, so
 * there is nothing on screen for a field-specific complaint to sit beside —
 * each is named by its field's label in the message instead.
 */
function reportCommentFailure(e, fallbackKey) {
  const { general } = partitionSaveErrors(e, {
    canShow: () => false,
    labelOf: fieldLabeller(roModule.value),
  })

  if (general.length) $toast?.toastDanger(general.join('\n'))
  else $toast?.toastErrorHandler(t(fallbackKey))(e)
}

// ---- Edit ----

async function onEditComment(comment, { title, content }) {
  const mod = roModule.value
  if (!mod) return

  try {
    const record = new compose.Record(mod, { ...comment })

    if (titleField.value) {
      record.values[titleField.value.name] = title
    }
    if (contentField.value) {
      record.values[contentField.value.name] = content
    }

    const updatedRaw = await $ComposeAPI.recordUpdate(record)
    notifyMentions(updatedRaw?.recordID, content)
    const updatedRecord = new compose.Record(mod, updatedRaw)
    updatedRecord.author = comment.author
    updatedRecord.reply = comment.reply

    // Update in-place
    comments.value.forEach(dateGroup => {
      dateGroup.messages.forEach(messageGroup => {
        const idx = messageGroup.comments.findIndex(c => c.recordID === updatedRecord.recordID)
        if (idx > -1) {
          messageGroup.comments.splice(idx, 1, updatedRecord)
        }
      })
    })
  } catch (e) {
    console.error('Failed to update comment:', e)
    reportCommentFailure(e, 'block.comment.error.editFailed')
  }
}

// ---- Reactions ----

async function onReact(comment, emoji) {
  if (!reactionsField.value) return

  const mod = roModule.value
  if (!mod) return

  try {
    const record = new compose.Record(mod, { ...comment })
    const fieldName = reactionsField.value.name
    let reactions = {}

    try {
      reactions = JSON.parse(record.values[fieldName] || '{}') || {}
    } catch {
      reactions = {}
    }

    const userID = currentUserID.value
    if (!userID) return

    // Toggle: add or remove current user
    if (!reactions[emoji]) {
      reactions[emoji] = []
    }

    const idx = reactions[emoji].indexOf(userID)
    if (idx > -1) {
      reactions[emoji].splice(idx, 1)
      if (reactions[emoji].length === 0) {
        delete reactions[emoji]
      }
    } else {
      reactions[emoji].push(userID)
    }

    record.values[fieldName] = JSON.stringify(reactions)

    const updatedRaw = await $ComposeAPI.recordUpdate(record)
    const updatedRecord = new compose.Record(mod, updatedRaw)
    updatedRecord.author = comment.author
    updatedRecord.reply = comment.reply

    resolveReactionUsers(updatedRecord)

    comments.value.forEach(dateGroup => {
      dateGroup.messages.forEach(messageGroup => {
        const idx = messageGroup.comments.findIndex(c => c.recordID === updatedRecord.recordID)
        if (idx > -1) {
          messageGroup.comments.splice(idx, 1, updatedRecord)
        }
      })
    })
  } catch (e) {
    console.error('Failed to update reaction:', e)
    reportCommentFailure(e, 'block.comment.error.reactionFailed')
  }
}

function resolveReactionUsers(record) {
  if (!reactionsField.value) return

  try {
    const reactions = JSON.parse(record.values[reactionsField.value.name] || '{}') || {}
    const userIDs = [...new Set(Object.values(reactions).flat())].filter(Boolean)
    if (userIDs.length) {
      userStore.resolveUsers(userIDs).catch(() => {})
    }
  } catch {
    // ignore
  }
}

// ---- File attachments ----

function openFileUpload() {
  fileInput.value?.click()
}

async function onFileSelected(event) {
  const files = event.target.files
  if (!files || files.length === 0) return

  for (const file of files) {
    await uploadFile(file)
  }

  // Reset file input
  if (fileInput.value) {
    fileInput.value.value = ''
  }
}

function handleFileUpload(files) {
  if (!attachmentField.value || !files) return
  Array.from(files).forEach(file => uploadFile(file))
}

async function uploadFile(file) {
  if (!attachmentField.value || !$ComposeAPI) return

  try {
    const url = $ComposeAPI.recordUploadEndpoint({
      namespaceID: props.namespace.namespaceID,
      moduleID: roModule.value.moduleID,
    })

    const formData = new FormData()
    formData.append('fieldName', attachmentField.value.name)
    formData.append('upload', file, file.name)

    const { data } = await $ComposeAPI
      .api()
      .post(url, formData, { headers: { 'Content-Type': undefined } })

    const failed = apiError(data, `Upload failed for "${file.name}"`)
    if (failed) throw failed

    const attachment = data?.response ?? data
    if (!attachment?.attachmentID) throw new Error('Upload failed: no attachmentID')

    pendingMeta.value = {
      ...pendingMeta.value,
      [attachment.attachmentID]: {
        name: attachment.name || file.name,
        mimetype: attachment.meta?.original?.mimetype || file.type,
        size: attachment.meta?.original?.size || file.size,
      },
    }
    if (attachmentField.value.isMulti) {
      newComment.value.attachmentIDs = [...newComment.value.attachmentIDs, attachment.attachmentID]
    } else {
      newComment.value.attachmentIDs = [attachment.attachmentID]
    }
  } catch (e) {
    console.error('Failed to upload file:', e)
    $toast?.toastErrorHandler(t('block.comment.error.uploadFailed'))(e)
  }
}

// The files uploaded for the comment being written, by name, type and size.
const pendingMeta = ref({})
const pendingFiles = computed(() =>
  newComment.value.attachmentIDs.map(id => ({
    key: id,
    name: pendingMeta.value[id]?.name || String(id),
    mimetype: pendingMeta.value[id]?.mimetype,
    size: pendingMeta.value[id]?.size,
  })),
)

function removeAttachment(id) {
  newComment.value.attachmentIDs = newComment.value.attachmentIDs.filter(a => a !== id)
}

// ---- Reply ----

function replyToComment(comment) {
  newComment.value.replyTo = comment
  replyModal.value.show = false
  nextTick(() => {
    contentInput.value?.$el?.focus?.()
  })
}

function handleReplyClick(recordID) {
  const el = document.getElementById(`comment-${recordID}`)
  if (el) {
    el.scrollIntoView({ behavior: 'smooth', block: 'center' })
    highlightedCommentId.value = recordID
  } else {
    openReplyInModal(recordID)
  }
}

async function openReplyInModal(recordID) {
  if (!roModule.value) return

  replyModal.value.show = true
  replyModal.value.comment = null

  try {
    let comment = recordStore.getByID(recordID)

    if (!comment) {
      comment = await recordStore.findByID({
        namespaceID: props.namespace.namespaceID,
        moduleID: roModule.value.moduleID,
        recordID,
      })
    }

    if (!comment) {
      replyModal.value.show = false
      return
    }

    comment = new compose.Record(roModule.value, comment)
    if (comment.createdBy) await userStore.resolveUsers([comment.createdBy]).catch(() => {})
    await fetchReplyRecords([comment])
    comment.reply = getReplyComment(comment)
    comment.author = getAuthor(comment.createdBy)

    replyModal.value.comment = comment
  } catch (e) {
    console.error('Failed to load reply record:', e)
    replyModal.value.show = false
  }
}

// ---- Linked comment (?comment=<recordID>) ----

let shownLinkedComment = null
let flashTimer = null

function flashComment(recordID) {
  flashedCommentId.value = recordID
  clearTimeout(flashTimer)
  flashTimer = setTimeout(() => {
    flashedCommentId.value = null
  }, 2500)
}

function isLoaded(recordID) {
  return comments.value.some(dg =>
    dg.messages.some(mg => mg.comments.some(c => c.recordID === recordID)),
  )
}

// Whether a comment of this block's module belongs to the record it is shown for.
function belongsHere(record) {
  if (!referenceField.value || reference.value === '0') return true
  return record.values?.[referenceField.value.name] === reference.value
}

async function showLinkedComment(recordID) {
  if (isLoaded(recordID)) {
    await nextTick()
    const el = chatContainer.value?.querySelector(`[data-comment-id="${recordID}"]`)
    el?.scrollIntoView({ behavior: 'smooth', block: 'center' })
    flashComment(recordID)
    return
  }

  const record = await recordStore
    .findByID({
      namespaceID: props.namespace.namespaceID,
      moduleID: roModule.value.moduleID,
      recordID,
    })
    .catch(() => null)
  if (!record || !belongsHere(new compose.Record(roModule.value, record))) return

  await openReplyInModal(recordID)
  flashComment(recordID)
}

watch(
  () => [route?.query?.comment, processing.value, comments.value.length],
  ([recordID, busy]) => {
    if (!isSet(recordID)) {
      shownLinkedComment = null
      return
    }
    if (busy || !roModule.value) return
    if (shownLinkedComment === recordID) return
    shownLinkedComment = recordID
    showLinkedComment(recordID)
  },
)

function resetHighlightedComment(recordID) {
  if (highlightedCommentId.value === recordID) {
    highlightedCommentId.value = null
  }
}

// ---- Scroll helpers ----

function scrollToPosition() {
  const container = chatContainer.value
  if (!container) return
  if (showNewestFirst.value) {
    container.scrollTop = container.scrollHeight
  } else {
    container.scrollTop = 0
  }
}

function scrollToLatest() {
  const container = chatContainer.value
  if (container) {
    container.scrollTop = container.scrollHeight
  }
}

function isScrollAtBottom() {
  const container = chatContainer.value
  if (!container) return false
  return container.scrollTop + container.clientHeight >= container.scrollHeight - 25
}

// ---- Prefilter ----

function expandFilter() {
  if (!props.record) {
    // If there is no current record and we are using recordID/ownerID variable in (pre)filter
    // we should disable the block
    if ((options.value.filter || '').includes('${record')) {
      throw Error(t('block.comment.invalidRecordVar', ['${record...}']))
    }

    if ((options.value.filter || '').includes('${ownerID}')) {
      throw Error(t('block.comment.invalidOwnerVar', ['${ownerID}']))
    }
  }

  if (options.value.filter) {
    try {
      return evaluatePrefilter(options.value.filter, {
        record: props.record,
        user: $Auth?.user || {},
        recordID: (props.record || {}).recordID || '0',
        ownerID: (props.record || {}).ownedBy || '0',
        userID: ($Auth?.user || {}).userID || '0',
      })
    } catch (e) {
      return e
    }
  }

  return ''
}

// ---- Watchers ----

watch(
  () => props.record?.recordID,
  () => refresh(),
  { immediate: true },
)

watch(
  () => options.value,
  () => refresh(),
  { deep: true },
)

// ---- Lifecycle ----

onMounted(() => {
  refreshInterval = setInterval(() => {
    if (autoFetching || submitting.value || loadingMore.value) return
    if (!showNewestFirst.value && filter.value.nextPage) return

    autoFetching = true
    loadNewComments()
      .catch(() => {})
      .finally(() => {
        autoFetching = false
      })
  }, 5000)
})

onBeforeUnmount(() => {
  // Cancel pending requests
  abortableRequests.value.forEach(cancel => {
    if (typeof cancel === 'function') cancel()
  })
  abortableRequests.value = []

  if (refreshInterval) {
    clearInterval(refreshInterval)
    refreshInterval = null
  }

  clearTimeout(flashTimer)

  offRefetch?.()
})

const offRefetch = $eventBus?.on('refetch-records', () => refresh())
</script>

<style scoped>
.reply-to-container .reply-to-close {
  position: absolute;
  top: 0;
  inset-inline-end: 0;
  opacity: 0;
  transition: opacity 0.2s ease;
  z-index: 1;
}

.reply-to-container:hover .reply-to-close {
  opacity: 1;
}
</style>
