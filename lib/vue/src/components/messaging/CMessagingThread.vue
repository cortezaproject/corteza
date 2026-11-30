<template>
  <div
    class="relative flex min-h-0 flex-1 flex-col"
    data-testid="messaging-thread"
    @dragenter="onDragEnter"
    @dragover="onDragOver"
    @dragleave="onDragLeave"
    @drop="onDrop"
  >
    <!-- What a screen reader is told: messages from others as they arrive -->
    <div class="sr-only" aria-live="polite" data-testid="messaging-announce">
      {{ announcement }}
    </div>
    <!-- Files dragged over the conversation -->
    <div
      v-if="dragging"
      class="pointer-events-none absolute inset-2 z-20 flex items-center justify-center rounded-border border-2 border-dashed border-primary bg-surface p-4 text-center text-sm font-medium text-primary opacity-95"
      data-testid="messaging-drop"
    >
      {{ t('messaging.files.drop', { room: title }) }}
    </div>
    <!-- Header: the conversation and who is in it; in the element `headerTo`
         names (the shell's topbar title) when given -->
    <Teleport :to="headerTo || 'body'" :disabled="!headerTo" defer>
      <div
        :class="
          headerTo
            ? 'flex items-center gap-3 min-w-0'
            : 'flex items-center gap-2 px-3 py-2 border-b border-surface shrink-0'
        "
      >
        <!-- Brings the folded list back -->
        <Button
          v-if="showListToggle"
          icon="pi pi-bars"
          severity="secondary"
          variant="text"
          rounded
          size="small"
          class="!w-8 !h-8 shrink-0"
          :aria-label="t('messaging.list.show')"
          :aria-expanded="false"
          v-tooltip.bottom="{ value: t('messaging.list.show'), showDelay: 500 }"
          data-testid="messaging-list-toggle"
          @click="emit('toggle-list')"
        />
        <!-- The tile's initials are not part of the tab title -->
        <CMessagingRoomTile
          v-if="room"
          :room="room"
          :size="headerTo ? 'lg' : 'sm'"
          data-title-exclude
        />
        <CIconTile
          v-else
          v-bind="RESOURCE_KINDS['system:chat-room']"
          tile="soft"
          :size="headerTo ? 'md' : 'sm'"
        />
        <div class="min-w-0" data-testid="messaging-thread-title">
          <span
            :class="
              headerTo
                ? 'block whitespace-normal break-words text-lg font-semibold leading-tight text-color'
                : 'block whitespace-normal break-words text-base font-semibold text-color'
            "
          >
            {{ room ? title : t('messaging.title') }}
          </span>
        </div>
        <!-- ⓘ, the way to the details, right after the name -->
        <Button
          v-if="room"
          icon="pi pi-info-circle"
          severity="secondary"
          variant="text"
          rounded
          size="small"
          :class="['!w-8 !h-8 shrink-0', detailsOpen && detailsTint]"
          :aria-label="detailsLabel"
          :aria-pressed="detailsOpen"
          v-tooltip.bottom="{ value: detailsLabel, showDelay: 500 }"
          data-testid="messaging-details"
          @click="detailsOpen = !detailsOpen"
        />
        <!-- A muted conversation says so beside its name, and leads to the choice -->
        <Button
          v-if="room?.notify === 'muted'"
          icon="pi pi-bell-slash"
          severity="secondary"
          variant="text"
          rounded
          size="small"
          class="!w-8 !h-8 shrink-0"
          :aria-label="t('messaging.details.notifications.mutedMarker')"
          v-tooltip.bottom="{
            value: t('messaging.details.notifications.mutedMarker'),
            showDelay: 300,
          }"
          data-testid="messaging-muted"
          @click="openNotifications"
        />
        <div v-if="$slots.actions" class="ms-auto flex shrink-0 items-center gap-1">
          <slot name="actions" />
        </div>
      </div>
    </Teleport>

    <!-- Nothing picked, or the pick is not one of the person's conversations -->
    <div v-if="!room" class="flex flex-1 flex-col items-center justify-center p-6">
      <CLoadingState v-if="roomID && !chat.loaded" size="sm" />
      <CEmptyState v-else bare>
        {{ t(mayStart ? 'messaging.thread.none' : 'messaging.thread.noneNoStart') }}
        <template #action>
          <Button
            :label="t('messaging.new.action')"
            icon="pi pi-plus"
            severity="secondary"
            outlined
            size="small"
            v-if="mayStart"
            data-testid="messaging-thread-new"
            @click="newOpen = true"
          />
        </template>
      </CEmptyState>
    </div>

    <!-- The conversation, and its details beside it or, in a drawer, in its place -->
    <div v-else class="flex min-h-0 flex-1" data-testid="messaging-body">
      <div v-show="!swapped" class="flex min-h-0 min-w-0 flex-1 flex-col">
        <div
          ref="scroller"
          class="flex flex-1 min-h-0 flex-col overflow-y-auto px-3 py-2"
          data-testid="messaging-messages"
          @scroll.passive="onScroll"
        >
          <CLoadingState v-if="!th?.loaded && !th?.failed" size="sm" />
          <CErrorState v-else-if="!th?.loaded" bare retry @retry="load" />
          <!-- A conversation nobody has written in yet -->
          <div
            v-else-if="!rows.length && !th.cursor"
            class="flex h-full items-center justify-center p-6"
            data-testid="messaging-thread-empty"
          >
            <CEmptyState bare>{{ t('messaging.thread.empty') }}</CEmptyState>
          </div>
          <template v-else>
            <!-- a conversation shorter than the screen sits next to the message box -->
            <div class="mt-auto" aria-hidden="true" data-testid="messaging-messages-spacer" />
            <div v-if="th.cursor" class="flex h-6 items-center justify-center">
              <i v-if="th.loading" class="pi pi-spin pi-spinner text-xs text-muted-color" />
            </div>
            <div v-else class="py-2 text-center text-caption">
              {{ t('messaging.thread.start') }}
            </div>

            <template v-for="row in rows" :key="row.key">
              <div
                v-if="row.day"
                class="day-line flex items-center gap-3 py-2 text-caption"
                data-testid="messaging-day"
              >
                {{ row.day }}
              </div>
              <!-- Where the messages the reader has not seen begin -->
              <div
                v-if="row.newLine"
                class="new-line flex items-center gap-2 pt-2 text-xs font-semibold"
                role="separator"
                :aria-label="t('messaging.thread.newLineLabel')"
                data-testid="messaging-new-line"
              >
                {{ t('messaging.thread.newLine') }}
              </div>
              <!-- A run of one person's messages names them once; the ones
                 after it show their time at the end of the row on hover -->
              <div
                class="message-row group relative flex items-start gap-2.5 rounded-border px-1.5"
                :class="[
                  row.grouped ? 'py-0.5' : 'pt-1.5 pb-0.5 mt-1.5',
                  row.pending ? 'opacity-60' : '',
                  row.mentionsMe ? 'mentions-me' : '',
                  editingID === row.key || deletingID === row.key || reactingID === row.key
                    ? 'is-active'
                    : '',
                  flashed === row.key ? 'is-flashed' : '',
                  row.seenBelow ? 'has-seen-below' : row.seenRoom ? 'has-seen' : '',
                ]"
                :data-grouped="row.grouped || undefined"
                :data-mentions-me="row.mentionsMe || undefined"
                :data-message-id="row.key"
                data-testid="messaging-message"
              >
                <span v-if="row.grouped" class="message-face shrink-0" aria-hidden="true" />
                <CAgentFace
                  v-else-if="row.assistant"
                  round
                  :system="row.assistant.system"
                  :icon="row.assistant.icon"
                  :color="row.assistant.color"
                  size="sm"
                  class="message-face message-tile shrink-0"
                />
                <CUserAvatar v-else :userID="row.createdBy" size="md" tooltip="" :lift="false" />
                <div class="min-w-0 flex-1">
                  <!-- An assistant's answer: a tinted card with its steps -->
                  <CMessagingAssistantCard
                    v-if="row.assistant"
                    :reply="row.assistant"
                    :body="row.body"
                    :askedBy="row.askedBy"
                    :createdAt="row.createdAt"
                    :time="row.time"
                    @link="openLink"
                  />
                  <div
                    v-if="!row.grouped && !row.assistant"
                    class="flex flex-wrap items-baseline gap-x-2"
                  >
                    <span class="text-base font-semibold" :class="row.mine ? 'text-primary' : ''">
                      {{ row.author }}
                    </span>
                    <time class="text-caption" :datetime="row.createdAt">
                      {{ row.time }}
                    </time>
                  </div>
                  <!-- The message this one replies to, as it is now -->
                  <button
                    v-if="row.quote && !row.deleted"
                    type="button"
                    class="reply-quote"
                    :class="{ 'is-assistant': row.quote.assistant }"
                    :style="row.quote.tone ? { '--reply-tone': row.quote.tone } : undefined"
                    :aria-label="t('messaging.thread.replyGo', { name: row.quote.who })"
                    data-testid="messaging-reply-quote"
                    :data-reply-to="row.quote.messageID"
                    @click="jumpTo(row.quote.messageID)"
                  >
                    <span class="flex items-center gap-1.5 text-xs font-semibold">
                      <CAgentFace
                        v-if="row.quote.assistant"
                        round
                        v-bind="row.quote.face"
                        size="xs"
                        class="!h-[24px] !w-[24px]"
                      />
                      <CUserAvatar
                        v-else
                        :userID="row.quote.createdBy"
                        size="xs"
                        tooltip=""
                        :lift="false"
                      />
                      {{ row.quote.who }}
                    </span>
                    <span
                      class="reply-quote-text text-xs text-muted-color"
                      :class="{ italic: row.quote.deleted }"
                    >
                      {{ row.quote.text }}
                    </span>
                  </button>
                  <div
                    v-if="row.deleted"
                    class="flex items-center gap-1.5 text-sm text-muted-color"
                    data-testid="messaging-message-deleted"
                  >
                    <i class="pi pi-trash text-xs" aria-hidden="true" />
                    {{ t('messaging.thread.deleted') }}
                  </div>
                  <!-- Editing one's own message, in its place -->
                  <div
                    v-else-if="editingID === row.key"
                    class="relative py-1"
                    data-testid="messaging-edit"
                  >
                    <CMentionList
                      v-if="editMentions.open.value"
                      :id="editListID"
                      :items="editMentions.items.value"
                      :active="editMentions.active.value"
                      :label="t('messaging.mentions.list')"
                      @pick="editMentions.pick"
                      @hover="i => (editMentions.active.value = i)"
                    />
                    <Textarea
                      :ref="setEditBox"
                      v-model="editText"
                      rows="1"
                      autoResize
                      class="w-full resize-none text-base"
                      :disabled="editSaving"
                      :aria-label="t('messaging.thread.edit')"
                      aria-autocomplete="list"
                      :aria-controls="editMentions.open.value ? editListID : undefined"
                      :aria-activedescendant="
                        editMentions.open.value
                          ? `${editListID}-${editMentions.active.value}`
                          : undefined
                      "
                      data-testid="messaging-edit-text"
                      @keydown="onEditKeydown"
                      @input="editMentions.update"
                      @keyup="onEditCaret"
                      @click="editMentions.update"
                    />
                    <div class="mt-1.5 flex flex-wrap items-center gap-x-2 gap-y-1">
                      <span class="text-caption">{{ t('messaging.thread.editHint') }}</span>
                      <span v-if="editFailed" class="text-xs text-red-600" role="alert">
                        {{ t('messaging.thread.changeFailed') }}
                      </span>
                      <div class="ms-auto flex items-center gap-1.5">
                        <Button
                          :label="t('general.label.cancel')"
                          severity="secondary"
                          variant="text"
                          size="small"
                          data-testid="messaging-edit-cancel"
                          @click="cancelEdit"
                        />
                        <Button
                          :label="t('general.label.save')"
                          size="small"
                          :loading="editSaving"
                          data-testid="messaging-edit-save"
                          @click="saveEdit"
                        />
                      </div>
                    </div>
                  </div>
                  <div v-else-if="row.html && !row.assistant" class="text-base break-words">
                    <!-- Rich text the server has made safe; sanitised here again -->
                    <div
                      class="message-body rt-content"
                      :class="{
                        'is-edited': row.edited,
                        'is-emoji-only': row.emojiOnly,
                        'has-seen': row.readers.length,
                      }"
                      :style="row.seenRoom ? { '--seen-room': `${row.seenRoom}px` } : undefined"
                      v-html="row.html"
                      @click="openLink"
                    />
                    <span
                      v-if="row.edited"
                      class="ms-1 text-caption"
                      v-tooltip.top="{ value: row.editedAt, showDelay: 300 }"
                      data-testid="messaging-message-edited"
                    >
                      {{ t('messaging.thread.edited') }}
                    </span>
                  </div>
                  <CMessagingAttachments
                    v-if="row.attachments.length"
                    :roomID="roomID"
                    :attachments="row.attachments"
                    :pending="row.pending || row.failed"
                  />
                  <!-- Each emoji on the message, its count, the person's own tinted -->
                  <div
                    v-if="row.reactions.length && editingID !== row.key"
                    class="mt-1 flex flex-wrap items-center gap-1"
                    data-testid="messaging-reactions"
                  >
                    <button
                      v-for="r in row.reactions"
                      :key="r.emoji"
                      type="button"
                      class="reaction-pill"
                      :class="{ 'is-mine': r.mine }"
                      :aria-pressed="r.mine"
                      :aria-label="r.label"
                      :disabled="!row.canReact"
                      v-tooltip.top="{ value: r.label, showDelay: 200 }"
                      data-testid="messaging-reaction"
                      :data-emoji="r.emoji"
                      @click="toggleReaction(row.key, r.emoji, r.mine)"
                    >
                      <span class="reaction-emoji" aria-hidden="true">{{ r.emoji }}</span>
                      <span class="reaction-count" aria-hidden="true">{{ r.count }}</span>
                    </button>
                    <button
                      v-if="row.canReact"
                      type="button"
                      class="reaction-pill is-add opacity-0 group-hover:opacity-100 focus-visible:opacity-100"
                      :aria-label="t('messaging.thread.react')"
                      v-tooltip.top="{ value: t('messaging.thread.react'), showDelay: 500 }"
                      data-testid="messaging-reaction-add"
                      @click="askReact($event, row)"
                    >
                      <i class="pi pi-face-smile" aria-hidden="true" />
                    </button>
                  </div>
                  <div
                    v-if="row.failed"
                    class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-red-600"
                    role="alert"
                    data-testid="messaging-message-failed"
                  >
                    <span>{{ t('messaging.thread.notSent') }}</span>
                    <Button
                      :label="t('general.tryAgain')"
                      severity="secondary"
                      variant="text"
                      size="small"
                      @click="retry(row)"
                    />
                    <Button
                      :label="t('messaging.thread.discard')"
                      severity="secondary"
                      variant="text"
                      size="small"
                      @click="chat.discard(roomID, row.key)"
                    />
                  </div>
                </div>
                <time
                  v-if="row.grouped"
                  class="run-time absolute top-1/2 -translate-y-1/2 rounded-border border border-surface bg-surface px-1.5 text-caption !whitespace-nowrap opacity-0 group-hover:opacity-100"
                  :class="
                    row.canEdit && row.canDelete
                      ? 'end-32'
                      : row.canReact || row.canEdit || row.canDelete
                        ? 'end-16'
                        : 'end-1.5'
                  "
                  :style="row.seenRoom ? { marginInlineEnd: `${row.seenRoom}px` } : undefined"
                  :datetime="row.createdAt"
                  data-testid="messaging-message-run-time"
                >
                  {{ row.time }}
                </time>
                <!-- Who has read up to this message, at the end of its last line -->
                <button
                  v-if="row.readers.length"
                  v-tooltip.left="{
                    value: seenID === row.key ? '' : row.readLabel,
                    showDelay: 500,
                  }"
                  type="button"
                  class="seen-button absolute -bottom-1 end-1 flex rounded-full"
                  :aria-label="row.readLabel"
                  aria-haspopup="dialog"
                  :aria-expanded="seenID === row.key"
                  data-testid="messaging-read-receipts"
                  :data-readers="row.readers.join(',')"
                  @click="askSeen($event, row)"
                >
                  <CAvatarStack :people="row.readPeople" size="xs" plain />
                </button>
                <!-- React and Reply on every sent message, Edit and Delete on
                   one's own, each as the person's access allows, on hover or
                   keyboard focus -->
                <div
                  v-if="(row.canReact || row.canEdit || row.canDelete) && editingID !== row.key"
                  class="message-actions absolute -top-3 end-2 z-10 flex gap-0.5 rounded-border border border-surface bg-surface p-0.5 shadow-sm group-hover:opacity-100"
                  :class="
                    deletingID === row.key || reactingID === row.key ? 'opacity-100' : 'opacity-0'
                  "
                  data-testid="messaging-message-actions"
                >
                  <Button
                    v-if="row.canReact"
                    icon="pi pi-face-smile"
                    severity="secondary"
                    variant="text"
                    size="small"
                    class="!h-7 !w-7"
                    :aria-label="t('messaging.thread.react')"
                    v-tooltip.top="{ value: t('messaging.thread.react'), showDelay: 500 }"
                    data-testid="messaging-message-react"
                    @click="askReact($event, row)"
                  />
                  <Button
                    v-if="row.canReact"
                    icon="pi pi-reply"
                    severity="secondary"
                    variant="text"
                    size="small"
                    class="!h-7 !w-7"
                    :aria-label="t('messaging.thread.reply')"
                    v-tooltip.top="{ value: t('messaging.thread.reply'), showDelay: 500 }"
                    data-testid="messaging-message-reply"
                    @click="startReply(row)"
                  />
                  <Button
                    v-if="row.canEdit"
                    icon="pi pi-pencil"
                    severity="secondary"
                    variant="text"
                    size="small"
                    class="!h-7 !w-7"
                    :aria-label="t('messaging.thread.edit')"
                    v-tooltip.top="{ value: t('messaging.thread.edit'), showDelay: 500 }"
                    data-testid="messaging-message-edit"
                    @click="startEdit(row)"
                  />
                  <Button
                    v-if="row.canDelete"
                    icon="pi pi-trash"
                    severity="secondary"
                    variant="text"
                    size="small"
                    class="!h-7 !w-7"
                    :aria-label="t('messaging.thread.delete')"
                    v-tooltip.top="{ value: t('messaging.thread.delete'), showDelay: 500 }"
                    data-testid="messaging-message-delete"
                    @click="askDelete($event, row)"
                  />
                </div>
              </div>
            </template>
          </template>
        </div>

        <!-- A private conversation with someone whose account is gone -->
        <CNotice
          v-if="inactiveNotice"
          tone="neutral"
          class="mx-3 mb-1"
          data-testid="messaging-inactive"
        >
          {{ inactiveNotice }}
        </CNotice>
        <p
          v-if="uploadsNotice"
          class="m-0 px-4 text-xs text-red-600"
          role="alert"
          data-testid="messaging-files-notice"
        >
          {{ uploadsNotice }}
        </p>
        <!-- What the next message replies to, until it is sent or let go -->
        <div
          v-if="replying"
          class="reply-card mx-3"
          :style="{ '--reply-tone': replying.tone || undefined }"
          :class="{ 'is-assistant': replying.assistant }"
          data-testid="messaging-replying"
          :data-reply-to="replying.messageID"
        >
          <button
            type="button"
            class="reply-card-main"
            :aria-label="t('messaging.thread.replyGo', { name: replying.who })"
            data-testid="messaging-replying-quote"
            @click="jumpTo(replying.messageID)"
          >
            <span class="flex flex-wrap items-center gap-1.5 text-xs text-muted-color">
              <i class="pi pi-reply text-[0.7rem]" aria-hidden="true" />
              {{ t('messaging.thread.replyingTo') }}
              <CAgentFace
                v-if="replying.assistant"
                round
                v-bind="replying.face"
                size="xs"
                class="!h-[24px] !w-[24px]"
              />
              <CUserAvatar v-else :userID="replying.createdBy" size="xs" tooltip="" :lift="false" />
              <b class="font-semibold text-color">{{ replying.who }}</b>
            </span>
            <span class="reply-quote-text text-xs text-muted-color">
              {{ replying.text }}
            </span>
          </button>
          <Button
            icon="pi pi-times"
            severity="secondary"
            variant="text"
            size="small"
            class="!h-6 !w-6 shrink-0"
            :aria-label="t('messaging.thread.cancelReply')"
            v-tooltip.top="{ value: t('messaging.thread.cancelReply'), showDelay: 500 }"
            data-testid="messaging-replying-cancel"
            @click="replying = null"
          />
        </div>
        <!-- Read-only for a person whose access leaves out sending -->
        <div
          v-if="!may.send"
          class="mx-3 mb-3 flex items-center gap-2.5 rounded-xl bg-emphasis px-3.5 py-3 text-sm text-muted-color"
          data-testid="messaging-read-only"
        >
          <i class="pi pi-lock text-sm" aria-hidden="true" />
          <span class="whitespace-normal break-words">{{ t('messaging.thread.readOnly') }}</span>
        </div>
        <CChatComposer
          v-else
          ref="composer"
          :draft-key="room ? `messaging.${me}.${roomID}` : ''"
          inline
          attachable
          :files="uploads"
          :filesReady="uploadsReady"
          :attachLabel="t('messaging.files.attach')"
          :removeLabel="t('messaging.files.remove')"
          :placeholder="t('messaging.thread.placeholder')"
          :disabled="!th?.loaded"
          :mentionable="mentionable"
          :mentionLabel="t('messaging.mentions.list')"
          emojiPicker
          emojiShortcodes
          :emojiLabel="t('messaging.thread.emoji')"
          :emojiSearchLabel="t('messaging.thread.reactSearch')"
          :emojiListLabel="t('messaging.thread.emojiList')"
          @send="send"
          @keydown.esc="replying = null"
          @up="editLast"
          @attach="attach"
          @remove="removeUpload"
        />
      </div>
      <div
        v-if="detailsOpen"
        :class="
          detailsSwap
            ? 'flex min-h-0 min-w-0 flex-1 flex-col'
            : 'details-card flex min-h-0 w-[440px] max-w-[50%] shrink-0 flex-col'
        "
      >
        <CMessagingRoomPanel
          ref="detailsPanel"
          :roomID="roomID"
          :title="title"
          :swap="detailsSwap"
          @close="detailsOpen = false"
        />
      </div>
    </div>

    <!-- Asks before a message's text is taken away for good -->
    <Popover ref="deletePop" @hide="onDeleteHide">
      <div class="flex max-w-64 flex-col gap-2 text-sm" data-testid="messaging-delete-confirm">
        <span>{{ t('messaging.thread.deleteConfirm') }}</span>
        <span v-if="deleteFailed" class="text-xs text-red-600" role="alert">
          {{ t('messaging.thread.changeFailed') }}
        </span>
        <div class="flex justify-end gap-1.5">
          <Button
            :label="t('general.label.cancel')"
            severity="secondary"
            variant="text"
            size="small"
            @click="deletePop?.hide()"
          />
          <Button
            :label="t('general.label.delete')"
            severity="danger"
            size="small"
            :loading="deleteSaving"
            data-testid="messaging-delete-confirm-button"
            @click="confirmDelete"
          />
        </div>
      </div>
    </Popover>

    <!-- The emoji to react with -->
    <!-- Who has seen up to a message, and when -->
    <Popover ref="seenPop" @hide="seenID = ''">
      <div class="flex w-64 max-w-full flex-col gap-2 text-sm" data-testid="messaging-seen">
        <span class="text-xs font-semibold text-muted-color">
          {{ t('messaging.thread.seenByCount', { count: seen.length }) }}
        </span>
        <ul class="m-0 flex list-none flex-col gap-2 p-0">
          <li
            v-for="s in seen"
            :key="s.userID"
            class="flex items-center gap-2"
            data-testid="messaging-seen-person"
            :data-user="s.userID"
          >
            <CUserAvatar :userID="s.userID" size="xs" tooltip="" :lift="false" />
            <span class="min-w-0 flex-1 break-words font-medium">{{ s.name }}</span>
            <time
              v-if="s.at"
              :datetime="s.at"
              class="shrink-0 text-end text-xs text-muted-color"
              data-testid="messaging-seen-time"
            >
              {{ s.when }}
            </time>
            <span v-else class="shrink-0 text-xs text-muted-color" aria-hidden="true">—</span>
          </li>
        </ul>
      </div>
    </Popover>

    <Popover ref="reactPop" @show="onReactShow" @hide="reactingID = ''">
      <div data-testid="messaging-react-picker">
        <CEmojiPicker
          ref="picker"
          :emojis="emojiData"
          :item-size="40"
          :viewport-width="336"
          :viewport-height="320"
          :labels="{
            search: t('messaging.thread.reactSearch'),
            quickReactions: t('messaging.thread.quickReactions'),
          }"
          @select="pickReaction"
        />
      </div>
    </Popover>

    <CMessagingNewDialog v-if="newOpen" v-model:visible="newOpen" />
  </div>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onBeforeUnmount, reactive, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { routerKey } from 'vue-router'
import { sanitizeHtml } from '@planetcrust/human-js'
import { quoteOf, useChatStore } from '../../stores/useChatStore'
import { useUserStore } from '../../stores/useUserStore'
import {
  userAvatarColors,
  userAvatarPerson,
  userDisplayName,
  type AvatarPerson,
} from '../../utils/avatars'
import CAvatarStack from '../avatar/CAvatarStack.vue'
import { RESOURCE_KINDS, openTint } from '../../utils/resourceKinds'
import { decorateLinks, internalLinks, linkKindKey } from '../../utils/links'
import { handleInternalAnchorClick } from '../../utils/internalNav'
import { isEmojiOnly, loadEmojiData, type EmojiEntry } from '../../utils/emoji'
import { finePointer } from '../../utils/chatDrafts'
import {
  ASSISTANT,
  ASSISTANT_PICK,
  EVERYONE,
  decorateMentions,
  mentionAvatarOf,
  mentionIDs,
  mentionPicks,
  type MentionPick,
} from '../../utils/mentions'
import { useMentionPicker, type Mentionable } from '../../composables/useMentionPicker'
import CChatComposer from '../agent/CChatComposer.vue'
import CMentionList from '../input/CMentionList.vue'
import CEmojiPicker from '../CEmojiPicker.vue'
import CUserAvatar from '../avatar/CUserAvatar.vue'
import CIconTile from '../card/CIconTile.vue'
import CAgentFace from '../agent/CAgentFace.vue'
import CEmptyState from '../CEmptyState.vue'
import CNotice from '../CNotice.vue'
import CErrorState from '../CErrorState.vue'
import CLoadingState from '../CLoadingState.vue'
import CMessagingAssistantCard from './CMessagingAssistantCard.vue'
import CMessagingAttachments from './CMessagingAttachments.vue'
import CMessagingNewDialog from './CMessagingNewDialog.vue'
import CMessagingRoomPanel from './CMessagingRoomPanel.vue'
import CMessagingRoomTile from './CMessagingRoomTile.vue'
import {
  dayKey,
  dayOf,
  htmlToText,
  isDirect,
  listNames,
  mentionsReader,
  messagePreview,
  quoteExcerpt,
  readReceipts,
  readTimes,
  ownName,
  roomTitle,
  textToHTML,
} from './rooms'
import { useMessagingStarts } from './starts'

// One conversation: its header, its messages oldest first as flat rows, and
// the box to write in. It opens at the newest message, fetches older ones as
// the reader scrolls up, and counts what is on screen as read.
defineOptions({ name: 'CMessagingThread' })

const props = defineProps({
  roomID: {
    type: String,
    default: '',
  },
  // A selector the header is drawn in instead of above the messages.
  headerTo: {
    type: String,
    default: '',
  },
  // Offers ☰ in the header, for a host whose list is folded away.
  showListToggle: {
    type: Boolean,
    default: false,
  },
  // The details take the conversation's place rather than standing beside
  // it, for a host too narrow for both (the drawer).
  detailsSwap: {
    type: Boolean,
    default: false,
  },
  // A message of the room to open at instead of the newest, lit up on
  // arrival; `opened-at` says when it has been shown or could not be.
  openAt: {
    type: String,
    default: '',
  },
})

const emit = defineEmits<{
  (_e: 'toggle-list'): void
  (_e: 'opened-at', _messageID: string): void
}>()

const { t, te, locale } = useI18n()
const chat = useChatStore()
const { any: mayStart } = useMessagingStarts()
const users = useUserStore()
const $Auth = inject<any>('$Auth', null)
const $Settings = inject<any>('$Settings', null)
const $SystemAPI = inject<any>('$SystemAPI', null)
const me = computed(() => String($Auth?.user?.userID || ''))
// The reader's conversation with only themselves, by their name.
const ownTitle = computed(() =>
  t('messaging.list.you', {
    name: ownName(me.value, users.findByID, $Auth?.user) || t('messaging.you'),
  }),
)

const room = computed(() => (props.roomID ? chat.findRoom(props.roomID) : undefined))
// What the person's access lets them do here, as the room was sent; a room
// that says nothing about it offers everything and the server decides.
const may = computed(() => ({
  send: room.value?.canSend !== false,
  edit: room.value?.canEdit !== false,
  delete: room.value?.canDelete !== false,
}))
const direct = computed(() => isDirect(room.value))
const th = computed(() => (props.roomID ? chat.threads[props.roomID] : undefined))
const title = computed(
  () =>
    roomTitle(room.value, me.value, users.findByID, ownTitle.value, locale.value) ||
    t('messaging.list.unnamed'),
)

// In a private conversation, the other people whose account is deleted or
// suspended: writing still works, but they do not read it.
const inactiveNotice = computed(() => {
  if (!direct.value) return ''
  const names = (room.value?.members || [])
    .filter((m: any) => m.inactive && String(m.userID) !== me.value)
    .map((m: any) => m.name || personName(String(m.userID)))
  if (!names.length) return ''
  return names.length === 1
    ? t('messaging.thread.inactive', { name: names[0] })
    : t('messaging.thread.inactivePeople', { names: listNames(names, locale.value) })
})

const detailsOpen = ref(false)
const detailsPanel = ref<any>(null)
// Opens the details on one of their pages.
function openDetails(page: string) {
  detailsOpen.value = true
  nextTick(() => detailsPanel.value?.show?.(page))
}
const openNotifications = () => openDetails('notifications')
// A page asked for from outside, by the list's menu on this conversation.
watch(
  () => [chat.detailsAsked, props.roomID] as const,
  ([asked]) => {
    if (!asked || asked.roomID !== props.roomID) return
    chat.detailsAsked = null
    openDetails(asked.page)
  },
  { immediate: true, flush: 'post' },
)
const newOpen = ref(false)
const detailsLabel = computed(() =>
  t(direct.value ? 'messaging.details.directTitle' : 'messaging.details.roomTitle'),
)
// Pressed, ⓘ wears the tint the topbar's drawer buttons wear while open.
const detailsTint = openTint('system:chat-room')
// In a drawer the details stand in for the conversation.
const swapped = computed(() => detailsOpen.value && props.detailsSwap)

// --- Rows ---

const timeFormat = computed(
  () => new Intl.DateTimeFormat(locale.value, { hour: '2-digit', minute: '2-digit' }),
)
const editedFormat = computed(
  () => new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short' }),
)
const dayFormat = computed(
  () => new Intl.DateTimeFormat(locale.value, { weekday: 'long', day: 'numeric', month: 'long' }),
)

function dayLabel(iso: string): string {
  const day = dayOf(iso)
  if (day === 'today') return t('messaging.thread.today')
  if (day === 'yesterday') return t('messaging.thread.yesterday')
  return dayFormat.value.format(new Date(iso))
}

// Messages one person writes this soon after each other read as one run.
const RUN_MS = 5 * 60000

// Read receipts, while the room shows them: who has read up to each message.
const receipts = computed(() => readReceipts(room.value, th.value?.messages || [], me.value))

const readAt = computed(() => readTimes(room.value))

// When someone saw a message: the hour today, "Yesterday, 16:12", else the
// date and hour; nothing for a receipt with no time.
function seenWhen(at?: string): string {
  if (!at) return ''
  const day = dayOf(at)
  if (day === 'earlier') return editedFormat.value.format(new Date(at))
  const time = timeFormat.value.format(new Date(at))
  return day === 'today' ? time : t('messaging.thread.seenYesterday', { time })
}

function readerPerson(userID: string): AvatarPerson {
  const user = users.findByID(userID)
  return user
    ? userAvatarPerson($SystemAPI?.baseURL || '', user)
    : { id: userID, name: personName(userID) }
}

// The width a message's read receipts take at the end of its last line: up
// to three 24px faces and a count, each overlapping the last by 4px, the
// button's padding and a gap to the text. Nothing for nobody.
function seenRoom(readers: number): number {
  return readers ? 24 + (Math.min(readers, 4) - 1) * 20 + 4 + 8 : 0
}

// The message whose readers the popover lists, each with when they saw it.
const seenPop = ref<any>(null)
const seenID = ref('')
const seen = computed(() =>
  (receipts.value[seenID.value] || []).map(userID => ({
    userID,
    name: personName(userID),
    at: readAt.value[userID] || '',
    when: seenWhen(readAt.value[userID]),
  })),
)

// Pressed again, the faces close their list; another message's faces move
// the open list to them.
function askSeen(event: Event, row: { key: string }) {
  if (seenID.value === row.key) {
    seenPop.value?.hide()
    return
  }
  const moving = !!seenID.value
  seenID.value = row.key
  seenPop.value?.show(event)
  if (moving) nextTick(() => seenPop.value?.alignOverlay?.())
}

// Where the reader had read up to when the conversation opened: the line goes
// above the first message after it. A conversation never read before has none.
const newFrom = ref<{ roomID: string; after: number } | null>(null)
const firstNewID = computed(() => {
  const from = newFrom.value
  if (!from || from.roomID !== props.roomID) return ''
  const m = (th.value?.messages || []).find((x: any) => !x.pending && (x.seq || 0) > from.after)
  return m ? String(m.messageID) : ''
})

const rows = computed(() => {
  let lastDay = ''
  let before: any = null
  return (th.value?.messages || []).map((m: any) => {
    const readers = receipts.value[String(m.messageID)] || []
    const day = dayKey(m.createdAt)
    const newDay = day !== lastDay
    lastDay = day
    const mine = String(m.createdBy) === me.value
    const deleted = !!m.deletedAt
    // an answer nobody wrote: always a row of its own
    const assistant = !deleted && m.meta?.assistant ? m.meta.assistant : null
    // the first message not read starts a run, so the line names its writer
    const grouped =
      !assistant &&
      !newDay &&
      String(m.messageID) !== firstNewID.value &&
      !!before &&
      !before.meta?.assistant &&
      String(before.createdBy) === String(m.createdBy) &&
      Math.abs(new Date(m.createdAt).getTime() - new Date(before.createdAt).getTime()) < RUN_MS
    before = m
    return {
      grouped,
      assistant,
      askedBy: assistant?.askedBy ? personName(String(assistant.askedBy)) : '',
      key: String(m.messageID),
      day: newDay && m.createdAt ? dayLabel(m.createdAt) : '',
      newLine: String(m.messageID) === firstNewID.value,
      createdBy: String(m.createdBy),
      createdAt: m.createdAt,
      mine,
      author: mine
        ? t('messaging.you')
        : userDisplayName(users.findByID(String(m.createdBy))) || t('messaging.details.unknown'),
      time: m.createdAt ? timeFormat.value.format(new Date(m.createdAt)) : '',
      body: m.body,
      html: assistant ? '' : withLinks(withFaces(sanitizeHtml(String(m.body || '')))),
      emojiOnly: !assistant && !deleted && isEmojiOnly(htmlToText(String(m.body || ''))),
      readers,
      readPeople: readers.map(readerPerson),
      seenRoom: seenRoom(readers.length),
      seenBelow: !!readers.length && (!!assistant || !m.body),
      readLabel: readers.length
        ? t('messaging.thread.seenBy', { names: listNames(readers.map(personName), locale.value) })
        : '',
      mentionsMe: mentionsReader(m, me.value),
      pending: !!m.pending,
      failed: !!m.failed,
      deleted,
      edited: !deleted && !assistant && !!m.updatedAt,
      editedAt: m.updatedAt
        ? t('messaging.thread.editedAt', { time: editedFormat.value.format(new Date(m.updatedAt)) })
        : '',
      canEdit: mine && !deleted && !m.pending && !m.failed && may.value.edit,
      canDelete: mine && !deleted && !m.pending && !m.failed && may.value.delete,
      canReact: !deleted && !m.pending && !m.failed && may.value.send,
      reactions: deleted ? [] : reactionPills(m.reactions),
      attachments: deleted ? [] : m.meta?.attachments || [],
      replyTo: String(m.meta?.replyTo || ''),
      quote: m.quote ? quoteRow(m.quote) : null,
    }
  })
})

// A person's name as the thread shows it: You, or their name as the person
// may see it.
function personName(userID: string): string {
  if (userID === me.value) return t('messaging.you')
  return userDisplayName(users.findByID(userID)) || t('messaging.details.unknown')
}

// A message's emoji as pills: the count, whether the person's own is among
// them, and who put it there.
function reactionPills(groups: any[] | undefined) {
  return (groups || [])
    .filter(g => g?.emoji && g.userIDs?.length)
    .map(g => {
      const ids = g.userIDs.map(String)
      return {
        emoji: g.emoji,
        count: ids.length,
        mine: ids.includes(me.value),
        label: t('messaging.thread.reactedBy', {
          names: listNames(ids.map(personName), locale.value),
          emoji: g.emoji,
        }),
      }
    })
}

// --- Mentions ---

// Who the @ list offers, in this order: @Human while an assistant answers
// here, everyone while room mentions are on (not in a private conversation,
// where everyone is one), then the room's other people.
const mentionable = computed<Mentionable[]>(() => {
  const people = (room.value?.members || [])
    .map((m: any) => String(m.userID))
    .filter((id: string) => id !== me.value)
    .map((id: string) => {
      const user = users.findByID(id)
      return { userID: id, label: userDisplayName(user), handle: user?.handle || '' }
    })
    .filter((p: Mentionable) => p.label)
    .sort((a: Mentionable, b: Mentionable) => a.label.localeCompare(b.label))
  if (!direct.value && !$Settings?.get?.('messaging.roomMentionsDisabled', false)) {
    people.unshift({
      userID: EVERYONE,
      label: 'room',
      hint: t('messaging.mentions.everyone'),
      room: room.value,
    })
  }
  if (!$Settings?.get?.('messaging.assistant.disabled', false)) {
    people.unshift({
      ...ASSISTANT_PICK,
      hint: t('messaging.assistant.hint'),
      face: room.value?.assistantFace || {},
    })
  }
  return people
})

// --- Links ---
// The webapp's own origin: a link on it is one into @Human.
const origin = typeof window === 'undefined' ? '' : window.location.origin
// absent in the gallery, where a link is left to the browser
const router = inject(routerKey, null)

// What a link to something of kind is called when it is all the reader may
// know of it.
function kindWord(kind: string): string {
  const key = linkKindKey(kind)
  return te(key) ? t(key) : t('messaging.links.kinds.other')
}

// Each link into @Human as the chip the server named it, for this reader.
function withLinks(html: string): string {
  return decorateLinks(html, origin, href => chat.linkPreview(href), kindWord)
}

// A link into @Human opens in this tab, through the router; a modified
// click, or a path the router does not host, is left to the browser.
function openLink(e: MouseEvent) {
  const a = (e.target as HTMLElement | null)?.closest?.('a[href]')
  const href = a?.getAttribute('href')
  if (href && !e.defaultPrevented) handleInternalAnchorClick(router || undefined, e, href)
}

// The links into @Human the loaded messages hold, named in one batch.
watch(
  () =>
    (th.value?.messages || [])
      .filter((m: any) => !m.deletedAt)
      .flatMap((m: any) => internalLinks(String(m.body || ''), origin))
      .join('\n'),
  hrefs => {
    if (hrefs) chat.nameLinks(hrefs.split('\n'))
  },
  { immediate: true },
)

// A mention chip with its person's picture or initials, and the reader's
// own marked.
function withFaces(html: string): string {
  if (!html.includes('data-type="mention"')) return html
  const faced = decorateMentions(html, id => {
    const user = id === EVERYONE || id === ASSISTANT ? null : users.findByID(id)
    return user ? mentionAvatarOf($SystemAPI?.baseURL || '', user) : null
  })
  const doc = new DOMParser().parseFromString(faced, 'text/html')
  doc
    .querySelectorAll(`span[data-type="mention"][data-id="${ASSISTANT}"]`)
    .forEach(el => el.classList.add('mention-assistant'))
  if (me.value) {
    doc
      .querySelectorAll(`span[data-type="mention"][data-id="${CSS.escape(me.value)}"]`)
      .forEach(el => el.classList.add('mention-me'))
  }
  return doc.body.innerHTML
}

// The people who wrote here, reacted, are mentioned or can be, fetched when
// the store does not hold them.
watch(
  () =>
    [
      ...new Set([
        ...(th.value?.messages || []).flatMap((m: any) => [
          String(m.meta?.assistant ? m.meta.assistant.askedBy || '' : m.createdBy),
          ...(m.reactions || []).flatMap((g: any) => (g.userIDs || []).map(String)),
          ...mentionIDs(String(m.body || '')).filter(id => id !== EVERYONE && id !== ASSISTANT),
        ]),
        ...(room.value?.members || []).map((m: any) => String(m.userID)),
      ]),
    ]
      .filter(id => id && id !== '0')
      .join(),
  ids => {
    if (!ids) return
    Promise.resolve()
      .then(() => users.resolveUsers(ids.split(',')))
      .catch(() => {})
  },
  { immediate: true },
)

// --- Scrolling ---

const scroller = ref<HTMLElement | null>(null)

// Within this many pixels of the end, a new message keeps the reader there.
const NEAR_END = 120
// This close to the top, the page before is fetched.
const NEAR_START = 160

let atEnd = true

function toEnd() {
  nextTick(() => {
    const el = scroller.value
    if (el) el.scrollTop = el.scrollHeight
    atEnd = true
  })
}

async function older() {
  const el = scroller.value
  const state = th.value
  if (!el || !state?.cursor || state.loading) return
  const fromEnd = el.scrollHeight - el.scrollTop
  try {
    await chat.loadOlder(props.roomID)
  } catch {
    return
  }
  // The reader stays on the message they were looking at.
  await nextTick()
  if (scroller.value) scroller.value.scrollTop = scroller.value.scrollHeight - fromEnd
}

function onScroll() {
  const el = scroller.value
  if (!el) return
  atEnd = el.scrollHeight - el.scrollTop - el.clientHeight < NEAR_END
  if (el.scrollTop < NEAR_START) older()
}

// Back from the details a drawer showed in its place, the reader is where
// they left off: at the end if they were there, else as far from it.
let fromEndBeforeSwap = 0
watch(swapped, on => {
  const el = scroller.value
  if (on) {
    if (el) fromEndBeforeSwap = el.scrollHeight - el.scrollTop
    return
  }
  if (atEnd) return toEnd()
  nextTick(() => {
    if (scroller.value) scroller.value.scrollTop = scroller.value.scrollHeight - fromEndBeforeSwap
  })
})

// A message landing at the end is followed when the reader is already there,
// or wrote it.
watch(
  () => th.value?.messages.at(-1)?.messageID,
  (id, before) => {
    if (!id || id === before) return
    const last = th.value?.messages.at(-1)
    if (atEnd || String(last?.createdBy) === me.value) toEnd()
  },
)

// --- Announcing new messages ---
// A screen reader hears each message someone else sends while the thread is
// open, its author and its text, once; never the history a load or paging
// back brings, and at most the latest few after a gap.
const ANNOUNCE_MAX = 3
const announcement = ref('')

const newestSent = computed(() =>
  (th.value?.messages || []).reduce(
    (n: number, m: any) => (!m.pending && !m.failed && m.seq > n ? m.seq : n),
    0,
  ),
)

let heardRoom = ''
// The newest message already heard of; null until the thread has loaded.
let heardSeq: number | null = null

watch(
  () => [props.roomID, th.value?.loaded ? newestSent.value : -1] as const,
  ([roomID, newest]) => {
    if (roomID !== heardRoom || heardSeq === null || newest < 0) {
      heardRoom = roomID
      heardSeq = newest < 0 ? null : newest
      return
    }
    const since = heardSeq
    heardSeq = Math.max(since, newest)
    const fresh = (th.value?.messages || []).filter(
      (m: any) =>
        m.seq > since &&
        !m.pending &&
        !m.failed &&
        !m.deletedAt &&
        !m.meta?.assistant &&
        String(m.createdBy) !== me.value,
    )
    if (!fresh.length) return
    const text = fresh
      .slice(-ANNOUNCE_MAX)
      .map((m: any) =>
        t('messaging.thread.announce', {
          name: personName(String(m.createdBy)),
          text: messagePreview(m, count => t('messaging.files.count', { count }, count)),
        }),
      )
      .join(' ')
    // emptied first, so the same words said twice are heard twice
    announcement.value = ''
    nextTick(() => (announcement.value = text))
  },
  { immediate: true },
)

// --- The room on screen ---

let release: (() => void) | null = null

async function load() {
  const roomID = props.roomID
  try {
    await chat.loadLatest(roomID)
  } catch {
    return
  }
  if (roomID === props.roomID) arrive()
}

// Shows the room at the message asked for, else where the unread messages
// begin, else at its newest; then the box takes the caret.
async function arrive() {
  const at = props.openAt
  if (at) {
    if (!(await jumpTo(at, 'auto'))) toEnd()
    emit('opened-at', at)
  } else if (!(await toNew())) {
    toEnd()
  }
  focusBox()
}

// How much of what was read stays above the line, for context.
const NEW_CONTEXT = 72

// Scrolls the line to near the top, reading older pages to reach it.
async function toNew(): Promise<boolean> {
  const roomID = props.roomID
  const from = newFrom.value
  if (!from || from.roomID !== roomID) return false
  for (let i = 0; i < 10; i++) {
    const state = chat.thread(roomID)
    const oldest = state.messages[0]?.seq || 0
    if (!state.cursor || (oldest && oldest <= from.after + 1)) break
    if (!(await chat.loadOlder(roomID).catch(() => false))) break
  }
  if (roomID !== props.roomID) return false
  await nextTick()
  const el = scroller.value
  const line = el?.querySelector('[data-testid="messaging-new-line"]') as HTMLElement | null
  if (!el || !line) return false
  el.scrollTop += line.getBoundingClientRect().top - el.getBoundingClientRect().top - NEW_CONTEXT
  atEnd = el.scrollHeight - el.scrollTop - el.clientHeight < NEAR_END
  return true
}

// On a device with a mouse, the box takes the caret as a conversation opens.
function focusBox() {
  if (!may.value.send || !finePointer()) return
  nextTick(() => composer.value?.focus?.())
}

watch(
  () => (room.value ? props.roomID : ''),
  roomID => {
    release?.()
    release = null
    if (props.detailsSwap) detailsOpen.value = false
    newFrom.value = null
    if (!roomID) return
    // read before opening marks the room read
    const opened = chat.findRoom(roomID)
    const seen = opened?.lastReadSeq || 0
    if (seen > 0 && (opened?.lastSeq || 0) > seen) newFrom.value = { roomID, after: seen }
    const state = chat.thread(roomID)
    release = chat.watch(roomID)
    if (state.loaded) arrive()
    else load()
  },
  { immediate: true },
)

// A message asked for while its room is already open.
watch(
  () => props.openAt,
  at => {
    if (at && room.value && th.value?.loaded) arrive()
  },
)

onBeforeUnmount(() => {
  release?.()
  dropUploads(props.roomID)
})

// --- Writing ---

function post(body: string, attachments: any[] = [], replyTo = '') {
  // A message that fails stays on screen, marked, with Try again.
  chat.post(props.roomID, body, attachments, replyTo).catch(() => {})
  toEnd()
}

function send(text: string, mentions: MentionPick[] = []) {
  const files = uploads.value.map(u => ({ ...u.attachment, localURL: u.previewURL }))
  uploads.value = []
  uploadsNotice.value = ''
  const replyTo = replying.value?.messageID || ''
  replying.value = null
  post(text.trim() ? textToHTML(text, mentions) : '', files, replyTo)
}

function retry(row: { key: string; body: string; attachments: any[]; replyTo: string }) {
  chat.discard(props.roomID, row.key)
  post(row.body, row.attachments, row.replyTo)
}

// --- Replies ---

// The message the next one replies to, as a reply to it will quote it.
const replying = ref<ReturnType<typeof quoteRow> | null>(null)
const composer = ref<any>(null)
watch(
  () => props.roomID,
  () => (replying.value = null),
)

const filesCount = (count: number) => t('messaging.files.count', { count }, count)

// A quote as a row shows it: who wrote the original, what it says now, and
// the colour of their face for the rule beside it.
function quoteRow(q: any) {
  const createdBy = String(q.createdBy || '')
  const user = q.assistant ? null : users.findByID(createdBy)
  return {
    messageID: String(q.messageID),
    createdBy,
    assistant: q.assistant || '',
    face: q.assistantFace || {},
    who: q.assistant || (createdBy === me.value ? t('messaging.you') : personName(createdBy)),
    text: q.deleted ? t('messaging.thread.deleted') : quoteExcerpt(q, filesCount),
    deleted: !!q.deleted,
    tone: user ? userAvatarColors(user).bgColor || '' : '',
  }
}

function startReply(row: any) {
  const held = th.value?.messages.find((m: any) => String(m.messageID) === row.key)
  if (!held) return
  const q = quoteRow(quoteOf(held))
  // the line above the box takes room from the thread; its end stays in view
  const stay = atEnd
  replying.value = q
  if (stay) toEnd()
  nextTick(() => composer.value?.$el?.querySelector('textarea')?.focus())
}

// Scrolls to a message, reading older pages to reach it, and lights it up.
const flashed = ref('')
async function jumpTo(messageID: string, behavior: 'auto' | 'instant' | 'smooth' = 'smooth') {
  if (!(await chat.loadUntil(props.roomID, messageID).catch(() => false))) return false
  await nextTick()
  const el = scroller.value?.querySelector(`[data-message-id="${CSS.escape(messageID)}"]`)
  if (!el) return false
  el.scrollIntoView({ block: 'center', behavior })
  flashed.value = messageID
  setTimeout(() => {
    if (flashed.value === messageID) flashed.value = ''
  }, 1600)
  return true
}

// --- Files for the next message ---

interface PickedFile {
  key: string
  name: string
  progress: number
  failed?: boolean
  error?: string
  previewURL?: string
  attachment?: any
}

const MAX_FILES = 10
const MAX_BYTES = 25 * 1024 * 1024

const uploads = ref<PickedFile[]>([])
const uploadsReady = computed(() => uploads.value.every(u => u.attachment))
let pickedSeq = 0

function attach(files: File[]) {
  const roomID = props.roomID
  const room = MAX_FILES - uploads.value.length
  for (const file of files.slice(0, Math.max(0, room))) {
    const picked = reactive<PickedFile>({
      key: `file-${++pickedSeq}`,
      name: file.name,
      progress: 0,
      previewURL: file.type.startsWith('image/') ? URL.createObjectURL(file) : undefined,
    })
    uploads.value.push(picked)
    if (file.size > MAX_BYTES) {
      picked.failed = true
      picked.error = t('messaging.files.tooLarge')
      continue
    }
    chat
      .upload(roomID, file, share => (picked.progress = share))
      .then(att => {
        picked.progress = 1
        if (roomID !== props.roomID || !uploads.value.includes(picked)) {
          chat.discardUpload(roomID, att.attachmentID).catch(() => {})
          return
        }
        picked.attachment = att
      })
      .catch(() => {
        picked.failed = true
        picked.error = t('messaging.files.uploadFailed')
      })
  }
  if (files.length > room) {
    uploadsNotice.value = t('messaging.files.tooMany', { max: MAX_FILES })
  }
}

const uploadsNotice = ref('')

function removeUpload(key: string) {
  const i = uploads.value.findIndex(u => u.key === key)
  if (i < 0) return
  const [u] = uploads.value.splice(i, 1)
  if (u.previewURL) URL.revokeObjectURL(u.previewURL)
  if (u.attachment) chat.discardUpload(props.roomID, u.attachment.attachmentID).catch(() => {})
  uploadsNotice.value = ''
}

// Files picked and not sent are taken back when the conversation changes.
function dropUploads(roomID: string) {
  for (const u of uploads.value) {
    if (u.previewURL) URL.revokeObjectURL(u.previewURL)
    if (u.attachment) chat.discardUpload(roomID, u.attachment.attachmentID).catch(() => {})
  }
  uploads.value = []
  uploadsNotice.value = ''
}

// Files dragged over the conversation are dropped into the message box.
const dragging = ref(false)
let dragDepth = 0
const carriesFiles = (e: DragEvent) => !!e.dataTransfer?.types?.includes('Files')

function onDragEnter(e: DragEvent) {
  if (!room.value || !may.value.send || !carriesFiles(e)) return
  e.preventDefault()
  dragDepth++
  dragging.value = true
}

function onDragOver(e: DragEvent) {
  if (!room.value || !may.value.send || !carriesFiles(e)) return
  e.preventDefault()
  if (e.dataTransfer) e.dataTransfer.dropEffect = 'copy'
}

function onDragLeave() {
  dragDepth = Math.max(0, dragDepth - 1)
  if (!dragDepth) dragging.value = false
}

function onDrop(e: DragEvent) {
  dragDepth = 0
  dragging.value = false
  if (!room.value || !may.value.send || !carriesFiles(e)) return
  e.preventDefault()
  const files = Array.from(e.dataTransfer?.files || [])
  if (files.length) attach(files)
}

// --- Editing and deleting one's own messages ---

const editingID = ref('')
const editText = ref('')
const editSaving = ref(false)
const editFailed = ref(false)
let editBox: any = null

function setEditBox(el: any) {
  editBox = el
}

// The edit box's own @ list, starting from the mentions the message has.
const editListID = `messaging-edit-mentions-${Math.random().toString(36).slice(2, 9)}`
const editMentions = useMentionPicker({
  text: editText,
  textarea: () => editBox?.$el,
  candidates: mentionable,
})

function onEditKeydown(e: KeyboardEvent) {
  if (editMentions.onKeydown(e)) return
  const plain = !e.shiftKey && !e.ctrlKey && !e.altKey && !e.metaKey
  if (e.key === 'Enter' && plain) {
    e.preventDefault()
    saveEdit()
  } else if (e.key === 'Escape') {
    e.preventDefault()
    cancelEdit()
  }
}

function onEditCaret(e: KeyboardEvent) {
  if (['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(e.key)) editMentions.update()
}

function startEdit(row: { key: string; body: string }) {
  editingID.value = row.key
  editText.value = htmlToText(row.body)
  editMentions.reset(mentionPicks(row.body))
  editFailed.value = false
  nextTick(() => {
    const el: HTMLTextAreaElement | undefined = editBox?.$el
    if (!el) return
    el.focus({ preventScroll: true })
    el.setSelectionRange(el.value.length, el.value.length)
    // the box and its buttons in full, the last message's included
    el.closest('[data-testid="messaging-edit"]')?.scrollIntoView({ block: 'nearest' })
  })
}

function cancelEdit() {
  editingID.value = ''
  editSaving.value = false
  editFailed.value = false
}

async function saveEdit() {
  const row = rows.value.find(r => r.key === editingID.value)
  const text = editText.value.trim()
  if (!row || editSaving.value) return
  if ((!text && !row.attachments.length) || text === htmlToText(row.body)) {
    cancelEdit()
    return
  }
  editSaving.value = true
  editFailed.value = false
  try {
    await chat.editMessage(props.roomID, row.key, textToHTML(text, editMentions.picks.value))
    cancelEdit()
  } catch {
    editFailed.value = true
  } finally {
    editSaving.value = false
  }
}

// ↑ in an empty message box edits the person's last message.
function editLast() {
  const row = [...rows.value].reverse().find(r => r.canEdit)
  if (row) startEdit(row)
}

const deletePop = ref<any>(null)
const deletingID = ref('')
const deleteSaving = ref(false)
const deleteFailed = ref(false)

function askDelete(event: Event, row: { key: string }) {
  deletingID.value = row.key
  deleteFailed.value = false
  deletePop.value?.show(event)
}

function onDeleteHide() {
  if (!deleteSaving.value) deletingID.value = ''
}

async function confirmDelete() {
  const messageID = deletingID.value
  if (!messageID || deleteSaving.value) return
  deleteSaving.value = true
  deleteFailed.value = false
  try {
    await chat.deleteMessage(props.roomID, messageID)
    deleteSaving.value = false
    deletePop.value?.hide()
    deletingID.value = ''
  } catch {
    deleteFailed.value = true
    deleteSaving.value = false
  }
}

// --- Reacting ---

const reactPop = ref<any>(null)
const picker = ref<any>(null)
const reactingID = ref('')
// The emoji to react with, loaded the first time React is opened.
const emojiData = shallowRef<EmojiEntry[]>([])

function askReact(event: Event, row: { key: string }) {
  reactingID.value = row.key
  reactPop.value?.show(event)
  if (!emojiData.value.length) {
    loadEmojiData().then(list => {
      emojiData.value = list
    })
  }
}

function onReactShow() {
  nextTick(() => picker.value?.reset?.())
}

// A refused reaction is undone on screen by the store.
function toggleReaction(messageID: string, emoji: string, mine: boolean) {
  const go = mine ? chat.unreact : chat.react
  go(props.roomID, messageID, emoji).catch(() => {})
}

function pickReaction(picked: { emoji?: string }) {
  const messageID = reactingID.value
  reactPop.value?.hide()
  if (!messageID || !picked?.emoji) return
  const row = rows.value.find(r => r.key === messageID)
  if (row?.reactions.some(r => r.emoji === picked.emoji && r.mine)) return
  toggleReaction(messageID, picked.emoji, false)
}

// Another conversation on screen leaves any edit, delete, reaction or picked
// file behind.
watch(
  () => props.roomID,
  (_, before) => {
    if (before) dropUploads(before)
    cancelEdit()
    deletePop.value?.hide()
    reactPop.value?.hide()
  },
)
</script>

<style scoped>
/* A day's label, ruled on both sides across the thread. */
.new-line {
  color: var(--p-red-500);
}
.new-line::before {
  content: '';
  flex: 1;
  height: 1px;
  background: var(--p-red-500);
}
.day-line::before,
.day-line::after {
  content: '';
  flex: 1;
  height: 1px;
  background: var(--p-content-border-color);
}
/* What a reply answers: a card like the one above the box while replying,
   edged in the colour of its writer's face (violet for an assistant), with
   their name and the start of what they wrote. */
.reply-quote {
  display: flex;
  flex-direction: column;
  gap: 0.125rem;
  width: fit-content;
  max-width: 100%;
  margin-block: 0.25rem 0.375rem;
  padding-block: 0.5rem;
  padding-inline: 0.75rem;
  border: 1px solid var(--p-content-border-color);
  border-inline-start: 3px solid var(--reply-tone, var(--p-content-border-color));
  border-radius: var(--p-content-border-radius);
  background: var(--p-content-background);
  color: inherit;
  text-align: start;
  cursor: pointer;
}
.reply-quote.is-assistant {
  --reply-tone: var(--p-violet-500, #8b5cf6);
}
.reply-quote:hover {
  background: var(--p-content-hover-background);
}
.reply-quote:hover .reply-quote-text {
  color: var(--p-text-color);
}
.reply-quote:focus-visible {
  outline: 2px solid var(--p-primary-color);
  outline-offset: 2px;
}
.reply-quote-text {
  overflow-wrap: anywhere;
}
/* The message the next one replies to, above the box: a card edged in the
   colour of its writer's face, violet for an assistant. */
.reply-card {
  display: flex;
  align-items: flex-start;
  gap: 0.5rem;
  margin-block-end: 0.375rem;
  padding-block: 0.5rem;
  padding-inline: 0.75rem 0.375rem;
  border: 1px solid var(--p-content-border-color);
  border-inline-start: 3px solid var(--reply-tone, var(--p-content-border-color));
  border-radius: var(--p-content-border-radius);
  background: var(--p-content-background);
}
.reply-card.is-assistant {
  --reply-tone: var(--p-violet-500, #8b5cf6);
}
.reply-card:hover {
  background: var(--p-content-hover-background);
}
.reply-card-main {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 0.125rem;
  min-width: 0;
  padding: 0;
  border: 0;
  background: none;
  color: inherit;
  text-align: start;
  cursor: pointer;
}
.reply-card-main:focus-visible {
  outline: 2px solid var(--p-primary-color);
  outline-offset: 2px;
}
/* The message a quote was clicked for, lit for a moment. */
.message-row.is-flashed {
  background: color-mix(in srgb, var(--p-primary-color) 14%, transparent);
  transition: background-color 0.6s;
}
/* The read receipts of one message, pressed for who saw it and when. */
.seen-button {
  cursor: pointer;
  padding: 2px;
}
.seen-button:hover,
.seen-button:focus-visible,
.seen-button[aria-expanded='true'] {
  background-color: var(--p-content-hover-background);
  box-shadow: 0 0 0 1px var(--p-content-border-color);
}
/* Read receipts hang a little under the last line, clear of the one above. */
.message-row.has-seen {
  padding-bottom: 0.375rem;
}
/* A message with no line of text to end (an assistant's card, files alone)
   keeps its read receipts under it. */
.message-row.has-seen-below {
  padding-bottom: 1.875rem;
}
/* Room at the end of a message's last line for its read receipts, so the
   text wraps under them only when that line is full. */
.message-body.has-seen :deep(> :last-child::after) {
  content: '';
  display: inline-block;
  width: var(--seen-room);
  height: 1px;
}
.seen-button:focus-visible {
  outline: 2px solid var(--p-primary-color);
  outline-offset: 2px;
}

/* A message of one to three emoji and nothing else, drawn large. */
.message-body.is-emoji-only {
  font-size: 2.25rem;
  line-height: 1.2;
}
/* The details beside the conversation: a card like the shell's drawers. */
.details-card {
  margin: 0 0.75rem 0.75rem 0.5rem;
  background-color: var(--p-content-background);
  border: 1px solid var(--p-content-border-color);
  border-radius: var(--p-border-radius-xl);
  box-shadow: var(--p-overlay-popover-shadow);
  overflow: hidden;
}
/* A message is a line of chat, not a document: its paragraphs sit close. */
.message-body :deep(p) {
  margin: 0;
}
.message-body :deep(p + p) {
  margin-top: 0.25rem;
}
/* Hover effects ease in and out at one pace, and hold still for reduced motion. */
.message-row,
.reply-quote,
.reply-card,
.seen-button {
  transition: background-color 180ms cubic-bezier(0.2, 0, 0, 1);
}
.message-actions,
.run-time {
  transition: opacity 180ms cubic-bezier(0.2, 0, 0, 1);
}
@media (prefers-reduced-motion: reduce) {
  .message-row,
  .reply-quote,
  .reply-card,
  .seen-button,
  .message-actions,
  .run-time {
    transition: none;
  }
}
/* A row lights up under the pointer, while it is being edited or its delete
   is being asked: a wash of the text colour, which reads on the drawer's
   surface and on the page's ground alike, in either theme. */
.message-row:hover,
.message-row:has(:focus-visible),
.message-row.is-active {
  background: color-mix(in srgb, var(--p-text-color) 6%, transparent);
}
/* A message's React, Edit and Delete show to the keyboard as to the pointer. */
.message-row:has(:focus-visible) .message-actions,
.message-row:has(:focus-visible) .run-time {
  opacity: 1;
}
/* The picture beside a message, or the room it leaves in a run: a medium
   avatar's width, and the assistant's tile that avatar's square. */
.message-face {
  width: 34px;
}
.message-tile {
  height: 34px;
}
/* A message that calls on the reader, by name or as everyone: a warm wash
   and a bar on its start side, kept under the pointer. Their own chip in it
   wears the primary colour. */
.message-row.mentions-me {
  background: color-mix(in srgb, var(--p-amber-400) 12%, transparent);
  box-shadow: inset 3px 0 0 var(--p-amber-500);
}
.message-row.mentions-me:dir(rtl) {
  box-shadow: inset -3px 0 0 var(--p-amber-500);
}
.message-row.mentions-me:hover,
.message-row.mentions-me:has(:focus-visible),
.message-row.mentions-me.is-active {
  background: color-mix(in srgb, var(--p-amber-400) 18%, transparent);
}
.message-body :deep(.mention.mention-me) {
  background: color-mix(in srgb, var(--p-primary-color) 14%, transparent);
  border-color: color-mix(in srgb, var(--p-primary-color) 40%, transparent);
}
/* @Human in the assistant's violet. */
.message-body :deep(.mention.mention-assistant) {
  background: color-mix(in srgb, var(--p-violet-500, #8b5cf6) 14%, transparent);
  border-color: color-mix(in srgb, var(--p-violet-500, #8b5cf6) 40%, transparent);
  color: var(--p-violet-600, #7c3aed);
}
/* An emoji on a message: a rounded pill with its count, the person's own
   tinted with the primary colour. */
.reaction-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  min-height: 1.75rem;
  padding: 0 0.5625rem;
  border: 1px solid var(--p-content-border-color);
  border-radius: 999px;
  background: var(--p-content-background);
  color: var(--p-text-muted-color);
  font-size: 0.75rem;
  line-height: 1.375rem;
  cursor: pointer;
  transition:
    background-color 180ms cubic-bezier(0.2, 0, 0, 1),
    border-color 180ms cubic-bezier(0.2, 0, 0, 1),
    opacity 180ms cubic-bezier(0.2, 0, 0, 1);
}
@media (prefers-reduced-motion: reduce) {
  .reaction-pill {
    transition: none;
  }
}
.reaction-pill:hover {
  background: var(--p-content-hover-background);
  border-color: var(--p-text-muted-color);
}
.reaction-pill:focus-visible {
  outline: 2px solid var(--p-primary-color);
  outline-offset: 1px;
}
.reaction-pill.is-mine {
  background: color-mix(in srgb, var(--p-primary-color) 10%, transparent);
  border-color: var(--p-primary-color);
  color: var(--p-primary-color);
}
.reaction-pill.is-add {
  padding: 0 0.5rem;
}
.reaction-pill.is-add i {
  font-size: 1rem;
}
.reaction-emoji {
  font-size: 1rem;
}
.reaction-count {
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
/* An edited message's mark follows its last line. */
.message-body.is-edited,
.message-body.is-edited :deep(> :last-child) {
  display: inline;
}
</style>
