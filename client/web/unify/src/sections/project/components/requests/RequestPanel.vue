<template>
  <div v-if="draft" class="flex flex-col" data-test-id="request-panel">
    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectRequest')"
      :conflict="saving.conflict.value"
      :busy="saveStatus === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
    <PanelHeader
      :title="draft.title || $t(`${T}.newTitle`, { kind: kindLabel })"
      :subtitle="headerLine"
      :back-label="$t(`${T}.back`, { section: sectionLabel })"
      :editable="editable"
      savable
      :can-save="!!draft.title.trim() && requesterGiven"
      :save-label="draft.id ? '' : $t(`${T}.create`)"
      :dirty="dirty"
      :status="saveStatus"
      :saved-at="savedAt"
      :error="saveError"
      @back="$emit('back')"
      @save="saving.save"
    >
      <template v-if="draft.id" #description>
        <span class="max-sm:hidden mx-1" aria-hidden="true">·</span>
        <CPill :tone="PRIORITY_TONE[priority]" data-test-id="request-header-priority">
          {{ $t(`${T}.priorities.${priority}`) }}
        </CPill>
      </template>
    </PanelHeader>

    <PanelBody>
      <div class="flex flex-col gap-4 min-w-0">
        <p v-if="draft.archived" class="text-description" data-test-id="request-archived">
          {{ $t(`${T}.archivedNote`) }}
        </p>

        <section v-if="draft.id" :class="CARD" data-test-id="request-context">
          <dl
            class="grid gap-x-4 gap-y-2 [grid-template-columns:repeat(auto-fit,minmax(min(100%,150px),1fr))]"
            data-test-id="request-facts"
          >
            <div v-for="f in facts" :key="f.key" class="flex flex-col gap-1 min-w-0">
              <dt :class="LABEL">{{ $t(`${T}.facts.${f.key}`) }}</dt>
              <dd :class="VALUE">
                {{ f.value }}
              </dd>
            </div>
          </dl>
          <div
            class="flex rounded-lg overflow-hidden border border-surface"
            data-test-id="request-steps"
          >
            <span
              v-for="(s, i) in STEPS"
              :key="s"
              class="flex-1 px-2 py-1.5 text-xs font-semibold text-center whitespace-normal break-words"
              :class="
                i < stepAt
                  ? 'bg-emphasis text-color'
                  : i === stepAt
                    ? `${CURRENT.solid}`
                    : 'text-muted-color'
              "
              :data-test-id="`request-step-${s}`"
            >
              {{ i === stepAt ? statusLabel(draft.status) : statusLabel(s) }}
            </span>
          </div>
          <RouterLink
            v-for="r in reports"
            :key="r.id"
            :to="reportRoute(r)"
            class="flex flex-wrap items-center gap-2 rounded-lg border border-surface px-3 py-2 text-sm transition-colors hover:bg-emphasis"
            data-test-id="request-report"
          >
            <i class="pi pi-building-columns text-muted-color" />
            <span class="flex-1 min-w-0 font-semibold text-color whitespace-normal break-words">
              {{ $t(`${T}.reports.${r.obligation}`) }}
            </span>
            <span class="font-mono text-xs text-muted-color">{{ r.ref }}</span>
            <CPill :tone="REPORT_TONE[r.status]">
              {{ reportStatus(r) }}
            </CPill>
          </RouterLink>
        </section>

        <section v-if="draft.parentID" :class="CARD" data-test-id="request-parent">
          <PartHeading :title="$t(`${T}.family.belongsTo`)" />
          <RouterLink
            v-if="parent"
            :to="requestRoute(parent)"
            class="flex flex-wrap items-center gap-2 rounded-lg border border-surface px-3 py-2 text-sm transition-colors hover:bg-emphasis"
            data-test-id="request-parent-link"
          >
            <i class="pi pi-arrow-up text-muted-color" />
            <span class="flex-1 min-w-0 flex flex-col">
              <span class="text-color font-semibold whitespace-normal break-words">
                {{ parent.title }}
              </span>
              <span class="text-caption">
                {{ parent.ref }} · {{ $t(`${T}.kinds.${parent.type}`) }}
              </span>
            </span>
            <CPill :tone="STATUS_TONE[parent.status]">{{ statusLabel(parent.status) }}</CPill>
          </RouterLink>
          <p v-else class="text-sm text-muted-color" data-test-id="request-parent-gone">
            {{ $t(`${T}.family.parentGone`) }}
          </p>
          <div
            v-if="draft.type === 'issue_backlog'"
            class="flex flex-col gap-0.5"
            data-test-id="request-parent-required"
          >
            <span :class="LABEL">{{ $t(`${T}.family.required`) }}</span>
            <span class="text-item-title">
              {{ $t(`${T}.family.${draft.blocksParent ? 'blocks' : 'blocksNot'}`) }}
            </span>
          </div>
        </section>

        <section v-if="intakeShown" :class="CARD" data-test-id="request-intake">
          <PartHeading :title="$t(`${T}.intake.title`)" />
          <div class="flex flex-col gap-1.5">
            <span :class="LABEL">
              {{ $t(`${T}.intake.channel`) }}
              <span class="text-red-500">*</span>
            </span>
            <CSegmented
              v-model="draft.channel"
              :options="channelOptions"
              option-label="name"
              option-value="id"
              fluid
              test-id="request-channel"
            />
            <span v-if="liveChannel" class="text-caption" data-test-id="request-channel-live">
              {{ $t(`${T}.intake.live`) }}
            </span>
          </div>
          <div
            class="grid gap-x-4 gap-y-3 [grid-template-columns:repeat(auto-fit,minmax(min(100%,240px),1fr))]"
          >
            <CFormGroup input-id="request-requester" :label="$t(`${T}.intake.who`)" required>
              <div class="flex flex-col gap-2">
                <CInputUser
                  v-if="endUserIDs.length"
                  v-model="draft.requesterID"
                  :users="endUserIDs"
                  :placeholder="$t(`${T}.intake.endUser`)"
                  data-test-id="request-requester-user"
                />
                <InputText
                  v-if="!draft.requesterID"
                  id="request-requester"
                  v-model="draft.requesterName"
                  :placeholder="$t(`${T}.intake.namePlaceholder`)"
                  data-test-id="request-requester-name"
                />
              </div>
            </CFormGroup>
            <CFormGroup input-id="request-contact" :label="$t(`${T}.intake.contact`)">
              <InputText
                v-if="!draft.requesterID"
                id="request-contact"
                v-model="draft.requesterContact"
                :placeholder="$t(`${T}.intake.contactPlaceholder`)"
                data-test-id="request-requester-contact"
              />
              <span
                v-else
                class="text-body whitespace-normal break-words"
                data-test-id="request-requester-email"
              >
                {{ endUserContact || $t(`${T}.intake.noEmail`) }}
              </span>
            </CFormGroup>
          </div>
        </section>

        <section :class="CARD" data-test-id="request-description">
          <div class="flex items-center gap-2">
            <PartHeading class="flex-1" :title="$t(`${T}.description.title`)" />
            <Button
              v-if="editable && draft.id && !editingDescription"
              :label="$t(`${T}.description.edit`)"
              icon="pi pi-pencil"
              severity="secondary"
              text
              size="small"
              data-test-id="request-description-edit"
              @click="editingDescription = true"
            />
          </div>
          <CFormGroup input-id="request-title" :label="$t(`${T}.fields.title`)">
            <InputText
              id="request-title"
              v-model="draft.title"
              :placeholder="$t(`${T}.fields.titlePlaceholder`)"
              :disabled="!editable"
              data-test-id="request-title"
            />
          </CFormGroup>
          <MarkdownTextarea
            v-if="!draft.id || editingDescription"
            v-model="draft.description"
            rows="4"
            auto-resize
            :placeholder="$t(`${T}.description.placeholders.${draft.type}`)"
            data-test-id="request-description-input"
          />
          <MarkdownText
            v-else-if="draft.description"
            class="text-sm text-color"
            :source="draft.description"
            data-test-id="request-description-text"
          />
          <p v-else class="text-sm text-muted-color" data-test-id="request-description-text">
            {{ $t(`${T}.description.none`) }}
          </p>
          <span v-if="draft.id" class="text-xs text-muted-color flex items-center gap-1.5">
            <i class="pi pi-inbox text-xs" />
            {{ fromLine }}
          </span>
        </section>

        <section v-if="breachAssessments.length" :class="CARD" data-test-id="request-breach">
          <PartHeading :title="$t(`${T}.family.breach`)" />
          <ul class="flex flex-col gap-1.5">
            <li v-for="r in breachAssessments" :key="r.id">
              <RouterLink
                :to="requestRoute(r)"
                class="flex flex-wrap items-center gap-2 rounded-lg border border-surface px-3 py-2 text-sm transition-colors hover:bg-emphasis"
                :data-test-id="`request-breach-${r.id}`"
              >
                <span class="font-semibold text-color">{{ r.ref }}</span>
                <span class="flex-1 min-w-0 text-color whitespace-normal break-words">
                  {{ r.title }}
                </span>
                <CPill :tone="STATUS_TONE[r.status]">{{ statusLabel(r.status) }}</CPill>
              </RouterLink>
            </li>
          </ul>
        </section>

        <section v-if="backlog.length" :class="CARD" data-test-id="request-backlog">
          <div class="flex flex-wrap items-center gap-2">
            <PartHeading class="flex-1" :title="$t(`${T}.family.backlog`)" />
            <span class="text-caption" data-test-id="request-backlog-progress">
              {{ $t(`${T}.family.progress`, { done: backlogDone, count: backlog.length }) }}
            </span>
          </div>
          <ul class="flex flex-col gap-1.5">
            <li v-for="r in backlog" :key="r.id">
              <RouterLink
                :to="requestRoute(r)"
                class="flex flex-wrap items-center gap-2 rounded-lg border border-surface px-3 py-2 text-sm transition-colors hover:bg-emphasis"
                :data-test-id="`request-backlog-${r.id}`"
              >
                <span class="font-semibold text-color">{{ r.ref }}</span>
                <span class="flex-1 min-w-0 text-color whitespace-normal break-words">
                  {{ r.title }}
                </span>
                <CPill v-if="r.blocksParent" tone="attention" icon="pi pi-lock">
                  {{ $t(`${T}.family.requiredPill`) }}
                </CPill>
                <CPill :tone="STATUS_TONE[r.status]">{{ statusLabel(r.status) }}</CPill>
              </RouterLink>
            </li>
          </ul>
        </section>

        <section
          v-if="awaitsTriage"
          class="rounded-xl border p-4 flex flex-col gap-3"
          :class="[TRIAGE.border, TRIAGE.bg]"
          data-test-id="request-triage"
        >
          <span class="flex items-center gap-2" :class="[LABEL, TRIAGE.text]">
            <i class="pi pi-sparkles" aria-hidden="true" />
            {{ $t(advised ? `${T}.triage.recommended` : `${T}.triage.title`) }}
          </span>
          <dl
            class="grid gap-x-4 gap-y-2 [grid-template-columns:repeat(auto-fit,minmax(min(100%,140px),1fr))]"
            data-test-id="request-triage-facts"
          >
            <div class="flex flex-col gap-1 min-w-0">
              <dt :class="LABEL">{{ $t(`${T}.triage.priority`) }}</dt>
              <dd>
                <CPill :tone="PRIORITY_TONE[triageShown.priority]">
                  {{ $t(`${T}.priorities.${triageShown.priority}`) }}
                </CPill>
              </dd>
            </div>
            <div class="flex flex-col gap-1 min-w-0">
              <dt :class="LABEL">{{ $t(`${T}.triage.queue`) }}</dt>
              <dd class="text-item-title whitespace-normal break-words">
                {{ queueName(triageShown.queue) }}
              </dd>
            </div>
            <div class="flex flex-col gap-1 min-w-0">
              <dt :class="LABEL">
                {{ $t(advised ? `${T}.triage.assignTo` : `${T}.triage.assignee`) }}
              </dt>
              <dd class="text-item-title whitespace-normal break-words">
                {{
                  triageShown.assigneeID
                    ? memberName(triageShown.assigneeID)
                    : $t(`${T}.unassigned`)
                }}
              </dd>
            </div>
          </dl>
          <template v-if="advised">
            <p
              v-if="request.advice.why"
              class="text-description m-0 whitespace-normal break-words"
              data-test-id="request-triage-why"
            >
              {{ request.advice.why }}
            </p>
            <p class="text-caption m-0" data-test-id="request-triage-note">{{ adviceNote }}</p>
          </template>
          <template v-else>
            <p class="text-description m-0" data-test-id="request-triage-note">{{ triageNote }}</p>
            <p
              v-if="request.advice?.error"
              class="text-description m-0 whitespace-normal break-words"
              data-test-id="request-triage-error"
            >
              {{ $t(`${T}.triage.errors.${request.advice.error}`) }}
            </p>
          </template>
          <div v-if="editable" class="flex flex-wrap gap-2">
            <Button
              v-if="advised"
              :label="$t(`${T}.triage.accept`)"
              icon="pi pi-check"
              size="small"
              :loading="triaging === 'accept'"
              :disabled="!!triaging || saveStatus === 'saving'"
              data-test-id="request-triage-accept"
              @click="acceptAdvice"
            />
            <Button
              :label="$t(advised ? `${T}.triage.manually` : `${T}.triage.confirm`)"
              :icon="advised ? 'pi pi-pencil' : 'pi pi-check'"
              size="small"
              :severity="advised ? 'secondary' : undefined"
              :outlined="advised"
              :loading="saveStatus === 'saving'"
              :disabled="!!triaging"
              data-test-id="request-triage-confirm"
              @click="confirmTriage"
            />
            <Button
              v-if="mayAsk"
              :label="$t(request.advice?.error ? `${T}.triage.askAgain` : `${T}.triage.ask`)"
              icon="pi pi-refresh"
              size="small"
              severity="secondary"
              outlined
              :loading="triaging === 'advise'"
              :disabled="!!triaging || saveStatus === 'saving'"
              :data-test-id="
                request.advice?.error ? 'request-triage-ask-again' : 'request-triage-ask'
              "
              @click="askAgain"
            />
          </div>
        </section>

        <section
          v-else-if="asksWhy"
          :class="CARD"
          class="flex flex-col gap-3"
          data-test-id="request-triage-why-prompt"
        >
          <PartHeading :title="$t(`${T}.triage.whyTitle`)" />
          <p class="text-description m-0 whitespace-normal break-words">
            {{
              $t(`${T}.triage.whyAsk`, {
                priority: $t(`${T}.priorities.${request.priority}`),
                recommended: $t(`${T}.priorities.${request.advice.priority}`),
              })
            }}
          </p>
          <InputText
            v-model="whyText"
            :aria-label="$t(`${T}.triage.whyTitle`)"
            :placeholder="$t(`${T}.triage.whyPlaceholder`)"
            fluid
            data-test-id="request-triage-why-input"
          />
          <Button
            :label="$t(`${T}.triage.whySave`)"
            size="small"
            class="self-start"
            :disabled="!whyText.trim() || saveStatus === 'saving'"
            :loading="saveStatus === 'saving'"
            data-test-id="request-triage-why-save"
            @click="recordWhy"
          />
        </section>

        <section :class="CARD" data-test-id="request-provenance">
          <div class="flex flex-wrap items-start gap-2">
            <div class="flex-1 min-w-48 flex flex-col gap-1">
              <PartHeading :title="$t(`${T}.provenance.title`)" />
              <span
                v-if="draft.ruleID && rule"
                class="text-item-title"
                data-test-id="request-provenance-rule"
              >
                {{ ruleLine }}
              </span>
              <span
                v-if="draft.repeats"
                class="flex flex-wrap items-center gap-2"
                data-test-id="request-repeats"
              >
                <CPill tone="attention">
                  {{ $t(`${T}.provenance.fired`, { count: draft.repeats + 1 }) }}
                </CPill>
                <span class="text-caption">
                  {{
                    $t(`${T}.provenance.lastFired`, {
                      when: formatStamp(draft.lastFiredAt, locale),
                    })
                  }}
                </span>
              </span>
              <p class="text-sm text-muted-color" data-test-id="request-provenance-note">
                {{ $t(`${T}.provenance.${provenanceKey}`) }}
              </p>
            </div>
            <template v-if="rule">
              <Button
                v-if="firing"
                v-tooltip.top="$t(`${T}.provenance.evidenceTitle`)"
                severity="secondary"
                outlined
                size="small"
                data-test-id="request-evidence"
                @click="evidenceOpen = true"
              >
                <i class="pi pi-file" />
                {{ $t(`${T}.provenance.evidence`) }}
                <span
                  class="text-xs font-bold rounded-full px-2 py-0.5 bg-emphasis text-muted-color"
                  data-test-id="request-evidence-count"
                >
                  {{ firing.events }}
                </span>
              </Button>
              <Button
                as="router-link"
                :to="ruleRoute"
                :label="$t(`${T}.provenance.openRule`)"
                severity="secondary"
                outlined
                size="small"
                data-test-id="request-open-rule"
              />
            </template>
          </div>
          <div
            v-if="draft.ruleID"
            class="grid gap-3 [grid-template-columns:repeat(auto-fit,minmax(min(100%,240px),1fr))]"
            data-test-id="request-inherited"
          >
            <div class="flex flex-col gap-1">
              <span :class="LABEL">{{ $t(`${T}.fields.riskScenario`) }}</span>
              <span class="text-body">
                {{ scenarioName(draft.riskScenarioID) }}
              </span>
            </div>
            <div class="flex flex-col gap-1">
              <span :class="LABEL">{{ $t(`${T}.fields.aiSystem`) }}</span>
              <span class="text-body">
                {{ systemName(draft.aiSystemID) }}
              </span>
            </div>
          </div>
          <div
            v-else
            class="grid gap-3 [grid-template-columns:repeat(auto-fit,minmax(min(100%,240px),1fr))]"
            data-test-id="request-upstream"
          >
            <CFormGroup input-id="request-scenario" :label="$t(`${T}.fields.riskScenario`)">
              <CInputSelect
                v-model="draft.riskScenarioID"
                input-id="request-scenario"
                :options="scenarioOptions"
                option-label="label"
                option-value="value"
                :placeholder="$t(`${T}.upstream.none`)"
                show-clear
                :hide-search="false"
                :disabled="!editable"
                data-test-id="request-scenario"
                @update:model-value="draft.riskScenarioID = $event || ''"
              />
            </CFormGroup>
            <CFormGroup input-id="request-system" :label="$t(`${T}.fields.aiSystem`)">
              <CInputSelect
                v-model="draft.aiSystemID"
                input-id="request-system"
                :options="systemOptions"
                option-label="label"
                option-value="value"
                :placeholder="$t(`${T}.upstream.none`)"
                show-clear
                :hide-search="false"
                :disabled="!editable"
                data-test-id="request-system"
                @update:model-value="draft.aiSystemID = $event || ''"
              />
            </CFormGroup>
          </div>
          <template v-if="firing">
            <p
              v-if="!siblings.length"
              class="text-sm text-muted-color"
              data-test-id="request-siblings-none"
            >
              {{ $t(`${T}.provenance.siblingsNone`) }}
            </p>
            <ul v-else class="flex flex-col gap-1.5">
              <li v-for="r in siblings" :key="r.id">
                <RouterLink
                  :to="requestRoute(r)"
                  class="flex flex-wrap items-center gap-2 rounded-lg border border-surface px-3 py-2 text-sm transition-colors hover:bg-emphasis"
                  :data-test-id="`request-sibling-${r.id}`"
                >
                  <span class="font-semibold text-color">{{ r.ref }}</span>
                  <span class="flex-1 min-w-0 text-color whitespace-normal break-words">
                    {{ r.title }}
                  </span>
                  <CPill :tone="STATUS_TONE[r.status]">{{ statusLabel(r.status) }}</CPill>
                </RouterLink>
              </li>
            </ul>
          </template>
          <EvidenceModal
            v-if="rule && firing"
            :project-id="String(draft.revisionID)"
            :rule="rule"
            :firing="evidenceOpen ? firing : null"
            @close="evidenceOpen = false"
          />
          <EvidenceModal
            v-if="repeat"
            :project-id="repeat.projectID"
            :rule="repeat.rule"
            :firing="repeat.firing"
            @close="repeat = null"
          />
        </section>

        <section :class="CARD" data-test-id="request-record">
          <div class="flex items-center gap-2">
            <PartHeading class="flex-1" :title="$t(`${T}.record.title`)" />
            <Button
              v-if="hasAdvanced"
              :label="
                showAll
                  ? $t(`${T}.record.commonOnly`)
                  : $t(`${T}.record.allFields`, { count: advancedCount })
              "
              severity="secondary"
              text
              size="small"
              data-test-id="request-record-all"
              @click="showAll = !showAll"
            />
          </div>
          <div class="flex flex-col gap-3">
            <div class="flex flex-col gap-3">
              <span class="text-item-title">{{ $t(`${T}.groups.envelope`) }}</span>
              <div
                class="grid gap-x-4 gap-y-3 [grid-template-columns:repeat(auto-fit,minmax(min(100%,240px),1fr))]"
              >
                <CFormGroup input-id="request-tags" :label="$t(`${T}.fields.tags`)">
                  <CInputTags
                    v-model="draft.tags"
                    :placeholder="$t(`${T}.fields.tagsPlaceholder`)"
                    :disabled="!editable"
                    test-id="request-tags"
                  />
                </CFormGroup>
              </div>
            </div>

            <RequestFieldGroups
              v-model="draft.fields"
              :type="type"
              :show-all="showAll"
              :editable="editable"
            />
          </div>
        </section>
      </div>

      <template #aside>
        <div class="flex flex-col gap-4 min-w-0" data-test-id="request-aside">
          <section v-if="draft.id" :class="CARD" data-test-id="request-status">
            <div class="flex items-center gap-2">
              <PartHeading class="flex-1" :title="$t(`${T}.status.title`)" />
              <CPill :tone="STATUS_TONE[draft.status]" data-test-id="request-status-pill">
                {{ statusLabel(draft.status) }}
              </CPill>
            </div>
            <template v-if="editable">
              <div
                v-if="resolving && regulatoryKeys.length"
                class="flex flex-col gap-3 rounded-lg border border-surface p-3"
                data-test-id="request-regulatory"
              >
                <span class="text-item-title">{{ $t(`${T}.status.regulatory.title`) }}</span>
                <div v-for="key in regulatoryKeys" :key="key" class="flex flex-col gap-2">
                  <span class="text-body">{{ $t(`${T}.status.regulatory.${key}`) }}</span>
                  <span v-if="key === 'serious_incident_art73'" class="text-caption">
                    {{ $t(`${T}.status.regulatory.seriousDefinition`) }}
                  </span>
                  <CSegmented
                    option-value="key"
                    :model-value="draft.fields[key] || ''"
                    :options="key === 'privacy_outcome' ? outcomeOptions : answerOptions"
                    class="self-start"
                    :test-id="`request-regulatory-${key}`"
                    @update:model-value="answerRegulatory(key, $event)"
                  />
                  <span
                    v-if="key === 'personal_data_affected' && draft.fields[key] === 'yes'"
                    class="text-caption"
                    data-test-id="request-regulatory-breach-note"
                  >
                    {{ $t(`${T}.status.regulatory.breachNote`) }}
                  </span>
                  <template v-if="key === 'serious_incident_art73' && followUpKey">
                    <span class="text-body">
                      {{ $t(`${T}.status.regulatory.${followUpKey}`) }}
                    </span>
                    <CInputChoices
                      buttons
                      layout="column"
                      :model-value="draft.fields[followUpKey] || null"
                      :options="caseOptions"
                      :data-test-id="`request-regulatory-${followUpKey}`"
                      @update:model-value="
                        draft.fields = { ...draft.fields, [followUpKey]: $event || '' }
                      "
                    />
                    <span
                      v-if="linkedSystem?.classification?.role === 'deployer'"
                      class="text-caption"
                      data-test-id="request-regulatory-deployer-note"
                    >
                      {{ $t(`${T}.status.regulatory.deployerNote`) }}
                    </span>
                  </template>
                  <template
                    v-if="
                      key === 'privacy_outcome' &&
                      draft.fields[key] &&
                      draft.fields[key] !== 'fulfilled'
                    "
                  >
                    <MarkdownTextarea
                      :model-value="draft.fields.refusal_reasons || ''"
                      rows="2"
                      auto-resize
                      :placeholder="$t(`${T}.status.regulatory.refusalReasons`)"
                      data-test-id="request-regulatory-refusal_reasons"
                      @update:model-value="
                        draft.fields = { ...draft.fields, refusal_reasons: $event }
                      "
                    />
                    <CCheckbox
                      :model-value="draft.fields.rights_told === 'yes'"
                      :label="$t(`${T}.status.regulatory.rightsTold`)"
                      data-test-id="request-regulatory-rights_told"
                      @update:model-value="
                        draft.fields = { ...draft.fields, rights_told: $event ? 'yes' : '' }
                      "
                    />
                  </template>
                </div>
              </div>
              <MarkdownTextarea
                v-if="resolving"
                v-model="draft.resolution"
                rows="3"
                auto-resize
                :placeholder="$t(`${T}.status.resolutionPlaceholder`)"
                data-test-id="request-resolution"
              />
              <MarkdownText
                v-else-if="draft.resolution"
                class="text-sm text-color"
                :source="draft.resolution"
              />
              <div class="flex flex-wrap gap-2">
                <Button
                  v-for="a in actions"
                  :key="a.to"
                  :label="$t(`${T}.status.actions.${a.key}`)"
                  :severity="a.primary ? undefined : 'secondary'"
                  :outlined="!a.primary"
                  size="small"
                  :disabled="saveStatus === 'saving' || (a.needsNote && !mayResolve)"
                  :data-test-id="`request-action-${a.key}`"
                  @click="move(a.to)"
                />
              </div>
            </template>
            <MarkdownText
              v-else-if="draft.resolution"
              class="text-sm text-color"
              :source="draft.resolution"
            />
            <p
              v-for="a in answeredLines"
              :key="a.key"
              class="text-body"
              :data-test-id="`request-regulatory-answer-${a.key}`"
            >
              {{ a.line }}
            </p>
          </section>

          <section :class="CARD" data-test-id="request-classification">
            <PartHeading :title="$t(`${T}.classification.title`)" />
            <CFormGroup
              v-for="key in ['impact', 'urgency']"
              :key="key"
              :input-id="`request-${key}`"
              :label="$t(`${T}.fields.${key}`)"
            >
              <CInputSelect
                v-model="draft[key]"
                :input-id="`request-${key}`"
                :options="levelOptions"
                option-label="label"
                option-value="value"
                :disabled="!editable"
                :data-test-id="`request-${key}`"
              />
            </CFormGroup>
            <div class="flex flex-col gap-1">
              <span :class="LABEL">{{ $t(`${T}.fields.priority`) }}</span>
              <span class="flex flex-wrap items-center gap-2">
                <CPill :tone="PRIORITY_TONE[priority]" data-test-id="request-priority">
                  {{ $t(`${T}.priorities.${priority}`) }}
                </CPill>
                <span class="text-caption whitespace-normal break-words">
                  {{ $t(`${T}.classification.hint`) }}
                </span>
              </span>
            </div>
          </section>

          <section :class="CARD" data-test-id="request-routing">
            <PartHeading :title="$t(`${T}.routing.title`)" />
            <CFormGroup
              v-if="queueOptions.length > 1"
              input-id="request-queue"
              :label="$t(`${T}.fields.queue`)"
            >
              <CInputSelect
                v-model="draft.queue"
                input-id="request-queue"
                :options="queueOptions"
                option-label="label"
                option-value="value"
                :placeholder="$t(`${T}.queueRouted`)"
                :disabled="!editable"
                data-test-id="request-queue"
              />
            </CFormGroup>
            <CFormGroup input-id="request-due" :label="$t(`${T}.fields.dueAt`)">
              <DatePicker
                :model-value="dueDate"
                input-id="request-due"
                :placeholder="$t(`${T}.fields.dueAtPlaceholder`)"
                show-icon
                show-button-bar
                fluid
                :disabled="!editable"
                data-test-id="request-due"
                @update:model-value="setDue"
              />
            </CFormGroup>
            <CFormGroup input-id="request-assignee" :label="$t(`${T}.assignee.title`)">
              <CInputUser
                :model-value="draft.assigneeID"
                input-id="request-assignee"
                :users="members.map(m => m.id)"
                :placeholder="$t(`${T}.unassigned`)"
                :disabled="!editable"
                data-test-id="request-assignee-select"
                @update:model-value="draft.assigneeID = $event || ''"
              />
            </CFormGroup>
            <Button
              v-if="editable && isMember && draft.assigneeID !== me"
              :label="$t(`${T}.assignee.take`)"
              icon="pi pi-user"
              severity="secondary"
              outlined
              size="small"
              class="self-start"
              data-test-id="request-take"
              @click="draft.assigneeID = me"
            />
            <RequestPeople
              v-if="draft.id"
              :project="project"
              :request="draft"
              :members="members"
              :editable="editable"
              @changed="peopleStored"
            />
          </section>

          <RequestServiceLevel v-if="draft.id && draft.sla" :request="draft" :card="CARD" />

          <RequestDiscussion
            v-if="draft.id"
            :project="project"
            :request="draft"
            :members="members"
            :editable="editable"
            :privacy="draft.type === PRIVACY || parent?.type === PRIVACY"
            :card="CARD"
            @use-as-resolution="useAsResolution"
            @stored="saving.markSaved()"
            @backlog-made="loadFamily().catch(() => {})"
          />

          <RequestTimeline
            v-if="draft.id"
            :project="project"
            :request="draft"
            :rule-name="rule?.name || ''"
            :members="members"
            :refresh="logged"
            @evidence="openRepeat"
          />
        </div>
      </template>
    </PanelBody>
  </div>

  <PanelMissing
    v-else-if="loaded"
    :back-label="$t(`${T}.back`, { section: sectionLabel })"
    @back="$emit('back')"
  />
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, inject, onMounted, provide, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { aiSystemFromApi } from '../../config/aiSystems'
import { listedName, namedLine, personName } from '../../config/people'
import {
  EVENT_TITLES,
  eventTitles,
  evidenceFromApi,
  ruleFromApi,
} from '../../config/monitoringRules'
import {
  advancedFieldCount,
  blankRequest,
  CATEGORY_FIELD,
  isResolved,
  PRIORITY_TONE,
  regulatoryChecks,
  regulatoryFollowUp,
  regulatoryAnswered,
  ART73_CASES,
  PRIVACY_OUTCOMES,
  requestFromApi,
  requestPayload,
  requestSnapshot,
  INTAKE_TYPES,
  STATUS_TONE,
  adviceUsable,
  triages,
  typeSection,
} from '../../config/requests'
import { STATUS_TONE as REPORT_TONE, regimeByKey, submissionFromApi } from '../../config/comply'
import { classFor, intakeChannels, LEVELS, priorityFor } from '../../config/sla'
import { queuesOf } from '../../config/stages'
import { scenarioFromApi } from '../../config/riskFrameworks'
import { usePanelSave } from '../../composables/usePanelSave'
import { useConsoleStore } from '../../stores/console'
import { useDeskSettingsLoad } from '../../composables/useDeskSettingsLoad'
import { formatStamp } from '../../utils/time'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import PartHeading from '../shared/PartHeading.vue'
import EvidenceModal from '../monitoringRules/EvidenceModal.vue'
import RequestFieldGroups from './RequestFieldGroups.vue'
import RequestDiscussion from './RequestDiscussion.vue'
import RequestPeople from './RequestPeople.vue'
import RequestServiceLevel from './RequestServiceLevel.vue'
import RequestTimeline from './RequestTimeline.vue'
import MarkdownText from '@/components/MarkdownText.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { listAll } from '@/utils/listAll'

// One Manage request as its ticket: where it stands on the steps bar, what
// happened, the scenario and AI system it concerns, how it came to be raised,
// and the fields of its type; beside it its status and the moves out of it,
// who works it, and the facts it was raised with; last, what happened to it.
// One a rule filed names the rule, opens the logged events behind the firing,
// and lists what else the firing filed. A new one is raised on the selected
// version.
const props = defineProps({
  project: { type: Object, required: true },
  type: { type: String, required: true },
  // The priority and queue a new request starts at.
  priority: { type: String, default: '' },
  queue: { type: String, default: '' },
  request: { type: Object, default: null },
  loaded: { type: Boolean, default: false },
  mayRaise: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  kindLabel: { type: String, required: true },
  versionLine: { type: Function, required: true },
})

const emit = defineEmits(['saved', 'back'])

const {
  CCheckbox,
  CInputChoices,
  CInputSelect,
  CInputTags,
  CInputUser,
  CPill,
  CSaveConflictDialog,
  CSegmented,
} = components

const T = 'project.console.requests'
const PRIVACY = 'privacy_request'
const CARD = 'bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm'
// A field's label and a read-only value, as the form's own fields draw them.
const LABEL = 'text-sm font-semibold uppercase tracking-wide text-muted-color'
const VALUE = 'text-base text-color whitespace-normal break-words'
const CURRENT = hue('blue')
const TRIAGE = hue('purple')

// The steps bar; a request waiting on somebody stands on In progress.
const STEPS = ['new', 'assigned', 'in_progress', 'resolved', 'closed']
const STEP_OF = { waiting_customer: 'in_progress', waiting_third_party: 'in_progress' }

// The moves out of each status; one that resolves needs the note.
const MOVES = {
  new: [{ key: 'start', to: 'in_progress', primary: true }],
  assigned: [{ key: 'start', to: 'in_progress', primary: true }],
  in_progress: [
    { key: 'resolve', to: 'resolved', primary: true, needsNote: true },
    { key: 'waitCustomer', to: 'waiting_customer' },
    { key: 'waitThirdParty', to: 'waiting_third_party' },
  ],
  waiting_customer: [{ key: 'resume', to: 'in_progress', primary: true }],
  waiting_third_party: [{ key: 'resume', to: 'in_progress', primary: true }],
  resolved: [
    { key: 'close', to: 'closed', primary: true },
    { key: 'reopen', to: 'in_progress' },
  ],
  closed: [{ key: 'reopen', to: 'in_progress' }],
}

const { t, te, locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const store = useConsoleStore()
const loadDesk = useDeskSettingsLoad()
const paneSection = inject('projectPaneSection', null)

const project = toRef(props, 'project')
const projectID = computed(() => String(project.value?.projectID || ''))
const sectionLabel = computed(() =>
  paneSection?.value?.labelKey ? t(paneSection.value.labelKey) : props.kindLabel,
)

const me = computed(() => String(store.currentUserID || ''))
const isMember = computed(() => props.members.some(m => m.id === me.value))
// Bumped by each save and by each collaborator or watcher added or taken
// off, so the timeline reloads even when two land within the second its
// updatedAt counts in.
const logged = ref(0)
const peopleStored = () => {
  logged.value += 1
  saving.markSaved()
}

const draft = ref(null)
const editingDescription = ref(false)
const showAll = ref(false)

// Raised by whoever may edit the section; worked by whoever the server lets,
// as it said when the request was read or last saved.
const editable = computed(() => (draft.value?.id ? !!draft.value.canUpdate : props.mayRaise))

const clone = v => JSON.parse(JSON.stringify(v))

const reset = () => {
  draft.value = props.request
    ? clone(props.request)
    : {
        ...blankRequest(props.type, projectID.value),
        ...(props.priority ? startingClass(props.priority) : {}),
        ...(props.queue ? { queue: props.queue } : {}),
      }
  editingDescription.value = false
  showAll.value = false
  saving.reset()
}

async function write(r, opts = {}) {
  const body = {
    projectID: projectID.value,
    ...requestPayload(r),
    triaged: triages(r, props.request),
  }
  const stamp = r.updatedAt || r.createdAt
  if (r.id && stamp && !opts.overwrite) body.updatedAt = stamp
  const raw = r.id
    ? await $SystemAPI.projectRequestUpdate({ ...body, requestID: r.id })
    : await $SystemAPI.projectRequestCreate(body)
  const saved = requestFromApi(raw)
  logged.value += 1
  emit('saved', saved, !r.id)
  return saved
}

async function reloadOpen() {
  if (!draft.value?.id) return reset()
  const raw = await $SystemAPI.projectRequestRead({
    projectID: projectID.value,
    requestID: draft.value.id,
  })
  emit('saved', requestFromApi(raw), false)
  draft.value = requestFromApi(raw)
  saving.reset()
}

const saving = usePanelSave({
  draft,
  editable,
  snapshot: requestSnapshot,
  write,
  meta: [
    'id',
    'ref',
    'projectID',
    'test',
    'resolvedAt',
    'sla',
    'versions',
    'archived',
    'canUpdate',
    'createdAt',
    'updatedAt',
    'createdBy',
  ],
  onError: err => $toast?.toastErrorHandler(t('project.console.panel.saveFailed'))(err),
  reload: reloadOpen,
})
const { status: saveStatus, savedAt, error: saveError, dirty } = saving

watch(
  () => [props.request?.id || 'new', props.loaded],
  ([id]) => {
    if (draft.value && (draft.value.id || 'new') === id && (id !== 'new' || !draft.value.id)) return
    if (id !== 'new' && !props.request) return (draft.value = null)
    reset()
  },
  { immediate: true },
)

// A picked assignee on a new request assigns it; a request loaded with one is
// left as it is.
watch(
  () => [draft.value, draft.value?.assigneeID],
  ([d, id], [wasDraft, was]) => {
    if (d && d === wasDraft && id && !was && d.status === 'new') d.status = 'assigned'
  },
)

// Moves the request to `to` and saves it at once, with whatever else was
// changed.
const move = to => {
  draft.value.status = to
  saving.save()
}

const actions = computed(() => MOVES[draft.value?.status] || [])
const resolving = computed(() => draft.value?.status === 'in_progress')

// The regulatory question the request answers before it is resolved, and
// the answer once given; resolving waits for both it and the note.
const regulatoryKeys = computed(() =>
  draft.value ? regulatoryChecks(draft.value.type, draft.value.fields, linkedSystem.value) : [],
)
const answerOptions = computed(() =>
  ['no', 'yes'].map(key => ({ key, label: t(`${T}.status.regulatory.answers.${key}`) })),
)
// The follow-up the answer asks: a serious incident's Art. 73 case, each with
// the days its report is due in.
const followUpKey = computed(() =>
  draft.value ? regulatoryFollowUp(draft.value.type, draft.value.fields) : '',
)
const caseOptions = computed(() =>
  Object.entries(ART73_CASES).map(([value, days]) => ({
    value,
    label: t(`${T}.status.regulatory.cases.${value}`),
    hint: t(`${T}.status.regulatory.caseDue`, { days }),
    testId: `request-regulatory-serious_incident_case-${value}`,
  })),
)
const outcomeOptions = computed(() =>
  PRIVACY_OUTCOMES.map(key => ({ key, label: t(`${T}.status.regulatory.outcomes.${key}`) })),
)
// An answer drops what only an earlier answer asked: a serious incident's
// case, a refusal's reasons and rights.
const answerRegulatory = (key, answer) => {
  const fields = { ...draft.value.fields, [key]: answer }
  if (!regulatoryFollowUp(draft.value.type, fields)) delete fields.serious_incident_case
  if (key === 'privacy_outcome' && answer === 'fulfilled') {
    delete fields.refusal_reasons
    delete fields.rights_told
  }
  draft.value.fields = fields
}
// The answers given, one line each, once the request is no longer resolving.
const answeredLines = computed(() => {
  if (resolving.value || !draft.value) return []
  return regulatoryKeys.value
    .filter(key => draft.value.fields[key])
    .map(key => {
      const answer = draft.value.fields[key]
      const label =
        key === 'privacy_outcome'
          ? t(`${T}.status.regulatory.outcomes.${answer}`)
          : t(`${T}.status.regulatory.answers.${answer}`)
      let line = t(`${T}.status.regulatory.answered.${key}`, { answer: label })
      const kind = key === 'serious_incident_art73' && draft.value.fields.serious_incident_case
      if (kind) line = `${line} · ${t(`${T}.status.regulatory.cases.${kind}`)}`
      return { key, line }
    })
})
const mayResolve = computed(
  () =>
    !!draft.value.resolution.trim() &&
    regulatoryAnswered(draft.value.type, draft.value.fields, linkedSystem.value),
)

const stepAt = computed(() => STEPS.indexOf(STEP_OF[draft.value.status] || draft.value.status))

// --- what it concerns ----------------------------------------------------------

const scenarios = ref([])
const systems = ref([])
// The AI system the request is about, as loaded; null when it names none.
const linkedSystem = computed(() =>
  draft.value?.aiSystemID ? systems.value.find(s => s.id === draft.value.aiSystemID) || null : null,
)

// The scenarios and AI systems of the version the request was raised on.
const loadRefs = async () => {
  const id = draft.value?.revisionID || projectID.value
  const [c, s] = await Promise.all([
    listAll($SystemAPI, 'projectFriaScenarioList', { projectID: id, limit: 500 }),
    listAll($SystemAPI, 'projectAiSystemList', { projectID: id, limit: 500 }),
  ])
  scenarios.value = (c?.set || []).map(scenarioFromApi)
  systems.value = (s?.set || []).map(aiSystemFromApi)
}

onMounted(() => {
  loadRefs().catch(err => $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err))
  loadDesk()
  // Whoever may not list the project's end-users types who asked.
  if (intakeShown.value) store.loadEndUserIDs(project.value).catch(() => {})
})
watch(
  () => draft.value?.revisionID,
  (id, was) => id && was && id !== was && loadRefs(),
)

const scenarioLabel = s =>
  `${t(`${T}.scenarioKinds.${s.kind}`)} · ${s.title || t(`${T}.untitledScenario`)}`
const scenarioOptions = computed(() =>
  scenarios.value.map(s => ({ value: s.id, label: scenarioLabel(s) })),
)
const systemOptions = computed(() =>
  systems.value.map(s => ({ value: s.id, label: s.name || t(`${T}.untitledSystem`) })),
)
const scenarioName = id => {
  if (!id) return t(`${T}.upstream.none`)
  const s = scenarios.value.find(x => x.id === id)
  return s ? scenarioLabel(s) : t(`${T}.gone`)
}
const systemName = id => {
  if (!id) return t(`${T}.upstream.none`)
  const s = systems.value.find(x => x.id === id)
  return s ? s.name || t(`${T}.untitledSystem`) : t(`${T}.gone`)
}

// --- provenance -----------------------------------------------------------------

const route = useRoute()

// The rule that filed the request, while it is readable; the firing behind
// it, with how many events completed the pattern; and what else it filed.
const rule = ref(null)
const ruleMissing = ref(false)
const firing = ref(null)
const siblings = ref([])
const evidenceOpen = ref(false)
const catalogue = ref([])
provide(
  EVENT_TITLES,
  computed(() => eventTitles(catalogue.value)),
)

const loadProvenance = async () => {
  rule.value = firing.value = null
  ruleMissing.value = false
  siblings.value = []
  const d = draft.value
  if (!d?.ruleID) return
  const version = String(d.revisionID)
  try {
    rule.value = ruleFromApi(
      await $SystemAPI.projectMonitoringRuleRead({
        projectID: version,
        projectMonitoringRuleID: d.ruleID,
      }),
    )
  } catch {
    ruleMissing.value = true
    return
  }
  if (!d.firingID) return
  const [ev, list, cat] = await Promise.all([
    $SystemAPI.projectMonitoringRuleEvidence({
      projectID: version,
      projectMonitoringRuleID: d.ruleID,
      firingID: d.firingID,
    }),
    $SystemAPI.projectRequestList({
      projectID: projectID.value,
      versionID: version,
      firingID: d.firingID,
      limit: 100,
    }),
    $SystemAPI.projectMonitoringRuleEvents({ projectID: version }),
  ])
  const e = evidenceFromApi(ev, rule.value)
  firing.value = { id: String(d.firingID), firedAt: e.firedAt, events: e.events }
  siblings.value = (list?.set || []).map(requestFromApi).filter(r => r.id !== d.id)
  catalogue.value = Array.isArray(cat) ? cat : []
}

// A later firing added to the request, opened from its timeline entry; the
// rule that fired may be another version's.
const repeat = ref(null)
const openRepeat = async e => {
  try {
    const same = rule.value && e.ruleID === draft.value.ruleID
    const r = same
      ? rule.value
      : ruleFromApi(
          await $SystemAPI.projectMonitoringRuleRead({
            projectID: e.ruleVersionID,
            projectMonitoringRuleID: e.ruleID,
          }),
        )
    repeat.value = {
      projectID: String(same ? draft.value.revisionID : e.ruleVersionID),
      rule: r,
      firing: { id: String(e.firingID), firedAt: e.at, events: e.events },
    }
  } catch (err) {
    $toast?.toastErrorHandler(t(`${T}.provenance.ruleGone`))(err)
  }
}

watch(
  () => draft.value?.id && `${draft.value.id}:${draft.value.ruleID}`,
  (key, was) => key !== was && loadProvenance().catch(() => {}),
  { immediate: true },
)

const provenanceKey = computed(() => {
  const d = draft.value
  if (!d.ruleID) return props.request?.untriaged ? 'outsideDesk' : 'byHand'
  if (ruleMissing.value) return 'ruleGone'
  return d.firingID ? 'byRule' : 'byRuleByHand'
})

const ruleLine = computed(() =>
  t(`${T}.provenance.createdBy`, {
    name: rule.value?.name || t('project.console.monitoringRules.untitled'),
  }),
)

// The rule, on the version that filed the request.
const ruleRoute = computed(() => ({
  name: 'project.stage',
  params: {
    projectId: String(draft.value.revisionID),
    stage: 'govern',
    section: 'monitoringRules',
  },
  query: { panel: draft.value.ruleID },
}))

// Another request, in the list this one is shown in: the Service Desk's or
// Manage's.
const requestRoute = r =>
  route.meta?.section === 'desk'
    ? {
        name: 'desk',
        params: { section: typeSection(r.type) },
        query: { ...route.query, panel: r.id },
      }
    : {
        name: 'project.stage',
        params: { ...route.params, stage: 'manage', section: typeSection(r.type) },
        query: { panel: r.id },
      }

// --- parent and backlog -------------------------------------------------------------

// The request a backlog item belongs to, while it is readable, and the backlog
// items of any other request.
const parent = ref(null)
const children = ref([])
// Its backlog items, and the breach assessment its incident opened.
const backlog = computed(() => children.value.filter(r => r.type === 'issue_backlog'))
const breachAssessments = computed(() => children.value.filter(r => r.type === 'privacy_request'))
const backlogDone = computed(() => backlog.value.filter(r => isResolved(r.status)).length)

const loadFamily = async () => {
  parent.value = null
  children.value = []
  const d = draft.value
  if (!d?.id) return
  if (d.parentID) {
    parent.value = await $SystemAPI
      .projectRequestRead({ projectID: projectID.value, requestID: d.parentID })
      .then(requestFromApi)
      .catch(() => null)
    return
  }
  const list = await $SystemAPI.projectRequestList({
    projectID: projectID.value,
    versionID: String(d.lastRevisionID || d.revisionID),
    parentID: d.id,
    limit: 100,
  })
  children.value = (list?.set || []).map(requestFromApi)
}

watch(
  () => draft.value?.id && `${draft.value.id}:${draft.value.parentID}:${draft.value.updatedAt}`,
  (key, was) => key !== was && loadFamily().catch(() => {}),
  { immediate: true },
)

// The reports a request opened in Comply — an incident's Art. 73 report, a
// breach assessment's Art. 33 record — while the viewer may read them.
const reports = ref([])

watch(
  () => draft.value?.id && regulatoryKeys.value.length && `${draft.value.id}:${draft.value.status}`,
  async key => {
    reports.value = []
    if (!key) return
    const { set = [] } = await $SystemAPI
      .projectSubmissionList({ projectID: projectID.value, requestID: draft.value.id })
      .catch(() => ({}))
    reports.value = set.map(submissionFromApi)
  },
  { immediate: true },
)

const reportRoute = r => ({
  name: 'project.stage',
  params: { projectId: projectID.value, stage: 'comply', section: regimeByKey(r.regime).key },
  query: { panel: r.id },
})

// A report's status in its regime's words ("Filed" under the GDPR).
const reportStatus = r => {
  const own = `project.console.comply.regimes.${regimeByKey(r.regime).key}.status.${r.status}`
  return te(own) ? t(own) : t(`project.console.comply.status.${r.status}`)
}

// A discussion message taken as the resolution note, after what is typed
// there already; saved with the request.
const useAsResolution = text => {
  if (!text) return
  draft.value.resolution = [draft.value.resolution?.trim(), text].filter(Boolean).join('\n\n')
  $toast?.toastSuccess(t(`${T}.discussion.resolutionFilled`))
}

// --- the record -----------------------------------------------------------------

const advancedCount = computed(() => advancedFieldCount(props.type))
const hasAdvanced = computed(() => advancedCount.value > 0)

const dueDate = computed(() => (draft.value.dueAt ? new Date(draft.value.dueAt) : null))
const setDue = d => (draft.value.dueAt = d ? new Date(d).toISOString() : '')

// --- labels ---------------------------------------------------------------------

const statusLabel = s => t(`${T}.statuses.${s}`)
const valueLabel = (key, v) => t(`${T}.values.${key}.${v}`)
const levelOptions = computed(() => LEVELS.map(l => ({ value: l, label: t(`${T}.levels.${l}`) })))

// A new request a desk section raises at a priority starts at the impact and
// urgency that give it.
function startingClass(p) {
  const [impact, urgency] = classFor(store.deskSla, p)
  return { impact, urgency, priority: p }
}

// The priority the impact and urgency give through the desk's table; a saved
// request keeps the one it has until it is reclassified.
const priority = computed(() => {
  const d = draft.value
  const saved = props.request
  if (saved && d.impact === saved.impact && d.urgency === saved.urgency) return saved.priority
  return priorityFor(store.deskSla, d.impact, d.urgency) || d.priority
})
const queueOptions = computed(() =>
  queuesOf(typeSection(draft.value.type)).map(q => ({ value: q.value, label: t(q.labelKey) })),
)
// A request a person asks for, logged at the desk, records the channel it
// came in by and who asked: an end-user of the project, or a name as typed.
const intakeShown = computed(
  () => !!draft.value && !draft.value.id && INTAKE_TYPES.includes(draft.value.type),
)
const channels = computed(() => intakeChannels(store.deskIntake))
const channelOptions = computed(() => channels.value.filter(c => c.enabled))
const liveChannel = computed(
  () => channels.value.find(c => c.id === draft.value.channel)?.liveContact || false,
)
// Received by starts empty: the agent says how it came in, and who asked.
const requesterGiven = computed(
  () =>
    !intakeShown.value ||
    (channelOptions.value.some(c => c.id === draft.value.channel) &&
      (!!draft.value.requesterID || !!draft.value.requesterName.trim())),
)
const endUserIDs = computed(() => store.endUserIDsFor(project.value))
const endUserContact = computed(() => store.userById(draft.value.requesterID)?.email || '')
// The end-user who asked, named on the request's origin line.
watch(
  () => draft.value?.requesterID,
  id => id && store.ensureUsers([id]).catch(() => {}),
  { immediate: true },
)

const headerLine = computed(() => {
  const d = draft.value
  if (!d.id) return t(`${T}.newSubtitle`, { kind: props.kindLabel.toLowerCase() })
  const key = CATEGORY_FIELD[d.type]
  const category = key && d.fields[key]
  return [category ? valueLabel(key, category) : props.kindLabel, d.ref].join(' · ')
})

const fromLine = computed(() => {
  const d = draft.value
  const when = formatStamp(d.createdAt, locale.value)
  if (!d.channel) {
    return t(`${T}.description.from`, {
      source: t(d.ruleID ? `${T}.fromRule` : `${T}.sources.${d.source}`),
      when,
    })
  }
  const asker = d.requesterID ? store.userById(d.requesterID) : null
  const name = asker ? asker.name || asker.email || d.requesterID : d.requesterName
  const contact = asker ? asker.email : d.requesterContact
  return t(`${T}.description.${contact ? 'fromChannelContact' : 'fromChannel'}`, {
    channel: channels.value.find(c => c.id === d.channel)?.name || d.channel,
    name,
    contact,
    by: personName(d.createdBy, memberOf) || t(`${T}.timeline.someone`),
    when,
  })
})

const memberOf = id => props.members.find(m => m.id === id)
const memberName = id => listedName(id, memberOf, t('project.console.people.hidden'))

// A saved request still awaiting triage shows how it was filed, to confirm
// as it is or to change.
const awaitsTriage = computed(
  () => !!props.request?.untriaged && !!draft.value?.id && !isResolved(props.request.status),
)
const queueName = q => queueOptions.value.find(o => o.value === q)?.label || q || '—'

// With a recommendation from the triage advisor the box shows it, to accept
// or to classify by hand; without one, the request as filed.
const advised = computed(() => adviceUsable(props.request?.advice))
const triageShown = computed(() => (advised.value ? props.request.advice : props.request))
const adviceNote = computed(() => {
  const r = props.request
  return t(`${T}.triage.adviceNote`, {
    priority: t(`${T}.priorities.${r.priority}`),
    queue: queueName(r.queue),
  })
})

// The advisor is asked again after it gave no recommendation, and asked at
// all for one filed before it was switched on, while it is on.
const mayAsk = computed(
  () => !!props.request?.advice?.error || (!props.request?.advice && !!store.deskAdvisor?.on),
)

// Accept and Ask again go to the server, which applies or asks for the
// recommendation; this one answers with the request as it stands.
const triaging = ref('')
async function triageCall(kind, call, failed) {
  triaging.value = kind
  try {
    const raw = await call()
    const saved = requestFromApi(Array.isArray(raw?.set) ? raw.set[0] : raw)
    logged.value += 1
    emit('saved', saved, false)
    draft.value = clone(saved)
    saving.reset()
  } catch (err) {
    $toast?.toastErrorHandler(t(`${T}.triage.${failed}`))(err)
  } finally {
    triaging.value = ''
  }
}
const acceptAdvice = () =>
  triageCall(
    'accept',
    () =>
      $SystemAPI.projectRequestTriage({
        projectID: projectID.value,
        requestID: [draft.value.id],
        accept: true,
      }),
    'acceptFailed',
  )
const askAgain = () =>
  triageCall(
    'advise',
    () =>
      $SystemAPI.projectRequestAdvise({ projectID: projectID.value, requestID: draft.value.id }),
    'askFailed',
  )

// Triaged at another priority than recommended, the ticket asks why, once,
// until it is answered; the answer is kept for whoever reviews the advisor.
const asksWhy = computed(() => {
  const r = props.request
  return (
    editable.value &&
    !!r?.id &&
    !r.untriaged &&
    !r.triageReason &&
    !isResolved(r.status) &&
    adviceUsable(r.advice) &&
    !!r.advice.priority &&
    r.priority !== r.advice.priority
  )
})
const whyText = ref('')
function recordWhy() {
  draft.value.triageReason = whyText.value.trim()
  whyText.value = ''
  saving.save()
}
const triageNote = computed(() => {
  const r = props.request
  const other = namedLine('byOther', 'byOtherNameless', r.createdBy, memberOf)
  const how =
    r.ruleID && rule.value
      ? t(`${T}.triage.byRule`, {
          name: rule.value.name || t('project.console.monitoringRules.untitled'),
        })
      : t(`${T}.triage.${other.key}`, { name: other.name })
  return `${how} ${t(`${T}.triage.hint`)}`
})
function confirmTriage() {
  draft.value.untriaged = false
  saving.save()
}

const facts = computed(() => {
  const d = draft.value
  return [
    { key: 'version', value: props.versionLine(d) },
    { key: 'opened', value: formatStamp(d.createdAt, locale.value) },
    ...(d.createdBy ? [{ key: 'raisedBy', value: memberName(d.createdBy) }] : []),
    ...(d.resolvedAt ? [{ key: 'resolved', value: formatStamp(d.resolvedAt, locale.value) }] : []),
  ]
})
</script>
