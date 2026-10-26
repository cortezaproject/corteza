<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ pageTitle }}</span>
  </Teleport>

  <Teleport to="#topbar-tools" defer>
    <ButtonGroup v-if="isEdit" class="gap-1">
      <Button
        v-if="page?.isRecordPage"
        :label="$t('page.moduleEdit')"
        :icon="resourceKind('compose:module').icon"
        size="small"
        @click="goToModuleEdit"
      />
      <Button
        :label="$t('page.edit.pageBuilder')"
        icon="pi pi-wrench"
        size="small"
        @click="goToBuilder"
      />
      <Button
        :label="$t('page.edit.viewPage')"
        icon="pi pi-eye"
        size="small"
        @click="goToViewPage"
      />
      <PageTranslator
        ref="pageTranslator"
        v-if="page && namespace"
        :page="page"
        :namespace="namespace"
        :layouts="layouts.filter(l => l.pageLayoutID !== '0')"
        @update:page="page = $event"
        @update:layouts="layouts = $event"
      />
    </ButtonGroup>
  </Teleport>

  <!-- Loading -->
  <div v-if="loading" class="flex items-center justify-center h-full">
    <ProgressSpinner />
  </div>

  <!-- Form -->
  <Form
    v-else-if="page"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer width="sections" class="flex-1 min-h-0">
      <CEditorSections fill>
        <template v-if="isEdit && (namespace?.canCreatePage || page?.canGrant)" #toolbar>
          <CEditorToolbar
            :create-to="namespace?.canCreatePage ? { name: 'admin.pages.create' } : null"
            :create-label="$t('page.createLabel')"
          >
            <CPermissionsButton
              v-if="page?.canGrant"
              :resource="`corteza::compose:page/${page.namespaceID}/${page.pageID}`"
              :title="page.title || page.handle || page.pageID"
              :target="page.title || page.handle || page.pageID"
              v-tooltip.bottom="$t('general.label.permissions')"
              severity="secondary"
              size="small"
            />
          </CEditorToolbar>
        </template>

        <CEditorSection
          id="general"
          icon="pi pi-file"
          :title="$t('general.label.general')"
          :description="$t('page.edit.generalDescription')"
        >
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
            <CFormGroup name="title" :label="$t('page.label.title')" required>
              <InputText id="title" name="title" v-model="page.title" />
            </CFormGroup>

            <CFormGroup name="handle" :label="$t('page.label.handle')">
              <InputText id="handle" name="handle" v-model="page.handle" />
            </CFormGroup>
          </div>

          <CFormGroup :label="$t('page.label.description')" input-id="description" class="mb-6">
            <Textarea id="description" v-model="page.description" rows="4" auto-resize />
          </CFormGroup>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6" data-test-id="page-icon-preset">
            <CInputIconColor
              :icon="preset.icon"
              :color="preset.hue"
              :icons="PAGE_ICONS"
              :icon-label="$t('page.icon.preset')"
              :color-label="$t('page.icon.color')"
              allow-none-icon
              :none-icon-label="$t('page.icon.noIcon')"
              :none-color-label="$t('page.icon.noColor')"
              :color-disabled="!preset.icon"
              :color-disabled-hint="$t('page.icon.colorNeedsPreset')"
              icon-test-id="page-icon"
              color-test-id="page-icon-color"
              @update:icon="setPreset({ icon: $event })"
              @update:color="setPreset({ hue: $event })"
            />
          </div>

          <!-- Custom image + Other Options -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
            <CFormGroup :label="$t('page.icon.custom')">
              <template #actions>
                <Button
                  v-tooltip.top="$t('page.icon.configure')"
                  icon="pi pi-pencil"
                  text
                  severity="secondary"
                  size="small"
                  :aria-label="$t('page.icon.configure')"
                  data-test-id="page-icon-custom"
                  @click="openIconModal"
                />
              </template>

              <div class="inline-flex">
                <img v-if="pageIconSrc" :src="pageIconSrc" class="h-10 w-auto" />
                <span v-else class="text-muted-color">
                  {{ $t('page.icon.noImage') }}
                </span>
              </div>
            </CFormGroup>

            <!-- Other Options -->
            <CFormGroup>
              <CInputToggleCard
                v-model="page.visible"
                :label="$t('page.edit.visible')"
                :description="$t('page.edit.visibleDescription')"
              />

              <CInputToggleCard
                v-model="showSubPages"
                :label="$t('page.showSubPages')"
                :description="$t('page.showSubPagesDescription')"
              />

              <CInputToggleCard
                v-if="isRecordPage"
                v-model="notificationsEnabled"
                :label="$t('page.edit.notifications.enabled')"
                :description="$t('page.edit.notifications.description')"
              />
            </CFormGroup>
          </div>
        </CEditorSection>

        <CEditorSection
          v-if="isEdit"
          id="layouts"
          resource="compose:page-layout"
          :title="$t('page.page-layout.layouts')"
          :description="$t('page.page-layout.layoutsDescription')"
        >
          <CFormGroup :label="$t('page.page-layout.layouts')">
            <template #actions>
              <Button
                :label="$t('general.label.add')"
                icon="pi pi-plus"
                severity="secondary"
                size="small"
                @click="addLayout"
              />
            </template>

            <CFormList
              v-model="layouts"
              hide-remove
              draggable
              fit-width
              :empty-message="$t('page.page-layout.layoutsEmpty')"
              :columns="[
                {
                  label: $t('page.page-layout.title'),
                  width: 'minmax(180px, 1fr)',
                  tooltip: $t('page.page-layout.tooltip.title'),
                },
                {
                  label: $t('page.page-layout.condition.label'),
                  width: 'minmax(190px, 1.1fr)',
                  tooltip: $t('page.page-layout.tooltip.condition'),
                },
                {
                  label: $t('page.page-layout.roles.label'),
                  width: 'minmax(170px, 1fr)',
                  tooltip: $t('page.page-layout.tooltip.roles'),
                },
                { width: '7rem' },
              ]"
            >
              <template #row="{ item, index }">
                <div data-layout-title class="flex flex-col gap-1 min-w-0">
                  <!-- With useTitle on this string is the page's own title, read as
                     a `${}` template — so it is authored the way the config
                     dialog authors it. focusin, not a component event: the hint
                     under the list inserts into whichever row was last edited,
                     and CodeMirror has no focus event of its own. The translator
                     addon sits here because `meta.title` is what it translates. -->
                  <InputGroup @focusin="onLayoutTitleFocus(item, index)">
                    <CInputExpression
                      v-if="item.config?.useTitle"
                      :ref="el => (layoutRowInputs[index] = el)"
                      v-model="item.meta.title"
                      dialect="interpolation"
                      :scope="scope"
                      :min-lines="1"
                      size="small"
                      :invalid="
                        validationTriggered && (!item.meta?.title || !item.meta.title.trim())
                      "
                      @update:model-value="item._updated = true"
                    />
                    <InputText
                      v-else
                      v-model="item.meta.title"
                      class="w-full"
                      size="small"
                      :invalid="
                        validationTriggered && (!item.meta?.title || !item.meta.title.trim())
                      "
                      @input="item._updated = true"
                    />
                    <InputGroupAddon
                      v-if="showTranslatorButton && item.pageLayoutID && item.pageLayoutID !== NoID"
                    >
                      <Button
                        v-tooltip.top="$t('page.page-layout.tooltip.translate')"
                        icon="pi pi-language"
                        severity="secondary"
                        size="small"
                        class="w-full border-none"
                        @click="openLayoutTranslation(item)"
                      />
                    </InputGroupAddon>
                  </InputGroup>
                  <Message
                    v-if="validationTriggered && (!item.meta?.title || !item.meta.title.trim())"
                    severity="error"
                    size="small"
                    variant="simple"
                  >
                    {{ $t('general.label.required') }}
                  </Message>
                </div>

                <!-- Layouts are matched in weight order and the first whose
                   condition and roles both pass is the one shown. Both halves of
                   that rule are edited here and in the config dialog, the way the
                   title is; empty means the half imposes nothing. The handle is
                   the dialog's alone. -->
                <InputGroup data-layout-condition class="min-w-0">
                  <!-- The addon has no small variant of its own, and at its normal
                     size it is what sets the group's height — 40px beside a
                     33.25px field. -->
                  <InputGroupAddon class="px-2 py-0 text-sm">ƒ</InputGroupAddon>
                  <CInputExpression
                    v-model="item.config.visibility.expression"
                    dialect="expr"
                    :scope="exprScope"
                    :min-lines="1"
                    size="small"
                    :placeholder="$t('page.page-layout.condition.listPlaceholder')"
                    @update:model-value="item._updated = true"
                  />
                </InputGroup>

                <CInputRole
                  v-model="item.config.visibility.roles"
                  :placeholder="$t('page.page-layout.roles.listPlaceholder')"
                  multiple
                  size="small"
                  data-layout-roles
                  class="min-w-0"
                  @update:model-value="item._updated = true"
                />

                <div data-layout-actions class="flex items-center justify-end gap-1">
                  <Button
                    v-tooltip.top="$t('page.page-layout.tooltip.configure')"
                    icon="pi pi-cog"
                    severity="secondary"
                    text
                    size="small"
                    @click="openLayoutConfig(item)"
                  />
                  <Button
                    v-tooltip.top="$t('page.page-layout.tooltip.builder')"
                    icon="pi pi-wrench"
                    severity="secondary"
                    text
                    size="small"
                    :disabled="item.pageLayoutID === NoID"
                    @click="goToLayoutBuilder(item)"
                  />
                  <Button
                    icon="pi pi-trash"
                    severity="danger"
                    text
                    size="small"
                    @click="removeLayout(index)"
                  />
                </div>
              </template>
            </CFormList>
          </CFormGroup>

          <CExpressionHint
            v-if="anyLayoutUsesTitle"
            :scope="scope"
            @insert="layoutRowInputs[activeLayoutRow]?.insert($event)"
          />
        </CEditorSection>
      </CEditorSections>
    </CViewContainer>

    <CSaveConflictDialog
      :visible="conflict.open.value"
      :subject="$t('general.editor.conflict.subject.page')"
      :conflict="conflict.conflict.value"
      :busy="conflict.busy.value"
      @keep="conflict.keepEditing()"
      @overwrite="handleOverwrite"
      @reload="conflict.reload()"
    />

    <CEditorActions :back-to="{ name: 'admin.pages' }">
      <!-- Delete with strategy for pages with children -->
      <template v-if="isEdit && page.canDeletePage">
        <template v-if="hasChildren">
          <Button
            :label="$t('general.label.delete')"
            icon="pi pi-trash"
            severity="danger"
            size="small"
            @click="toggleDeleteMenu"
          />
          <TieredMenu ref="deleteMenu" :model="deleteMenuItems" popup />
        </template>

        <CInputDelete
          v-else
          :label="$t('general.label.delete')"
          :message="$t('page.edit.deleteConfirm')"
          :header="page.title"
          :disabled="deleting"
          @confirm="handleDelete('abort')"
        />
      </template>

      <Button
        v-if="isEdit && !isRecordPage"
        :label="$t('general.label.saveAsCopy')"
        icon="pi pi-copy"
        severity="secondary"
        :loading="cloning"
        :disabled="!canSave"
        @click="handleClone"
      />

      <Button
        type="submit"
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
        :disabled="!canSave"
      />
    </CEditorActions>
  </Form>

  <!-- Layout Configuration Dialog -->
  <Dialog
    v-model:visible="layoutConfigVisible"
    :header="layoutConfigTitle"
    modal
    :style="{ width: '50vw' }"
    :breakpoints="{ '768px': '90vw' }"
    :closable="true"
    @hide="onLayoutConfigClose"
  >
    <template v-if="configLayout">
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-4">
        <CFormGroup :label="$t('page.page-layout.title')" required>
          <template v-if="configLayout.config.useTitle">
            <CInputExpression
              ref="layoutTitleInput"
              v-model="configLayout.meta.title"
              dialect="interpolation"
              :scope="scope"
              :placeholder="$t('page.page-layout.titleExpressionPlaceholder')"
            />
            <CExpressionHint :scope="scope" @insert="layoutTitleInput?.insert($event)" />
          </template>
          <InputText v-else v-model="configLayout.meta.title" />
        </CFormGroup>
        <CFormGroup
          :label="$t('page.page-layout.handle')"
          :description="$t('page.page-layout.handleDescription')"
        >
          <InputText v-model="configLayout.handle" />
        </CFormGroup>
      </div>

      <CFormGroup
        :label="$t('page.label.description')"
        :description="$t('page.page-layout.descriptionHint')"
        class="mb-4"
      >
        <Textarea v-model="configLayout.meta.description" rows="2" auto-resize />
      </CFormGroup>

      <CInputToggleCard
        v-model="configLayout.config.useTitle"
        :label="$t('page.page-layout.useTitle')"
        :description="$t('page.page-layout.useTitleDescription')"
        class="mb-4"
      />

      <Divider />

      <CFormGroup :label="$t('page.page-layout.condition.label')" class="mb-4">
        <InputGroup>
          <InputGroupAddon>ƒ</InputGroupAddon>
          <CInputExpression
            v-model="configLayout.config.visibility.expression"
            dialect="expr"
            :scope="exprScope"
            :placeholder="$t('page.page-layout.condition.placeholder')"
          />
        </InputGroup>
        <template #description>
          <template v-if="isRecordPage">
            {{
              $t('page.page-layout.condition.description.record-page', [
                'record.values.fieldName',
                'user.(userID/email...)',
                'screen.(width/height)',
                'isView/isCreate/isEdit',
                'user.userID == record.createdBy',
                'screen.width < 1024',
              ])
            }}
          </template>
          <template v-else>
            {{
              $t('page.page-layout.condition.description.non-record-page', [
                'user.(userID/email...)',
                'screen.(width/height)',
                'user.email == "test@mail.com"',
                'screen.width < 1024',
              ])
            }}
          </template>
        </template>
      </CFormGroup>

      <CFormGroup :label="$t('page.page-layout.roles.label')" class="mb-4">
        <CInputRole
          v-model="configLayout.config.visibility.roles"
          :placeholder="$t('page.page-layout.roles.placeholder')"
          multiple
        />
      </CFormGroup>

      <!-- Record Toolbar (record pages only) -->
      <template v-if="isRecordPage">
        <Divider />

        <CFormGroup class="mb-4">
          <template #label>
            <span class="flex items-center gap-2">
              {{ $t('page.page-layout.requiredFields.label') }}
              <i
                class="pi pi-exclamation-triangle text-orange-500 text-sm"
                v-tooltip="$t('page.page-layout.tooltip.performance.requiredFields')"
              />
            </span>
          </template>

          <template #actions>
            <Button
              :label="$t('general.label.add')"
              icon="pi pi-plus"
              severity="secondary"
              size="small"
              @click="addRequiredField"
            />
          </template>

          <CFormList
            :model-value="configLayout.config.validation?.requiredFields || []"
            :columns="requiredFieldColumns"
            :empty-message="$t('page.page-layout.requiredFields.empty')"
            fit-width
            @change="onRequiredFieldsChange"
          >
            <template #row="{ item: rule, index }">
              <CInputModuleField
                :model-value="rule.field"
                :module-i-d="page.moduleID"
                value-key="fieldID"
                size="small"
                :placeholder="$t('page.page-layout.requiredFields.selectPlaceholder')"
                @update:model-value="updateRequiredField(index, 'field', $event)"
              />

              <CInputExpression
                :model-value="rule.condition"
                dialect="expr"
                :scope="exprScope"
                :min-lines="1"
                size="small"
                :placeholder="$t('page.page-layout.requiredFields.conditionPlaceholder')"
                @update:model-value="updateRequiredField(index, 'condition', $event)"
              />
            </template>
          </CFormList>

          <template #description>
            {{ $t('page.page-layout.requiredFields.description') }}
          </template>
        </CFormGroup>

        <Divider />

        <CFormGroup :label="$t('page.page-layout.recordToolbar.buttons.label')" class="mb-4">
          <div class="flex flex-col gap-2">
            <div class="flex items-center gap-3">
              <Checkbox
                v-model="configLayout.config.buttons.back.enabled"
                :binary="true"
                input-id="btn-back"
              />
              <label for="btn-back">
                {{ $t('page.page-layout.recordToolbar.buttons.showBack') }}
              </label>
            </div>
            <div class="flex items-center gap-3">
              <Checkbox
                v-model="configLayout.config.buttons.delete.enabled"
                :binary="true"
                input-id="btn-delete"
              />
              <label for="btn-delete">
                {{ $t('page.page-layout.recordToolbar.buttons.showDelete') }}
              </label>
            </div>
            <div class="flex items-center gap-3">
              <Checkbox
                v-model="configLayout.config.buttons.clone.enabled"
                :binary="true"
                input-id="btn-clone"
              />
              <label for="btn-clone">
                {{ $t('page.page-layout.recordToolbar.buttons.showClone') }}
              </label>
            </div>
            <div class="flex items-center gap-3">
              <Checkbox
                v-model="configLayout.config.buttons.new.enabled"
                :binary="true"
                input-id="btn-new"
              />
              <label for="btn-new">
                {{ $t('page.page-layout.recordToolbar.buttons.showNew') }}
              </label>
            </div>
            <div class="flex items-center gap-3">
              <Checkbox
                v-model="configLayout.config.buttons.edit.enabled"
                :binary="true"
                input-id="btn-edit"
              />
              <label for="btn-edit">
                {{ $t('page.page-layout.recordToolbar.buttons.showEdit') }}
              </label>
            </div>
            <div class="flex items-center gap-3">
              <Checkbox
                v-model="configLayout.config.buttons.submit.enabled"
                :binary="true"
                input-id="btn-submit"
              />
              <label for="btn-submit">
                {{ $t('page.page-layout.recordToolbar.buttons.showSave') }}
              </label>
            </div>
          </div>
        </CFormGroup>

        <Divider />

        <!-- Custom Actions -->
        <CFormGroup :label="$t('page.page-layout.recordToolbar.actions.label')">
          <template #actions>
            <Button
              :label="$t('general.label.add')"
              icon="pi pi-plus"
              severity="secondary"
              size="small"
              @click="addLayoutAction"
            />
          </template>

          <CFormList
            v-model="configLayout.config.actions"
            draggable
            :empty-message="$t('page.page-layout.recordToolbar.actions.empty')"
            :columns="[
              { label: $t('page.page-layout.recordToolbar.actions.buttonLabel'), width: '1fr' },
              { label: $t('page.page-layout.recordToolbar.actions.kind.label'), width: '180px' },
              { label: $t('page.page-layout.recordToolbar.actions.variant'), width: '140px' },
              {
                label: $t('page.page-layout.recordToolbar.actions.placement.label'),
                width: '120px',
              },
              {
                label: $t('page.page-layout.recordToolbar.actions.visible'),
                width: '5rem',
                headerClass: 'text-center',
              },
            ]"
          >
            <template #row="{ item }">
              <InputText v-model="item.meta.label" class="w-full" size="small" />

              <Select
                v-model="item.kind"
                :options="actionKindOptions"
                option-label="label"
                option-value="value"
                class="w-full"
                size="small"
                @change="onActionKindChange(item)"
              />

              <Select
                v-model="item.meta.style.variant"
                :options="actionVariantOptions"
                option-label="label"
                option-value="value"
                class="w-full"
                size="small"
              />

              <Select
                v-model="item.placement"
                :options="actionPlacementOptions"
                option-label="label"
                option-value="value"
                class="w-full"
                size="small"
              />

              <div class="flex justify-center">
                <Checkbox v-model="item.enabled" :binary="true" />
              </div>
            </template>

            <template #extra="{ item }">
              <div
                v-if="item.kind === 'toLayout' || item.kind === 'toURL'"
                class="border-t border-surface pt-3 mt-1 grid grid-cols-1 md:grid-cols-2 gap-3"
              >
                <CFormGroup
                  v-if="item.kind === 'toLayout'"
                  :label="$t('page.page-layout.recordToolbar.actions.toLayout.label')"
                >
                  <Select
                    v-model="item.params.pageLayoutID"
                    :options="actionLayoutOptions"
                    option-label="label"
                    option-value="value"
                    class="w-full"
                    size="small"
                  />
                </CFormGroup>

                <template v-else-if="item.kind === 'toURL'">
                  <CFormGroup :label="$t('page.page-layout.recordToolbar.actions.toURL.label')">
                    <InputText
                      v-model="item.params.url"
                      :placeholder="$t('page.page-layout.recordToolbar.actions.toURL.placeholder')"
                      size="small"
                    />
                  </CFormGroup>
                  <CFormGroup :label="$t('page.page-layout.recordToolbar.actions.openIn.label')">
                    <Select
                      v-model="item.params.openIn"
                      :options="actionOpenInOptions"
                      option-label="label"
                      option-value="value"
                      class="w-full"
                      size="small"
                    />
                  </CFormGroup>
                </template>
              </div>
            </template>
          </CFormList>
        </CFormGroup>
      </template>
    </template>

    <template #footer>
      <div class="flex justify-end gap-2">
        <Button
          :label="$t('general.label.cancel')"
          severity="secondary"
          text
          size="small"
          @click="layoutConfigVisible = false"
        />
        <Button
          :label="$t('general.label.save')"
          size="small"
          :disabled="!configLayout?.meta?.title?.trim()"
          @click="saveLayoutConfig"
        />
      </div>
    </template>
  </Dialog>

  <!-- Icon Configuration Dialog -->
  <Dialog
    v-model:visible="showIconModal"
    :header="$t('page.icon.configure')"
    modal
    :style="{ width: '40rem' }"
    :breakpoints="{ '768px': '90vw' }"
    :closable="true"
    @hide="closeIconModal"
  >
    <div class="flex flex-col gap-4">
      <CFormGroup :label="$t('page.icon.upload')">
        <CFileDropZone
          accept="image/*"
          :uploading="iconUploading"
          :error="iconUploadError"
          :drop-label="$t('general.label.dropFiles')"
          compact
          @select="onIconFileSelect"
        />
      </CFormGroup>

      <CFormGroup :label="$t('page.url.label')">
        <InputGroup>
          <InputText v-model="linkUrl" :disabled="isIconSet" />
          <InputGroupAddon>
            <Button
              v-tooltip.top="$t('page.tooltip.preview-link')"
              icon="pi pi-external-link"
              severity="secondary"
              :disabled="!linkUrl"
              @click="showLinkPreview = true"
            />
          </InputGroupAddon>
        </InputGroup>
      </CFormGroup>

      <template v-if="attachments.length > 0">
        <Divider />

        <CFormGroup :label="$t('page.icon.list')" class="mb-4">
          <div v-if="processingIcon" class="flex items-center justify-center h-24">
            <ProgressSpinner style="width: 2rem; height: 2rem" />
          </div>
          <div v-else class="flex flex-wrap gap-2">
            <img
              v-for="a in attachments"
              :key="a.attachmentID"
              :src="a.src"
              :alt="a.name"
              class="h-12 w-auto rounded cursor-pointer p-1 border-2"
              :class="
                selectedAttachmentID === a.attachmentID ? 'border-primary' : 'border-transparent'
              "
              @click="toggleSelectedIcon(a.attachmentID)"
            />
          </div>
        </CFormGroup>
      </template>
    </div>

    <template #footer>
      <div class="flex items-center w-full">
        <CInputDelete
          v-if="selectedAttachmentID"
          :label="$t('page.icon.delete')"
          :message="$t('page.icon.delete')"
          :header="$t('page.icon.delete')"
          :disabled="processingIcon"
          size="small"
          @confirm="deleteIcon"
        />
        <div class="ml-auto flex gap-2">
          <Button
            :label="$t('general.label.cancel')"
            severity="secondary"
            text
            size="small"
            @click="closeIconModal"
          />
          <Button :label="$t('general.label.saveAndClose')" size="small" @click="saveIconModal" />
        </div>
      </div>
    </template>
  </Dialog>

  <Dialog
    v-model:visible="showLinkPreview"
    modal
    dismissable-mask
    :closable="true"
    :show-header="false"
    :style="{ maxWidth: '90vw' }"
  >
    <img :src="linkUrl" class="max-w-full h-auto" />
  </Dialog>
</template>

<script setup>
import { usePageStore } from '@planetcrust/human-vue'
import { resourceKind } from '@planetcrust/human-vue'
import { usePageLayoutStore } from '@planetcrust/human-vue'
import { compose, NoID } from '@planetcrust/human-js'
import {
  PAGE_ICONS,
  components,
  pageIconImage,
  pagePreset,
  useFileUpload,
  useUnsavedGuard,
  useSaveConflict,
  usePresence,
  withPagePreset,
} from '@planetcrust/human-vue'
import { cloneDeep, isEqual } from 'lodash-es'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'

const {
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CInputDelete,
  CInputIconColor,
  CInputToggleCard,
  CFileDropZone,
  CViewContainer,
  CSaveConflictDialog,
} = components
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useExpressionScope } from '@/sections/compose/composables/useExpressionScope'
import PageTranslator from '@/sections/compose/components/Admin/Page/PageTranslator.vue'
import { useResourceTranslations } from '@/sections/compose/composables/useResourceTranslations'

const props = defineProps({
  namespace: {
    type: Object,
    required: true,
  },
})

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const { showTranslatorButton } = useResourceTranslations()
const $toast = inject('$toast')
const $ComposeAPI = inject('$ComposeAPI')
const pageStore = usePageStore()
const pageLayoutStore = usePageLayoutStore()

// State
const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const cloning = ref(false)
const page = ref(null)
const initialPage = ref(null)

// Page layouts state
const layouts = ref([])
const initialLayouts = ref([])
const removedLayouts = ref([])

const { markSaved } = useUnsavedGuard({
  isDirty: () => {
    if (saving.value || deleting.value || cloning.value) return false
    if (!page.value || !initialPage.value) return false
    if (!isEqual(page.value, initialPage.value)) return true
    if (!isEqual(layouts.value, initialLayouts.value)) return true
    return false
  },
  messageKey: 'general.editor.unsavedChanges',
})
let layoutKeyCounter = 0

// Layout config dialog state
const layoutConfigVisible = ref(false)
const configLayout = ref(null)
const configLayoutIndex = ref(-1)
const layoutConfigIsNew = ref(false)

// Delete menu ref
const deleteMenu = ref()

// Computed
const isEdit = computed(() => !!route.params.pageID)

const isRecordPage = computed(() => {
  return page.value && page.value.moduleID && page.value.moduleID !== NoID
})

const layoutTitleInput = ref(null)

// A layout's required fields are only ever added to what the module already
// requires, so a rule with no condition simply asks for the field outright.
function requiredFieldRules() {
  const validation = (configLayout.value.config.validation ??= {})
  return (validation.requiredFields ??= [])
}

function addRequiredField() {
  requiredFieldRules().push({ field: undefined, condition: '' })
}

function removeRequiredField(index) {
  requiredFieldRules().splice(index, 1)
}

function updateRequiredField(index, key, value) {
  const rules = requiredFieldRules()
  rules[index] = { ...rules[index], [key]: value }
}

// CFormList reorders and removes in place; this re-seats the array so the
// layout draft sees it change.
function onRequiredFieldsChange() {
  const validation = (configLayout.value.config.validation ??= {})
  validation.requiredFields = [...(validation.requiredFields || [])]
}

const requiredFieldColumns = computed(() => [
  { label: t('page.page-layout.requiredFields.field'), width: 'minmax(160px, 1fr)' },
  { label: t('page.page-layout.requiredFields.condition'), width: 'minmax(220px, 1.6fr)' },
])
const pageTranslator = ref(null)
const layoutRowInputs = ref([])
// The row a hint chip lands in. Starts at the first, so a chip clicked before
// any title has been focused appends there rather than nowhere.
const activeLayoutRow = ref(0)
// The hint only earns its space once some layout titles the page itself.
const anyLayoutUsesTitle = computed(() => layouts.value.some(l => l.config?.useTitle))

// Only a row holding an expression input can take a hint chip, so a plain title
// input passing through must not become the one the hint aims at.
function onLayoutTitleFocus(layout, index) {
  if (layout.config?.useTitle) activeLayoutRow.value = index
}
const { scope, exprScope } = useExpressionScope({
  page: computed(() => page.value),
  hasRecord: isRecordPage,
})

const parentPage = computed(() => {
  const parentID = route.query.parent
  return parentID ? pageStore.set.find(p => p.pageID === parentID) : undefined
})

const pageTitle = computed(() => {
  if (isEdit.value) return t('page.edit.edit')
  return parentPage.value
    ? t('page.edit.createUnder', { parent: parentPage.value.title || parentPage.value.handle })
    : t('page.edit.create')
})

const initialValues = computed(() => {
  return {
    title: page.value?.title || '',
    handle: page.value?.handle || '',
  }
})

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.title || values.title.trim().length === 0) {
    errors.title = [{ message: t('general.label.required') }]
  }

  if (values.handle && !/^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$|^[A-Za-z]$/.test(values.handle)) {
    errors.handle = [{ message: t('page.block.general.invalid-handle-characters') }]
  }

  return { errors }
})

const layoutsValid = computed(() => {
  return layouts.value.every(l => !!l.meta?.title && l.meta.title.trim().length > 0)
})

const canSave = computed(() => {
  if (isEdit.value && !page.value?.canUpdatePage) return false
  return true
})

const validationTriggered = ref(false)

const hasChildren = computed(() => {
  if (!page.value) return false
  return pageStore.set.some(p => p.selfID === page.value.pageID)
})

// ─── Icon state ─────────────────────────────────────────────────────────────
const showIconModal = ref(false)
const showLinkPreview = ref(false)
const attachments = ref([])
const selectedAttachmentID = ref('')
const linkUrl = ref('')
const processingIcon = ref(false)

const {
  uploading: iconUploading,
  uploadError: iconUploadError,
  uploadFileRaw: uploadIconRaw,
  reset: resetIconUpload,
} = useFileUpload()

const pageIcon = computed({
  get() {
    return page.value?.config?.navItem?.icon || {}
  },
  set(icon) {
    if (!page.value) return
    if (!page.value.config) page.value.config = {}
    if (!page.value.config.navItem) page.value.config.navItem = {}
    page.value.config.navItem.icon = icon
  },
})

function makeAttachmentUrl(src) {
  return `${$ComposeAPI.baseURL}${src}`
}

// The page icon's image, previewed as the navigation draws it; a preset or
// any other icon has none.
const pageIconSrc = computed(() => pageIconImage(page.value, $ComposeAPI.baseURL))

// The preset the page's icon is; picking one replaces an image. "No icon"
// clears a preset and leaves an image alone, and a hue is kept only beside an
// icon.
const preset = computed(() => pagePreset(page.value) || { icon: '', hue: '' })

function setPreset(changes) {
  if (!page.value) return
  page.value.config = withPagePreset(page.value.config || {}, { ...preset.value, ...changes })
}

const isIconSet = computed(() => !!selectedAttachmentID.value)

// Show sub-pages computed property with getter/setter
const showSubPages = computed({
  get() {
    return page.value?.config?.navItem?.expanded ?? false
  },
  set(val) {
    if (page.value) {
      if (!page.value.config) page.value.config = {}
      if (!page.value.config.navItem) page.value.config.navItem = {}
      page.value.config.navItem.expanded = val
    }
  },
})

// Notifications enabled computed property
const notificationsEnabled = computed({
  get() {
    return page.value?.meta?.notifications?.enabled ?? false
  },
  set(val) {
    if (page.value) {
      if (!page.value.meta) page.value.meta = {}
      if (!page.value.meta.notifications) page.value.meta.notifications = {}
      page.value.meta.notifications.enabled = val
    }
  },
})

// Delete menu items for pages with children
const deleteMenuItems = computed(() => [
  {
    label: t('page.delete.rebase'),
    icon: 'pi pi-arrow-up',
    command: () => handleDelete('rebase'),
  },
  {
    label: t('page.delete.cascade'),
    icon: 'pi pi-trash',
    command: () => handleDelete('cascade'),
  },
])

// Layout config dialog title. The same dialog creates a layout and configures
// one, and an untitled "Configure layout" is the wrong promise for the first.
const layoutConfigTitle = computed(() => {
  if (layoutConfigIsNew.value) {
    return t('page.page-layout.create')
  }
  return t('page.page-layout.configure', { title: configLayout.value?.meta?.title || '' })
})

// Action options for layout config
const actionKindOptions = computed(() => [
  { value: 'toLayout', label: t('page.page-layout.recordToolbar.actions.kind.toLayout') },
  { value: 'toURL', label: t('page.page-layout.recordToolbar.actions.kind.toURL') },
])

const actionLayoutOptions = computed(() => {
  const options = [
    { value: '', label: t('page.page-layout.recordToolbar.actions.toLayout.placeholder') },
  ]
  layouts.value
    .filter(l => l.pageLayoutID !== NoID)
    .forEach(l => {
      options.push({
        value: l.pageLayoutID,
        label: l.meta.title || l.handle || l.pageLayoutID,
      })
    })
  return options
})

const actionOpenInOptions = computed(() => [
  { value: 'sameTab', label: t('page.page-layout.recordToolbar.actions.openIn.sameTab') },
  { value: 'newTab', label: t('page.page-layout.recordToolbar.actions.openIn.newTab') },
])

const actionVariantOptions = computed(() => [
  { value: 'primary', label: 'Primary' },
  { value: 'secondary', label: 'Secondary' },
  { value: 'success', label: 'Success' },
  { value: 'warning', label: 'Warning' },
  { value: 'danger', label: 'Danger' },
  { value: 'info', label: 'Info' },
])

const actionPlacementOptions = computed(() => [
  { value: 'start', label: t('page.page-layout.recordToolbar.actions.placement.start') },
  { value: 'center', label: t('page.page-layout.recordToolbar.actions.placement.center') },
  { value: 'end', label: t('page.page-layout.recordToolbar.actions.placement.end') },
])
// ─── Methods ────────────────────────────────────────────────────────────────

function ensureLayoutKey(layout) {
  if (!layout._key) {
    layout._key =
      layout.pageLayoutID && layout.pageLayoutID !== NoID
        ? layout.pageLayoutID
        : `new_${++layoutKeyCounter}`
  }
}

async function loadPage() {
  const pageID = route.params.pageID
  if (!pageID) {
    // Create new
    page.value = new compose.Page({
      namespaceID: props.namespace?.namespaceID,
      selfID: route.query.parent || '0',
      visible: true,
    })
    initialPage.value = cloneDeep(page.value)
    initialLayouts.value = []
    return
  }

  loading.value = true
  try {
    // Fetched, never taken from the namespace's cached set: a page authored
    // elsewhere since the namespace loaded would otherwise be edited and saved
    // in its stale shape.
    const fetched = await pageStore.findByID({
      namespaceID: props.namespace?.namespaceID,
      pageID,
      force: true,
    })
    page.value = new compose.Page({ ...fetched })

    // Load layouts for this page
    await loadLayouts()
    await fetchAttachments()
    initialPage.value = cloneDeep(page.value)
    initialLayouts.value = cloneDeep(layouts.value)
  } catch (e) {
    console.error('Failed to load page:', e)
    $toast.toastDanger(t('notification.page.loadFailed'))
    router.push({ name: 'admin.pages' })
  } finally {
    loading.value = false
  }
}

async function loadLayouts() {
  if (!page.value?.pageID || page.value.pageID === NoID) return

  try {
    const storeLayouts = await pageLayoutStore.findByPageID({
      namespaceID: props.namespace.namespaceID,
      pageID: page.value.pageID,
      force: true,
    })

    layouts.value = storeLayouts.map(l => {
      const layout = new compose.PageLayout(l)
      ensureLayoutKey(layout)
      return layout
    })
    removedLayouts.value = []
  } catch (e) {
    console.error('Failed to load page layouts:', e)
  }
}

// ─── Layout CRUD ────────────────────────────────────────────────────────────

// A layout is created through its own dialog, so the row that appears is one
// that has already been named and scoped. Nothing joins `layouts` until Save,
// and the draft is the typed resource itself — it is not in the list yet, so
// there is nothing to clone it away from.
function addLayout() {
  const layout = new compose.PageLayout({
    namespaceID: props.namespace.namespaceID,
    pageID: page.value.pageID,
  })
  ensureLayoutKey(layout)
  layout._updated = true
  ensureVisibility(layout)

  configLayout.value = layout
  configLayoutIndex.value = -1
  layoutConfigIsNew.value = true
  layoutConfigVisible.value = true
}

function removeLayout(index) {
  const layout = layouts.value[index]
  if (layout && layout.pageLayoutID !== NoID) {
    removedLayouts.value.push(layout)
  }
  layouts.value.splice(index, 1)
}

// The page's translations are one set covering the page, its blocks and every
// layout, so a layout row opens that same dialog rather than one of its own —
// aimed at the row it was clicked from.
function openLayoutTranslation(layout) {
  pageTranslator.value?.open({
    resource: `compose:page-layout/${layout.namespaceID}/${layout.pageID}/${layout.pageLayoutID}`,
    key: 'meta.title',
  })
}

// ─── Layout Config Dialog ───────────────────────────────────────────────────

// Both editors of a layout's visibility bind straight into it, so the shape has
// to be there before either renders.
function ensureVisibility(layout) {
  const config = (layout.config ??= {})
  const visibility = (config.visibility ??= {})
  visibility.expression ??= ''
  visibility.roles ??= []
  return layout
}

function openLayoutConfig(layout) {
  configLayoutIndex.value = layouts.value.indexOf(layout)
  layoutConfigIsNew.value = false
  // Deep clone the layout for editing
  configLayout.value = ensureVisibility(JSON.parse(JSON.stringify(layout)))
  layoutConfigVisible.value = true
}

function onLayoutConfigClose() {
  configLayout.value = null
  configLayoutIndex.value = -1
  layoutConfigIsNew.value = false
}

function saveLayoutConfig() {
  if (layoutConfigIsNew.value && configLayout.value) {
    layouts.value.push(configLayout.value)
  } else if (configLayoutIndex.value >= 0 && configLayout.value) {
    configLayout.value._updated = true

    // Preserve the _key
    configLayout.value._key = layouts.value[configLayoutIndex.value]._key
    layouts.value.splice(configLayoutIndex.value, 1, configLayout.value)
  }
  layoutConfigVisible.value = false
}

// ─── Layout Actions ─────────────────────────────────────────────────────────

function addLayoutAction() {
  if (!configLayout.value) return
  if (!configLayout.value.config.actions) {
    configLayout.value.config.actions = []
  }
  configLayout.value.config.actions.push({
    kind: 'toLayout',
    placement: 'end',
    enabled: true,
    params: {
      pageLayoutID: '',
    },
    meta: {
      label: '',
      style: {
        variant: 'primary',
      },
    },
  })
}

function onActionKindChange(action) {
  if (action.kind === 'toURL' && !action.params.openIn) {
    action.params.openIn = 'sameTab'
  }
}

// ─── Save / Delete ──────────────────────────────────────────────────────────

async function handleSubmit({ valid }) {
  if (!valid || !layoutsValid.value) {
    validationTriggered.value = true
    $toast.toastWarning(t('general.notification.formErrors'))
    nextTick(() => {
      document
        .querySelector('.p-message-error, .p-inputtext.p-invalid')
        ?.scrollIntoView({ behavior: 'smooth', block: 'center' })
    })
    return
  }
  if (!canSave.value) return
  validationTriggered.value = false

  saving.value = true
  try {
    const payload = {
      namespaceID: props.namespace.namespaceID,
      title: page.value.title,
      handle: page.value.handle,
      description: page.value.description,
      visible: page.value.visible,
      selfID: page.value.selfID || '0',
      blocks: page.value.blocks || [],
      config: page.value.config || {},
      meta: page.value.meta || {},
    }

    if (isEdit.value) {
      payload.pageID = page.value.pageID

      // Save icon first; merge the returned icon into the page payload
      const savedIcon = await saveIcon()
      if (savedIcon) {
        if (!payload.config.navItem) payload.config.navItem = {}
        payload.config.navItem.icon = savedIcon
      }

      pendingPayload = payload
      const updated = await conflict.run()
      if (!updated) return
      await finishPageSave(updated)
    } else {
      // The primary layout comes with the page: compose's page service creates
      // it, seeded from the page's blocks, so every client gets one.
      const created = await pageStore.create(payload)

      $toast.toastSuccess(t('notification.page.created'))
      markSaved()
      router.push({
        name: 'admin.pages.edit',
        params: { pageID: created.pageID },
      })
    }
  } catch (e) {
    console.error('Failed to save page:', e)
    $toast.toastErrorHandler(t('notification.page.saveFailed'))(e)
  } finally {
    saving.value = false
  }
}

// What follows a saved page: its layouts, then the draft guard's baseline.
async function finishPageSave(updated) {
  page.value = new compose.Page({ ...updated })
  await saveLayouts()
  initialPage.value = cloneDeep(page.value)
  initialLayouts.value = cloneDeep(layouts.value)
  $toast.toastSuccess(t('notification.page.saved'))
}

// Who else has this page open, for the topbar pill.
usePresence(
  () =>
    isEdit.value && page.value?.pageID
      ? [`corteza::compose:page/${page.value.namespaceID}/${page.value.pageID}`]
      : [],
  { reload: loadPage },
)

// The payload handleSubmit built, kept for the conflict's overwrite.
let pendingPayload = null

// A save carries the stamp the page was loaded with; another person's save in
// between opens the conflict dialog instead of failing.
const conflict = useSaveConflict({
  stamp: () => page.value?.updatedAt ?? page.value?.createdAt,
  save: updatedAt => pageStore.update({ ...pendingPayload, updatedAt }),
  reload: loadPage,
  inspect: async () => {
    const p = await pageStore.findByID({
      namespaceID: props.namespace?.namespaceID,
      pageID: page.value.pageID,
      force: true,
    })
    return { updatedAt: p?.updatedAt }
  },
})

async function handleOverwrite() {
  saving.value = true
  try {
    const updated = await conflict.overwrite()
    await finishPageSave(updated)
  } catch (e) {
    console.error('Failed to save page:', e)
    $toast.toastErrorHandler(t('notification.page.saveFailed'))(e)
  } finally {
    saving.value = false
  }
}

async function saveLayouts() {
  const { namespaceID } = props.namespace
  const pageID = page.value.pageID

  // Delete removed layouts first (so old handles don't interfere)
  await Promise.all(
    removedLayouts.value.map(layout =>
      pageLayoutStore
        .delete({
          namespaceID,
          pageID,
          pageLayoutID: layout.pageLayoutID,
        })
        .catch(e => console.error('Failed to delete layout:', e)),
    ),
  )

  // Create or update layouts
  await Promise.all(
    layouts.value.map(layout => {
      if (layout.pageLayoutID === NoID) {
        return pageLayoutStore.create({
          namespaceID,
          pageID,
          handle: layout.handle,
          meta: layout.meta,
          config: layout.config,
          blocks: layout.blocks || [],
        })
      } else if (layout._updated) {
        return pageLayoutStore.update({
          namespaceID,
          pageID,
          pageLayoutID: layout.pageLayoutID,
          handle: layout.handle,
          meta: layout.meta,
          config: layout.config,
          blocks: layout.blocks || [],
        })
      }
      return Promise.resolve()
    }),
  )

  // Reorder
  const pageIDs = layouts.value.map(l => l.pageLayoutID).filter(id => id !== NoID)
  if (pageIDs.length > 0) {
    try {
      await $ComposeAPI.pageLayoutReorder({ namespaceID, pageID, pageIDs })
      // Reload the store to reflect new order
      await pageLayoutStore.load({ namespaceID, clear: true })
    } catch (e) {
      console.error('Failed to reorder layouts:', e)
    }
  }

  // Reload layouts from API
  removedLayouts.value = []
  await loadLayouts()
}

function toggleDeleteMenu(event) {
  deleteMenu.value.toggle(event)
}

async function handleClone() {
  cloning.value = true
  try {
    const payload = {
      namespaceID: props.namespace.namespaceID,
      title: `${page.value.title} (${t('general.label.clone').toLowerCase()})`,
      handle: '',
      description: page.value.description,
      visible: page.value.visible,
      selfID: page.value.selfID || '0',
      blocks: page.value.blocks || [],
      config: page.value.config || {},
      meta: page.value.meta || {},
    }

    // The clone's primary layout comes with it, seeded from the blocks the
    // payload carries — the page service creates it.
    const created = await pageStore.create(payload)

    $toast.toastSuccess(t('notification.page.created'))
    markSaved()
    router.push({
      name: 'admin.pages.edit',
      params: { pageID: created.pageID },
    })
  } catch (e) {
    console.error('Failed to clone page:', e)
    $toast.toastDanger(t('notification.page.cloneFailed'))
  } finally {
    cloning.value = false
  }
}

async function handleDelete(strategy = 'abort') {
  deleting.value = true
  try {
    await pageStore.delete({
      pageID: page.value.pageID,
      namespaceID: props.namespace.namespaceID,
      strategy,
    })
    initialPage.value = cloneDeep(page.value)
    initialLayouts.value = cloneDeep(layouts.value)
    $toast.toastSuccess(t('notification.page.deleted'))
    router.push({ name: 'admin.pages' })
  } catch (e) {
    console.error('Failed to delete page:', e)
    $toast.toastDanger(t('notification.page.deleteFailed'))
  } finally {
    deleting.value = false
  }
}

// ─── Icon ───────────────────────────────────────────────────────────────────

async function fetchAttachments() {
  processingIcon.value = true
  try {
    const { set = [] } = await $ComposeAPI.iconList({ sort: 'id DESC' })
    const baseURL = $ComposeAPI.baseURL
    if (set.length === 0) {
      attachments.value = []
      if (page.value && pageIconSrc.value && pageIcon.value.type !== 'link') {
        pageIcon.value = {}
      }
      if (initialPage.value?.config?.navItem) {
        initialPage.value.config.navItem.icon = cloneDeep(pageIcon.value)
      }
    } else {
      attachments.value = set.map(a => ({
        ...a,
        src: a.url && !a.url.includes(baseURL) ? makeAttachmentUrl(a.url) : a.url,
      }))
    }
  } catch (e) {
    console.error('Failed to fetch icons:', e)
    $toast.toastDanger(t('notification.page.iconFetchFailed'))
  } finally {
    processingIcon.value = false
  }
}

function setCurrentIcon() {
  const match = attachments.value.find(a => a.url === pageIcon.value?.src)
  selectedAttachmentID.value = match?.attachmentID || ''
  if (!selectedAttachmentID.value && pageIconSrc.value && pageIcon.value.type !== 'link') {
    pageIcon.value = {}
  }
}

function toggleSelectedIcon(attachmentID = '') {
  selectedAttachmentID.value = selectedAttachmentID.value === attachmentID ? '' : attachmentID
}

function openIconModal() {
  linkUrl.value = pageIcon.value?.type === 'link' ? pageIcon.value.src : ''
  setCurrentIcon()
  resetIconUpload()
  showIconModal.value = true
}

function closeIconModal() {
  linkUrl.value = pageIcon.value?.type === 'link' ? pageIcon.value.src : ''
  setCurrentIcon()
  resetIconUpload()
  showIconModal.value = false
}

function saveIconModal() {
  const type = selectedAttachmentID.value ? 'attachment' : 'link'
  let src = linkUrl.value
  if (selectedAttachmentID.value) {
    const att = attachments.value.find(
      ({ attachmentID }) => attachmentID === selectedAttachmentID.value,
    )
    src = att?.url || ''
  }

  if (src) pageIcon.value = { type, src }
  else if (!preset.value.icon) pageIcon.value = {}
  showIconModal.value = false
}

async function onIconFileSelect(files) {
  const file = files?.[0]
  if (!file) return
  try {
    const endpoint = $ComposeAPI.baseURL + $ComposeAPI.iconUploadEndpoint()
    const token = $ComposeAPI.accessTokenFn ? $ComposeAPI.accessTokenFn() : ''
    const att = await uploadIconRaw(file, {
      url: endpoint,
      token,
      fieldName: 'icon',
    })
    await fetchAttachments()
    if (att?.attachmentID) {
      toggleSelectedIcon(att.attachmentID)
    }
  } catch (e) {
    console.error('Failed to upload icon:', e)
  }
}

async function deleteIcon() {
  if (!selectedAttachmentID.value) return
  processingIcon.value = true
  try {
    await $ComposeAPI.iconDelete({ iconID: selectedAttachmentID.value })
    await fetchAttachments()
    setCurrentIcon()
    $toast.toastSuccess(t('notification.page.iconDeleteSuccess'))
  } catch (e) {
    console.error('Failed to delete icon:', e)
    $toast.toastDanger(t('notification.page.iconDeleteFailed'))
  } finally {
    processingIcon.value = false
  }
}

async function saveIcon() {
  if (!page.value?.pageID || page.value.pageID === NoID) return null
  const icon = pageIcon.value || {}
  return $ComposeAPI.pageUpdateIcon({
    namespaceID: props.namespace.namespaceID,
    pageID: page.value.pageID,
    type: icon.type || 'link',
    source: icon.src || '',
    style: icon.style || {},
  })
}

// ─── Navigation ─────────────────────────────────────────────────────────────

function goToBuilder() {
  router.push({
    name: 'admin.pages.builder',
    params: { pageID: page.value.pageID },
  })
}

function goToViewPage() {
  router.push({
    name: 'page',
    params: { pageID: page.value.pageID },
  })
}

function goToModuleEdit() {
  if (page.value?.moduleID) {
    router.push({
      name: 'admin.modules.edit',
      params: { moduleID: page.value.moduleID },
    })
  }
}

function goToLayoutBuilder(layout) {
  router.push({
    name: 'admin.pages.builder',
    params: { pageID: page.value.pageID },
    query: { layoutID: layout.pageLayoutID },
  })
}

// ─── Lifecycle ──────────────────────────────────────────────────────────────

onMounted(() => {
  loadPage()
})

watch(
  () => route.params.pageID,
  () => {
    loadPage()
  },
)
</script>
