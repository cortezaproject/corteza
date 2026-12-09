<template>
  <Teleport to="#topbar-title" defer>
    <span v-if="isCreate">{{ $t('agent.editor.titleCreate') }}</span>
    <template v-else>
      <CAgentFace
        v-if="isShippedFace(agent?.meta)"
        :system="agent.meta.system"
        size="md"
        data-topbar-part="tile"
        data-title-exclude
      />
      <TopbarTile v-else v-bind="topbarTile" />
      <span>
        {{ agent?.meta?.short || agent?.handle || $t('agent.editor.titleEdit') }}
      </span>
      <CTypeChip
        v-if="isSystem"
        brand
        icon="pi pi-verified"
        :label="$t('agent.list.builtIn')"
        data-testid="agent-builtin"
      />
    </template>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <Form
    v-else-if="agent"
    ref="formRef"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full overflow-hidden"
  >
    <!-- In the page's own gutters, so it lines up with the cards below -->
    <div
      v-if="!canEdit || isSystem || problems.length"
      class="shrink-0 flex flex-col gap-2 px-4 md:ps-6 pt-4"
      data-testid="agent-editor-notices"
    >
      <CNotice v-if="problems.length" tone="attention" class="!my-0" data-testid="agent-problems">
        <span class="font-semibold">{{ $t('agent.editor.problems.title') }}</span>
        {{ $t('agent.editor.problems.intro') }}
        <ul class="m-0 mt-1 ps-4 list-disc flex flex-col gap-0.5">
          <li
            v-for="(problem, index) in problems"
            :key="index"
            :data-testid="`agent-problem-${problem.code}`"
          >
            {{ problemText(problem) }}
            <a
              href="#"
              class="underline text-primary"
              :data-testid="`agent-problem-fix-${sectionOfProblem(problem)}`"
              @click.prevent="goToSection(sectionOfProblem(problem))"
            >
              {{ $t(`agent.editor.problems.fix.${sectionOfProblem(problem)}`) }}
            </a>
          </li>
        </ul>
      </CNotice>
      <CNotice v-if="!canEdit" tone="attention" class="!my-0">
        {{ $t('general.editor.readOnly') }}
      </CNotice>
      <CNotice v-if="canEdit && isSystem" tone="info" class="!my-0">
        {{ $t('agent.editor.builtIn') }}
      </CNotice>
    </div>

    <div class="flex-1 flex flex-row min-h-0 overflow-hidden">
      <CViewContainer width="sections" class="flex-1 flex flex-col min-h-0">
        <CEditorSections
          ref="sectionsRef"
          v-model:view="activeView"
          fill
          :aside="showChat ? chatWidth + 8 : 0"
          :views="views"
        >
          <template #toolbar>
            <CEditorToolbar
              :title="isCreate ? $t('agent.editor.titleCreate') : agent.meta?.short || agent.handle"
              :description="isCreate ? '' : agent.meta?.description"
              resource="system:agent"
              :icon="headerTile.icon"
              :hue="headerTile.hue"
              :back-to="true"
              @back="goBack({ name: 'agentic' })"
              :saved-at="savedAt"
              :dirty="isDirty()"
              :permissions="
                !isCreate && !isCreate && agent.canGrant
                  ? {
                      resource: `corteza::system:agent/${agent.agentID}`,
                      title: agent.meta?.short || agent.handle || agent.agentID,
                      target: agent.meta?.short || agent.handle || agent.agentID,
                    }
                  : null
              "
              :remove="
                !isCreate && agent.canDeleteAgent && !isSystem
                  ? {
                      label: $t('general.label.delete'),
                      message: $t('agent.list.delete'),
                      header: agent?.meta?.short || agent?.handle || $t('general.label.delete'),
                    }
                  : null
              "
              @remove="handleDelete"
            >
              <Button
                v-if="!showChat && !isCreate"
                type="button"
                :label="$t('agent.editor.split.openChat')"
                icon="pi pi-comments"
                severity="secondary"
                size="small"
                :aria-expanded="chatOpen ? 'true' : 'false'"
                data-testid="agent-chat-open"
                @click="chatOpen = true"
              />
              <template #save>
                <Button
                  v-if="canEdit"
                  data-test-id="editor-save"
                  :disabled="!isDirty()"
                  size="small"
                  type="button"
                  :label="$t('general.label.save')"
                  icon="pi pi-check"
                  :loading="saving"
                  @click="submitForm"
                />
              </template>
            </CEditorToolbar>
          </template>

          <CEditorSection
            id="general"
            icon="pi pi-info-circle"
            :group="$t('agent.editor.groups.build')"
            :title="$t('agent.editor.panels.general')"
            :description="$t('agent.editor.panels.generalDescription')"
          >
            <div class="grid grid-cols-1 gap-4">
              <CFormSection :columns="2">
                <CFormGroup
                  name="name"
                  :label="$t('agent.editor.name.label')"
                  input-id="name"
                  required
                  data-testid="agent-name"
                >
                  <InputText
                    id="name"
                    name="name"
                    v-model="agent.meta.short"
                    :placeholder="$t('agent.editor.name.placeholder')"
                    :disabled="!canEditDefinition"
                  />
                </CFormGroup>
                <CFormGroup
                  :label="$t('agent.editor.handle.label')"
                  :description="$t('agent.editor.handle.help')"
                  input-id="handle"
                >
                  <InputText id="handle" v-model="agent.handle" :disabled="!canEditDefinition" />
                </CFormGroup>
                <CInputToggleCard
                  :model-value="agent.status === 'active'"
                  :label="$t('agent.editor.status.label')"
                  :description="$t('agent.editor.status.help')"
                  :disabled="!canEdit"
                  data-testid="agent-status"
                  @update:model-value="on => (agent.status = on ? 'active' : 'inactive')"
                />
              </CFormSection>

              <CFormSection :columns="2" data-testid="agent-tile">
                <ItemTileInput
                  :icon="agent.meta.icon"
                  :color="agent.meta.color"
                  :disabled="!canEditDefinition"
                  @update:icon="agent.meta.icon = $event"
                  @update:color="agent.meta.color = $event"
                />
              </CFormSection>

              <CFormGroup
                :label="$t('agent.editor.description.label')"
                :description="$t('agent.editor.description.help')"
                input-id="description"
              >
                <MarkdownTextarea
                  id="description"
                  :html="false"
                  v-model="agent.meta.description"
                  :rows="3"
                  :disabled="!canEditDefinition"
                />
              </CFormGroup>

              <CFormSection :columns="2">
                <CFormGroup
                  :label="$t('agent.editor.labels.label')"
                  :description="$t('agent.editor.labels.help')"
                >
                  <CInputLabel
                    v-model="agent.labels"
                    :projectID="agent.projectID"
                    :disabled="!canEdit"
                  />
                </CFormGroup>
              </CFormSection>
            </div>
          </CEditorSection>
          <CEditorSection
            id="instructions"
            icon="pi pi-align-left"
            :group="$t('agent.editor.groups.build')"
            :title="$t('agent.editor.panels.instructions')"
            :description="$t('agent.editor.panels.instructionsDescription')"
          >
            <div class="grid grid-cols-1 gap-4">
              <CFormGroup
                name="systemPrompt"
                :label="$t('agent.editor.systemPrompt.label')"
                :description="$t('agent.editor.systemPrompt.help')"
                required
              >
                <Textarea
                  id="systemPrompt"
                  name="systemPrompt"
                  v-model="agent.behavior.systemPrompt"
                  rows="6"
                  autoResize
                  :disabled="!canEditDefinition"
                />
              </CFormGroup>

              <CFormGroup
                :label="$t('agent.editor.rules.label')"
                :description="$t('agent.editor.rules.help')"
              >
                <template #actions>
                  <Button
                    :label="$t('general.label.add')"
                    icon="pi pi-plus"
                    severity="secondary"
                    size="small"
                    :disabled="!canEdit"
                    @click="addRule"
                  />
                </template>
                <CFormList
                  v-model="agent.behavior.rules"
                  :empty-message="$t('agent.editor.rules.empty')"
                  :disabled="!canEdit"
                >
                  <template #row="{ index }">
                    <InputText
                      v-model="agent.behavior.rules[index]"
                      size="small"
                      class="w-full"
                      :placeholder="$t('agent.editor.rules.placeholder')"
                      :disabled="!canEdit"
                    />
                  </template>
                </CFormList>
              </CFormGroup>

              <!-- Each rule is on unless the agent stores false for it, so
                   the toggles read a resolved view and write only on change. -->
              <CFormGroup
                :label="$t('agent.editor.platformRules.label')"
                :description="$t('agent.editor.platformRules.help')"
              >
                <CFormSection :columns="2">
                  <CInputToggleCard
                    v-for="rule in platformRules"
                    :key="rule.key"
                    :model-value="rule.on"
                    :label="$t(`agent.editor.platformRules.${rule.key}.label`)"
                    :description="$t(`agent.editor.platformRules.${rule.key}.help`)"
                    :disabled="!canEditDefinition"
                    class="!max-w-none"
                    :data-testid="`platform-rule-${rule.key}`"
                    @update:model-value="on => setPlatformRule(rule.key, on)"
                  />
                </CFormSection>
              </CFormGroup>
            </div>
          </CEditorSection>
          <CEditorSection
            id="knowledgeBase"
            resource="system:knowledge-base"
            :group="$t('agent.editor.groups.build')"
            :title="$t('agent.editor.panels.knowledgeBase')"
            :description="$t('agent.editor.panels.knowledgeBaseDescription')"
          >
            <div class="flex flex-col gap-3">
              <CFormGroup
                :label="$t('agent.editor.knowledgeBases.label')"
                :description="$t('agent.editor.knowledgeBases.help')"
              >
                <CInputKnowledgeBase
                  v-model="agent.behavior.knowledgeBases"
                  :placeholder="$t('agent.editor.knowledgeBases.placeholder')"
                  :create-label="$t('agent.editor.knowledgeBases.createNew')"
                  :create-dialog-label="$t('agent.editor.knowledgeBases.dialogCreate')"
                  :edit-label="$t('agent.editor.knowledgeBases.dialogEdit')"
                  :title-label="$t('agent.editor.knowledgeBases.title')"
                  :description-label="$t('agent.editor.knowledgeBases.description')"
                  :description-help="$t('agent.editor.knowledgeBases.descriptionHelp')"
                  :compose-context-label="$t('agent.editor.knowledgeBases.composeContext')"
                  :namespace-placeholder="$t('agent.editor.knowledgeBases.namespacePlaceholder')"
                  :modules-placeholder="$t('agent.editor.knowledgeBases.modulesPlaceholder')"
                  :add-namespace-label="$t('general.label.add')"
                  :compose-context-empty="$t('agent.editor.knowledgeBases.composeContextEmpty')"
                  :save-label="$t('general.label.save')"
                  :cancel-label="$t('general.label.cancel')"
                  :scan-reader="scanReader"
                  :disabled="!canEdit"
                />
              </CFormGroup>
            </div>
          </CEditorSection>
          <!-- Two statements about what this agent may reach, both
                       stored under access: the namespace it is confined to,
                       and the tools it holds — the TAQs and workflows it may
                       run among them. The namespace leads because it bounds
                       the tools below it. -->
          <CEditorSection
            id="access"
            icon="pi pi-shield"
            :attention="problemSections.has('access')"
            :group="$t('agent.editor.groups.build')"
            :title="$t('agent.editor.panels.access')"
            :description="$t('agent.editor.panels.accessDescription')"
          >
            <div class="flex flex-col gap-3">
              <CFormGroup
                :label="$t('agent.editor.tools.worksIn.label')"
                :description="$t('agent.editor.tools.worksIn.help')"
              />

              <div class="max-w-lg">
                <CInputNamespace
                  :model-value="agentNamespaceID"
                  :placeholder="$t('agent.editor.tools.worksIn.placeholder')"
                  :disabled="!canEditDefinition"
                  @update:model-value="setAgentNamespace"
                />
              </div>

              <!-- A narrowing written against the old namespace names
                           nothing the agent can still reach. It is dropped
                           rather than left to deny the tool everything in
                           silence. -->
              <CNotice
                v-if="clearedNarrowings"
                tone="attention"
                class="!my-0"
                data-testid="narrowings-cleared"
              >
                {{ $t('agent.editor.tools.worksIn.cleared', clearedNarrowings) }}
              </CNotice>

              <Divider class="my-4" />

              <CFormGroup
                :label="$t('agent.editor.tools.label')"
                :description="$t('agent.editor.tools.help')"
              >
                <!-- Beside the thing it edits. Under the description it
                             read as the first item of the summary below it. -->
                <template #actions>
                  <Button
                    :label="$t('agent.editor.tools.configureTools')"
                    icon="pi pi-sliders-h"
                    severity="secondary"
                    size="small"
                    :loading="loadingTools"
                    :disabled="!canEditDefinition || toolsFailed"
                    data-testid="browse-tools"
                    @click="toolDialogOpen = true"
                  />
                </template>
              </CFormGroup>

              <AgentToolDialog
                v-model:visible="toolDialogOpen"
                :tools="availableTools"
                :actions="actionCatalog"
                :grants="agent.access.tools"
                :namespaces="agent.access.allow || []"
                :modules="scopeModules"
                :disabled="!canEditDefinition"
                @apply="onToolsApplied"
              />

              <!-- The summary counts what the agent holds against the
                           list of tools that exist, so it can only be read once
                           that list is in. Without the guard a configured agent
                           reads as holding nothing for as long as the fetch
                           takes, and for good if it fails. -->
              <CNotice
                v-if="toolsFailed"
                tone="attention"
                class="!my-0"
                data-testid="tools-load-failed"
              >
                {{ $t('agent.editor.tools.loadFailed') }}
              </CNotice>

              <span v-else-if="!toolsLoaded" class="text-sm text-muted-color">
                {{ $t('general.label.loading') }}
              </span>

              <!-- A readout, bounded the way the pickers below it are:
                           loose text under a button, between two framed
                           controls, reads as something that has come adrift.

                           A cross-tab over two partitions of the same tools —
                           how much of a subject runs unattended, and how much
                           of it changes or destroys something. A subject is one
                           row, each group sums to it, and the whole agent's is
                           the ruled row at the foot. -->
              <div
                v-else-if="toolSummary.total"
                class="w-fit max-w-xl overflow-hidden rounded-border border border-surface text-sm"
                data-testid="tool-summary"
              >
                <!-- Sized by its content rather than by the box, so a
                             count sits beside the subject it belongs to however
                             few rows there are. -->
                <table>
                  <thead>
                    <tr class="text-muted-color">
                      <!-- The subject column heads itself: every cell
                                   under it names one. -->
                      <th class="border-b border-surface ps-4" />
                      <!-- The glyph alone heads the column; what it
                                   counts is the sentence the dialog's own rows
                                   carry, so the two read as one notation. -->
                      <th
                        v-for="col in SUMMARY_COLUMNS"
                        :key="col"
                        scope="col"
                        class="border-b border-surface pb-2 pt-4 text-center font-normal"
                        :class="[columnClass(col), columnLit(col)]"
                        :aria-label="columnLabel(col)"
                        @mouseenter="litColumn = col"
                        @mouseleave="litColumn = null"
                      >
                        <i
                          v-tooltip.top="columnLabel(col)"
                          :class="[columnIcon(col), columnColour(col)]"
                          class="text-base"
                        />
                      </th>
                    </tr>
                  </thead>

                  <tbody>
                    <tr
                      v-for="subject in toolSummary.subjects"
                      :key="subject.key"
                      class="hover:bg-emphasis"
                      :data-testid="`tool-summary-${subject.key}`"
                    >
                      <th scope="row" class="py-2 ps-4 pe-2 text-start font-normal text-color">
                        {{ subject.label }}
                      </th>
                      <!-- A subject with nothing in one column has no
                                   count there, and a dash says so without
                                   putting a number in the eye's way. -->
                      <td
                        v-for="col in SUMMARY_COLUMNS"
                        :key="col"
                        class="py-2 text-center tabular-nums"
                        :class="[
                          columnClass(col),
                          columnLit(col),
                          subject[col] ? 'text-color' : 'text-muted-color',
                        ]"
                      >
                        {{ count(subject[col]) }}
                      </td>
                    </tr>
                  </tbody>

                  <!-- One subject is its own total, and a row
                               restating the row above it is noise. -->
                  <tfoot v-if="toolSummary.subjects.length > 1">
                    <tr class="font-medium text-color" data-testid="tool-summary-total">
                      <th
                        scope="row"
                        class="border-t border-surface pb-4 ps-4 pe-2 pt-3 text-start font-medium"
                      >
                        {{ $t('agent.editor.tools.summary.allTools') }}
                      </th>
                      <td
                        v-for="col in SUMMARY_COLUMNS"
                        :key="col"
                        class="border-t border-surface pb-4 pt-3 text-center tabular-nums"
                        :class="[
                          columnClass(col),
                          columnLit(col),
                          toolSummary.totals[col] ? '' : 'text-muted-color',
                        ]"
                      >
                        {{ count(toolSummary.totals[col]) }}
                      </td>
                    </tr>
                  </tfoot>
                </table>
              </div>

              <div
                v-else
                class="max-w-lg rounded-border border border-surface bg-emphasis p-3 text-sm text-muted-color"
              >
                {{ $t('agent.editor.tools.summary.inheritsHelp') }}
              </div>
            </div>
          </CEditorSection>

          <CEditorSection
            id="execution"
            resource="system:llm-provider"
            :attention="problemSections.has('execution')"
            :group="$t('agent.editor.groups.run')"
            :title="$t('agent.editor.panels.execution')"
            :description="$t('agent.editor.panels.executionDescription')"
          >
            <CFormSection :columns="2">
              <CFormGroup
                name="llmProvider"
                :label="$t('agent.editor.provider.label')"
                :description="$t('agent.editor.provider.help')"
                input-id="provider"
                required
              >
                <CInputLLM
                  id="provider"
                  v-model="agent.execution.model.llmProviderID"
                  @update:model-value="revalidateField('llmProvider')"
                  @loaded="count => (providerCount = count)"
                  :disabled="!canEdit"
                >
                  <template v-if="canCreateProvider" #footer>
                    <a
                      :href="newProviderHref"
                      target="_blank"
                      rel="noopener"
                      class="block px-3 py-2 text-sm text-primary"
                      data-testid="provider-add"
                    >
                      <i class="pi pi-plus text-xs me-1" />
                      {{ $t('agent.editor.provider.add') }}
                    </a>
                  </template>
                </CInputLLM>
                <!-- With no provider to choose, the field says so and where one
                     is added, rather than leaving an empty list to find out. -->
                <CNotice
                  v-if="providerCount === 0"
                  tone="attention"
                  class="!my-0"
                  data-testid="provider-none"
                >
                  <span class="block font-semibold">
                    {{ $t('agent.editor.provider.none.title') }}
                  </span>
                  <a
                    v-if="canCreateProvider"
                    :href="newProviderHref"
                    target="_blank"
                    rel="noopener"
                    class="underline"
                  >
                    {{ $t('agent.editor.provider.add') }}
                  </a>
                  <span v-else class="block">{{ $t('agent.editor.provider.none.ask') }}</span>
                </CNotice>
              </CFormGroup>
              <CFormGroup
                name="llmModel"
                :label="$t('agent.editor.model.label')"
                :description="$t('agent.editor.model.help')"
                input-id="model"
                required
              >
                <CInputModel
                  id="model"
                  v-model="agent.execution.model.model"
                  :llmProviderID="providerID"
                  @update:model-value="revalidateField('llmModel')"
                  :disabled="!canEdit"
                />
              </CFormGroup>
              <CFormGroup
                :label="$t('agent.editor.effort.label')"
                :description="$t('agent.editor.effort.help')"
                input-id="effort"
              >
                <CInputSelect
                  id="effort"
                  v-model="agent.execution.model.effort"
                  :options="effortOptions"
                  optionLabel="label"
                  optionValue="value"
                  :placeholder="$t('agent.editor.effort.placeholder')"
                  showClear
                  :disabled="!canEdit"
                />
              </CFormGroup>
              <CInputToggleCard
                :model-value="temperatureEnabled"
                @update:model-value="toggleTemperature"
                :disabled="!canEdit"
              >
                <template #label>
                  {{ $t('agent.editor.temperature.label') }}
                  <span v-if="temperatureEnabled">({{ agent.execution.model.temperature }})</span>
                </template>
                <template #description>
                  {{ $t('agent.editor.temperature.help') }}
                  <Slider
                    v-if="temperatureEnabled"
                    id="temperature"
                    v-model="agent.execution.model.temperature"
                    :min="0"
                    :max="1"
                    :step="0.1"
                    class="w-full mt-3"
                    @click.stop.prevent
                    :disabled="!canEdit"
                  />
                </template>
              </CInputToggleCard>

              <!-- Execution limits -->
              <div class="md:col-span-2">
                <CFormSection :columns="2">
                  <CFormGroup
                    :label="$t('agent.editor.budget.label')"
                    :description="$t('agent.editor.budget.help')"
                    input-id="budget"
                  >
                    <TokenLimitInput
                      v-model="agent.execution.limits.budget"
                      input-id="budget"
                      :presets="BUDGET_PRESETS"
                      :disabled="!canEdit"
                    />
                  </CFormGroup>
                  <CFormGroup
                    :label="$t('agent.editor.outputTokens.label')"
                    :description="$t('agent.editor.outputTokens.help')"
                    input-id="outputTokens"
                  >
                    <TokenLimitInput
                      v-model="agent.execution.limits.outputTokens"
                      input-id="outputTokens"
                      :presets="OUTPUT_TOKEN_PRESETS"
                      :disabled="!canEdit"
                    />
                  </CFormGroup>
                  <CFormGroup
                    :label="$t('agent.editor.maxIterations.label')"
                    :description="$t('agent.editor.maxIterations.help')"
                    input-id="maxIterations"
                  >
                    <InputNumber
                      id="maxIterations"
                      v-model="agent.execution.limits.maxIterations"
                      mode="decimal"
                      :useGrouping="false"
                      :min="1"
                      :max="50"
                      :disabled="!canEdit"
                      fluid
                    />
                  </CFormGroup>
                  <CFormGroup
                    :label="$t('agent.editor.timeout.label')"
                    :description="$t('agent.editor.timeout.help')"
                    input-id="timeout"
                  >
                    <CInputDuration
                      v-model="agent.execution.limits.timeout"
                      input-id="timeout"
                      :presets="['30s', '1m', '2m', '5m', '10m', '30m']"
                      :empty-label="$t('agent.editor.timeout.none')"
                      :disabled="!canEdit"
                      test-id="timeout"
                    />
                  </CFormGroup>
                </CFormSection>
              </div>
            </CFormSection>
          </CEditorSection>

          <CEditorSection
            id="safety"
            resource="system:project-runtime-enforcement"
            :group="$t('agent.editor.groups.run')"
            :title="$t('agent.editor.panels.safety')"
            :description="$t('agent.editor.panels.safetyDescription')"
          >
            <p v-if="isCreate" class="text-caption" data-testid="agent-safety-unsaved">
              {{ $t('agent.editor.safety.unsaved') }}
            </p>
            <AgentSafety
              v-else
              :agent-id="String(agent.agentID || '')"
              :project-id="
                agent.projectID && agent.projectID !== '0' ? String(agent.projectID) : ''
              "
            />
          </CEditorSection>

          <CEditorSection
            id="inChat"
            icon="pi pi-comments"
            :group="$t('agent.editor.groups.run')"
            :title="$t('agent.editor.panels.inChat')"
            :description="$t('agent.editor.panels.inChatDescription')"
          >
            <CFormSection :columns="2">
              <CInputToggleCard
                :model-value="!agent.meta.hideReasoning"
                :label="$t('agent.editor.showThinking.label')"
                :description="$t('agent.editor.showThinking.help')"
                :disabled="!canEdit"
                class="!max-w-none"
                data-testid="agent-show-thinking"
                @update:model-value="on => setChatShows('hideReasoning', on)"
              />

              <CInputToggleCard
                :model-value="!agent.meta.hideToolUsage"
                :label="$t('agent.editor.showToolUsage.label')"
                :description="$t('agent.editor.showToolUsage.help')"
                :disabled="!canEdit"
                class="!max-w-none"
                data-testid="agent-show-tool-usage"
                @update:model-value="on => setChatShows('hideToolUsage', on)"
              />

              <CInputToggleCard
                :model-value="!agent.meta.hideViews"
                :label="$t('agent.editor.showViews.label')"
                :description="$t('agent.editor.showViews.help')"
                :disabled="!canEdit"
                class="!max-w-none"
                data-testid="agent-show-views"
                @update:model-value="on => setChatShows('hideViews', on)"
              />

              <CInputToggleCard
                :model-value="!!agent.meta.acceptFiles"
                :label="$t('agent.editor.acceptFiles.label')"
                :description="$t('agent.editor.acceptFiles.help')"
                :disabled="!canEdit"
                class="!max-w-none"
                data-testid="agent-accept-files"
                @update:model-value="on => (agent.meta = { ...agent.meta, acceptFiles: on })"
              />

              <!-- Locked while files are off; its stored value is kept -->
              <CInputToggleCard
                :model-value="!!agent.meta.acceptFiles && !!agent.meta.readScans"
                :label="$t('agent.editor.readScans.label')"
                :description="$t('agent.editor.readScans.help')"
                :hint="$t('agent.editor.readScans.hint')"
                :disabled="!canEdit || !agent.meta.acceptFiles"
                :dim="!agent.meta.acceptFiles"
                class="!max-w-none"
                data-testid="agent-read-scans"
                @update:model-value="on => (agent.meta = { ...agent.meta, readScans: on })"
              >
                <template #description>
                  {{ $t('agent.editor.readScans.help') }}
                  <span
                    v-if="!agent.meta.acceptFiles"
                    class="mt-1 flex items-baseline gap-1"
                    data-testid="agent-read-scans-needs-files"
                  >
                    <i class="pi pi-lock text-[10px]" aria-hidden="true" />
                    {{ $t('agent.editor.readScans.needsFiles') }}
                  </span>
                </template>
              </CInputToggleCard>
            </CFormSection>
          </CEditorSection>

          <CEditorSection
            id="deployment"
            icon="pi pi-send"
            :group="$t('agent.editor.groups.run')"
            :title="$t('agent.editor.panels.deployment')"
            :description="$t('agent.editor.panels.deploymentDescription')"
          >
            <div class="flex flex-col gap-4">
              <div class="flex flex-col gap-3" data-testid="agent-offer">
                <CInputChoices
                  :model-value="offeredIn"
                  :options="offerPlaces"
                  :label="$t('agent.editor.offer.in.label')"
                  :description="$t('agent.editor.offer.in.help')"
                  :disabled="!canEdit"
                  multiple
                  cards
                  layout="grid"
                  :columns="2"
                  input-id="offerPlaces"
                  data-testid="agent-offer-places"
                  @update:model-value="setOfferedIn"
                />

                <CInputChoices
                  :model-value="offerMode"
                  :options="offerModes"
                  :label="$t('agent.editor.offer.label')"
                  :description="$t('agent.editor.offer.help')"
                  :disabled="!canEdit"
                  cards
                  layout="grid"
                  :columns="2"
                  input-id="offerMode"
                  @update:model-value="setOfferMode"
                />

                <CFormSection
                  v-if="offerMode === 'chosen'"
                  :columns="2"
                  data-testid="agent-offer-chosen"
                >
                  <CFormGroup :label="$t('agent.editor.offer.roles')" input-id="offerRoles">
                    <CInputRole
                      id="offerRoles"
                      v-model="agent.meta.offer.roles"
                      :multiple="true"
                      filter-context-roles
                      :disabled="!canEdit"
                    />
                  </CFormGroup>
                  <CFormGroup :label="$t('agent.editor.offer.users')" input-id="offerUsers">
                    <CInputUser
                      id="offerUsers"
                      v-model="agent.meta.offer.users"
                      :multiple="true"
                      :disabled="!canEdit"
                    />
                  </CFormGroup>
                </CFormSection>
              </div>

              <CFormGroup
                v-if="!isCreate && (usageFailed || usageRows.length)"
                :label="$t('agent.editor.deployment.label')"
                :description="$t('agent.editor.deployment.help')"
              >
                <CNotice
                  v-if="usageFailed"
                  tone="attention"
                  class="!my-0"
                  data-testid="usage-load-failed"
                >
                  {{ $t('agent.editor.deployment.loadFailed') }}
                </CNotice>

                <ul
                  v-else
                  class="max-w-2xl rounded-border border border-surface divide-y divide-surface text-sm"
                  data-testid="usage"
                >
                  <li
                    v-for="row in usageRows"
                    :key="row.key"
                    class="flex items-start gap-3 px-3 py-2"
                    :data-testid="`usage-${row.kind}`"
                  >
                    <CTypeChip
                      :resource="row.resource"
                      :label="$t(`agent.editor.deployment.kinds.${row.kind}`)"
                      class="shrink-0 w-28"
                    />
                    <div class="min-w-0 flex-1">
                      <CNewTabLink
                        v-if="row.to"
                        :to="row.to"
                        class="text-primary hover:underline whitespace-normal break-words"
                      >
                        {{ row.name }}
                      </CNewTabLink>
                      <span v-else class="text-color whitespace-normal break-words">
                        {{ row.name }}
                      </span>
                      <span
                        v-if="row.scenarios?.length"
                        class="block text-muted-color whitespace-normal break-words"
                      >
                        {{
                          $t('agent.editor.deployment.scenarios', {
                            scenarios: row.scenarios.join(', '),
                          })
                        }}
                      </span>
                    </div>
                  </li>
                </ul>
              </CFormGroup>
            </div>
          </CEditorSection>
          <template #view-exec>
            <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
              <AiTrace
                :key="'trace-' + (openConversationID || 'new')"
                :agent="agent"
                :conversation="inspected"
              />
            </div>
          </template>

          <template #view-usage>
            <div class="flex-1 min-h-0 overflow-auto">
              <TokenUsage
                :load="loadTokenUsage"
                scope="conversation"
                @open-conversation="openHistoryChat({ aiConversationID: $event })"
              />
            </div>
          </template>

          <template #view-history>
            <div class="flex-1 min-h-0 overflow-auto">
              <CResourceList
                icon="pi pi-history"
                :title="$t('agent.editor.tabs.history')"
                :description="$t('agent.editor.tabs.historyDescription')"
                :items="agentConversations"
                :fields="historyTableFields"
                :loading="loadingConversations"
                primary-key="aiConversationID"
                :pagination="pagingConversations"
                :sorting="sortingConversations"
                :filter="filterConversations"
                :filter-defaults="HISTORY_FILTER_DEFAULTS"
                :filter-labels="historyFilterLabels"
                clickable
                :translations="{
                  searchPlaceholder: $t('agent.editor.history.filters.search'),
                  showingPagination: 'general.resourceList.pagination.showing',
                  singlePluralPagination: 'general.resourceList.pagination.single',
                  prevPagination: $t('general.resourceList.pagination.prev'),
                  nextPagination: $t('general.resourceList.pagination.next'),
                  recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
                  resourceSingle: $t('general.label.conversation.single'),
                  resourcePlural: $t('general.label.conversation.plural'),
                }"
                data-test-id="agent-history"
                @update:filter="setConversationFilter"
                @row-click="openHistoryChat($event)"
                @page-change="onConversationsPageChange"
                @sort="onConversationsSort"
              >
                <template #header>
                  <CSegmented
                    :model-value="filterConversations.range"
                    :options="historyRangeOptions"
                    option-label="label"
                    option-value="value"
                    test-id="agent-history-range"
                    :aria-label="$t('agent.editor.history.filters.range')"
                    @update:model-value="setConversationFilter({ range: $event })"
                  >
                    <template #option="{ option }">
                      <span v-tooltip.bottom="{ value: option.title, showDelay: 300 }">
                        {{ option.label }}
                      </span>
                    </template>
                  </CSegmented>
                </template>

                <template #filter>
                  <Button
                    :label="$t('general.filter.label')"
                    icon="pi pi-filter"
                    severity="secondary"
                    size="small"
                    outlined
                    data-test-id="agent-history-filter-open"
                    @click="historyFilterMenu.toggle($event)"
                  />
                </template>

                <template #empty>
                  {{
                    historyFiltered
                      ? $t('agent.editor.history.noMatch')
                      : $t('agent.editor.history.empty')
                  }}
                </template>
                <template #body-name="{ data }">
                  <span class="text-color whitespace-normal break-words">
                    {{ conversationLabel(data) }}
                  </span>
                </template>
                <template #body-startedBy="{ data }">
                  <span
                    v-if="isWebsiteStarter(data.createdBy)"
                    class="text-muted-color whitespace-nowrap"
                    data-test-id="agent-history-website"
                  >
                    {{ $t('agent.editor.history.filters.website') }}
                  </span>
                  <CUserAvatar
                    v-else-if="data.createdBy && data.createdBy !== '0'"
                    :userID="String(data.createdBy)"
                    with-name
                  />
                  <span v-else class="text-muted-color">–</span>
                </template>
                <template #body-createdAt="{ data }">
                  {{ data.createdAt ? new Date(data.createdAt).toLocaleString() : '' }}
                </template>
              </CResourceList>

              <Popover ref="historyFilterMenu">
                <div class="flex flex-col gap-4 p-2 w-72" data-test-id="agent-history-filter-menu">
                  <CFormGroup :label="$t('agent.editor.history.filters.startedBy')">
                    <CInputSelect
                      :model-value="filterConversations.startedBy"
                      :options="starterOptions"
                      option-label="label"
                      option-value="value"
                      :placeholder="$t('agent.editor.history.filters.anyone')"
                      :hide-search="starterOptions.length < 8"
                      show-clear
                      size="small"
                      data-test-id="agent-history-started-by"
                      @update:model-value="setConversationFilter({ startedBy: $event || '' })"
                    />
                  </CFormGroup>
                </div>
              </Popover>
            </div>
          </template>
        </CEditorSections>
      </CViewContainer>

      <!-- Resize handle -->
      <div v-if="showChat" class="resize-handle group" @mousedown="startChatResize">
        <div class="resize-handle-bar group-hover:opacity-100" />
      </div>

      <!-- Right: the chat, docked or a drawer -->
      <CEditorAside
        v-model:open="chatOpen"
        :docked="showChat"
        :label="$t('agent.editor.split.chatTitle')"
        class="shrink-0 flex flex-col p-4 ps-0 overflow-hidden"
        :style="{ width: chatWidth + 'px' }"
      >
        <CPanel fill flush class="flex-1 overflow-hidden" data-testid="agent-chat-pane">
          <div
            v-if="isCreate"
            class="flex items-center justify-center h-full p-6 text-muted-color text-sm text-center"
          >
            {{ $t('agent.editor.split.chatPlaceholder') }}
          </div>
          <CAgentChat
            v-else-if="agent?.agentID"
            :key="agent.agentID"
            :translations="chatTranslations"
            :allowed-agent-i-ds="[agent.agentID]"
            list-placement="beside"
            :list-open="false"
            data-testid="agent-chat"
            @turn="onChatTurn"
          />
        </CPanel>
      </CEditorAside>
    </div>

    <!-- Tool Configuration Dialog -->
  </Form>

  <CSaveConflictDialog
    :visible="conflict.open.value"
    :subject="$t('general.editor.conflict.subject.agent')"
    :conflict="conflict.conflict.value"
    :busy="conflict.busy.value"
    @keep="conflict.keepEditing()"
    @overwrite="handleOverwrite"
    @reload="conflict.reload()"
  />
</template>

<script setup>
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import ItemTileInput from '@/components/ItemTileInput.vue'
import TopbarTile from '@/components/TopbarTile.vue'
import { editorTile, itemTopbarTile } from '@/utils/itemNav'
import {
  ASSISTANT_PLACES,
  CAgentChat,
  isShippedFace,
  makeAgentChatTranslations,
  offeredIn as isOfferedIn,
} from '@planetcrust/human-vue'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import {
  useAgentChatStore,
  useAgentStore,
  useAgentScreen,
  useRBACStore,
  useUserStore,
  userDisplayName,
} from '@planetcrust/human-vue'
import { useRoute, useRouter } from 'vue-router'
import {
  useModuleStore,
  useHistoryBack,
  useDraftGuard,
  useSaveConflict,
  usePresence,
} from '@planetcrust/human-vue'
import { system } from '@planetcrust/human-js'

// Components (not globally registered)
import { components } from '@planetcrust/human-vue'
import AiTrace from '../components/AiTrace.vue'
import TokenUsage from '@/components/tokenUsage/TokenUsage.vue'
import AgentToolDialog from '../components/AgentToolDialog.vue'
import TokenLimitInput from '../components/TokenLimitInput.vue'
import { BUDGET_PRESETS, OUTPUT_TOKEN_PRESETS } from '../tokenLimits'
import { RANGES, rangeStart } from '@/sections/project/config/eventLog'
import AgentSafety from '../components/AgentSafety.vue'
import { useEditorSplit } from '../composables/useEditorSplit'
import {
  MODE_COLOURS,
  MODE_ICONS,
  RISK_COLOURS,
  RISK_ICONS,
  RISK_MODES,
  SUMMARY_COLUMNS,
  actionTool,
  confineTo,
  splitGrants,
  summaryOf,
  taqParams,
} from '../toolAccess'

const {
  CAgentFace,
  CEditorAside,
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CInputChoices,
  CInputDuration,
  CInputKnowledgeBase,
  CInputLLM,
  CInputLabel,
  CInputModel,
  CInputNamespace,
  CInputRole,
  CInputSelect,
  CInputToggleCard,
  CInputUser,
  CLoadingState,
  CNewTabLink,
  CNotice,
  CPanel,
  CResourceList,
  CSaveConflictDialog,
  CSegmented,
  CTypeChip,
  CUserAvatar,
  CViewContainer,
} = components

const route = useRoute()

// The agent's tile in its header: its own icon and colour, else the kind's.
const headerTile = computed(() =>
  editorTile({
    icon: agent.value?.meta?.icon,
    color: agent.value?.meta?.color,
    kind: 'system:agent',
  }),
)

// The agent's tile before its name in the topbar, as its drawer row draws it.
const topbarTile = computed(() =>
  itemTopbarTile({
    icon: agent.value?.meta?.icon,
    color: agent.value?.meta?.color,
  }),
)
const rbac = useRBACStore()
const router = useRouter()
const canCreateProvider = computed(() => rbac.can('system/', 'llm-provider.create'))
const newProviderHref = computed(() => router.resolve({ name: 'system.llmProviders.create' }).href)
// How many providers the provider field can offer; null until it has asked.
const providerCount = ref(null)
const goBack = useHistoryBack()
const { t, te } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const $AutomationAPI = inject('$AutomationAPI')
const agentStore = useAgentStore()
// The chat drawer's copy of the agent, kept in step with each save.
const agentChatStore = useAgentChatStore()
const moduleStore = useModuleStore()

const loading = ref(false)
const saving = ref(false)
const agent = ref(null)

// What the Assistant sees of the agent being edited.
useAgentScreen(() => {
  const a = agent.value
  if (!a) return null
  return {
    kind: 'agent',
    agentID: a.agentID && a.agentID !== '0' ? a.agentID : undefined,
    handle: a.handle || undefined,
    name: a.meta?.short || undefined,
    status: a.status || undefined,
    model: a.execution?.model?.model || undefined,
    tools: (a.access?.tools || []).map(t => t.name || `${t.group}:${t.maxRisk || 'read'}`),
    builtIn: !!a.meta?.system || undefined,
  }
})
const { capture, markSaved, isDirty } = useDraftGuard({
  draft: agent,
  busy: () => saving.value,
})
// When this screen last saved, for the header.
const savedAt = ref(null)
// The open rail view; null shows the config sections
const activeView = ref(null)
const sectionsRef = ref(null)

// What keeps the agent from running, as the server read it on load or save,
// and the section each is fixed in.
const problems = computed(() => agent.value?.problems || [])
const problemSections = computed(() => new Set(problems.value.map(sectionOfProblem)))

function sectionOfProblem(problem) {
  return problem.code === 'namespace_gone' ? 'access' : 'execution'
}

function problemText(problem) {
  const key = `agent.editor.problems.codes.${problem.code}`
  return te(key)
    ? t(key, {
        provider: problem.provider || '',
        model: problem.model || '',
        namespaceID: problem.namespaceID || '',
      })
    : problem.code
}

// goToSection leaves any rail view open and scrolls to the section.
function goToSection(id) {
  activeView.value = null
  nextTick(() => sectionsRef.value?.jump(id))
}
const views = computed(() => [
  {
    id: 'exec',
    title: t('agent.editor.tabs.exec'),
    description: t('agent.editor.tabs.execDescription'),
    icon: 'pi pi-bolt',
    flush: true,
  },
  ...(isCreate.value
    ? []
    : [
        {
          id: 'history',
          title: t('agent.editor.tabs.history'),
          description: t('agent.editor.tabs.historyDescription'),
          icon: 'pi pi-history',
          bare: true,
        },
      ]),
  // Token use is shown to those who can edit the agent.
  ...(!isCreate.value && agent.value?.canUpdateAgent
    ? [
        {
          id: 'usage',
          title: t('agent.editor.tabs.usage'),
          description: t('agent.tokenUsage.agentDescription'),
          icon: 'pi pi-chart-bar',
        },
      ]
    : []),
])
const formRef = ref(null)

function submitForm() {
  formRef.value?.submit?.()
}

const { chatWidth, showChat, chatOpen, startChatResize } = useEditorSplit()

// The chat is the Assistant's, offering only this agent; its conversations
// are the drawer's store's, under this agent.
const chatTranslations = computed(() => makeAgentChatTranslations(t, 'agent.sidebar.'))

// What Inspect shows for each conversation, by its ID: the exchanges run in
// this screen and the prompt it last ran with. The server stores no trace, so
// a conversation reopened here has its prompt alone.
const traces = ref({})

const openConversationID = computed(() => {
  const agentID = agent.value?.agentID
  if (!agentID) return null
  return agentChatStore.getConversation(agentID)?.conversationID || null
})

const inspected = computed(
  () => traces.value[openConversationID.value] || { traceHistory: [], systemPrompt: '' },
)

function traceOf(conversationID) {
  if (!traces.value[conversationID]) {
    traces.value[conversationID] = { traceHistory: [], systemPrompt: '' }
  }
  return traces.value[conversationID]
}

function onChatTurn({ conversationID, prompt, response, error }) {
  if (!conversationID) return
  const trace = traceOf(conversationID)
  if (error !== undefined) {
    trace.traceHistory.push({ error })
    return
  }
  trace.traceHistory.push({
    prompt,
    decisions: response?.decisions || [],
    toolCalls: response?.toolCalls || [],
    usage: response?.usage || null,
    conversationTokens: response?.conversationTokens || 0,
  })
  if (response?.systemPrompt) trace.systemPrompt = response.systemPrompt
}

watch(
  () => inspected.value.traceHistory.length,
  (len, prev) => {
    if (len > 0 && (prev || 0) === 0) activeView.value = 'exec'
  },
)

// A conversation opened in Inspect without a prompt reads the one it was
// stored with.
watch(
  () => [openConversationID.value, activeView.value === 'exec'],
  async ([conversationID, inspecting]) => {
    if (!conversationID || !inspecting || traces.value[conversationID]?.systemPrompt) return
    try {
      const res = await $SystemAPI.aiConversationRead({ aiConversationID: conversationID })
      if (res?.systemPrompt) traceOf(conversationID).systemPrompt = res.systemPrompt
    } catch {
      // Inspect shows that it has no prompt
    }
  },
)

const isCreate = computed(() => !route.params.agentID)

// Whether the backend would accept a write to this agent at all.
const canEdit = computed(() => isCreate.value || !!agent.value?.canUpdateAgent)

// A shipped agent is the release's: an admin may switch it off, choose who sees
// it and pick the model it runs on, and nothing else.
const isSystem = computed(() => !!agent.value?.meta?.system)
const canEditDefinition = computed(() => canEdit.value && !isSystem.value)

// How hard a reasoning model works; unset leaves the model's default.
const effortOptions = computed(() =>
  ['quick', 'balanced', 'thorough'].map(value => ({
    value,
    label: t(`agent.editor.effort.options.${value}`),
  })),
)

const temperatureEnabled = computed(
  () =>
    agent.value?.execution?.model?.temperature !== null &&
    agent.value?.execution?.model?.temperature !== undefined,
)

const historyTableFields = computed(() => [
  { key: 'name', header: t('agent.editor.history.columns.name'), wrap: true },
  { key: 'startedBy', header: t('agent.editor.history.columns.startedBy'), sortable: false },
  { key: 'createdAt', header: t('agent.editor.history.columns.createdAt') },
])

function loadTokenUsage(params) {
  return $SystemAPI.agentTokenUsage({ agentID: route.params.agentID, ...params })
}

// Opens a past conversation in the chat.
async function openHistoryChat(event) {
  const rowData = event.data || event
  const agentID = agent.value?.agentID
  if (!rowData.aiConversationID || !agentID) return

  try {
    const res = await $SystemAPI.aiConversationRead({ aiConversationID: rowData.aiConversationID })
    agentChatStore.openConversationFromHistory(agentID, res)
    if (res?.systemPrompt) traceOf(String(res.aiConversationID)).systemPrompt = res.systemPrompt
  } catch (e) {
    if (e.message !== 'canceled') {
      $toast.toastDanger(t('agent.editor.history.loadError'))
    }
  }
}

// The rules @Human adds to every agent's prompt. A rule the agent stores
// nothing for is on; only an explicit false turns it off.
const PLATFORM_RULES = ['grounding', 'citations', 'confirmDeletes']

const platformRules = computed(() =>
  PLATFORM_RULES.map(key => ({
    key,
    on: agent.value?.behavior?.platformRules?.[key] !== false,
  })),
)

// Turning a rule off stores false; turning it back on removes the key, so the
// agent holds only what differs from the default.
function setPlatformRule(key, on) {
  const rules = { ...(agent.value.behavior.platformRules || {}) }
  if (on) delete rules[key]
  else rules[key] = false
  agent.value.behavior.platformRules = rules
}

// What the chat shows, stored as what it hides: turning one off stores true,
// turning it back on removes the key.
// Who the agent is offered to: everyone signed in, or the roles and people
// listed. Switching to everyone keeps the lists, so switching back finds them.
const offerModes = computed(() => [
  {
    value: 'everyone',
    label: t('agent.editor.offer.everyone.label'),
    hint: t('agent.editor.offer.everyone.help'),
  },
  {
    value: 'chosen',
    label: t('agent.editor.offer.chosen.label'),
    hint: t('agent.editor.offer.chosen.help'),
  },
])

const offerMode = computed(() => (agent.value.meta.offer?.everyone ? 'everyone' : 'chosen'))

// Where the agent is offered, stored as the places it is left out of; offered
// everywhere stores nothing.
const offerPlaces = computed(() =>
  ASSISTANT_PLACES.map(place => ({
    value: place,
    label: t(`agent.editor.offer.in.${place}.label`),
    hint: t(`agent.editor.offer.in.${place}.help`),
  })),
)

const offeredIn = computed(() => ASSISTANT_PLACES.filter(place => isOfferedIn(agent.value, place)))

function setOfferedIn(places) {
  const notIn = ASSISTANT_PLACES.filter(place => !places.includes(place))
  const offer = { ...agent.value.meta.offer }
  if (notIn.length) offer.notIn = notIn
  else delete offer.notIn
  agent.value.meta = { ...agent.value.meta, offer }
}

function setOfferMode(mode) {
  agent.value.meta = {
    ...agent.value.meta,
    offer: { ...agent.value.meta.offer, everyone: mode === 'everyone' },
  }
}

function setChatShows(key, on) {
  const meta = { ...agent.value.meta }
  if (on) delete meta[key]
  else meta[key] = true
  agent.value.meta = meta
}

const availableTools = ref([])
const loadingTools = ref(false)
const toolsLoaded = ref(false)
const toolsFailed = ref(false)

// What the agent can actually do, read the way the runtime will read it.
// Access is deny-by-default, so a total of zero is an agent that refuses every
// question rather than one that is merely unconfigured.
const toolSummary = computed(() => {
  const { named, families } = splitGrants(agent.value?.access?.tools || [])

  const tools = [...availableTools.value, ...actionCatalog.value.map(actionTool)]

  return summaryOf(tools, named, families, key => t(`agent.editor.tools.dialog.domain.${key}`))
})

// The agent's own scope, which every tool is confined to. Held as allow entries
// so a tool may narrow within one; the panel sets whole namespaces and leaves
// the modules to the tool that needs them.
const agentNamespaceID = computed(() => agent.value?.access?.allow?.[0]?.namespaceID || null)

// How many tools lost a narrowing to the last namespace change, so the panel
// can say so once rather than leave it to be discovered at run time.
const clearedNarrowings = ref(0)

function setAgentNamespace(namespaceID) {
  agent.value.access.allow = namespaceID ? [{ namespaceID, moduleIDs: [] }] : []

  const { tools, cleared } = confineTo(agent.value.access.tools, namespaceID)
  agent.value.access.tools = tools
  clearedNarrowings.value = cleared
}

// The modules of the namespace the agent works in, so the dialog can show a
// narrowing back by name.
const scopeModules = ref([])

watch(
  agentNamespaceID,
  async namespaceID => {
    scopeModules.value = namespaceID ? await moduleStore.loadFor(namespaceID).catch(() => []) : []
  },
  { immediate: true },
)

function modeIcon(mode) {
  return MODE_ICONS[mode] || MODE_ICONS.custom
}

function modeColour(mode) {
  return MODE_COLOURS[mode] || ''
}

function modeLabel(mode) {
  return t(`agent.editor.tools.mode.${mode}`)
}

// The readout's columns are two partitions of the same tools. A rule and a
// wider gutter open before the second so the five numbers read as two answers
// rather than one run that does not add up.
function isRisk(col) {
  return RISK_MODES.includes(col)
}

// The column under the pointer. A row lights from its own hover; a column has
// no element spanning it, so its cells are told which one is lit.
const litColumn = ref(null)

function columnLit(col) {
  return litColumn.value === col ? 'bg-emphasis' : ''
}

// Every column the same width, so a highlight band is the same size whatever
// number sits in it and the rule keeps half a column of air either side.
// Every column the same width, so a highlight band is the same size whatever
// number sits in it and the rule keeps half a column of air either side. The
// last one carries the table's right inset and is widened by exactly that, so
// its content still centres on the same rhythm as the rest.
function columnClass(col) {
  const last = col === RISK_MODES[RISK_MODES.length - 1]
  const rule = col === RISK_MODES[0] ? ' border-l border-surface' : ''
  return (last ? 'w-20 pr-4' : 'w-16') + rule
}

function columnIcon(col) {
  return isRisk(col) ? RISK_ICONS[col] : modeIcon(col)
}

function columnColour(col) {
  return isRisk(col) ? RISK_COLOURS[col] : modeColour(col)
}

// A column with nothing in it reads the same in a subject's row and in the
// total beneath it; a dash there and a nought here made the two rows look like
// they were counting different things.
function count(n) {
  return n || '—'
}

function columnLabel(col) {
  return isRisk(col) ? t(`agent.editor.tools.dialog.risk.${col}`) : modeLabel(col)
}

// Tool configuration dialog

function toggleTemperature(enabled) {
  agent.value.execution.model.temperature = enabled ? 0.7 : null
}

function applyAgentData(res) {
  agent.value = new system.Agent(res)
  saved.value = {
    agentID: res?.agentID && res.agentID !== '0' ? res.agentID : '',
    providerID: res?.execution?.model?.llmProviderID || '',
  }
  capture()
}

// The agent as last saved: its topics' scans are read with the provider it
// was saved with, and wait for the first save of a new one.
const saved = ref({ agentID: '', providerID: '' })
const savedProviderName = ref('')

watch(
  () => saved.value.providerID,
  async id => {
    savedProviderName.value = ''
    if (!id || id === '0') return
    try {
      const p = await $SystemAPI.llmProviderRead({ llmProviderID: id })
      if (saved.value.providerID === id) savedProviderName.value = p?.meta?.short || p?.handle || ''
    } catch {
      // without a name the editor draws no line about who reads scans
    }
  },
)

const scanReader = computed(() => ({
  agentID: saved.value.agentID || 'new',
  name: savedProviderName.value,
  changed:
    !!saved.value.agentID && !!providerID.value && providerID.value !== saved.value.providerID,
}))

const initialValues = computed(() => ({
  name: agent.value?.meta?.short || '',
  systemPrompt: agent.value?.behavior?.systemPrompt || '',
}))

// The provider the agent names; empty when it names none, which the server
// refuses to run.
const providerID = computed(() => {
  const named = agent.value?.execution?.model?.llmProviderID
  return named && named !== '0' ? named : ''
})

const resolver = ref(({ values }) => {
  const errors = {}
  if (!values.name || values.name.trim().length === 0) {
    errors.name = [{ message: t('agent.editor.name.required') }]
  }
  if (!values.systemPrompt || values.systemPrompt.trim().length === 0) {
    errors.systemPrompt = [{ message: t('agent.editor.systemPrompt.required') }]
  }
  // Provider/model selects are severed from form binding (novalidate), so
  // their values come from the agent itself, not from form values.
  if (!providerID.value) {
    errors.llmProvider = [{ message: t('agent.editor.provider.required') }]
  }
  // A shipped agent with no model runs on its provider's default model.
  if (isSystem.value) return { errors }
  const { model } = agent.value?.execution?.model || {}
  if (!model || model.trim().length === 0) {
    errors.llmModel = [{ message: t('agent.editor.model.required') }]
  }
  return { errors }
})

function revalidateField(name) {
  nextTick(() => formRef.value?.validate?.(name))
}

async function loadAgent() {
  const agentID = route.params.agentID
  if (!agentID) {
    agent.value = new system.Agent()
    saved.value = { agentID: '', providerID: '' }
    capture()
    return
  }

  loading.value = true

  try {
    const res = await $SystemAPI.agentRead({ agentID })
    applyAgentData(res)
  } catch {
    $toast.toastDanger(t('notification.agent.loadFailed'))
    router.push({ name: 'agentic' })
  } finally {
    loading.value = false
  }
}

async function handleSubmit({ valid }) {
  if (!valid) {
    activeView.value = null
    $toast.toastWarning(t('general.notification.formErrors'))
    nextTick(() => {
      document
        .querySelector('.p-message-error')
        ?.scrollIntoView({ behavior: 'smooth', block: 'center' })
    })
    return
  }

  saving.value = true
  try {
    // The UI-only keys CInputKnowledgeBase hangs on a namespace context.
    const payload = JSON.parse(
      JSON.stringify(agent.value, (key, value) => {
        if (key === '_moduleOptions' || key === '_loadingModules') return undefined
        return value
      }),
    )

    if (isCreate.value) {
      const created = await $SystemAPI.agentCreate(payload)
      agentStore.updateInList(created)
      $toast.toastSuccess(t('notification.agent.created'))
      markSaved()
      router.push({ name: 'agentic.edit', params: { agentID: created.agentID } })
    } else {
      pendingPayload = { agentID: route.params.agentID, ...payload }
      const updated = await conflict.run()
      if (!updated) return
      agentStore.updateInList(updated)
      agentChatStore.updateAvailableAgent(updated)
      applyAgentData(updated)
      $toast.toastSuccess(t('notification.agent.saved'))
      savedAt.value = new Date()
    }
  } catch (err) {
    console.error(err)
    $toast.toastErrorHandler(t('notification.agent.saveFailed'))(err)
  } finally {
    saving.value = false
  }
}

// The payload handleSubmit built, kept for the conflict's overwrite.
let pendingPayload = null

// Who else has this agent open, for the topbar pill.
usePresence(
  () =>
    agent.value?.agentID && agent.value.agentID !== '0'
      ? [`corteza::system:agent/${agent.value.agentID}`]
      : [],
  { reload: loadAgent },
)

// A save carries the stamp the agent was loaded with; another person's save in
// between opens the conflict dialog instead of failing.
const conflict = useSaveConflict({
  stamp: () => agent.value?.updatedAt ?? agent.value?.createdAt,
  save: updatedAt => $SystemAPI.agentUpdate({ ...pendingPayload, updatedAt }),
  reload: loadAgent,
  inspect: async () => {
    const a = await $SystemAPI.agentRead({ agentID: route.params.agentID })
    return { updatedAt: a?.updatedAt }
  },
})

async function handleOverwrite() {
  saving.value = true
  try {
    const updated = await conflict.overwrite()
    agentStore.updateInList(updated)
    agentChatStore.updateAvailableAgent(updated)
    applyAgentData(updated)
    $toast.toastSuccess(t('notification.agent.saved'))
    savedAt.value = new Date()
  } catch (err) {
    console.error(err)
    $toast.toastErrorHandler(t('notification.agent.saveFailed'))(err)
  } finally {
    saving.value = false
  }
}

async function handleDelete() {
  try {
    await $SystemAPI.agentDelete({ agentID: route.params.agentID })
    agentStore.removeFromList(route.params.agentID)
    $toast.toastSuccess(t('notification.agent.deleted'))
    capture()
    router.push({ name: 'agentic' })
  } catch (err) {
    console.error(err)
    $toast.toastErrorHandler(t('notification.agent.deleteFailed'))(err)
  }
}

function addRule() {
  agent.value.behavior.rules.push('')
}

const agentConversations = ref([])
const loadingConversations = ref(false)

// History's filters: the period the conversations started in, who started
// them, and words in their title.
const HISTORY_FILTER_DEFAULTS = { range: 'any', startedBy: '', query: '' }
const filterConversations = ref({ ...HISTORY_FILTER_DEFAULTS })
const historyFilterMenu = ref(null)
const starters = ref([])
const historyFiltered = computed(() =>
  Object.keys(HISTORY_FILTER_DEFAULTS).some(
    k => filterConversations.value[k] !== HISTORY_FILTER_DEFAULTS[k],
  ),
)

// The period presets by their short names, as the panel is narrow; the full
// name is each one's tooltip.
const historyRangeOptions = computed(() => [
  ...RANGES.map(([value]) => ({
    value,
    label: value,
    title: t(`project.console.eventLog.ranges.${value}`),
  })),
  {
    value: 'any',
    label: t('agent.editor.history.filters.all'),
    title: t('project.console.mcpHistory.filters.allTime'),
  },
])

// "website" is the public chat's visitors; anyone else is a user ID.
const WEBSITE_STARTER = 'website'
const userStore = useUserStore()
const starterName = id =>
  id === WEBSITE_STARTER
    ? t('agent.editor.history.filters.website')
    : userDisplayName(userStore.findByID(id)) || id
const starterOptions = computed(() =>
  starters.value.map(value => ({ value, label: starterName(value) })),
)
const historyFilterLabels = computed(() => ({
  startedBy: { label: t('agent.editor.history.filters.startedBy'), value: starterName },
}))
const websiteUserID = ref('')
const isWebsiteStarter = createdBy => !!websiteUserID.value && createdBy === websiteUserID.value

// A conversation's name: its title, else its first question.
function conversationLabel(conv) {
  if (conv.title) return conv.title
  const first = (conv.messages || []).find(m => m.role === 'user' && m.content)
  return first ? String(first.content).replace(/\s+/g, ' ').trim() : '—'
}
const sortingConversations = ref({
  sortBy: 'createdAt',
  sortDesc: true,
})
const pagingConversations = ref({
  limit: 50,
  pageCursor: '',
  nextPage: '',
  prevPage: '',
  page: 1,
})

// Where the agent is put to use: the chatbots, workflows and TAQs that call it,
// and the pages that carry it. Null until loaded; an agent not yet created has
// none.
const usage = ref(null)
const usageFailed = ref(false)

// Each usage kind: its RBAC type for the chip's glyph and the editor a row
// links to.
const USAGE_KINDS = [
  {
    kind: 'chatbot',
    list: 'chatbots',
    resource: 'system:chatbot',
    id: r => r.chatbotID,
    name: r => r.name,
    to: r => ({ name: 'chatbot.edit', params: { chatbotID: r.chatbotID } }),
  },
  {
    kind: 'workflow',
    list: 'workflows',
    resource: 'automation:workflow',
    id: r => r.workflowID,
    name: r => r.name,
    to: r => ({ name: 'workflow.edit', params: { workflowID: r.workflowID } }),
  },
  {
    kind: 'taq',
    list: 'taqs',
    resource: 'automation:ng-automation',
    id: r => r.taqID,
    name: r => r.name,
    to: r => ({ name: 'taq.builder-edit', params: { id: r.taqID } }),
  },
  {
    kind: 'page',
    list: 'pages',
    resource: 'compose:page',
    id: r => r.pageID,
    name: r => r.title,
    to: r => ({ name: 'admin.pages.builder', params: { slug: r.namespaceID, pageID: r.pageID } }),
  },
]

const usageRows = computed(() => [
  ...USAGE_KINDS.flatMap(k =>
    (usage.value?.[k.list] || []).map(r => {
      const to = k.to(r)
      return {
        key: `${k.kind}-${k.id(r)}`,
        kind: k.kind,
        resource: k.resource,
        name: k.name(r) || k.id(r),
        scenarios: r.scenarios || [],
        to: router.hasRoute(to.name) ? to : null,
      }
    }),
  ),
])

async function loadUsage() {
  usage.value = null
  usageFailed.value = false
  const agentID = route.params.agentID
  if (!agentID) return
  try {
    const res = await $SystemAPI.agentUsage({ agentID })
    if (route.params.agentID === agentID) usage.value = res || {}
  } catch (e) {
    if (e?.message !== 'canceled') usageFailed.value = true
  }
}

// Watch for agentID changes (handles both initial mount and sidebar navigation)
watch(
  () => route.params.agentID,
  () => {
    // Reset editor state for the new agent
    traces.value = {}
    activeView.value = null
    agentConversations.value = []
    filterConversations.value = { ...HISTORY_FILTER_DEFAULTS }
    starters.value = []
    sortingConversations.value = { sortBy: 'createdAt', sortDesc: true }

    loadAgent()
    loadUsage()
  },
  { immediate: true },
)

// Each load is numbered, so a slower answer to an earlier filter never
// replaces the rows of a later one.
let conversationsLoad = 0

async function loadConversations() {
  if (!agent.value || !agent.value.agentID) return
  const load = ++conversationsLoad
  loadingConversations.value = true
  try {
    const res = await $SystemAPI.aiConversationList({
      agentID: agent.value.agentID,
      sort: `${sortingConversations.value.sortBy} ${sortingConversations.value.sortDesc ? 'DESC' : 'ASC'}`,
      limit: pagingConversations.value.limit,
      pageCursor: pagingConversations.value.pageCursor,
      incTotal: true,
      ...historyQuery(filterConversations.value),
    })
    if (load !== conversationsLoad) return
    agentConversations.value = res.set || []
    if (res.websiteUserID) websiteUserID.value = res.websiteUserID

    pagingConversations.value = {
      ...pagingConversations.value,
      nextPage: res.filter?.nextPage || '',
      prevPage: res.filter?.prevPage || '',
      total: res.filter?.total ?? agentConversations.value.length,
    }
  } catch (e) {
    if (load !== conversationsLoad) return
    if (e.message !== 'canceled') {
      agentConversations.value = []
      $toast.toastDanger(t('agent.editor.history.loadError'))
    }
  } finally {
    if (load === conversationsLoad) loadingConversations.value = false
  }
}

// The list parameters History's filters ask with.
function historyQuery({ range, startedBy, query }) {
  const from = rangeStart(range)
  return {
    ...(from ? { createdFrom: from.toISOString() } : {}),
    ...(startedBy ? { startedBy } : {}),
    ...(query?.trim() ? { query: query.trim() } : {}),
  }
}

let historySearchTimer = null
function setConversationFilter(changes) {
  const typed = 'query' in changes && changes.query !== filterConversations.value.query
  filterConversations.value = { ...filterConversations.value, ...changes }
  pagingConversations.value = { ...pagingConversations.value, pageCursor: '', page: 1 }
  clearTimeout(historySearchTimer)
  if (typed) historySearchTimer = setTimeout(loadConversations, 300)
  else loadConversations()
}

// Who has started the agent's conversations, for the Started by filter.
async function loadStarters() {
  if (!agent.value?.agentID) return
  try {
    const res = await $SystemAPI.aiConversationStarters({ agentID: agent.value.agentID })
    starters.value = res?.starters || []
    if (res?.websiteUserID) websiteUserID.value = res.websiteUserID
    const people = starters.value.filter(id => id !== WEBSITE_STARTER)
    if (people.length) await userStore.resolveUsers(people).catch(() => {})
  } catch {
    starters.value = []
  }
}

function onConversationsPageChange(event) {
  pagingConversations.value = {
    ...pagingConversations.value,
    ...event,
  }
  loadConversations()
}

function onConversationsSort(event) {
  sortingConversations.value = {
    sortBy: event.sortField,
    sortDesc: event.sortOrder < 0,
  }
  loadConversations()
}

watch(activeView, val => {
  if (val === 'history') {
    loadConversations()
    loadStarters()
  }
})

onMounted(() => {
  fetchAvailableTools()
})

async function fetchAvailableTools() {
  loadingTools.value = true
  toolsFailed.value = false
  try {
    const response = await $SystemAPI.mcpListTools()
    availableTools.value = Array.isArray(response) ? response : response.set || []
    toolsLoaded.value = true
  } catch (err) {
    console.error(err)
    availableTools.value = []
    toolsFailed.value = true
  } finally {
    loadingTools.value = false
  }
}

const toolDialogOpen = ref(false)

function onToolsApplied(tools) {
  agent.value.access.tools = tools
}

// The TAQs and workflows the agent can be given, each as the tool the server
// mints for it. Read from the automation lists, which hold only what the
// author may read; an agent in a project is offered that project's.
const actionCatalog = ref([])

let actionsRequest = 0

async function fetchActions(projectID) {
  const request = ++actionsRequest
  const scope = projectID && projectID !== '0' ? { projectID } : {}

  const [taqs, workflows] = await Promise.all([
    listOf(() => $AutomationAPI.ngAutomationList({ ...scope, sort: 'handle ASC' })),
    listOf(() => $AutomationAPI.workflowList({ ...scope, sort: 'handle ASC' })),
  ])

  if (request !== actionsRequest) return

  actionCatalog.value = [
    ...taqs.map(a => ({
      name: `taq_${a.automationID}`,
      kind: 'taq',
      title: a.meta?.short || a.handle || a.automationID,
      description: a.meta?.description || '',
      params: taqParams(a),
    })),
    ...workflows.map(w => ({
      name: `workflow_${w.workflowID}`,
      kind: 'workflow',
      title: w.meta?.name || w.handle || w.workflowID,
      description: w.meta?.description || '',
      params: [],
    })),
  ]
}

// A list that fails to load offers nothing rather than failing the editor.
async function listOf(call) {
  try {
    const res = await call()
    return Array.isArray(res) ? res : res?.set || []
  } catch (err) {
    console.error(err)
    return []
  }
}

watch(
  () => (agent.value ? agent.value.projectID || '0' : null),
  projectID => {
    if (projectID !== null) fetchActions(projectID)
  },
  { immediate: true },
)
</script>

<style scoped>
.resize-handle {
  width: 8px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: ew-resize;
}

.resize-handle-bar {
  width: 2px;
  height: 2rem;
  border-radius: 9999px;
  background-color: var(--p-content-border-color);
  opacity: 0.4;
  transition: opacity 150ms;
}
</style>
