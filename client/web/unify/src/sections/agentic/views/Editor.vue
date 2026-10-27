<template>
  <Teleport to="#topbar-title" defer>
    <span v-if="isCreate">{{ $t('agent.editor.titleCreate') }}</span>
    <span v-else class="font-semibold">
      {{ agent?.meta?.short || agent?.handle || $t('agent.editor.titleEdit') }}
    </span>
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
    <div class="flex-1 flex flex-row min-h-0 overflow-hidden">
      <CViewContainer width="sections" class="flex-1 flex flex-col min-h-0">
        <CEditorSections
          v-model:view="activeView"
          fill
          :aside="showChat ? chatWidth + 8 : 0"
          :views="views"
        >
          <template #toolbar>
            <CEditorToolbar
              :create-to="!isCreate && canCreate ? { name: 'agentic.create' } : null"
              :create-label="$t('agent.list.create')"
            >
              <template #start>
                <CFormGroup
                  name="name"
                  input-id="name"
                  class="flex-1 min-w-64 max-w-md"
                  data-testid="agent-name"
                >
                  <InputText
                    id="name"
                    name="name"
                    v-model="agent.meta.short"
                    :aria-label="$t('agent.editor.name.label')"
                    :placeholder="$t('agent.editor.name.placeholder')"
                    :disabled="!canEditDefinition"
                    fluid
                  />
                </CFormGroup>
                <label
                  class="flex items-center gap-2"
                  v-tooltip.bottom="$t('agent.editor.status.help')"
                  data-testid="agent-status"
                >
                  <ToggleSwitch
                    input-id="status"
                    :model-value="agent.status === 'active'"
                    :aria-label="$t('agent.editor.status.label')"
                    :disabled="!canEdit"
                    @update:model-value="on => (agent.status = on ? 'active' : 'inactive')"
                  />
                  <CPill :tone="agent.status === 'active' ? 'green' : 'neutral'">
                    {{
                      agent.status === 'active'
                        ? $t('agent.list.status.active')
                        : $t('agent.list.status.inactive')
                    }}
                  </CPill>
                </label>
              </template>
              <CPermissionsButton
                v-if="!isCreate && agent.canGrant"
                v-tooltip.bottom="$t('general.label.permissions')"
                :resource="`corteza::system:agent/${agent.agentID}`"
                :title="agent.meta?.short || agent.handle || agent.agentID"
                :target="agent.meta?.short || agent.handle || agent.agentID"
              />
            </CEditorToolbar>
          </template>

          <CEditorSection
            id="instructions"
            icon="pi pi-align-left"
            :group="$t('agent.editor.groups.build')"
            :title="$t('agent.editor.panels.instructions')"
            :description="$t('agent.editor.panels.instructionsDescription')"
          >
            <div class="grid grid-cols-1 gap-4">
              <CFormGroup
                :label="$t('agent.editor.description.label')"
                :description="$t('agent.editor.description.help')"
                input-id="description"
              >
                <Textarea
                  id="description"
                  v-model="agent.meta.description"
                  rows="3"
                  autoResize
                  :disabled="!canEditDefinition"
                />
              </CFormGroup>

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
                    :disabled="!canEditDefinition"
                    @click="addRule"
                  />
                </template>
                <CFormList
                  v-model="agent.behavior.rules"
                  :empty-message="$t('agent.editor.rules.empty')"
                  :disabled="!canEditDefinition"
                >
                  <template #row="{ index }">
                    <InputText
                      v-model="agent.behavior.rules[index]"
                      size="small"
                      class="w-full"
                      :placeholder="$t('agent.editor.rules.placeholder')"
                      :disabled="!canEditDefinition"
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
                <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
                  <CInputToggleCard
                    v-for="rule in platformRules"
                    :key="rule.key"
                    :model-value="rule.on"
                    :label="$t(`agent.editor.platformRules.${rule.key}.label`)"
                    :description="$t(`agent.editor.platformRules.${rule.key}.help`)"
                    :disabled="!canEditDefinition"
                    :data-testid="`platform-rule-${rule.key}`"
                    @update:model-value="on => setPlatformRule(rule.key, on)"
                  />
                </div>
              </CFormGroup>

              <Divider class="my-2" />

              <CFormSection :columns="2">
                <CFormGroup
                  :label="$t('agent.editor.handle.label')"
                  :description="$t('agent.editor.handle.help')"
                  input-id="handle"
                >
                  <InputText id="handle" v-model="agent.handle" :disabled="!canEditDefinition" />
                </CFormGroup>
                <CFormGroup
                  :label="$t('agent.editor.labels.label')"
                  :description="$t('agent.editor.labels.help')"
                >
                  <CInputLabel
                    v-model="agent.labels"
                    :placeholder="$t('agent.editor.labels.placeholder')"
                    :create-label="$t('agent.editor.labels.createNew')"
                    :create-dialog-label="$t('agent.editor.labels.dialogCreate')"
                    :name-label="$t('agent.editor.labels.name')"
                    :save-btn-label="$t('general.label.save')"
                    :cancel-btn-label="$t('general.label.cancel')"
                    :disabled="!canEditDefinition"
                  />
                </CFormGroup>
              </CFormSection>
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
                  :disabled="!canEditDefinition"
                />
              </CFormGroup>
            </div>
          </CEditorSection>
          <!-- Four statements about what this agent may reach, all of
                       them stored under access: the namespace it is confined
                       to, the tools it holds, and the two kinds of automation
                       it may set off. The namespace leads because it bounds the
                       three below it. -->
          <CEditorSection
            id="access"
            icon="pi pi-shield"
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
                      <th class="border-b border-surface pl-4" />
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
                      <th scope="row" class="py-2 pl-4 pr-2 text-left font-normal text-color">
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
                        class="border-t border-surface pb-4 pl-4 pr-2 pt-3 text-left font-medium"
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

              <Divider class="my-4" />

              <!-- TAQs -->
              <CFormGroup
                :label="$t('agent.editor.taqs.label')"
                :description="$t('agent.editor.taqs.help')"
              />

              <div class="max-w-lg">
                <CInputTAQ
                  v-model="taqPickerSelection"
                  :placeholder="$t('agent.editor.taqs.selectPlaceholder')"
                  @update:model-value="onTaqPickerSelect"
                  :disabled="!canEditDefinition"
                />
              </div>

              <CFormItemList
                v-if="agent.access.taqs?.length"
                :items="agent.access.taqs"
                item-key="id"
                @remove="(_, idx) => removeTaq(idx)"
                :disabled="!canEditDefinition"
              >
                <template #default="{ item, index }">
                  <span class="font-medium text-color text-sm truncate block">
                    {{ loadedTaqNames[item.id] || $t('general.label.loading') }}
                  </span>
                  <InputText
                    v-model="agent.access.taqs[index].description"
                    class="w-full mt-1"
                    size="small"
                    :placeholder="$t('agent.editor.taqs.descriptionPlaceholder')"
                    :disabled="!canEditDefinition"
                  />
                </template>
              </CFormItemList>

              <Divider class="my-4" />

              <!-- Workflows -->
              <CFormGroup
                :label="$t('agent.editor.workflows.label')"
                :description="$t('agent.editor.workflows.help')"
              />

              <div class="max-w-lg">
                <CInputWorkflow
                  v-model="workflowPickerSelection"
                  :placeholder="$t('agent.editor.workflows.selectPlaceholder')"
                  @update:model-value="onWorkflowPickerSelect"
                  :disabled="!canEditDefinition"
                />
              </div>

              <CFormItemList
                v-if="agent.access.workflows?.length"
                :items="agent.access.workflows"
                item-key="id"
                @remove="(_, idx) => removeWorkflow(idx)"
                :disabled="!canEditDefinition"
              >
                <template #default="{ item, index }">
                  <span class="font-medium text-color text-sm truncate block">
                    {{ loadedWorkflowNames[item.id] || $t('general.label.loading') }}
                  </span>
                  <InputText
                    v-model="agent.access.workflows[index].description"
                    class="w-full mt-1"
                    size="small"
                    :placeholder="$t('agent.editor.workflows.descriptionPlaceholder')"
                    :disabled="!canEditDefinition"
                  />
                </template>
              </CFormItemList>
            </div>
          </CEditorSection>

          <CEditorSection
            id="execution"
            resource="system:llm-provider"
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
                  resolve-sole
                  @update:model-value="revalidateField('llmProvider')"
                  @resolved="onProviderResolved"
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
                      <i class="pi pi-plus text-xs mr-1" />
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
                  :llmProviderID="effectiveProviderID"
                  @update:model-value="revalidateField('llmModel')"
                  :disabled="!canEdit"
                />
              </CFormGroup>
              <CFormGroup
                :label="$t('agent.editor.effort.label')"
                :description="$t('agent.editor.effort.help')"
                input-id="effort"
              >
                <Select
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
                      :disabled="!canEditDefinition"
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
                      :disabled="!canEditDefinition"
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
                      :disabled="!canEditDefinition"
                      fluid
                    />
                  </CFormGroup>
                  <CFormGroup
                    :label="$t('agent.editor.timeout.label')"
                    :description="$t('agent.editor.timeout.help')"
                    input-id="timeout"
                  >
                    <InputText
                      id="timeout"
                      v-model="agent.execution.limits.timeout"
                      placeholder="30s"
                      :disabled="!canEditDefinition"
                      fluid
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
            <CNotice tone="info" class="!my-0" data-testid="safety-pending">
              {{ $t('agent.editor.safety.pending') }}
            </CNotice>
          </CEditorSection>

          <CEditorSection
            id="deployment"
            icon="pi pi-send"
            :group="$t('agent.editor.groups.run')"
            :title="$t('agent.editor.panels.deployment')"
            :description="$t('agent.editor.panels.deploymentDescription')"
          >
            <div class="flex flex-col gap-4">
              <CFormGroup
                :label="$t('agent.editor.sidebarRoles.label')"
                :description="$t('agent.editor.sidebarRoles.help')"
                input-id="sidebarRoles"
              >
                <CInputRole
                  id="sidebarRoles"
                  v-model="agent.meta.sidebarRoles"
                  :multiple="true"
                  :disabled="!canEdit"
                />
              </CFormGroup>

              <CFormGroup
                v-if="!isCreate"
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

                <span v-else-if="!usage" class="text-sm text-muted-color">
                  {{ $t('general.label.loading') }}
                </span>

                <div
                  v-else-if="!usageRows.length"
                  class="max-w-lg rounded-border border border-surface bg-emphasis p-3 text-sm text-muted-color"
                  data-testid="usage-empty"
                >
                  {{ $t('agent.editor.deployment.empty') }}
                </div>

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
                      <RouterLink
                        v-if="row.to"
                        :to="row.to"
                        class="text-primary hover:underline whitespace-normal break-words"
                      >
                        {{ row.name }}
                      </RouterLink>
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
            <div
              class="flex-1 min-h-0 flex flex-col bg-surface border border-surface rounded-xl overflow-hidden"
            >
              <AiTrace
                :key="'trace-' + activeConvIndex"
                :agent="agent"
                :conversation="activeConversation"
              />
            </div>
          </template>

          <template #view-history>
            <div class="flex-1 min-h-0 overflow-auto">
              <CResourceList
                :items="agentConversations"
                :fields="historyTableFields"
                :loading="loadingConversations"
                primary-key="aiConversationID"
                :pagination="pagingConversations"
                :sorting="sortingConversations"
                :filter="filterConversations"
                hide-search
                clickable
                :translations="{
                  showingPagination: 'general.resourceList.pagination.showing',
                  singlePluralPagination: 'general.resourceList.pagination.single',
                  prevPagination: $t('general.resourceList.pagination.prev'),
                  nextPagination: $t('general.resourceList.pagination.next'),
                  recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
                  resourceSingle: $t('general.label.conversation.single'),
                  resourcePlural: $t('general.label.conversation.plural'),
                }"
                @row-click="openHistoryChat($event)"
                @page-change="onConversationsPageChange"
                @sort="onConversationsSort"
                class="w-full border border-surface rounded-xl"
              >
                <template #empty>
                  {{ $t('agent.editor.history.empty') }}
                </template>
                <template #body-snippet="{ data }">
                  <span class="text-color truncate block max-w-[250px] xl:max-w-[400px]">
                    {{ getWarningSnippet(data.messages) }}
                  </span>
                </template>
                <template #body-createdAt="{ data }">
                  {{ data.createdAt ? new Date(data.createdAt).toLocaleString() : '' }}
                </template>
              </CResourceList>
            </div>
          </template>
        </CEditorSections>
      </CViewContainer>

      <!-- Resize handle -->
      <div v-if="showChat" class="resize-handle group" @mousedown="startChatResize">
        <div class="resize-handle-bar group-hover:opacity-100" />
      </div>

      <!-- Right: permanent chatbox -->
      <div
        v-if="showChat"
        class="shrink-0 flex flex-col p-4 pl-0 overflow-hidden"
        :style="{ width: chatWidth + 'px' }"
      >
        <Card
          :pt="{
            body: { class: 'p-0 h-full flex flex-col' },
            content: { class: 'p-0 h-full flex flex-col min-h-0' },
          }"
          class="flex-1 min-h-0 overflow-hidden"
        >
          <template #content>
            <div
              v-if="isCreate"
              class="flex items-center justify-center h-full p-6 text-muted-color text-sm text-center"
            >
              {{ $t('agent.editor.split.chatPlaceholder') }}
            </div>
            <AiChat
              v-else
              :key="activeConvIndex"
              :agent="agent"
              :conversation="activeConversation"
              :isCreate="isCreate"
              :showTrace="false"
            >
              <template #header>
                <CConversationTabs
                  :tabs="conversations"
                  :active-index="activeConvIndex"
                  guard-close-when-last
                  @update:active-index="idx => (activeConvIndex = idx)"
                  @close="closeConversation"
                >
                  <template #actions>
                    <Button
                      icon="pi pi-plus"
                      severity="secondary"
                      variant="text"
                      rounded
                      size="small"
                      class="!w-7 !h-7"
                      :disabled="isCreate"
                      @click="addConversation"
                    />
                  </template>
                </CConversationTabs>
              </template>
            </AiChat>
          </template>
        </Card>
      </div>
    </div>

    <!-- Tool Configuration Dialog -->

    <CNotice v-if="!canEdit" tone="attention">
      {{ $t('general.editor.readOnly') }}
    </CNotice>

    <CNotice v-if="canEdit && isSystem" tone="info">
      {{ $t('agent.editor.builtIn') }}
    </CNotice>

    <CEditorActions :back-to="true" @back="goBack({ name: 'agentic' })">
      <CInputDelete
        v-if="!isCreate && agent.canDeleteAgent && !isSystem"
        :label="$t('general.label.delete')"
        :message="$t('agent.list.delete')"
        :header="agent?.meta?.short || agent?.handle || $t('general.label.delete')"
        @confirm="handleDelete"
      />
      <Button
        v-if="canEdit"
        type="button"
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
        @click="submitForm"
      />
    </CEditorActions>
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
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import { useAgentStore, useAgentScreen, useRBACStore } from '@planetcrust/human-vue'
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
import AiChat from '../components/AiChat.vue'
import AiTrace from '../components/AiTrace.vue'
import AgentToolDialog from '../components/AgentToolDialog.vue'
import TokenLimitInput from '../components/TokenLimitInput.vue'
import { BUDGET_PRESETS, OUTPUT_TOKEN_PRESETS } from '../tokenLimits'
import { useEditorSplit } from '../composables/useEditorSplit'
import {
  MODE_COLOURS,
  MODE_ICONS,
  RISK_COLOURS,
  RISK_ICONS,
  RISK_MODES,
  SUMMARY_COLUMNS,
  confineTo,
  splitGrants,
  summaryOf,
} from '../toolAccess'

const {
  CInputLLM,
  CInputModel,
  CInputDelete,
  CInputKnowledgeBase,
  CInputToggleCard,
  CInputRole,
  CInputTAQ,
  CInputWorkflow,
  CNotice,
  CResourceList,
  CInputNamespace,
  CInputLabel,
  CConversationTabs,
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CLoadingState,
  CPill,
  CTypeChip,
  CViewContainer,
  CSaveConflictDialog,
} = components

const route = useRoute()
const rbac = useRBACStore()
const canCreate = computed(() => rbac.can('system/', 'agent.create'))
const router = useRouter()
const canCreateProvider = computed(() => rbac.can('system/', 'llm-provider.create'))
const newProviderHref = computed(() => router.resolve({ name: 'system.llmProviders.create' }).href)
// How many providers the provider field can offer; null until it has asked.
const providerCount = ref(null)
const goBack = useHistoryBack()
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const $AutomationAPI = inject('$AutomationAPI')
const agentStore = useAgentStore()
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
const { capture, markSaved } = useDraftGuard({
  draft: agent,
  busy: () => saving.value,
})
// The open rail view; null shows the config sections
const activeView = ref(null)
const views = computed(() => [
  { id: 'exec', title: t('agent.editor.tabs.exec'), icon: 'pi pi-bolt' },
  ...(isCreate.value
    ? []
    : [{ id: 'history', title: t('agent.editor.tabs.history'), icon: 'pi pi-history' }]),
])
const formRef = ref(null)

function submitForm() {
  formRef.value?.submit?.()
}

const { chatWidth, showChat, startChatResize } = useEditorSplit()

// Conversation tabs
let convCounter = 1
const conversations = ref([
  { label: `Chat 1`, messages: [], conversationID: null, traceHistory: [], systemPrompt: '' },
])
const activeConvIndex = ref(0)
const activeConversation = computed(() => conversations.value[activeConvIndex.value])

watch(
  () => activeConversation.value?.traceHistory?.length || 0,
  (len, prev) => {
    if (len > 0 && (prev || 0) === 0) activeView.value = 'exec'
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
  {
    key: 'snippet',
    header: t('agent.editor.history.columns.snippet') || 'First Message',
    style: 'width: 60%',
  },
  { key: 'createdAt', header: t('agent.editor.history.columns.createdAt') },
])

function getWarningSnippet(messages) {
  if (!messages || messages.length === 0) return '—'
  const firstUserMsg = messages.find(m => m.role === 'user')
  const content = firstUserMsg ? firstUserMsg.content : messages[0].content || '—'
  return content.replace(/\n/g, ' ').substring(0, 80) + (content.length > 80 ? '...' : '')
}

async function openHistoryChat(event) {
  const rowData = event.data || event
  if (!rowData.aiConversationID) return

  try {
    const res = await $SystemAPI.aiConversationRead({ aiConversationID: rowData.aiConversationID })
    const messages = res?.messages || rowData.messages || []
    const convID = res?.aiConversationID || rowData.aiConversationID
    const existingIdx = conversations.value.findIndex(
      c => (c.conversationID || c.aiConversationID) === convID,
    )
    if (existingIdx >= 0) {
      activeConvIndex.value = existingIdx
      return
    }
    const snippet = getWarningSnippet(messages).slice(0, 24)
    conversations.value.push({
      label: snippet || 'History',
      messages,
      conversationID: convID,
      aiConversationID: convID,
      traceHistory: res?.traceHistory || [],
      // The prompt the stored conversation last ran with.
      systemPrompt: res?.systemPrompt || '',
    })
    activeConvIndex.value = conversations.value.length - 1
  } catch (e) {
    if (e.message !== 'canceled') {
      $toast.toastDanger(t('agent.editor.history.loadError'))
    }
  }
}

// The rules Human adds to every agent's prompt. A rule the agent stores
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

const availableTools = ref([])
const loadingTools = ref(false)
const toolsLoaded = ref(false)
const toolsFailed = ref(false)

// What the agent can actually do, read the way the runtime will read it.
// Access is deny-by-default, so a total of zero is an agent that refuses every
// question rather than one that is merely unconfigured.
const toolSummary = computed(() => {
  const { named, families } = splitGrants(agent.value?.access?.tools || [])

  return summaryOf(availableTools.value, named, families, key =>
    t(`agent.editor.tools.dialog.domain.${key}`),
  )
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
  capture()
}

const initialValues = computed(() => ({
  name: agent.value?.meta?.short || '',
  systemPrompt: agent.value?.behavior?.systemPrompt || '',
}))

// The provider the agent will actually run on: the one it names, or — when it
// names none and the instance has exactly one — that one. Held apart from the
// agent so standing in for a choice never writes to the resource or marks the
// form edited; the server resolves the same way when the field is left empty.
const resolvedProviderID = ref('')

const effectiveProviderID = computed(() => {
  const named = agent.value?.execution?.model?.llmProviderID
  if (named && named !== '0') return named
  return resolvedProviderID.value
})

function onProviderResolved(llmProviderID) {
  resolvedProviderID.value = llmProviderID || ''
}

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
  if (isSystem.value) return { errors }
  const { model } = agent.value?.execution?.model || {}
  if (!effectiveProviderID.value) {
    errors.llmProvider = [{ message: t('agent.editor.provider.required') }]
  }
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
      applyAgentData(updated)
      $toast.toastSuccess(t('notification.agent.saved'))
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
    applyAgentData(updated)
    $toast.toastSuccess(t('notification.agent.saved'))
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

function addConversation() {
  convCounter++
  conversations.value.push({
    label: `Chat ${convCounter}`,
    messages: [],
    conversationID: null,
    traceHistory: [],
    systemPrompt: '',
  })
  activeConvIndex.value = conversations.value.length - 1
}

function closeConversation(idx) {
  conversations.value.splice(idx, 1)
  if (activeConvIndex.value >= conversations.value.length) {
    activeConvIndex.value = conversations.value.length - 1
  }
}

function addRule() {
  agent.value.behavior.rules.push('')
}

const agentConversations = ref([])
const loadingConversations = ref(false)

const filterConversations = ref({})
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

// Where the agent is put in front of people: the roles that see it in their
// sidebar, the chatbots, workflows and TAQs that call it, and the pages that
// carry it. Null until loaded; an agent not yet created has none.
const usage = ref(null)
const usageFailed = ref(false)

// Each usage kind: its RBAC type for the chip's glyph and the editor a row
// links to.
const USAGE_KINDS = [
  {
    kind: 'sidebar',
    list: 'sidebarRoles',
    resource: 'system:role',
    id: r => r.roleID,
    name: r => r.name,
    to: r => ({ name: 'system.roles.edit', params: { roleID: r.roleID } }),
  },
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

const usageRows = computed(() =>
  USAGE_KINDS.flatMap(k =>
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
)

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
    convCounter = 1
    conversations.value = [
      { label: `Chat 1`, messages: [], conversationID: null, traceHistory: [], systemPrompt: '' },
    ]
    activeConvIndex.value = 0
    activeView.value = null
    agentConversations.value = []
    filterConversations.value = {}
    sortingConversations.value = { sortBy: 'createdAt', sortDesc: true }

    loadAgent()
    loadUsage()
  },
  { immediate: true },
)

async function loadConversations() {
  if (!agent.value || !agent.value.agentID) return
  loadingConversations.value = true
  try {
    const res = await $SystemAPI.aiConversationList({
      agentID: agent.value.agentID,
      sort: `${sortingConversations.value.sortBy} ${sortingConversations.value.sortDesc ? 'DESC' : 'ASC'}`,
      limit: pagingConversations.value.limit,
      pageCursor: pagingConversations.value.pageCursor,
    })
    agentConversations.value = res.set || []

    pagingConversations.value = {
      ...pagingConversations.value,
      nextPage: res.filter?.nextPage || '',
      prevPage: res.filter?.prevPage || '',
    }
  } catch (e) {
    if (e.message !== 'canceled') {
      agentConversations.value = []
      $toast.toastDanger(t('agent.editor.history.loadError'))
    }
  } finally {
    loadingConversations.value = false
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

const loadedTaqNames = ref({})
const loadingTaqNames = ref({})

async function resolveTaqName(id) {
  if (!id || loadedTaqNames.value[id] || loadingTaqNames.value[id]) return
  loadingTaqNames.value[id] = true
  try {
    const res = await $AutomationAPI.ngAutomationRead({ automationID: id })
    loadedTaqNames.value[id] = res.meta?.short || res.handle || res.automationID
  } catch {
    loadedTaqNames.value[id] = 'Unknown TAQ'
  }
}

watch(
  () => agent.value?.access?.taqs,
  taqs => {
    if (!taqs) return
    taqs.forEach(t => resolveTaqName(t.id))
  },
  { deep: true, immediate: true },
)

const loadedWorkflowNames = ref({})
const loadingWorkflowNames = ref({})

async function resolveWorkflowName(id) {
  if (!id || loadedWorkflowNames.value[id] || loadingWorkflowNames.value[id]) return
  loadingWorkflowNames.value[id] = true
  try {
    const res = await $AutomationAPI.workflowRead({ workflowID: id })
    loadedWorkflowNames.value[id] = res.meta?.name || res.handle || res.workflowID
  } catch {
    loadedWorkflowNames.value[id] = 'Unknown Workflow'
  }
}

watch(
  () => agent.value?.access?.workflows,
  workflows => {
    if (!workflows) return
    workflows.forEach(w => resolveWorkflowName(w.id))
  },
  { deep: true, immediate: true },
)

const taqPickerSelection = ref(null)
const workflowPickerSelection = ref(null)

function onTaqPickerSelect(id) {
  if (!id) return
  if (!agent.value.access.taqs) {
    agent.value.access.taqs = []
  }
  if (!agent.value.access.taqs.some(t => t.id === id)) {
    agent.value.access.taqs.push({ id, description: '' })
  }
  nextTick(() => {
    taqPickerSelection.value = null
  })
}

function removeTaq(idx) {
  agent.value.access.taqs.splice(idx, 1)
}

function onWorkflowPickerSelect(id) {
  if (!id) return
  if (!agent.value.access.workflows) {
    agent.value.access.workflows = []
  }
  if (!agent.value.access.workflows.some(w => w.id === id)) {
    agent.value.access.workflows.push({ id, description: '' })
  }
  nextTick(() => {
    workflowPickerSelection.value = null
  })
}

function removeWorkflow(idx) {
  agent.value.access.workflows.splice(idx, 1)
}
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
