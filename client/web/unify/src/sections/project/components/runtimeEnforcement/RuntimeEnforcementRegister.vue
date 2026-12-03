<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="rte-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="rte-counts"
      >
        {{ countLine }}
      </span>
    </SectionLead>

    <RegisterToolbar
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t(`${T}.search`)"
      test-id="rte"
    >
      <template #actions>
        <Button
          v-if="editable"
          :label="$t(`${T}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="rte-new"
          @click="open('new')"
        />
        <span
          v-if="!loading && items.length"
          class="self-center text-xs whitespace-normal break-words"
          :class="
            unwatched ? 'font-semibold text-amber-600 dark:text-amber-400' : 'text-muted-color'
          "
          data-test-id="rte-unwatched"
        >
          {{ $t(`${T}.unwatched`, { count: unwatched }, unwatched) }}
        </span>
      </template>
    </RegisterToolbar>

    <CPanel flush v-if="view === 'list'">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="id"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="rte-table"
        @row-click="open($event.data.id)"
      >
        <Column :header="$t(`${T}.columns.enforcement`)">
          <template #body="{ data: e }">
            <div class="flex flex-col gap-1 min-w-0" :data-test-id="`rte-row-${e.id}`">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-item-title">
                  {{ e.title || $t(`${T}.untitled`) }}
                </span>
                <StatusPill :tone="STATUS_TONE[e.status]">
                  {{ $t(`${T}.statuses.${e.status}`) }}
                </StatusPill>
              </div>
              <span class="text-caption">
                {{ targetLine(e) }}
              </span>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.terms`)">
          <template #body="{ data: e }">
            <div class="flex flex-col items-start gap-1.5">
              <div class="flex flex-wrap items-center gap-1.5">
                <CTypeChip :icon="STAGE_ICON[e.stage]" :data-test-id="`rte-row-stage-${e.id}`">
                  {{ $t(`${T}.stages.${e.stage}.short`) }}
                </CTypeChip>
                <CTypeChip :icon="KIND_ICON[e.kind]" :data-test-id="`rte-row-kind-${e.id}`">
                  {{ $t(`${T}.checkKinds.${e.kind}.short`) }}
                </CTypeChip>
              </div>
              <div class="flex flex-wrap items-center gap-1.5">
                <span
                  v-for="x in checksOf(e).slice(0, LIST_TERMS)"
                  :key="x"
                  class="inline-flex items-center rounded-md border border-surface bg-emphasis px-2 py-0.5 text-xs text-color whitespace-normal break-words"
                  :class="{ 'font-mono': MONO_KINDS.includes(e.kind) }"
                >
                  {{ entryLabel(e.kind, x) }}
                </span>
                <span
                  v-if="checksOf(e).length > LIST_TERMS"
                  class="text-xs font-semibold text-muted-color"
                >
                  {{ $t(`${T}.moreTerms`, { count: checksOf(e).length - LIST_TERMS }) }}
                </span>
                <span v-if="!checksOf(e).length" class="text-xs text-muted-color">
                  {{ countLabel(e) }}
                </span>
              </div>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.action`)">
          <template #body="{ data: e }">
            <div class="flex flex-col items-start gap-1">
              <CTypeChip :icon="ACTION_ICON[e.action]">
                {{ $t(`${T}.actions.${e.action}.short`) }}
              </CTypeChip>
              <span v-if="sourceLine(e)" class="text-caption">
                {{ sourceLine(e) }}
              </span>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.fired`)">
          <template #body="{ data: e }">
            <span class="text-xs font-semibold text-color whitespace-normal break-words">
              {{ firesLine(e) }}
            </span>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.watching`)">
          <template #body="{ data: e }">
            <span
              class="text-xs whitespace-normal break-words"
              :class="
                watching(e).length
                  ? 'text-muted-color'
                  : 'font-semibold text-amber-600 dark:text-amber-400'
              "
            >
              {{ $t(`${T}.ruleWatching`, { count: watching(e).length }, watching(e).length) }}
            </span>
          </template>
        </Column>
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: e }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(e)"
                :label="menuLabel(e)"
                :test-id="`rte-row-menu-${e.id}`"
              />
            </span>
          </template>
        </Column>
        <template #empty>
          <CTableSkeleton v-if="pending" />
          <CEmptyState v-else-if="emptyState" bare :data-test-id="emptyState.id">
            {{ emptyState.text }}
          </CEmptyState>
        </template>
      </DataTable>
    </CPanel>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else-if="pending"
      loading
    />

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      v-else
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      data-test-id="rte-grid"
    >
      <CCard
        v-for="e in paged"
        :key="e.id"
        :items="menuOf(e)"
        :menu-label="menuLabel(e)"
        :menu-test-id="`rte-menu-${e.id}`"
        :title="e.title || $t(`${T}.untitled`)"
        :subtitle="targetLine(e)"
        :icon="ownOver(e, ENFORCEMENT).icon"
        :hue="ownOver(e, ENFORCEMENT).hue"
        clickable
        :data-test-id="`rte-card-${e.id}`"
        @click="open(e.id)"
      >
        <template #aside>
          <StatusPill :tone="STATUS_TONE[e.status]" :data-test-id="`rte-status-${e.id}`">
            {{ $t(`${T}.statuses.${e.status}`) }}
          </StatusPill>
        </template>

        <div class="rounded-lg border border-surface bg-emphasis px-3 py-2.5 flex flex-col gap-2">
          <span
            class="text-xs font-semibold uppercase tracking-wide text-muted-color"
            :data-test-id="`rte-checks-${e.id}`"
          >
            {{ $t(`${T}.stages.${e.stage}.short`) }} · {{ countLabel(e) }}
          </span>
          <div v-if="checksOf(e).length" class="flex flex-wrap gap-1.5">
            <span
              v-for="x in checksOf(e).slice(0, CARD_TERMS)"
              :key="x"
              class="inline-flex items-center rounded-md border border-surface bg-surface px-2 py-0.5 text-xs text-color whitespace-normal break-words"
              :class="{ 'font-mono': MONO_KINDS.includes(e.kind) }"
            >
              {{ entryLabel(e.kind, x) }}
            </span>
            <span
              v-if="checksOf(e).length > CARD_TERMS"
              class="inline-flex items-center px-1 text-xs font-semibold text-muted-color"
            >
              {{ $t(`${T}.moreTerms`, { count: checksOf(e).length - CARD_TERMS }) }}
            </span>
          </div>
        </div>

        <template #chips>
          <CTypeChip :icon="KIND_ICON[e.kind]" :data-test-id="`rte-kind-${e.id}`">
            {{ $t(`${T}.checkKinds.${e.kind}.short`) }}
          </CTypeChip>
          <CTypeChip :icon="ACTION_ICON[e.action]" :data-test-id="`rte-action-${e.id}`">
            {{ $t(`${T}.actions.${e.action}.short`) }}
          </CTypeChip>
          <span v-if="sourceLine(e)" class="text-caption">
            {{ sourceLine(e) }}
          </span>
          <span class="text-xs font-semibold text-color" :data-test-id="`rte-fires-${e.id}`">
            {{ firesLine(e) }}
          </span>
        </template>

        <template #meta>
          <span
            :class="
              watching(e).length
                ? 'text-muted-color'
                : 'font-semibold text-amber-600 dark:text-amber-400'
            "
            :data-test-id="`rte-watching-${e.id}`"
          >
            {{ $t(`${T}.ruleWatching`, { count: watching(e).length }, watching(e).length) }}
          </span>
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="rte" />
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="rte-panel">
    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectRuntimeEnforcement')"
      :conflict="saving.conflict.value"
      :busy="saveStatus === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
    <PanelHeader
      :title="draft.title || $t(`${T}.untitled`)"
      :subtitle="headLine"
      :icon="ownOver(draft, ENFORCEMENT).icon"
      :tint="ownOver(draft, ENFORCEMENT).hue"
      :back-label="$t(`${T}.back`)"
      :delete-label="$t(`${T}.delete`)"
      :deletable="!!draft.id && itemDeletable"
      :editable="itemEditable"
      savable
      :save-label="draft.id ? '' : $t('project.console.panel.create')"
      :dirty="dirty"
      :status="saveStatus"
      :saved-at="savedAt"
      :error="saveError"
      @back="close"
      @save="saving.save"
      @delete="remove"
    >
      <template #tags>
        <StatusPill :tone="STATUS_TONE[draft.status]" data-test-id="rte-panel-status">
          {{ $t(`${T}.statuses.${draft.status}`) }}
        </StatusPill>
      </template>
      <template v-if="itemEditable && draft.id" #actions>
        <Button
          :label="$t(`${T}.duplicate`)"
          icon="pi pi-copy"
          size="small"
          severity="secondary"
          outlined
          :disabled="dirty"
          data-test-id="rte-panel-duplicate"
          @click="duplicate(original)"
        />
      </template>
    </PanelHeader>

    <ReadOnlyNotice
      v-if="editable && draft.id && !itemEditable"
      class="mt-3"
      data-test-id="item-read-only"
    >
      {{
        $t(
          `project.console.panel.readOnlyItem.runtimeEnforcement${itemDeletable ? '' : 'NoDelete'}`,
        )
      }}
    </ReadOnlyNotice>

    <PanelBody aside-first class="flex flex-col gap-4">
      <template #aside>
        <CPanel data-test-id="rte-settings">
          <CFormGroup input-id="rte-title" :label="$t(`${T}.fields.title`)">
            <InputText
              id="rte-title"
              v-model="draft.title"
              :placeholder="$t(`${T}.fields.titlePlaceholder`)"
              :disabled="!itemEditable"
              data-test-id="rte-title"
            />
            <template #description>{{ $t(`${T}.fields.titleHint`) }}</template>
          </CFormGroup>
          <ItemTileInput
            :icon="draft.icon"
            :color="draft.color"
            :disabled="!itemEditable"
            test-id="rte"
            @update:icon="draft.icon = $event || ''"
            @update:color="draft.color = $event || ''"
          />

          <CFormGroup input-id="rte-system" :label="$t(`${T}.fields.aiSystem`)">
            <CInputSelect
              :model-value="draft.aiSystemID || NONE"
              input-id="rte-system"
              :options="systemOptions"
              option-label="label"
              option-value="value"
              :pt="WRAP"
              :disabled="!itemEditable"
              data-test-id="rte-system"
              @update:model-value="pickSystem(unNone($event))"
            />
          </CFormGroup>

          <CFormGroup input-id="rte-target" :label="$t(`${T}.fields.target`)">
            <CInputSelect
              :model-value="draft.resourceRef || NONE"
              input-id="rte-target"
              :options="targetOptions"
              option-label="label"
              option-value="value"
              :pt="WRAP"
              :disabled="!itemEditable || !draft.aiSystemID || !targets.length"
              data-test-id="rte-target"
              @update:model-value="draft.resourceRef = unNone($event)"
            />
            <template #description>
              <span
                v-if="draft.aiSystemID && !targets.length"
                class="block rounded-md border border-amber-200 bg-amber-50 px-2.5 py-2 text-amber-800 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-200"
                data-test-id="rte-target-none"
              >
                {{ $t(`${T}.fields.targetNone`) }}
              </span>
              <template v-else>{{ $t(`${T}.fields.targetHint`) }}</template>
            </template>
          </CFormGroup>

          <CFormGroup input-id="rte-scenario" :label="$t(`${T}.fields.scenario`)">
            <CInputSelect
              :model-value="draft.riskScenarioID || NONE"
              input-id="rte-scenario"
              :options="scenarioOptions"
              option-label="label"
              option-value="value"
              :pt="WRAP"
              :disabled="!itemEditable"
              data-test-id="rte-scenario"
              @update:model-value="draft.riskScenarioID = unNone($event)"
            />
            <template #description>{{ $t(`${T}.fields.scenarioHint`) }}</template>
          </CFormGroup>

          <CFormGroup v-if="draft.kind === 'terms'" :label="$t(`${T}.fields.matching`)">
            <CSegmented
              option-value="key"
              v-model="draft.matching"
              :options="matchingOptions"
              :disabled="!itemEditable"
              fluid
              test-id="rte-matching"
            />
            <template #description>{{ $t(`${T}.matchings.${draft.matching}.hint`) }}</template>
          </CFormGroup>

          <CFormGroup :label="$t(`${T}.fields.status`)">
            <CSegmented
              option-value="key"
              v-model="draft.status"
              :options="statusOptions"
              :disabled="!itemEditable"
              fluid
              test-id="rte-state"
            />
            <template #description>
              <span
                v-if="activeNeeds"
                class="block rounded-md border border-amber-200 bg-amber-50 px-2.5 py-2 text-amber-800 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-200"
                data-test-id="rte-active-needs"
              >
                {{ $t(`${T}.activeNeeds.${activeNeeds}`) }}
              </span>
              <template v-else>{{ $t(`${T}.statusHints.${draft.status}`) }}</template>
            </template>
          </CFormGroup>

          <CFormGroup input-id="rte-notes" :label="$t(`${T}.fields.notes`)">
            <MarkdownTextarea
              id="rte-notes"
              v-model="draft.notes"
              rows="3"
              auto-resize
              :placeholder="$t(`${T}.fields.notesPlaceholder`)"
              :disabled="!itemEditable"
              data-test-id="rte-notes"
            />
          </CFormGroup>

          <CFormGroup input-id="rte-owner" :label="$t(`${T}.fields.owner`)">
            <CInputUser
              :placeholder="$t('project.console.panel.noOwner')"
              v-model="draft.ownerID"
              input-id="rte-owner"
              :users="members.map(m => m.id)"
              :disabled="!itemEditable"
              data-test-id="rte-owner"
            />
          </CFormGroup>

          <div
            v-if="draft.id"
            class="border-t border-surface pt-3 text-xs text-muted-color"
            data-test-id="rte-updated"
          >
            {{ updatedLine(draft) }}
          </div>
        </CPanel>
      </template>

      <CPanel
        :title="$t(`${T}.checks.title`)"
        :description="$t(`${T}.checks.hint`)"
        data-test-id="rte-checks"
      >
        <CInputChoices
          :model-value="draft.stage"
          :options="stageOptions"
          :label="$t(`${T}.checks.stage`)"
          :disabled="!itemEditable"
          cards
          layout="grid"
          :columns="2"
          input-id="rte-stage"
          @update:model-value="draft.stage = $event"
        />
        <CInputChoices
          :model-value="draft.kind"
          :options="kindOptions"
          :label="$t(`${T}.checks.kind`)"
          :disabled="!itemEditable"
          cards
          layout="grid"
          :columns="2"
          input-id="rte-kind"
          @update:model-value="draft.kind = $event"
        />
      </CPanel>

      <CPanel
        :title="$t(`${T}.whenFound`)"
        :description="$t(`${T}.whenFoundHint`)"
        data-test-id="rte-action"
      >
        <div class="flex flex-col gap-2" role="radiogroup">
          <button
            v-for="a in allowedActions"
            :key="a"
            type="button"
            role="radio"
            :aria-checked="draft.action === a"
            :disabled="!itemEditable"
            class="w-full rounded-lg border px-3.5 py-3 text-start transition-colors disabled:cursor-default"
            :class="
              draft.action === a
                ? [
                    ROSE.bg,
                    'border-rose-300 dark:border-rose-700 ring-1 ring-rose-200 dark:ring-rose-800',
                  ]
                : 'border-surface bg-surface enabled:hover:border-surface-hover'
            "
            :data-test-id="`rte-action-${a}`"
            @click="draft.action = a"
          >
            <span
              class="block text-sm font-semibold"
              :class="draft.action === a ? ROSE.text : 'text-color'"
            >
              {{ $t(`${T}.actions.${a}.label`) }}
            </span>
            <span class="block mt-0.5 text-caption">
              {{ $t(`${T}.actions.${a}.blurb`) }}
            </span>
          </button>
        </div>
      </CPanel>

      <CPanel
        v-if="noticeAction(draft.action)"
        :title="$t(`${T}.message.title`)"
        :description="$t(`${T}.message.intro.${draft.action}`)"
        data-test-id="rte-message"
      >
        <MarkdownTextarea
          v-model="draft.message"
          rows="3"
          auto-resize
          :placeholder="fallbackNotice"
          :disabled="!itemEditable"
          :aria-label="$t(`${T}.message.title`)"
          data-test-id="rte-message-text"
        />
        <div v-if="draft.kind !== 'classifier'" class="flex flex-wrap items-center gap-3">
          <span class="flex-1 min-w-40 text-caption">
            {{ $t(`${T}.message.reveal.${draft.revealTerm ? 'on' : 'off'}`) }}
          </span>
          <CSegmented
            option-value="key"
            :model-value="draft.revealTerm ? 'on' : 'off'"
            :options="revealOptions"
            :disabled="!itemEditable"
            test-id="rte-reveal"
            @update:model-value="draft.revealTerm = $event === 'on'"
          />
        </div>
        <div class="border-t border-surface pt-3 flex flex-col gap-2">
          <span class="text-xs font-semibold uppercase tracking-wide text-muted-color">
            {{ $t(`${T}.message.preview`) }}
          </span>
          <div
            class="flex gap-2.5 rounded-lg ring-1 px-3 py-2.5"
            :class="[ROSE.bg, ROSE.ring]"
            data-test-id="rte-message-preview"
          >
            <i class="pi pi-shield mt-0.5 text-sm" :class="ROSE.text" />
            <span class="flex-1 min-w-0 flex flex-col gap-1">
              <MarkdownText
                class="text-sm"
                :class="ROSE.text"
                :source="preview"
                data-test-id="rte-message-preview-text"
              />
              <span class="text-caption">
                {{
                  $t(`${T}.message.previewMeta.${draft.revealTerm ? 'on' : 'off'}`, {
                    title: draft.title || $t(`${T}.untitled`),
                  })
                }}
              </span>
            </span>
          </div>
        </div>
      </CPanel>

      <CPanel
        v-if="draft.kind === 'terms'"
        :title="$t(`${T}.blacklist.title`)"
        :description="$t(`${T}.blacklist.hint`)"
        data-test-id="rte-blacklist"
      >
        <template v-if="itemEditable" #actions>
          <Button
            :label="$t(`${T}.blacklist.attach`)"
            icon="pi pi-paperclip"
            size="small"
            severity="secondary"
            outlined
            data-test-id="rte-attach"
            @click="fileInput?.click()"
          />
          <input
            ref="fileInput"
            type="file"
            accept=".txt,.csv,.tsv,text/plain,text/csv,text/tab-separated-values"
            class="hidden"
            data-test-id="rte-file"
            @change="readFile"
          />
        </template>

        <div
          v-if="draft.source === 'file' && draft.fileName"
          class="flex items-center gap-2 rounded-lg ring-1 px-3 py-2"
          :class="[BLUE.bg, BLUE.ring]"
          data-test-id="rte-file-name"
        >
          <i class="pi pi-file text-sm" :class="BLUE.text" />
          <span
            class="flex-1 min-w-0 font-mono text-xs whitespace-normal break-all"
            :class="BLUE.text"
          >
            {{ draft.fileName }}
          </span>
          <Button
            v-if="itemEditable"
            v-tooltip.top="$t(`${T}.blacklist.detach`)"
            icon="pi pi-times"
            size="small"
            severity="secondary"
            text
            :aria-label="$t(`${T}.blacklist.detach`)"
            data-test-id="rte-detach"
            @click="detach"
          />
        </div>

        <Textarea
          v-model="termsText"
          rows="5"
          auto-resize
          class="font-mono text-sm"
          :placeholder="$t(`${T}.blacklist.placeholder`)"
          :disabled="!itemEditable"
          :aria-label="$t(`${T}.blacklist.title`)"
          data-test-id="rte-terms"
          @update:model-value="typeTerms"
        />
        <span
          class="text-xs font-semibold uppercase tracking-wide text-muted-color"
          data-test-id="rte-term-count"
        >
          {{ $t(`${T}.blacklist.count`, { count: draft.terms.length }, draft.terms.length) }}
        </span>
        <div
          v-if="!draft.terms.length"
          class="rounded-lg border border-dashed border-surface px-4 py-4 text-center text-xs text-muted-color"
          data-test-id="rte-terms-empty"
        >
          {{ $t(`${T}.blacklist.empty`) }}
        </div>
        <div v-else class="flex flex-wrap gap-1.5" data-test-id="rte-term-chips">
          <span
            v-for="(term, i) in draft.terms"
            :key="term"
            class="inline-flex items-center gap-1 rounded-md ring-1 ps-2 pe-1 py-0.5 font-mono text-xs whitespace-normal break-words"
            :class="[ROSE.bg, ROSE.text, ROSE.ring]"
          >
            {{ term }}
            <button
              v-if="itemEditable"
              type="button"
              class="grid place-items-center w-4 h-4 rounded hover:bg-[var(--p-content-background)]"
              :aria-label="$t(`${T}.blacklist.remove`, { term })"
              :data-test-id="`rte-term-remove-${i}`"
              @click="removeTerm(i)"
            >
              <i class="pi pi-times text-[10px]" />
            </button>
          </span>
        </div>
      </CPanel>

      <CPanel
        v-if="draft.kind === 'regex'"
        :title="$t(`${T}.patterns.title`)"
        :description="$t(`${T}.patterns.hint`)"
        data-test-id="rte-patterns"
      >
        <Textarea
          v-model="patternsText"
          rows="4"
          auto-resize
          class="font-mono text-sm"
          :placeholder="$t(`${T}.patterns.placeholder`)"
          :disabled="!itemEditable"
          :aria-label="$t(`${T}.patterns.title`)"
          data-test-id="rte-pattern-text"
          @update:model-value="draft.patterns = parsePatterns($event)"
        />
        <span
          class="text-xs font-semibold uppercase tracking-wide text-muted-color"
          data-test-id="rte-pattern-count"
        >
          {{ $t(`${T}.patterns.count`, { count: draft.patterns.length }, draft.patterns.length) }}
        </span>
        <div
          v-if="!draft.patterns.length"
          class="rounded-lg border border-dashed border-surface px-4 py-4 text-center text-xs text-muted-color"
          data-test-id="rte-patterns-empty"
        >
          {{ $t(`${T}.patterns.empty`) }}
        </div>
        <div v-else class="border-t border-surface pt-3 flex flex-col gap-2">
          <span class="text-xs font-semibold uppercase tracking-wide text-muted-color">
            {{ $t(`${T}.patterns.try`) }}
          </span>
          <Textarea
            v-model="sample"
            rows="2"
            auto-resize
            class="text-sm"
            :placeholder="$t(`${T}.patterns.tryPlaceholder`)"
            :aria-label="$t(`${T}.patterns.try`)"
            data-test-id="rte-pattern-sample"
          />
          <ul class="flex flex-col gap-1.5" data-test-id="rte-pattern-results">
            <li
              v-for="(r, i) in tried"
              :key="r.pattern"
              class="flex flex-col gap-0.5 rounded-md border border-surface px-2.5 py-1.5"
              :data-test-id="`rte-pattern-result-${i}`"
            >
              <span class="font-mono text-xs text-color whitespace-normal break-all">
                {{ r.pattern }}
              </span>
              <span
                class="text-xs whitespace-normal break-words"
                :class="
                  r.invalid
                    ? 'font-semibold text-amber-600 dark:text-amber-400'
                    : r.matches.length
                      ? ROSE.text
                      : 'text-muted-color'
                "
              >
                {{
                  r.invalid
                    ? $t(`${T}.patterns.invalid`)
                    : $t(
                        `${T}.patterns.found`,
                        { count: r.matches.length, matches: quoted(r.matches) },
                        r.matches.length,
                      )
                }}
              </span>
            </li>
          </ul>
          <span class="text-caption">{{ $t(`${T}.patterns.tryNote`) }}</span>
        </div>
      </CPanel>

      <CPanel
        v-if="draft.kind === 'pii'"
        :title="$t(`${T}.detectors.title`)"
        :description="$t(`${T}.detectors.hint`)"
        data-test-id="rte-detectors"
      >
        <CInputChoices
          v-model="draft.detectors"
          :options="detectorOptions"
          :disabled="!itemEditable"
          multiple
          layout="grid"
          :columns="2"
          input-id="rte-detector"
        />
        <div
          v-if="!draft.detectors.length"
          class="rounded-lg border border-dashed border-surface px-4 py-4 text-center text-xs text-muted-color"
          data-test-id="rte-detectors-empty"
        >
          {{ $t(`${T}.detectors.empty`) }}
        </div>
      </CPanel>

      <CPanel
        v-if="draft.kind === 'classifier'"
        :title="$t(`${T}.classifier.title`)"
        :description="$t(`${T}.classifier.hint`)"
        data-test-id="rte-classifier"
      >
        <CFormGroup input-id="rte-classifier-provider" :label="$t(`${T}.classifier.provider`)">
          <CInputSelect
            :model-value="draft.classifierProviderID || NONE"
            input-id="rte-classifier-provider"
            :options="providerOptions"
            option-label="label"
            option-value="value"
            :pt="WRAP"
            :disabled="!itemEditable || providerOptions.length <= 1"
            data-test-id="rte-classifier-provider"
            @update:model-value="draft.classifierProviderID = unNone($event)"
          />
          <template #description>
            <span
              v-if="providerOptions.length <= 1"
              class="block rounded-md border border-amber-200 bg-amber-50 px-2.5 py-2 text-amber-800 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-200"
              data-test-id="rte-classifier-none"
            >
              {{ $t(`${T}.classifier.noProvider`) }}
            </span>
            <template v-else>{{ $t(`${T}.classifier.providerHint`) }}</template>
          </template>
        </CFormGroup>
        <CInputChoices
          v-model="draft.classifierCategories"
          :options="categoryOptions"
          :label="$t(`${T}.classifier.categories`)"
          :description="$t(`${T}.classifier.categoriesHint`)"
          :disabled="!itemEditable"
          multiple
          layout="grid"
          :columns="2"
          input-id="rte-category"
        />
      </CPanel>

      <section
        class="rounded-xl ring-1 p-4 flex flex-col gap-1.5"
        :class="[BLUE.bg, BLUE.ring]"
        data-test-id="rte-logged"
      >
        <span
          class="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide"
          :class="BLUE.text"
        >
          <i class="pi pi-list text-xs" />
          {{ $t(`${T}.logged.title`) }}
        </span>
        <span class="text-body">
          {{ $t(`${T}.logged.category`) }} · {{ draft.title || $t(`${T}.untitled`) }}
        </span>
        <span class="text-xs text-color">{{ $t(`${T}.logged.line.${draft.action}`) }}</span>
        <span class="text-caption">
          {{ $t(`${T}.logged.meta`) }}
        </span>
        <div class="mt-2 pt-2 border-t border-surface flex flex-col gap-0.5 text-xs">
          <span class="text-color whitespace-normal break-words" data-test-id="rte-logged-rules">
            {{
              watching(draft).length
                ? $t(`${T}.logged.watchedBy`, {
                    names: watching(draft)
                      .map(r => r.name || $t(`${T}.untitledRule`))
                      .join(', '),
                  })
                : $t(`${T}.logged.noRule`)
            }}
          </span>
          <span class="text-muted-color" data-test-id="rte-logged-fires">
            {{ firesLine(draft, 'Project') }}
          </span>
        </div>
        <Button
          v-if="draft.id && mayWriteRules"
          :label="$t(`${T}.${watching(draft).length ? 'addRule' : 'makeRule'}`)"
          :icon="RULE.icon"
          size="small"
          severity="secondary"
          outlined
          class="self-start mt-2"
          :disabled="dirty || makingRule"
          data-test-id="rte-make-rule"
          @click="makeRule(draft)"
        />
      </section>
    </PanelBody>
  </div>

  <PanelMissing v-else-if="!loading" :back-label="$t(`${T}.back`)" @back="close" />
</template>

<script setup>
import ItemTileInput from '@/components/ItemTileInput.vue'
import { ownOver } from '@/utils/itemNav'
import {
  components,
  hue,
  resourceKind,
  useConfirmDelete,
  usePresence,
  useHeldLoading,
  useClientPages,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { aiSystemFromApi } from '../../config/aiSystems'
import {
  blankRule,
  ENFORCEMENT_RESOURCE,
  ENFORCEMENT_TRIGGER,
  ruleFromApi,
  rulePayload,
  rulesWatching,
} from '../../config/monitoringRules'
import { personName } from '../../config/people'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { useItemMenu } from '../../composables/useItemMenu'
import { scenarioFromApi } from '../../config/riskFrameworks'
import {
  actionsFor,
  blankEnforcement,
  CARD_TERMS,
  LIST_TERMS,
  checkedEntries,
  checksOf,
  DETECTORS,
  duplicateOf,
  enforcementFromApi,
  enforcementMatches,
  enforcementPayload,
  enforcementSnapshot,
  GUARD_CATEGORIES,
  hasChecks,
  isClassifierProvider,
  KINDS,
  MATCHINGS,
  noticeAction,
  parsePatterns,
  parseTerms,
  STAGES,
  STATUS_TONE,
  STATUSES,
  tryPatterns,
} from '../../config/runtimeEnforcement'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { usePanelSave } from '../../composables/usePanelSave'
import { useRecords } from '../../composables/useRecords'
import { relativeTime } from '../../utils/time'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import MarkdownText from '@/components/MarkdownText.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { listAll } from '@/utils/listAll'

// Govern › Runtime Enforcement: the version's checks as cards, each run on one
// agent or chatbot of an AI system at one stage of its turns. One opens in a
// panel: the stage and kind of check, what happens on a hit, the message the
// user reads instead, what it looks for, and how a hit is logged.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

const mayEdit = useAreaCapability(() => props.project, 'govern.runtimeEnforcement', 'edit')
const editable = computed(() => props.editable && mayEdit.value)

// The open item changes, and goes, only as far as the server lets the person:
// its own canUpdate and canDelete; a new one is the register's to create.
const itemEditable = computed(() => editable.value && (!original.value || original.value.canUpdate))
const itemDeletable = computed(() => editable.value && !!original.value?.canDelete)
const mayEditRules = useAreaCapability(() => props.project, 'govern.monitoringRules', 'edit')
const mayWriteRules = computed(() => props.editable && mayEditRules.value)

const {
  CCard,
  CCardGrid,
  CEmptyState,
  CInputChoices,
  CInputSelect,
  CInputUser,
  CItemMenu,
  CPanel,
  CSaveConflictDialog,
  CSegmented,
  CTableSkeleton,
  CTypeChip,
} = components

const RULE = resourceKind('system:project-monitoring-rule')

const ENFORCEMENT = resourceKind('system:project-runtime-enforcement')

const T = 'project.console.runtimeEnforcement'
const RESOURCE_TYPE = 'corteza::system:project-runtime-enforcement'
const ROSE = hue('rose')
const BLUE = hue('blue')
const ACTION_ICON = {
  block: 'pi pi-ban',
  rephrase: 'pi pi-replay',
  redact: 'pi pi-eye-slash',
  flag: 'pi pi-flag',
}
const STAGE_ICON = {
  input: 'pi pi-user',
  toolCall: 'pi pi-wrench',
  toolResult: 'pi pi-inbox',
  output: 'pi pi-comment',
}
const KIND_ICON = {
  terms: 'pi pi-list',
  regex: 'pi pi-code',
  pii: 'pi pi-id-card',
  classifier: 'pi pi-shield',
}
// The kinds whose entries are written text, shown in a monospace face.
const MONO_KINDS = ['terms', 'regex']

// A select reads '' as nothing chosen, so the empty option rides on a stand-in.
const NONE = '\u0000none'
const unNone = v => (v === NONE || v == null ? '' : v)

// Long option labels wrap instead of ending in an ellipsis.
const WRAP = {
  label: { class: 'whitespace-normal break-words' },
  option: { class: 'whitespace-normal break-words' },
}

const { t, locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()
const { openId, open, replace, close } = useOpenPanel()

const project = toRef(props, 'project')
const projectID = computed(() => String(props.project?.projectID || ''))

const records = useRecords(project, {
  list: 'projectRuntimeEnforcementList',
  create: 'projectRuntimeEnforcementCreate',
  update: 'projectRuntimeEnforcementUpdate',
  remove: 'projectRuntimeEnforcementDelete',
  idKey: 'projectRuntimeEnforcementID',
  fromApi: enforcementFromApi,
  toPayload: enforcementPayload,
})
const { items, loading, failed } = records
const pending = useHeldLoading(loading)

// The version's AI systems, risk scenarios, monitoring rules and the names of
// its agents and chatbots, for the pickers and the card lines.
const systems = ref([])
const scenarios = ref([])
const rules = ref([])
const names = ref({})
const graphIDs = ref(null)
const providers = ref([])

// The IDs of what the version holds that a monitoring rule step may name.
const held = computed(() =>
  graphIDs.value ? new Set([...graphIDs.value, ...items.value.map(e => e.id)]) : null,
)

const loadRefs = async () => {
  const id = projectID.value
  const [s, c, g, m] = await Promise.all([
    listAll($SystemAPI, 'projectAiSystemList', { projectID: id, limit: 500 }),
    listAll($SystemAPI, 'projectFriaScenarioList', { projectID: id, limit: 500 }),
    $SystemAPI.projectGraph({ projectID: id }),
    listAll($SystemAPI, 'projectMonitoringRuleList', { projectID: id, limit: 500 }),
  ])
  systems.value = (s?.set || []).map(aiSystemFromApi)
  scenarios.value = (c?.set || []).map(scenarioFromApi)
  names.value = Object.fromEntries((g?.nodes || []).map(n => [`${n.kind}:${n.id}`, n.name || '']))
  graphIDs.value = (g?.nodes || []).map(n => String(n.id))
  rules.value = (m?.set || []).map(ruleFromApi)
}

// The LLM providers a classifier check can ask; none when the caller cannot
// list them.
const loadProviders = async () => {
  const list = await $SystemAPI.llmProviderList({}).catch(() => null)
  providers.value = (list?.set || []).filter(p => !p.deletedAt && isClassifierProvider(p))
}

// The live monitoring rules watching an enforcement's trigger.
const watching = e => (e?.id ? rulesWatching(rules.value, e.id, held.value) : [])

const unwatched = computed(() => items.value.filter(e => !watching(e).length).length)

// A draft rule on one enforcement's trigger, for the same risk scenario,
// opened in Monitoring Rules.
const route = useRoute()
const router = useRouter()
const makingRule = ref(false)
const makeRule = async e => {
  const title = e.title || t(`${T}.untitled`)
  makingRule.value = true
  try {
    const rule = {
      ...blankRule(),
      name: t(`${T}.ruleFrom.name`, { title }),
      pattern: 'single',
      riskScenarioID: e.riskScenarioID,
      steps: [{ event: ENFORCEMENT_TRIGGER, target: `${ENFORCEMENT_RESOURCE}/${e.id}`, scope: '' }],
      notes: t(`${T}.ruleFrom.notes`, { title }),
    }
    const saved = await $SystemAPI.projectMonitoringRuleCreate({
      projectID: projectID.value,
      ...rulePayload(rule),
    })
    router.push({
      name: 'project.stage',
      params: { ...route.params, stage: 'govern', section: 'monitoringRules' },
      query: { panel: String(saved.projectMonitoringRuleID) },
    })
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.panel.saveFailed'))(err)
  } finally {
    makingRule.value = false
  }
}

onMounted(() =>
  Promise.all([records.load(), loadRefs(), loadProviders()]).catch(err =>
    $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err),
  ),
)

const systemOf = id => systems.value.find(s => s.id === id) || null
const systemName = id => (id ? systemOf(id)?.name || t(`${T}.untitledSystem`) : t(`${T}.noSystem`))

const targetName = e => {
  const hit = checkedEntries(systemOf(e.aiSystemID)).find(x => x.ref === e.resourceRef)
  if (!e.resourceRef) return t(`${T}.noTarget`)
  if (!hit) return t(`${T}.targetGone`)
  return names.value[`${hit.kind}:${hit.id}`] || t(`${T}.kinds.${hit.kind}`)
}

const targetLine = e => `${systemName(e.aiSystemID)} · ${targetName(e)}`

// One entry of what a check looks for, as the user reads it.
const entryLabel = (kind, x) => {
  if (kind === 'pii') return t(`${T}.detectors.${x}.label`)
  if (kind === 'classifier') return t(`${T}.classifier.category.${x}`)
  return x
}

const countLabel = e => {
  const n = checksOf(e).length
  return t(`${T}.checkCount.${e.kind}`, { count: n }, n)
}

const quoted = list => list.map(x => `“${x}”`).join(', ')

// --- list ---------------------------------------------------------------------

const query = ref('')
const filter = ref({ aiSystemID: '', status: '' })

const filters = computed(() => [
  {
    key: 'aiSystemID',
    label: t(`${T}.fields.aiSystem`),
    all: t(`${T}.allSystems`),
    options: systems.value.map(s => ({
      value: s.id,
      label: s.name || t(`${T}.untitledSystem`),
      count: items.value.filter(e => e.aiSystemID === s.id).length,
    })),
  },
  {
    key: 'status',
    quick: true,
    label: t(`${T}.fields.status`),
    all: t(`${T}.anyStatus`),
    options: STATUSES.map(value => ({
      value,
      label: t(`${T}.statuses.${value}`),
      count: items.value.filter(e => e.status === value).length,
    })),
  },
])

const shown = computed(() =>
  items.value
    .filter(e => enforcementMatches(e, filter.value, query.value))
    .sort((a, b) => (a.title || '').localeCompare(b.title || '')),
)

const pages = useClientPages(shown, { resetOn: () => [query.value, filter.value] })
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (failed.value) return { id: 'rte-failed', text: t('project.console.panel.loadFailed') }
  if (!shown.value.length)
    return {
      id: 'rte-empty',
      text: items.value.length
        ? t('project.console.register.none')
        : t(`${T}.${editable.value ? 'empty' : 'emptyReadOnly'}`),
    }
  return null
})

const countLine = computed(() =>
  shown.value.length === items.value.length
    ? t(`${T}.count`, { count: items.value.length }, items.value.length)
    : t(`${T}.shown`, { shown: shown.value.length, count: items.value.length }),
)

const sourceLine = e => {
  if (e.kind !== 'terms') return ''
  return e.source === 'file' ? e.fileName || t(`${T}.source.file`) : t(`${T}.source.text`)
}

const firesLine = (e, where = '') =>
  e.fires ? t(`${T}.fires`, { count: e.fires }, e.fires) : t(`${T}.notFired${where}`)

const updatedLine = e => {
  const owner = personName(e.ownerID, id => props.members.find(m => m.id === id))
  const when = relativeTime(e.updatedAt || e.createdAt, locale.value)
  return owner ? t(`${T}.ownerUpdated`, { owner, when }) : t(`${T}.updated`, { when })
}

// A copy of an enforcement as a new draft, opened at once.
async function duplicate(e) {
  if (!e) return
  try {
    const saved = await records.save(
      duplicateOf(e, t(`${T}.copyTitle`, { title: e.title || t(`${T}.untitled`) })),
    )
    open(saved.id)
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.panel.saveFailed'))(err)
  }
}

// --- panel -------------------------------------------------------------------

const draft = ref(null)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

async function reloadOpen() {
  await records.load()
  draft.value = original.value ? clone(original.value) : null
  saving.reset()
}

usePresence(() => (draft.value?.id ? [`${RESOURCE_TYPE}/${draft.value.id}`] : []), {
  reload: reloadOpen,
})

const saving = usePanelSave({
  draft,
  editable: itemEditable,
  snapshot: enforcementSnapshot,
  write: (d, opts) => records.save(d, opts),
  meta: ['id', 'fires', 'createdAt', 'updatedAt'],
  onCreated: saved => replace(saved.id),
  onError: err => $toast?.toastErrorHandler(t('project.console.panel.saveFailed'))(err),
  reload: reloadOpen,
})
const { status: saveStatus, savedAt, error: saveError, dirty } = saving

const clone = v => JSON.parse(JSON.stringify(v))

watch(
  [openId, () => records.loaded.value],
  () => {
    if (!openId.value) return (draft.value = null)
    if (openId.value === 'new') {
      if (!draft.value || draft.value.id) {
        draft.value = { ...blankEnforcement(), aiSystemID: filter.value.aiSystemID || '' }
        saving.reset()
      }
      return
    }
    if (draft.value && draft.value.id === openId.value) return
    draft.value = original.value ? clone(original.value) : null
    saving.reset()
  },
  { immediate: true },
)

const headLine = computed(() => {
  const d = draft.value
  return [
    t(`${T}.actions.${d.action}.short`),
    t(`${T}.stages.${d.stage}.short`),
    systemName(d.aiSystemID),
    targetName(d),
    countLabel(d),
  ].join(' · ')
})

const systemOptions = computed(() => [
  { value: NONE, label: t(`${T}.noSystem`) },
  ...systems.value.map(s => ({ value: s.id, label: s.name || t(`${T}.untitledSystem`) })),
])

const targets = computed(() => checkedEntries(systemOf(draft.value?.aiSystemID)))

const targetOptions = computed(() => [
  { value: NONE, label: t(`${T}.chooseTarget`) },
  ...targets.value.map(x => ({
    value: x.ref,
    label: `${names.value[`${x.kind}:${x.id}`] || x.id} · ${t(`${T}.kinds.${x.kind}`)}`,
  })),
])

// A new AI system keeps the checked agent only when it holds it too.
const pickSystem = id => {
  draft.value.aiSystemID = id || ''
  if (!checkedEntries(systemOf(id)).some(x => x.ref === draft.value.resourceRef)) {
    draft.value.resourceRef = ''
  }
}

const scenarioOptions = computed(() => [
  { value: NONE, label: t(`${T}.noScenario`) },
  ...scenarios.value.map(s => ({
    value: s.id,
    label: `${t(`${T}.scenarioKinds.${s.kind}`)} · ${s.title || t(`${T}.untitledScenario`)}`,
  })),
])

// What an active enforcement still lacks before it can check anything.
const activeNeeds = computed(() => {
  const d = draft.value
  if (d.status !== 'active') return ''
  if (!d.resourceRef) return 'target'
  return hasChecks(d) ? '' : d.kind
})

const matchingOptions = computed(() =>
  MATCHINGS.map(key => ({ key, label: t(`${T}.matchings.${key}.label`) })),
)
const choice = (key, group) => ({
  value: key,
  label: t(`${T}.${group}.${key}.label`),
  hint: t(`${T}.${group}.${key}.hint`),
  testId: `rte-${group}-${key}`,
})
const stageOptions = computed(() => STAGES.map(key => choice(key, 'stages')))
const kindOptions = computed(() => KINDS.map(key => choice(key, 'checkKinds')))
const detectorOptions = computed(() => DETECTORS.map(key => choice(key, 'detectors')))
const categoryOptions = computed(() =>
  GUARD_CATEGORIES.map(key => ({
    value: key,
    label: t(`${T}.classifier.category.${key}`),
    testId: `rte-category-${key}`,
  })),
)

// The Llama Guard providers to pick from; a chosen one no longer among them
// stays listed under a warning so the draft keeps it until changed.
const providerOptions = computed(() => {
  const listed = providers.value.map(p => ({
    value: String(p.llmProviderID),
    label: p.meta?.short || p.handle || String(p.llmProviderID),
  }))
  const chosen = draft.value?.classifierProviderID
  if (chosen && !listed.some(o => o.value === chosen)) {
    listed.push({ value: chosen, label: t(`${T}.classifier.providerGone`) })
  }
  return listed.length
    ? [{ value: NONE, label: t(`${T}.classifier.chooseProvider`) }, ...listed]
    : []
})

// The actions this stage and kind allow; one they rule out falls back to a
// block.
const allowedActions = computed(() =>
  draft.value ? actionsFor(draft.value.stage, draft.value.kind) : [],
)
watch(allowedActions, allowed => {
  if (draft.value && !allowed.includes(draft.value.action)) draft.value.action = 'block'
})

const statusOptions = computed(() =>
  STATUSES.map(key => ({ key, label: t(`${T}.statuses.${key}`) })),
)
const revealOptions = computed(() => [
  { key: 'off', label: t(`${T}.message.revealOptions.off`) },
  { key: 'on', label: t(`${T}.message.revealOptions.on`) },
])

// The built-in notice the runtime shows when the message is left empty.
const fallbackNotice = computed(() => {
  const { stage, action } = draft.value
  return t(`${T}.message.fallback.${stage === 'input' && action === 'block' ? 'input' : action}`)
})

const preview = computed(() => {
  const d = draft.value
  const text = d.message.trim() || fallbackNotice.value
  const first = checksOf(d)[0]
  if (!d.revealTerm || d.kind === 'classifier' || !first) return text
  return `${text} ${t(`${T}.message.revealed`, { term: `“${entryLabel(d.kind, first)}”` })}`
})

// The blacklist as typed. The text stays as written while the terms follow it;
// it is rewritten only when the terms change some other way.
const termsText = ref('')
watch(
  () => draft.value?.terms,
  terms => {
    if (!terms) return (termsText.value = '')
    if (parseTerms(termsText.value).join('\n') !== terms.join('\n')) {
      termsText.value = terms.join('\n')
    }
  },
  { immediate: true, deep: true },
)

// The patterns as typed, kept as written while the patterns follow them.
const patternsText = ref('')
watch(
  () => draft.value?.patterns,
  patterns => {
    if (!patterns) return (patternsText.value = '')
    if (parsePatterns(patternsText.value).join('\n') !== patterns.join('\n')) {
      patternsText.value = patterns.join('\n')
    }
  },
  { immediate: true, deep: true },
)

// A sample to try the patterns on; never saved.
const sample = ref('')
const tried = computed(() => tryPatterns(draft.value?.patterns || [], sample.value))

const typeTerms = text => {
  draft.value.terms = parseTerms(text)
}

const removeTerm = i => {
  draft.value.terms = draft.value.terms.filter((_, n) => n !== i)
}

// An attached list replaces the terms; it is read here, never uploaded.
const fileInput = ref(null)
const readFile = async event => {
  const file = event.target.files?.[0]
  event.target.value = ''
  if (!file) return
  try {
    draft.value.terms = parseTerms(await file.text())
    draft.value.source = 'file'
    draft.value.fileName = file.name
  } catch (err) {
    $toast?.toastErrorHandler(t(`${T}.blacklist.readFailed`))(err)
  }
}

const detach = () => {
  draft.value.source = 'text'
  draft.value.fileName = ''
}

// Deletes an enforcement once confirmed; `onDeleted` runs after.
const removeOf = (e, onDeleted = () => {}) =>
  confirmDelete({
    header: t(`${T}.deleteHeader`),
    message: t(`${T}.deleteConfirm`, { name: e.title || t(`${T}.untitled`) }),
    onConfirm: async () => {
      try {
        await records.destroy(e.id)
        onDeleted()
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.panel.deleteFailed'))(err)
      }
    },
  })

const remove = () =>
  removeOf(draft.value, () => {
    saving.reset()
    close()
  })

// An enforcement's ⋮: Duplicate on an editable version, then Permissions and
// Delete for whoever may delete it.
const itemMenu = useItemMenu()
const nameOf = e => e.title || t(`${T}.untitled`)
const menuLabel = e => itemMenu.label(nameOf(e))
const menuOf = e => [
  ...(editable.value
    ? [
        {
          key: 'duplicate',
          label: t(`${T}.duplicate`),
          icon: 'pi pi-copy',
          command: () => duplicate(e),
        },
      ]
    : []),
  ...itemMenu.tail({
    resource: `${RESOURCE_TYPE}/${e.id}`,
    name: nameOf(e),
    onDelete: editable.value && e.canDelete ? () => removeOf(e) : null,
  }),
]
</script>
