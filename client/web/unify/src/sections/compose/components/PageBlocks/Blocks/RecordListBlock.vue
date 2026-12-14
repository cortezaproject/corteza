<template>
  <PageBlock :block="block" :record="record" @refreshBlock="onRefreshBlock">
    <!-- Toolbar -->
    <div v-if="recordListModule" class="flex items-center gap-2 p-3 border-b">
      <!-- Add Record button (inline mode: prepend new row; otherwise: navigate) -->
      <!-- Not while the list is on deleted records: what it made would land
           among the existing ones, where this view cannot show it. -->
      <span
        v-if="!options.hideAddButton && recordListModule?.canCreateRecord && !showingDeletedRecords"
        v-tooltip.bottom="addRecordDisabled ? $t('block.noRecordPage') : ''"
      >
        <Button
          :label="$t('block.recordList.addRecord')"
          icon="pi pi-plus"
          size="small"
          :disabled="addRecordDisabled"
          @click="options.editable ? addInlineRecord() : handleAddRecord()"
        />
      </span>

      <!-- Import button -->
      <RecordImporter
        v-if="
          !options.hideImportButton &&
          recordListModule?.canImportRecords &&
          recordListModule?.canCreateRecord
        "
        :module="recordListModule"
        :namespace="namespace"
        @import-successful="fetchRecords(true)"
      />

      <!-- Export button -->
      <RecordExporter
        v-if="options.allowExport && recordListModule?.canExportRecords"
        :module="recordListModule"
        :namespace="namespace"
        :filter="currentQuery"
        :selection="selectedRecords"
      />

      <!-- Filter presets dropdown -->
      <Menu
        v-if="visiblePresets.length"
        ref="presetMenuRef"
        :model="presetMenuItems"
        :popup="true"
      />
      <Button
        v-if="visiblePresets.length"
        :label="$t('block.recordList.filter.filters.label')"
        icon="pi pi-sliders-h"
        severity="secondary"
        outlined
        size="small"
        @click="$refs.presetMenuRef?.toggle($event)"
      />

      <!-- Configure Fields button -->
      <Button
        v-if="!options.hideConfigureFieldsButton"
        icon="pi pi-table"
        :label="$t('block.recordList.configureFields')"
        severity="secondary"
        outlined
        size="small"
        @click="openFieldPicker"
      />

      <!-- Spacer -->
      <div class="flex-1" />

      <!-- Back to the block's presort, once the user has sorted by columns -->
      <Button
        v-if="sortResettable"
        :label="$t('block.recordList.sort.reset')"
        icon="pi pi-sort-alt-slash"
        severity="secondary"
        text
        size="small"
        class="shrink-0"
        @click="resetSort"
      />

      <!-- Existing or soft-deleted records; the filter and search then work on that set -->
      <CSegmented
        option-value="key"
        v-if="options.showDeletedRecordsOption"
        :model-value="showingDeletedRecords ? 'deleted' : 'existing'"
        :options="recordStateOptions"
        test-id="record-state"
        class="shrink-0"
        @update:model-value="onRecordStateChange"
      />

      <div class="flex items-center gap-1 flex-1 max-w-xl">
        <RecordListFilter
          v-if="showFilterButton"
          :module="recordListModule"
          :namespace="namespace"
          :path-fields="filterablePathColumns"
          :model-value="recordListFilter"
          :allow-preset-save="!!options.customFilterPresets"
          :presets="allPresets"
          @update:model-value="onFilterChange"
          @reset="onFilterReset"
          @save-preset="onSaveFilterPreset"
          @delete-preset="onDeleteFilterPreset"
          @load-preset="onLoadFilterPreset"
        />
        <CInputSearch
          v-if="!options.hideSearch"
          v-model="searchInput"
          :placeholder="$t('general.label.search')"
          size="small"
          class="flex-1"
          @keydown.enter="commitSearch"
        />
      </div>
    </div>

    <!-- Active filters bar -->
    <div v-if="filtersActive" class="flex items-center flex-wrap gap-2 px-3 py-2 border-b">
      <!-- What a metric tile put on the list. It is the tile's whole filter, so
           it is one chip rather than a group the user can take apart. -->
      <Chip v-if="drillDown" removable class="text-sm rounded-border" @remove="clearDrillDown">
        <span class="font-semibold text-primary">{{ drillDown.label }}</span>
      </Chip>

      <template v-for="(segment, si) in groupedActiveFilters" :key="si">
        <div class="flex items-center flex-wrap gap-1 border border-surface rounded-border p-1">
          <template v-for="(fg, fgi) in segment.groups" :key="fg.originalIndex">
            <template
              v-for="{ row: f, index: fi, connector } in orderFilterRows(fg.filter)"
              :key="fi"
            >
              <span v-if="connector" class="text-xs text-muted-color uppercase font-medium">
                {{ $t(`block.recordList.filter.conditions.${connector.toLowerCase()}`) }}
              </span>
              <Chip
                removable
                class="text-sm rounded-border"
                @remove="removeFilter(fg.originalIndex, fi)"
              >
                <span class="font-medium">{{ getFieldLabel(f) }}</span>
                <span class="mx-1 text-muted-color">{{ getOperatorLabel(f.operator) }}</span>
                <span
                  v-if="f.value != null"
                  class="font-semibold text-primary inline-flex gap-1 flex-wrap items-center"
                >
                  <template v-if="isBetweenOperator(f.operator)">
                    <CFieldViewer
                      v-if="getField(f.name)"
                      :field="getField(f.name)"
                      :record="getFilterMockRecord(f, f.value?.start)"
                      :namespace="namespace"
                    />
                    <span v-else>{{ f.value?.start || '?' }}</span>
                    <span class="text-muted-color mx-1">-</span>
                    <CFieldViewer
                      v-if="getField(f.name)"
                      :field="getField(f.name)"
                      :record="getFilterMockRecord(f, f.value?.end)"
                      :namespace="namespace"
                    />
                    <span v-else>{{ f.value?.end || '?' }}</span>
                  </template>
                  <template
                    v-else-if="['IN', 'NOT IN'].includes(f.operator) && !getField(f.name)?.isMulti"
                  >
                    <template
                      v-for="(v, i) in Array.isArray(f.value) ? f.value : [f.value]"
                      :key="i"
                    >
                      <CFieldViewer
                        v-if="getField(f.name)"
                        :field="getField(f.name)"
                        :record="getFilterMockRecord(f, v)"
                        :namespace="namespace"
                      />
                      <span v-else>{{ v }}</span>
                      <span
                        v-if="i < (Array.isArray(f.value) ? f.value.length : 1) - 1"
                        class="text-muted-color"
                      >
                        ,
                      </span>
                    </template>
                  </template>
                  <template v-else>
                    <CFieldViewer
                      v-if="getField(f.name)"
                      :field="getField(f.name)"
                      :record="getFilterMockRecord(f, f.value)"
                      :namespace="namespace"
                    />
                    <span v-else>{{ formatFilterValue(f) }}</span>
                  </template>
                </span>
                <!-- "is empty" already says what it tests; appending NULL to it
                   would read "Text is empty NULL". -->
                <CValueUnset v-else-if="!isValuelessOperator(f.operator)">
                  {{ $t('block.recordList.filter.nil') }}
                </CValueUnset>
              </Chip>
            </template>
            <span
              v-if="fgi < segment.groups.length - 1"
              class="text-xs text-muted-color uppercase font-medium"
            >
              {{ $t('block.recordList.filter.conditions.and') }}
            </span>
          </template>
        </div>
        <span v-if="segment.connector" class="text-xs text-muted-color uppercase font-medium">
          {{ $t('block.recordList.filter.conditions.or') }}
        </span>
      </template>

      <Button
        :label="$t('block.recordList.filter.reset')"
        icon="pi pi-filter-slash"
        severity="secondary"
        text
        size="small"
        @click="onFilterReset"
      />
    </div>

    <!-- Selection / dirty bar -->
    <div
      v-if="selectedRecords.length || showBulkSave"
      class="flex items-center gap-2 px-3 py-2 bg-highlight border-b"
    >
      <span v-if="selectedRecords.length && !selectedAllRecords" class="text-sm font-medium">
        {{
          $t(
            'block.recordList.selected',
            { selected: selectedRecords.length, total: totalRecords },
            totalRecords,
          )
        }}
      </span>
      <span v-else-if="selectedAllRecords" class="text-sm font-medium">
        {{
          $t(
            'block.recordList.selected',
            { selected: totalRecords, total: totalRecords },
            totalRecords,
          )
        }}
      </span>

      <Button
        v-if="
          selectedRecords.length === records.length &&
          records.length > 0 &&
          totalRecords > records.length &&
          !selectedAllRecords
        "
        :label="$t('block.recordList.selectAllRecords', { count: totalRecords })"
        text
        size="small"
        class="text-primary"
        @click="selectedAllRecords = true"
      />

      <Button
        v-if="selectedAllRecords"
        :label="$t('block.recordList.unselectAllRecords')"
        text
        size="small"
        class="text-primary"
        @click="clearSelection"
      />

      <div class="flex-1" />

      <template
        v-if="canSelectRecords && selectedRecords.length && (options.selectionButtons || []).length"
      >
        <AutomationButtons
          :buttons="options.selectionButtons || []"
          :namespace="namespace"
          :page="page"
          :module="recordListModule"
          :record="record"
          :records="selectedRecords"
          :filter="currentQuery"
          size="small"
          @refresh="fetchRecords(true)"
        />
        <Divider layout="vertical" class="!mx-1 !my-0 h-6" />
      </template>

      <!-- Save / discard all dirty (or just selected dirty rows) -->
      <template v-if="showBulkSave">
        <Button
          v-tooltip.bottom="$t('block.recordList.tooltip.saveChanges')"
          icon="pi pi-check"
          text
          size="small"
          severity="primary"
          :loading="processingDirtyRecords === 'save'"
          :disabled="!!processingDirtyRecords"
          @click="handleSaveDirtyRecords"
        />
        <Button
          v-tooltip.bottom="$t('block.recordList.tooltip.discardChanges')"
          icon="pi pi-times"
          text
          size="small"
          severity="secondary"
          :loading="processingDirtyRecords === 'deny'"
          :disabled="!!processingDirtyRecords"
          @click="handleDenyDirtyRecords"
        />
      </template>

      <Button
        v-if="options.bulkRecordEditEnabled && canUpdateSelected && !showingDeletedRecords"
        v-tooltip.bottom="$t('block.recordList.bulkRecord.title')"
        icon="pi pi-pencil"
        severity="secondary"
        text
        size="small"
        @click="showBulkEditModal = true"
      />

      <Button
        v-if="canDeleteSelected && !showingDeletedRecords"
        v-tooltip.bottom="$t('block.recordList.tooltip.deleteSelected')"
        icon="pi pi-trash"
        severity="danger"
        text
        size="small"
        @click="deleteSelected"
      />

      <Button
        v-if="canRestoreSelected"
        v-tooltip.bottom="$t('block.recordList.tooltip.restoreSelected')"
        icon="pi pi-replay"
        severity="warn"
        text
        size="small"
        @click="restoreSelected"
      />

      <CBulkRecordEditModal
        v-model:visible="showBulkEditModal"
        :module="recordListModule"
        :namespace="namespace"
        :target="bulkEditTarget"
        allow-add-field
        @save="fetchRecords(true)"
      />
    </div>

    <!-- No module configured, or one that cannot be resolved. The two read the
         same from `recordListModule` and mean opposite things to whoever has to
         fix it, so they are told apart here. -->
    <CEmptyState v-if="!recordListModule" bare class="flex-1 justify-center">
      {{
        options.moduleID && options.moduleID !== '0'
          ? $t('block.recordList.moduleMissing')
          : $t('block.recordList.noModule')
      }}
    </CEmptyState>

    <!-- Data table -->
    <div v-else class="flex-1 overflow-auto">
      <DataTable
        ref="tableRef"
        v-model:selection="selectedRecords"
        :value="records"
        :loading="masked"
        :rows="currentPerPage"
        :total-records="totalRecords"
        :lazy="true"
        :row-class="rowClass"
        scrollable
        scroll-height="flex"
        row-hover
        resizable-columns
        column-resize-mode="expand"
        data-key="recordID"
        sort-mode="multiple"
        removable-sort
        :multi-sort-meta="tableSortMeta"
        @sort="onSort"
        @row-click="onRowClick"
        class="record-list-table"
        :pt="{
          column: {
            headerCell: {
              class: 'bg-emphasis text-muted-color font-semibold uppercase text-sm tracking-wide',
            },
          },
        }"
      >
        <template #empty>
          <div
            v-if="!loading"
            class="flex items-center justify-center p-4 text-muted-color text-center"
          >
            {{
              prefilterUnresolved
                ? $t('block.recordList.noRecordContext')
                : $t('block.recordList.noRecords')
            }}
          </div>
        </template>

        <!-- Selection checkbox column -->
        <Column
          v-if="canSelectRecords"
          selection-mode="multiple"
          header-style="width: 3rem"
          frozen
        />

        <!-- Data columns -->
        <!-- The last column takes the width the others leave, so they sit at their content's width -->
        <Column
          v-for="(col, ci) in columns"
          :key="col.name"
          :field="col.name"
          :sortable="columnsSortable && !col.isPath"
          :pt="{
            ...hiddenSortBadgePt,
            headerCell: {
              'data-field': col.name,
              style: ci === columns.length - 1 ? 'width: 100%' : undefined,
            },
            bodyCell: { 'data-field': col.name },
          }"
        >
          <!-- The header slot renders in place of PrimeVue's built-in title span,
               so it has to carry that span's class or the labels lose their
               weight. The mark goes inside it: header items are laid out with a
               flex gap that would otherwise push it away from the label. -->
          <template #header>
            <span class="p-datatable-column-title">
              {{ col.label }}
              <span
                v-if="showsRequiredMark(col)"
                v-tooltip.top="$t('field.required-field')"
                class="text-red-500"
                aria-hidden="true"
              >
                *
              </span>
            </span>
          </template>

          <!-- PrimeVue's own sort icons, drawn here so the icon can carry the sort hint -->
          <template #sorticon="{ sorted, sortOrder, class: iconClass }">
            <i
              v-tooltip.top="{
                value: sortTooltip(col),
                showDelay: 500,
                class: 'max-w-sm',
              }"
              :class="[
                'pi',
                sortingColumn === col.name
                  ? 'pi-spin pi-spinner'
                  : sortIconClass(sorted, sortOrder),
                iconClass,
              ]"
            />
            <Badge
              v-if="sortRank(col.name)"
              :value="sortRank(col.name)"
              size="small"
              class="p-datatable-sort-badge ms-1"
            />
          </template>

          <template #body="{ data }">
            <div v-if="shouldShowEditor(data, col)">
              <CInlineFieldEditor
                :key="`${getRecordKey(data)}:${editorGeneration[getRecordKey(data)] || 0}`"
                :field="col"
                :namespace="namespace"
                :model-value="data.values[col.name]"
                :class="{ 'rounded ring-1 ring-red-500': cellError(data, col) }"
                style="min-width: 200px"
                @update:model-value="onInlineFieldUpdate(data, col.name, $event)"
                @stage-files="onInlineFilesStaged(data, $event)"
                @click.stop
              />
              <small v-if="cellError(data, col)" class="block mt-1 text-red-500">
                {{ cellError(data, col) }}
              </small>
            </div>
            <div
              v-else
              class="group flex items-start gap-1 min-w-0"
              :class="{ 'whitespace-normal break-words min-w-64': isWrappedField(col) }"
            >
              <div v-if="col.isPath" class="flex flex-col gap-1 min-w-0">
                <CFieldViewer
                  v-for="(cell, ci) in pathCells(expanded, data, col)"
                  :key="ci"
                  :field="cell.field"
                  :record="cell.record"
                  :namespace="namespace"
                  :extra-options="viewerOptions"
                  :data-record-link="cell.field?.kind === 'Record' || undefined"
                />
              </div>
              <CFieldViewer
                v-else
                :field="col"
                :record="data"
                :namespace="namespace"
                :extra-options="viewerOptions"
                :data-record-link="col.kind === 'Record' || undefined"
              />
              <div
                v-if="showInlineActions(col, data)"
                class="flex items-center opacity-0 group-hover:opacity-100 transition-opacity shrink-0"
              >
                <Button
                  v-if="options.inlineRecordEditEnabled && canInlineEdit(data, col)"
                  v-tooltip.top="$t('block.recordList.record.tooltip.edit')"
                  icon="pi pi-pencil"
                  text
                  rounded
                  size="small"
                  severity="secondary"
                  class="w-6 h-6 p-0 mt-0.5"
                  @click.stop="editInline(data, col)"
                />
                <Button
                  v-if="showInlineFilter(col)"
                  v-tooltip.top="$t('block.recordList.filterByValue')"
                  icon="pi pi-filter"
                  text
                  rounded
                  size="small"
                  severity="secondary"
                  class="w-6 h-6 p-0 mt-0.5"
                  @click.stop="filterByValue(data, col)"
                />
                <Button
                  v-if="showCopyFieldButton(data, col)"
                  v-tooltip.top="$t('block.recordList.tooltip.copy')"
                  icon="pi pi-copy"
                  text
                  rounded
                  size="small"
                  severity="secondary"
                  class="w-6 h-6 p-0 mt-0.5"
                  @click.stop="copyFieldValue(data, col)"
                />
              </div>
            </div>
          </template>
        </Column>

        <!-- Actions column: save/discard when dirty, ellipsis menu otherwise -->
        <Column
          v-if="options.editable || options.inlineRecordEditEnabled || hasRowActions"
          header-style="width: 5rem"
          :pt="{
            headerCell: { class: 'border-s-0' },
            bodyCell: { class: 'px-2 py-1 border-s-0' },
          }"
          frozen
          align-frozen="right"
        >
          <template #body="{ data, index }">
            <div class="flex items-center justify-end gap-1">
              <!-- Inline save/discard (only when row is dirty) -->
              <template
                v-if="(options.editable || options.inlineRecordEditEnabled) && showSaveAction(data)"
              >
                <Button
                  v-tooltip.top="$t('block.recordList.tooltip.saveChanges')"
                  icon="pi pi-check"
                  text
                  size="small"
                  severity="primary"
                  :loading="processingRecords[getRecordKey(data)] === 'save'"
                  :disabled="!!processingRecords[getRecordKey(data)]"
                  @click.stop="handleSaveInline(data, index)"
                />
                <Button
                  v-tooltip.top="$t('block.recordList.tooltip.discardChanges')"
                  icon="pi pi-times"
                  text
                  size="small"
                  severity="secondary"
                  :loading="processingRecords[getRecordKey(data)] === 'deny'"
                  :disabled="!!processingRecords[getRecordKey(data)]"
                  @click.stop="handleDenyInline(data, index)"
                />

                <Divider v-if="hasRowActions" layout="vertical" class="mx-1 h-5" />
              </template>

              <!-- Row action menu button (always visible for dirty rows) -->
              <Button
                v-if="hasRowActions"
                icon="pi pi-ellipsis-v"
                text
                size="small"
                severity="secondary"
                :class="showSaveAction(data) ? '' : 'row-action-btn'"
                @click.stop="openRowMenu($event, data)"
              />
            </div>
          </template>
        </Column>
      </DataTable>
    </div>

    <template v-if="recordListModule && showFooter" #footer>
      <!-- Summaries: the author's, then the ones the user added -->
      <div
        v-if="showSummaries"
        class="flex items-center flex-wrap border-b text-sm"
        data-test-id="record-list-summaries"
      >
        <div
          v-for="(summary, si) in listSummaries"
          :key="si"
          class="flex items-center border-e"
          data-test-id="record-list-summary"
        >
          <Button
            v-if="summary.custom"
            text
            size="small"
            severity="secondary"
            class="whitespace-normal break-words text-start"
            @click="openCustomSummary(summary)"
          >
            <span class="font-medium">{{ summary.label }}:</span>
            <i v-if="loading" class="pi pi-spin pi-spinner text-muted-color" />
            <span v-else>{{ summary.value }}</span>
          </Button>
          <div v-else class="flex items-center gap-1 px-3 py-2 whitespace-normal break-words">
            <span class="font-medium">{{ summary.label }}:</span>
            <i v-if="loading" class="pi pi-spin pi-spinner text-muted-color" />
            <span v-else>{{ summary.value }}</span>
          </div>
        </div>

        <Button
          v-if="options.customSummaries"
          v-tooltip.top="$t('block.recordList.summaries.customSummaries.add.tooltip')"
          :label="$t('block.recordList.summaries.customSummaries.add.label')"
          icon="pi pi-plus"
          text
          size="small"
          severity="secondary"
          class="m-1"
          data-test-id="record-list-summary-add"
          @click="openCustomSummary()"
        />
      </div>

      <div v-if="showPagination" class="flex items-center flex-wrap gap-2 px-3 py-2">
        <div class="flex items-center text-sm">
          <span v-if="options.showTotalCount !== false" class="whitespace-nowrap text-muted-color">
            {{ paginationRangeText }}
          </span>

          <Divider
            v-if="options.showRecordPerPageOption && options.showTotalCount !== false"
            layout="vertical"
          />

          <!-- Page size selector -->
          <div
            v-if="options.showRecordPerPageOption"
            class="flex items-center gap-2 whitespace-nowrap"
          >
            <span class="text-muted-color">
              {{ $t('block.recordList.pagination.recordsPerPage') }}
            </span>
            <CInputSelect
              v-model="currentPerPage"
              :options="pageSizeOptions"
              option-label="label"
              option-value="value"
              size="small"
              class="w-24"
              @change="onPageSizeChange"
            />
          </div>
        </div>

        <div v-if="!options.hidePaging" class="ms-auto flex items-center flex-wrap gap-2">
          <!-- Numbered pages: the first, the last and the ones around the current -->
          <div
            v-if="numberedPaging"
            class="flex items-center flex-wrap gap-1"
            data-test-id="record-list-pages"
          >
            <template v-for="link in pageLinks" :key="link.key">
              <span v-if="link.gap" class="px-1 text-muted-color">…</span>
              <Button
                v-else
                :label="String(link.page)"
                size="small"
                :severity="link.current ? 'primary' : 'secondary'"
                :outlined="!link.current"
                :aria-current="link.current ? 'page' : undefined"
                @click="goToPage(link.page)"
              />
            </template>
          </div>
          <CPager
            :has-prev="hasPrevPage"
            :has-next="hasNextPage"
            @first="goToFirstPage"
            @prev="goToPrevPage"
            @next="goToNextPage"
          />
        </div>
      </div>
    </template>

    <!-- A summary of the user's own -->
    <CDialog
      v-model:visible="customSummaryVisible"
      :title="$t('block.recordList.summaries.customSummaries.label')"
      size="sm"
    >
      <div class="flex flex-col gap-3">
        <CFormGroup :label="$t('block.recordList.summaries.param.label.label')">
          <InputText
            v-model="customSummaryDraft.label"
            :placeholder="$t('block.recordList.summaries.param.label.placeholder')"
            class="w-full"
          />
        </CFormGroup>
        <CFormGroup :label="$t('block.recordList.summaries.param.field.label')">
          <CInputSelect
            v-model="customSummaryDraft.field"
            :options="summaryFieldOptions"
            option-label="label"
            option-value="name"
            :placeholder="$t('block.recordList.summaries.param.field.placeholder')"
            :hide-search="false"
            class="w-full"
          />
        </CFormGroup>
        <CFormGroup :label="$t('block.recordList.summaries.param.metric.label')">
          <CInputSelect
            v-model="customSummaryDraft.metric"
            :options="summaryMetrics"
            option-label="label"
            option-value="value"
            :placeholder="$t('block.recordList.summaries.param.metric.placeholder')"
            class="w-full"
          />
        </CFormGroup>
      </div>
      <template #footer>
        <div class="flex items-center w-full gap-2">
          <Button
            v-if="customSummaryIndex !== -1"
            :label="$t('general.label.delete')"
            severity="danger"
            text
            size="small"
            @click="deleteCustomSummary"
          />
          <div class="flex-1" />
          <Button
            :label="$t('general.label.cancel')"
            severity="secondary"
            text
            size="small"
            @click="customSummaryVisible = false"
          />
          <Button
            :label="$t('general.label.save')"
            size="small"
            :disabled="
              !customSummaryDraft.label || !customSummaryDraft.field || !customSummaryDraft.metric
            "
            @click="saveCustomSummary"
          />
        </div>
      </template>
    </CDialog>

    <!-- One record's values, opened from the inline pencil when other fields may be added -->
    <CBulkRecordEditModal
      v-if="inlineEditModal.record"
      v-model:visible="inlineEditModal.visible"
      :module="recordListModule"
      :namespace="namespace"
      :target="{ recordID: [inlineEditModal.record.recordID] }"
      :selected-fields="inlineEditModal.fields"
      :initial-record="inlineEditModal.record"
      :modal-title="$t('block.recordList.inlineEdit.modal.title')"
      allow-add-field
      @save="fetchRecords(true)"
    />

    <!-- Configure Fields modal -->
    <CDialog
      v-model:visible="showFieldPickerModal"
      :title="$t('block.recordList.configureFields')"
      size="lg"
      :contentStyle="{ minHeight: 'min(60vh, 32rem)' }"
      @hide="cancelFieldPicker"
    >
      <CFieldPicker
        :all-fields="columnPickerFields"
        :model-value="localFieldNames"
        list-class="max-h-[32rem]"
        :available-label="$t('field.selector.available')"
        :selected-label="$t('field.selector.selected')"
        :select-all-label="$t('field.selector.selectAll')"
        :unselect-all-label="$t('field.selector.unselectAll')"
        :search-placeholder="$t('general.label.search')"
        :no-items-label="$t('field.no-items-found')"
        @update:model-value="localFieldNames = $event"
      />
      <template #footer>
        <div class="flex justify-end gap-2">
          <Button
            :label="$t('general.label.cancel')"
            severity="secondary"
            text
            size="small"
            @click="cancelFieldPicker"
          />
          <Button :label="$t('general.label.apply')" size="small" @click="applyFieldPicker" />
        </div>
      </template>
    </CDialog>

    <!-- Row action menu (teleported) -->
    <Menu :key="rowMenuKey" ref="rowMenuRef" :model="rowMenuItems" :popup="true">
      <template #item="{ item, props }">
        <router-link v-if="item.route" v-slot="{ href, navigate }" :to="item.route" custom>
          <a v-ripple :href="href" v-bind="props.action" @click="navigate">
            <span :class="item.icon" />
            <span class="ms-2">{{ item.label }}</span>
          </a>
        </router-link>
        <a v-else v-ripple v-bind="props.action" :class="item.class">
          <span :class="item.icon" />
          <span class="ms-2">{{ item.label }}</span>
        </a>
      </template>
    </Menu>
  </PageBlock>

  <CSaveConflictDialog
    :visible="conflict.open.value"
    :subject="$t('general.editor.conflict.subject.record')"
    :conflict="conflict.conflict.value"
    :busy="conflict.busy.value"
    @keep="conflict.keepEditing()"
    @overwrite="handleOverwrite"
    @reload="conflict.reload()"
  />
</template>

<script setup>
import axios from 'axios'
import { computed, inject, nextTick, onBeforeUnmount, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { compose, validator } from '@planetcrust/human-js'
import {
  components,
  useConfirmDelete,
  useGrowOnlyColumns,
  usePermissions,
  useTableBusy,
  useUserResolver,
  useSaveConflict,
  usePresence,
  isStaleError,
} from '@planetcrust/human-vue'
const {
  CEmptyState,
  CFieldPicker,
  CFieldViewer,
  CInputSearch,
  CInputSelect,
  CPager,
  CSaveConflictDialog,
  CSegmented,
  CValueUnset,
} = components
import { useModuleStore } from '@planetcrust/human-vue'
import { useRecordStore } from '@planetcrust/human-vue'
import { useReminderStore } from '@/reminders/store'
import PageBlock from './PageBlock.vue'
import { usePageStore } from '@planetcrust/human-vue'
import CBulkRecordEditModal from './CBulkRecordEditModal.vue'
import CInlineFieldEditor from './CInlineFieldEditor.vue'
import {
  mergeAttachmentIDs,
  uploadRecordAttachment,
} from '@/sections/compose/lib/record-attachments'
import {
  fieldLabeller,
  partitionSaveErrors,
  saveWarnings,
} from '@/sections/compose/lib/record-errors'
import AutomationButtons from '../Shared/AutomationButtons.vue'
import { PREVIEW_RECORD_LIST_OPTIONS, useBlockPreview } from '../preview'
import RecordListFilter from '../../Common/RecordListFilter.vue'
import RecordImporter from '../../Public/Record/Importer/index.vue'
import RecordExporter from '../../Public/Record/Exporter/index.vue'
import {
  evaluatePrefilter,
  usesRecordVariables,
  queryToFilter,
  getFieldFilter,
  convertRecordListFilter,
  orderFilterRows,
  formatActiveFilterOperator,
  isBetweenOperator,
  isValuelessOperator,
  recordListFilterStorageKey,
  recordListPresetsStorageKey,
  recordListRecordStateStorageKey,
} from '../../../lib/record-filter'
import { parseSortExpression, sortExpression } from '../../../lib/record-sort'
import {
  listColumns,
  pathCells,
  pathFilterOperators,
  pathLabel,
  pathLabelTargets,
  pathPickerFields,
} from '../../../lib/record-paths'

const props = defineProps({
  block: {
    type: Object,
    required: true,
  },
  namespace: {
    type: Object,
    default: () => ({}),
  },
  page: {
    type: Object,
    default: () => ({}),
  },
  record: {
    type: Object,
    default: undefined,
  },
})

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()
const $ComposeAPI = inject('$ComposeAPI')
const $Auth = inject('$Auth', {})
const $eventBus = inject('$eventBus', null)
const $toast = inject('$toast')
const moduleStore = useModuleStore()
const recordStore = useRecordStore()
const { resolveUsers } = useUserResolver()
const pageStore = usePageStore()
const reminderStore = useReminderStore()

// Injectable route resolver — allows admin views to override routes
// Default: public page routes using recordPageID
const $recordRoutes = inject('$recordRoutes', null)

const loading = ref(false)
const { masked, sortingColumn, sortStarted } = useTableBusy(loading)
const records = ref([])
// Values reached through the path columns, per record of the current page:
// { recordID: { 'account.industry': ['Tech'] } }. Kept apart from the records
// so nothing of it is ever saved.
const expanded = shallowRef({})
const totalRecords = ref(0)
const searchInput = ref('')
const searchQuery = ref('')
// Columns the user sorted by, in the order they were picked: [{ field, order }].
// null until the user sorts, which keeps the presort; [] once they clear every column.
const multiSortMeta = ref(null)

// Record list filter state
const recordListFilter = ref([])
const presetMenuRef = ref(null)
// Read off the block rather than the options computed: an initial value is
// wanted before anything reactive has run.
// The record state a list fetches: 0 leaves deleted records out, 2 shows
// nothing else. Mirrors the report and the record list endpoints.
const DELETED_ONLY = 2

const initiallyShowingDeleted = !!props.block.options?.showDeletedRecordsInitially
// What the user chose through the filter (or the block's initial state); a
// metric tile's drill-down overrides it only while its chip is on the list.
const chosenDeleted = ref(initiallyShowingDeleted)
const showingDeletedRecords = ref(initiallyShowingDeleted)
const recordStateOptions = computed(() => [
  { key: 'existing', label: t('block.recordList.filter.records.existing'), icon: 'pi pi-list' },
  { key: 'deleted', label: t('block.recordList.filter.records.deleted'), icon: 'pi pi-trash' },
])
const selectedRecords = ref([])
const showBulkEditModal = ref(false)

// Pagination state — cursor based
const pageCursors = ref([]) // stack of previous page cursors
const nextPageCursor = ref(null)
const currentPageIndex = ref(0) // 0-based page index for display
// Every page's cursor, sent with the first page when the block numbers its pages
const pageNavigation = ref([])

// Summaries: the author's (for the user's roles), then the user's own, kept in
// this browser. Values arrive with the first page, keyed "<metric> <field>".
const summaryValues = ref({})
const customSummaries = ref([])
const customSummaryVisible = ref(false)
const customSummaryIndex = ref(-1)
const customSummaryDraft = ref({ label: '', field: '', metric: '' })

function customSummariesStorageKey() {
  return `recordListCustomSummaries-${props.page?.pageID || '0'}-${props.block.blockID}`
}

try {
  const stored = JSON.parse(localStorage.getItem(customSummariesStorageKey()) || '[]')
  if (Array.isArray(stored)) customSummaries.value = stored
} catch {
  // localStorage not available or invalid data
}

const listSummaries = computed(() => {
  const o = props.block.options || {}
  return [
    ...(o.summaries || []).filter(s => s.metric && s.field && isUserRoleMember(s.roles)),
    ...(o.customSummaries ? customSummaries.value : [])
      .filter(s => s.metric && s.field)
      .map(s => ({ ...s, custom: true })),
  ].map(s => {
    const name = `${s.metric} ${s.field}`
    return {
      custom: !!s.custom,
      name,
      label: s.label,
      field: s.field,
      metric: s.metric,
      value: summaryValues.value[name]?.value,
    }
  })
})

const summaryMetrics = computed(() =>
  ['sum', 'min', 'max', 'avg', 'emptyCount', 'notEmptyCount', 'uniqueCount'].map(value => ({
    value,
    label: t(`block.recordList.summaries.metrics.${value}.label`),
  })),
)

function openCustomSummary(summary) {
  customSummaryIndex.value = summary
    ? customSummaries.value.findIndex(s => s.field === summary.field && s.metric === summary.metric)
    : -1
  const current = customSummaries.value[customSummaryIndex.value]
  customSummaryDraft.value = current
    ? { label: current.label, field: current.field, metric: current.metric }
    : { label: '', field: '', metric: '' }
  customSummaryVisible.value = true
}

function persistCustomSummaries(next) {
  customSummaries.value = next
  try {
    if (next.length) {
      localStorage.setItem(customSummariesStorageKey(), JSON.stringify(next))
    } else {
      localStorage.removeItem(customSummariesStorageKey())
    }
  } catch {
    // localStorage not available
  }
  customSummaryVisible.value = false
  fetchRecords(true)
}

function saveCustomSummary() {
  const next = [...customSummaries.value]
  if (customSummaryIndex.value === -1) {
    next.push({ ...customSummaryDraft.value })
  } else {
    next.splice(customSummaryIndex.value, 1, { ...customSummaryDraft.value })
  }
  persistCustomSummaries(next)
}

function deleteCustomSummary() {
  if (customSummaryIndex.value === -1) return
  const next = [...customSummaries.value]
  next.splice(customSummaryIndex.value, 1)
  persistCustomSummaries(next)
}

// A perPage of 0 lists every record (the server's own cap applies)
function configuredPerPage(value) {
  const n = Number(value)
  return value != null && value !== '' && Number.isFinite(n) && n >= 0 ? n : 20
}

// Page size — always includes the configured perPage, deduped and sorted, All last
const pageSizeOptions = computed(() => {
  const configured = configuredPerPage(props.block.options?.perPage)
  const sizes = [...new Set([10, 20, 50, 100, configured])].sort((a, b) =>
    a === 0 ? 1 : b === 0 ? -1 : a - b,
  )
  return sizes.map(value => ({
    value,
    label: value === 0 ? t('block.recordList.pagination.all') : String(value),
  }))
})
const currentPerPage = ref(configuredPerPage(props.block.options?.perPage))

// Row action menu
const rowMenuRef = ref(null)
const rowMenuKey = ref(0)
const activeRowRecord = ref(null)

// Configure Fields modal
const showFieldPickerModal = ref(false)
const localFieldNames = ref((props.block.options?.fields || []).map(f => f.name ?? f))
// The block's own columns replace the user's pick whenever they change (the builder)
watch(
  () => JSON.stringify((props.block.options?.fields || []).map(f => f.name ?? f)),
  names => {
    localFieldNames.value = JSON.parse(names)
  },
)
let _fieldPickerSnapshot = []
let _fieldPickerApplied = false

function openFieldPicker() {
  _fieldPickerSnapshot = [...localFieldNames.value]
  _fieldPickerApplied = false
  showFieldPickerModal.value = true
}

function cancelFieldPicker() {
  if (!_fieldPickerApplied) {
    localFieldNames.value = _fieldPickerSnapshot
  }
  showFieldPickerModal.value = false
}

function applyFieldPicker() {
  _fieldPickerApplied = true
  showFieldPickerModal.value = false
}

// Inline editing — @Human-style dirty tracking
const dirtyRecords = reactive({})
const activeInlineEdits = ref(new Map())
const processingRecords = reactive({})
const processingDirtyRecords = ref('')

// Counter for temp IDs on newly added inline rows
let _tempIdCounter = 0
function getRecordKey(record) {
  return record.recordID || record._tempID || ''
}

// In the builder's preview the list keeps sorting, paging, filtering and
// search, but offers nothing that changes data or opens a record.
const inPreview = useBlockPreview()
const options = computed(() =>
  inPreview
    ? { ...(props.block.options || {}), ...PREVIEW_RECORD_LIST_OPTIONS }
    : props.block.options || {},
)

// Sync perPage from block options (e.g. configurator changes)
watch(
  () => options.value.perPage,
  val => {
    currentPerPage.value = configuredPerPage(val)
  },
)

// What the cell viewers read off the block: where a linked record opens
const viewerOptions = computed(() => ({
  recordSelectorDisplayOption: options.value.recordSelectorDisplayOption,
  fileSize: 'compact',
}))

// A column whose text wraps; textStyles.wrappedFields holds field names or IDs
function isWrappedField(col) {
  return (options.value.textStyles?.wrappedFields || []).some(
    ref => ref === col.name || (!!col.fieldID && ref === col.fieldID),
  )
}

// Resolve the module for this block
const recordListModule = computed(() => {
  const moduleID = options.value.moduleID
  if (!moduleID) return null
  return moduleStore.getByID(moduleID) || null
})

// The field linking a listed record to the page record. A legacy block marked
// linkToParent links through the first Record field pointing at the page's module.
const parentRefField = computed(() => {
  if (options.value.refField) return options.value.refField
  const pageModuleID = props.page?.moduleID
  if (!options.value.linkToParent || !pageModuleID || pageModuleID === '0') return undefined
  return recordListModule.value?.fields?.find(
    f => f.kind === 'Record' && f.options?.moduleID === pageModuleID,
  )?.name
})

// Find the record page for this module (page with matching moduleID)
// Disabled rather than hidden when there is no record page to open. Inline
// editing needs no destination, so it is never disabled in that mode.
const addRecordDisabled = computed(() => !options.value.editable && !recordPageID.value)

const recordPageID = computed(() => {
  // When using custom routes, we don't need a public record page
  if ($recordRoutes) return 'admin'

  const moduleID = recordListModule.value?.moduleID
  if (!moduleID) return null

  const pages = pageStore.set
  const page = (pages || []).find(p => p.moduleID === moduleID)
  return page?.pageID || null
})

// All module fields available for the field picker (regular + system)
const allModuleFields = computed(() => {
  if (!recordListModule.value) return []
  const regular = recordListModule.value.fields || []
  const system = (recordListModule.value.systemFields?.() || []).map(f => ({
    ...f,
    label: t(`field.system.${f.name}`, f.label || f.name),
    isSystem: true,
  }))
  return [...regular, ...system]
})

// The fields a summary of the user's own can measure
const summaryFieldOptions = computed(() =>
  allModuleFields.value.map(f => ({ name: f.name, label: f.label || f.name })),
)

function findModule(moduleID) {
  return moduleStore.getByID(moduleID)
}

// The Configure Fields choices: the module's fields, then the lookup columns
const columnPickerFields = computed(() => [
  ...allModuleFields.value,
  ...pathPickerFields(recordListModule.value, findModule, t),
])

const columnsSortable = computed(() => !options.value.hideSorting && !options.value.editable)
// Anything other than the presort is worth a way back to it
const sortResettable = computed(
  () =>
    columnsSortable.value &&
    multiSortMeta.value !== null &&
    (multiSortMeta.value.length > 0 || presortMeta.value.length > 0),
)

// The block's presort as columns: what the headers show while the user has picked none
const presortMeta = computed(() => parseSortExpression(options.value.presort))

// A copy each time, because PrimeVue edits the array it is handed in place
const tableSortMeta = computed(() =>
  (multiSortMeta.value ?? presortMeta.value).map(m => ({ ...m })),
)

// PrimeVue numbers every sorted key, including ones on columns the list does not
// show; the headers number only the shown ones, and only when two or more are sorted
const hiddenSortBadgePt = { pcSortBadge: { root: { style: { display: 'none' } } } }

const shownSortFields = computed(() => {
  const shown = new Set(columns.value.map(c => c.name))
  return tableSortMeta.value.map(m => m.field).filter(f => shown.has(f))
})

function sortRank(name) {
  return shownSortFields.value.length > 1 ? shownSortFields.value.indexOf(name) + 1 : 0
}

// Record and user fields are sorted by the stored ID, not the displayed value
function sortTooltip(col) {
  return ['Record', 'User'].includes(col.kind)
    ? t('block.recordList.sort.tooltipByID')
    : t('block.recordList.sort.tooltip')
}

function sortIconClass(sorted, sortOrder) {
  if (!sorted) return 'pi-sort-alt'
  return sortOrder > 0 ? 'pi-sort-amount-up-alt' : 'pi-sort-amount-down'
}

// Columns derived from block field config or module fields
// localFieldNames (user runtime selection) takes precedence over block options
const columns = computed(() => {
  if (!recordListModule.value) return []

  const activeNames = localFieldNames.value.length
    ? localFieldNames.value
    : (options.value.fields || []).map(f => f.name ?? f)

  if (activeNames.length === 0) {
    // Fallback: show first 5 fields
    return (recordListModule.value.fields || []).slice(0, 5)
  }

  return listColumns(recordListModule.value, activeNames, findModule, t)
})

const pathColumns = computed(() => columns.value.filter(c => c.isPath))
const filterablePathColumns = computed(() => pathColumns.value.filter(c => c.isFilterable))

// The expand parameter for the shown path columns
const expandPaths = computed(() => pathColumns.value.map(c => c.name).join(','))

// A path column shown after the page was fetched has nothing to draw until
// the page is fetched with it; not over unsaved inline edits, which a refetch
// would replace
watch(expandPaths, (paths, before) => {
  if (!paths || paths === before || Object.keys(dirtyRecords).length) return
  fetchRecords()
})

const tableRef = ref(null)
useGrowOnlyColumns(() => tableRef.value?.$el, [records, columns], {
  // The stretched last column is never held: measured at max-content its 100% width reads wider every time
  flexible: name => {
    const col = columns.value.find(c => c.name === name)
    return !!col && (isWrappedField(col) || col === columns.value.at(-1))
  },
})

// Pagination helpers
const hasPrevPage = computed(() => pageCursors.value.length > 0)
const hasNextPage = computed(() => !!nextPageCursor.value)

// "Showing X–Y of N" text
const paginationRangeText = computed(() => {
  const perPage = currentPerPage.value
  const count = totalRecords.value
  const from = currentPageIndex.value * perPage + 1
  const to = perPage > 0 ? Math.min(from + perPage - 1, count) : count
  return t('block.recordList.pagination.showing', { from, to, count })
})

// Numbered pages, for a block with full page navigation once the server sent them
const numberedPaging = computed(
  () =>
    !!options.value.fullPageNavigation &&
    currentPerPage.value > 0 &&
    pageNavigation.value.length > 0,
)

// The numbered page buttons, with a gap where pages are left out
const pageLinks = computed(() => {
  const count = pageNavigation.value.length
  const current = currentPageIndex.value + 1
  const links = []
  let last = 0
  for (let page = 1; page <= count; page++) {
    if (page !== 1 && page !== count && Math.abs(page - current) > 2) continue
    if (page - last > 1) links.push({ key: `gap-${page}`, gap: true })
    links.push({ key: page, page, current: page === current })
    last = page
  }
  return links
})

// The footer's paging row: navigation, the total or the page size picker
const showPagination = computed(
  () =>
    totalRecords.value > 0 &&
    (!options.value.hidePaging ||
      options.value.showTotalCount !== false ||
      !!options.value.showRecordPerPageOption),
)
const showSummaries = computed(
  () => listSummaries.value.length > 0 || !!options.value.customSummaries,
)
const showFooter = computed(() => showPagination.value || showSummaries.value)

// Permission-based helpers
const canSelectRecords = computed(() => options.value.selectable !== false)
const canDeleteSelected = computed(() => selectedRecords.value.some(r => r.canDeleteRecord))
// The selected rows the person may delete, and change; unsaved rows have no ID.
const savedRow = r => r.recordID && r.recordID !== '0'
const deletableSelected = computed(() =>
  selectedRecords.value.filter(r => r.canDeleteRecord && savedRow(r)),
)
const updatableSelected = computed(() =>
  selectedRecords.value.filter(r => r.canUpdateRecord && savedRow(r)),
)
const canRestoreSelected = computed(
  () => showingDeletedRecords.value && selectedRecords.value.some(r => r.canUndeleteRecord),
)
const canUpdateSelected = computed(() => updatableSelected.value.length > 0)
const hasRowActions = computed(() => {
  const o = options.value
  // View/Edit/Clone require a record page to navigate to
  const hasPageActions =
    recordPageID.value &&
    (!o.hideRecordViewButton || !o.hideRecordEditButton || !o.hideRecordCloneButton)
  // These actions don't require a record page
  const hasStandaloneActions =
    !o.hideRecordReminderButton || !o.hideRecordPermissionsButton || !o.hideRecordDeleteButton
  return hasPageActions || hasStandaloneActions
})

// Row action menu items — filtered by per-record permissions and configurator hide options
const rowMenuItems = computed(() => {
  const record = activeRowRecord.value
  const items = []
  // A deleted record is read-only until restored, so the row offers reading it
  // and putting it back — nothing that writes to it.
  const rowDeleted = !!record?.deletedAt

  if (recordPageID.value && record?.canReadRecord && !options.value.hideRecordViewButton) {
    items.push({
      label: t('block.recordList.record.tooltip.view'),
      icon: 'pi pi-eye',
      route: $recordRoutes
        ? $recordRoutes.view(recordListModule.value.moduleID, record.recordID)
        : {
            name: 'page.record',
            params: {
              pageID: recordPageID.value,
              recordID: record.recordID,
            },
          },
    })
  }

  if (
    recordPageID.value &&
    record?.canUpdateRecord &&
    !rowDeleted &&
    !options.value.hideRecordEditButton
  ) {
    items.push({
      label: t('block.recordList.record.tooltip.edit'),
      icon: 'pi pi-pencil',
      route: $recordRoutes
        ? $recordRoutes.edit
          ? $recordRoutes.edit(recordListModule.value.moduleID, record.recordID)
          : $recordRoutes.view(recordListModule.value.moduleID, record.recordID)
        : {
            name: 'page.record',
            params: {
              pageID: recordPageID.value,
              recordID: record.recordID,
            },
            query: { edit: '1' },
          },
    })
  }

  if (
    recordPageID.value &&
    recordListModule.value?.canCreateRecord &&
    !rowDeleted &&
    !options.value.hideRecordCloneButton
  ) {
    items.push({
      label: t('block.recordList.record.tooltip.clone'),
      icon: 'pi pi-copy',
      command: () => handleCloneRecord(record),
    })
  }

  if (record?.recordID && !rowDeleted && !options.value.hideRecordReminderButton) {
    items.push({
      label: t('reminder.add'),
      icon: 'pi pi-clock',
      command: () => createReminder(record),
    })
  }

  if (
    record?.recordID &&
    (record.canGrant ?? recordListModule.value?.canGrant) &&
    !options.value.hideRecordPermissionsButton
  ) {
    items.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () => {
        openPermissions({
          resource: `corteza::compose:record/${props.namespace.namespaceID}/${recordListModule.value.moduleID}/${record.recordID}`,
          title: record.recordID,
        })
      },
    })
  }

  if (!rowDeleted && record?.canDeleteRecord && !options.value.hideRecordDeleteButton) {
    if (items.length > 0) {
      items.push({ separator: true })
    }

    items.push({
      label: t('block.recordList.record.tooltip.delete'),
      icon: 'pi pi-trash',
      class: 'text-red-500',
      command: () => confirmDeleteRecord(record),
    })
  }

  if (rowDeleted && record?.canUndeleteRecord && !options.value.hideRecordDeleteButton) {
    if (items.length > 0) {
      items.push({ separator: true })
    }

    items.push({
      label: t('block.recordList.record.tooltip.restore'),
      icon: 'pi pi-replay',
      command: () => restoreRecord(record),
    })
  }

  return items
})

// Inline editing helpers
const dirtyRecordsCount = computed(() => Object.keys(dirtyRecords).length)

const showBulkSave = computed(() => {
  if (!options.value.editable) return false
  if (selectedRecords.value.length > 0) {
    const toSaveCount = selectedRecords.value.filter(r => showSaveAction(r)).length
    return toSaveCount > 0
  }
  return dirtyRecordsCount.value > 1
})

function rowClass(data) {
  return dirtyRecords[getRecordKey(data)] ? 'bg-yellow-50 dark:bg-yellow-950' : ''
}

// Whether a field list option (names, objects with a name, or legacy field IDs)
// includes the column; an empty list includes every column.
function listsColumn(list, col) {
  if (col.isPath) return false
  if (!list?.length) return true
  return list.some(f => {
    const ref = f?.name ?? f
    return ref === col.name || (!!col.fieldID && ref === col.fieldID)
  })
}

// A column Editable mode edits
function isEditModeField(col) {
  return listsColumn(options.value.editFields, col)
}

// A column the inline pencil edits
function isInlineEditField(col) {
  return listsColumn(options.value.inlineEditFields, col)
}

// A column the user can change from the list in either mode
function isEditableField(col) {
  return (
    (!!options.value.editable && isEditModeField(col)) ||
    (!!options.value.inlineRecordEditEnabled && isInlineEditField(col))
  )
}

function shouldShowEditor(data, col) {
  // A deleted record is read-only until restored
  if (data.deletedAt) return false
  if (col.isPath) return false
  if (options.value.editable && isEditModeField(col)) {
    return !data.recordID || data.recordID === '0' || data.canUpdateRecord !== false
  }
  const key = getRecordKey(data)
  const fields = activeInlineEdits.value.get(key)
  return fields && fields.has(col.name)
}

function canInlineEdit(data, col) {
  if (data.canUpdateRecord === false) return false
  if (data.deletedAt && !showingDeletedRecords.value) return false
  if (showingDeletedRecords.value) return false
  return isInlineEditField(col)
}

// The stored rows being edited inline, so the people on those records see
// that this person is editing them.
usePresence(
  () => {
    const nsID = props.namespace?.namespaceID
    const moduleID = options.value.moduleID
    if (!nsID || !moduleID) return []
    return [...activeInlineEdits.value.keys()]
      .filter(key => /^\d+$/.test(key) && key !== '0')
      .map(id => `corteza::compose:record/${nsID}/${moduleID}/${id}`)
  },
  { editing: () => activeInlineEdits.value.size > 0 },
)

// The record the inline pencil opened in the values dialog, and its first field
const inlineEditModal = reactive({ visible: false, record: null, fields: [] })

// The inline pencil: the cell becomes an editor, or, when the block lets other
// fields be added, the record opens in the values dialog on that field
function editInline(data, col) {
  if (options.value.inlineRecordEditAllowAddField && data.recordID && data.recordID !== '0') {
    inlineEditModal.record = data
    inlineEditModal.fields = [col.name]
    inlineEditModal.visible = true
    return
  }
  startInlineEdit(data, col)
}

function startInlineEdit(data, col) {
  const key = getRecordKey(data)
  let fields = activeInlineEdits.value.get(key)
  if (!fields) {
    fields = new Set()
    activeInlineEdits.value.set(key, fields)
  }
  fields.add(col.name)
}

function clearInlineEdits(record) {
  const key = getRecordKey(record)
  activeInlineEdits.value.delete(key)
}

// Validation errors per row, as { recordKey: { fieldName: message } }. Shown
// under the offending cell, the way the record editors show them under a field.
const rowErrors = reactive({})

function cellError(record, col) {
  return rowErrors[getRecordKey(record)]?.[col.name]
}

// Only worth marking a column required where the list can actually be edited.
function showsRequiredMark(col) {
  return !!col.isRequired && isEditableField(col)
}

function clearRowErrors(record, fieldName) {
  const errors = rowErrors[getRecordKey(record)]
  if (!errors) return
  if (fieldName) delete errors[fieldName]
  if (!fieldName || !Object.keys(errors).length) delete rowErrors[getRecordKey(record)]
}

// Required fields the user can actually fill from here. One that is required but
// not shown as a column has no cell to complain in, so it is left to the server —
// its message still reaches the user through the toast below.
function missingRequiredValues(record) {
  const errors = {}
  for (const field of columns.value) {
    if (!field.isRequired || !isEditableField(field)) continue
    if (validator.IsEmpty(record.values[field.name])) {
      errors[field.name] = t('field.required-field')
    }
  }
  return errors
}

// Map a rejected save onto the cells it came from. Anything that does not match a
// visible column is reported in the toast instead of vanishing into the console.
function reportSaveFailure(record, e, fallbackKey) {
  const key = getRecordKey(record)
  const shown = new Set(columns.value.map(c => c.name))
  const { fieldErrors, general } = partitionSaveErrors(e, {
    canShow: name => shown.has(name),
    labelOf: fieldLabeller(recordListModule.value),
  })

  if (Object.keys(fieldErrors).length) {
    rowErrors[key] = fieldErrors
    $toast?.toastWarning(t('general.notification.formErrors'))
  }

  if (general.length) {
    $toast?.toastDanger(general.join('\n'))
  } else if (!Object.keys(fieldErrors).length) {
    $toast?.toastErrorHandler(t(fallbackKey))(e)
  }
}

// A duplicate-detection rule that is not strict lets the save through and
// reports on it. The row is stored, so this warns rather than marking a cell.
function reportSaveWarnings(saved) {
  const warnings = saveWarnings(saved, { labelOf: fieldLabeller(recordListModule.value) })
  if (warnings.length) $toast?.toastWarning(warnings.join('\n'))
}

function onInlineFieldUpdate(record, fieldName, value) {
  record.values[fieldName] = value
  clearRowErrors(record, fieldName)
  onInlineFieldChange(record)
}

// Files picked in a File cell are only uploaded once the row is saved — a brand
// new row has no recordID to attach them to yet. Hold them per row until then.
// Not reactive: nothing renders from this, and the cells keep their own preview.
const stagedFiles = new Map()

function onInlineFilesStaged(record, { fieldName, files }) {
  const key = getRecordKey(record)
  const forRecord = stagedFiles.get(key)

  if (!files.length) {
    forRecord?.delete(fieldName)
    if (forRecord && !forRecord.size) stagedFiles.delete(key)
    return
  }

  if (forRecord) {
    forRecord.set(fieldName, files)
  } else {
    stagedFiles.set(key, new Map([[fieldName, files]]))
  }
  // A staged file is an unsaved change like any other — without this the row
  // never goes dirty and there is no save control to flush it with.
  onInlineFieldChange(record)
}

// A File cell keeps its staged files in local state that the saved record cannot
// reach, so it would go on showing them as pending next to the attachment they
// became. Bumping this remounts that row's editors on the values that persisted.
const editorGeneration = reactive({})

// Upload whatever the row staged and fold the attachment IDs into its values.
// Runs before the save so a new record claims its attachments on create: the
// upload endpoint accepts an empty recordID and the server binds them there.
// Reports whether anything was uploaded, since only then do the editors go stale.
async function applyStagedFiles(record) {
  const staged = stagedFiles.get(getRecordKey(record))
  if (!staged?.size) return false

  for (const [fieldName, files] of staged) {
    const ids = await Promise.all(
      files.map(file =>
        uploadRecordAttachment($ComposeAPI, {
          namespaceID: props.namespace.namespaceID,
          moduleID: recordListModule.value.moduleID,
          recordID: record.recordID || '',
          fieldName,
          file,
        }),
      ),
    )
    // setValue rather than a plain assignment: it normalises the value to the
    // field's own multiplicity, the same way the record editors write it.
    const field = recordListModule.value.fields.find(f => f.name === fieldName)
    record.setValue(fieldName, mergeAttachmentIDs(record.values[fieldName], ids, !!field?.isMulti))
  }
  return true
}

function refreshRowEditors(key) {
  editorGeneration[key] = (editorGeneration[key] || 0) + 1
}

function onInlineFieldChange(record) {
  const key = getRecordKey(record)
  if (!dirtyRecords[key]) {
    dirtyRecords[key] = true
  }
}

function showSaveAction(record) {
  if (!recordListModule.value) return false
  const key = getRecordKey(record)
  // New inline record (no recordID) always shows save action if module allows create
  if (!record.recordID || record.recordID === '0') return !!recordListModule.value.canCreateRecord
  if (!dirtyRecords[key]) return false
  return record.canUpdateRecord !== false
}

function addInlineRecord() {
  const r = new compose.Record(recordListModule.value, {})
  // Assign a temp ID so multiple new rows can be tracked independently
  r._tempID = `_new_${++_tempIdCounter}`

  // Prefill refField if present (links to parent record)
  if (parentRefField.value && props.record) {
    const refField = recordListModule.value.fields.find(f => f.name === parentRefField.value)
    if (refField?.isMulti) {
      r.values[parentRefField.value] = [props.record.recordID]
    } else {
      r.values[parentRefField.value] = props.record.recordID
    }
  }

  records.value.unshift(r)
  // Mark new row as dirty immediately so save/discard controls appear
  dirtyRecords[r._tempID] = true
}

async function handleSaveInline(record, index) {
  if (!recordListModule.value) return
  const key = getRecordKey(record)
  const isNew = !record.recordID || record.recordID === '0'

  const missing = missingRequiredValues(record)
  if (Object.keys(missing).length) {
    rowErrors[key] = missing
    $toast?.toastWarning(t('general.notification.formErrors'))
    return
  }

  processingRecords[key] = 'save'
  try {
    const uploaded = await applyStagedFiles(record)
    pendingRow = { record, index }
    const saved = isNew ? await recordStore.create(record) : await conflict.run()
    if (!saved) return
    reportSaveWarnings(saved)
    delete dirtyRecords[key]
    stagedFiles.delete(key)
    clearRowErrors(record)
    clearInlineEdits(record)
    const newRecord = new compose.Record(recordListModule.value, saved)
    records.value.splice(index, 1, newRecord)
    if (uploaded) refreshRowEditors(getRecordKey(newRecord))
  } catch (e) {
    console.error('Failed to save inline record:', e)
    reportSaveFailure(
      record,
      e,
      isNew ? 'notification.record.createFailed' : 'notification.record.updateFailed',
    )
  } finally {
    delete processingRecords[key]
  }
}

// The row a single save is for, kept for the conflict's reload and overwrite.
let pendingRow = null
let overwriting = false

// A row's save carries the stamp it was loaded with; another person's save in
// between opens the conflict dialog for that row. Reload takes the stored row
// and drops the edits; Overwrite runs the same save without the stamp.
const conflict = useSaveConflict({
  stamp: () => pendingRow?.record.updatedAt ?? pendingRow?.record.createdAt,
  save: updatedAt =>
    recordStore.update(pendingRow.record, { updatedAt: overwriting ? undefined : updatedAt }),
  reload: reloadPendingRow,
  inspect: async () => {
    const r = await recordStore.findByID({
      namespaceID: pendingRow.record.namespaceID,
      moduleID: pendingRow.record.moduleID,
      recordID: pendingRow.record.recordID,
      force: true,
    })
    return { updatedAt: r?.updatedAt }
  },
})

async function reloadPendingRow() {
  if (!pendingRow) return
  const { record } = pendingRow
  const key = getRecordKey(record)
  const fresh = await recordStore.findByID({
    namespaceID: record.namespaceID,
    moduleID: record.moduleID,
    recordID: record.recordID,
    force: true,
  })
  const index = records.value.findIndex(r => getRecordKey(r) === key)
  delete dirtyRecords[key]
  stagedFiles.delete(key)
  clearRowErrors(record)
  clearInlineEdits(record)
  if (index > -1) records.value.splice(index, 1, new compose.Record(recordListModule.value, fresh))
}

async function handleOverwrite() {
  if (!pendingRow) return
  overwriting = true
  conflict.keepEditing()
  try {
    const index = records.value.findIndex(r => getRecordKey(r) === getRecordKey(pendingRow.record))
    await handleSaveInline(pendingRow.record, index)
  } finally {
    overwriting = false
  }
}

async function handleDenyInline(record, index) {
  if (!recordListModule.value) return
  const key = getRecordKey(record)
  processingRecords[key] = 'deny'
  delete dirtyRecords[key]
  stagedFiles.delete(key)
  clearRowErrors(record)
  clearInlineEdits(record)
  const isNew = !record.recordID || record.recordID === '0'
  if (isNew) {
    records.value.splice(index, 1)
    delete processingRecords[key]
    return
  }
  try {
    const fresh = await recordStore.findByID({
      namespaceID: props.namespace.namespaceID,
      moduleID: recordListModule.value.moduleID,
      recordID: record.recordID,
      force: true,
    })
    records.value.splice(index, 1, fresh)
  } catch (e) {
    console.error('Failed to revert inline record:', e)
  } finally {
    delete processingRecords[key]
  }
}

async function handleSaveDirtyRecords() {
  if (!recordListModule.value) return
  // Collect: if rows selected, only those; otherwise all dirty
  const toSave = records.value.filter(r => {
    if (!showSaveAction(r)) return false
    if (selectedRecords.value.length > 0) {
      return selectedRecords.value.some(s => getRecordKey(s) === getRecordKey(r))
    }
    return true
  })
  if (!toSave.length) return

  processingDirtyRecords.value = 'save'
  let hasError = false
  let hasRequiredGap = false
  let staleRows = 0

  for (const record of toSave) {
    const key = getRecordKey(record)
    const index = records.value.findIndex(r => getRecordKey(r) === key)
    if (index === -1) continue
    const isNew = !record.recordID || record.recordID === '0'

    // Marked in place and skipped — the other rows still save.
    const missing = missingRequiredValues(record)
    if (Object.keys(missing).length) {
      rowErrors[key] = missing
      hasError = true
      hasRequiredGap = true
      continue
    }

    try {
      const uploaded = await applyStagedFiles(record)
      const saved = isNew
        ? await recordStore.create(record)
        : await recordStore.update(record, { updatedAt: record.updatedAt ?? record.createdAt })
      reportSaveWarnings(saved)
      delete dirtyRecords[key]
      stagedFiles.delete(key)
      clearRowErrors(record)
      clearInlineEdits(record)
      const newRecord = new compose.Record(recordListModule.value, saved)
      records.value.splice(index, 1, newRecord)
      if (uploaded) refreshRowEditors(getRecordKey(newRecord))
    } catch (e) {
      hasError = true
      // Someone else saved this row since it was loaded: it stays dirty, to be
      // saved on its own where the conflict dialog can ask.
      if (isStaleError(e)) {
        staleRows += 1
        continue
      }
      console.error('Failed to save record:', e)
      reportSaveFailure(
        record,
        e,
        isNew ? 'notification.record.createFailed' : 'notification.record.updateFailed',
      )
    }
  }

  processingDirtyRecords.value = ''
  if (hasRequiredGap) $toast?.toastWarning(t('general.notification.formErrors'))
  if (staleRows) $toast?.toastWarning(t('block.recordList.inlineEdit.staleRows', staleRows))
  if (!hasError) selectedRecords.value = []
}

async function handleDenyDirtyRecords() {
  if (!recordListModule.value) return
  const toDeny = records.value.filter(r => {
    if (!showSaveAction(r)) return false
    if (selectedRecords.value.length > 0) {
      return selectedRecords.value.some(s => getRecordKey(s) === getRecordKey(r))
    }
    return true
  })
  if (!toDeny.length) return

  processingDirtyRecords.value = 'deny'

  for (const record of [...toDeny]) {
    const key = getRecordKey(record)
    const index = records.value.findIndex(r => getRecordKey(r) === key)
    if (index === -1) continue
    delete dirtyRecords[key]
    clearInlineEdits(record)
    const isNew = !record.recordID || record.recordID === '0'
    if (isNew) {
      records.value.splice(index, 1)
      continue
    }
    try {
      const fresh = await recordStore.findByID({
        namespaceID: props.namespace.namespaceID,
        moduleID: recordListModule.value.moduleID,
        recordID: record.recordID,
        force: true,
      })
      records.value.splice(index, 1, fresh)
    } catch (e) {
      console.error('Failed to revert record:', e)
    }
  }

  processingDirtyRecords.value = ''
  selectedRecords.value = []
}

// Request cancellation
let cancelPendingRequest = null
// Which fetch is the latest, so one overtaken while it waits on labels drops its rows
let fetchSeq = 0

function abortPendingRequest() {
  if (cancelPendingRequest) {
    cancelPendingRequest()
    cancelPendingRequest = null
  }
}

// A prefilter reading record variables (${record.values.x}, ${ownerID}) can only be
// resolved on a record page. In the page builder or on a list page there is no record
// to interpolate, so the block lists nothing — evaluating anyway threw on the missing
// record, and dropping the prefilter would list the whole module instead.
const prefilterUnresolved = computed(
  () => !props.record && usesRecordVariables(options.value.prefilter || ''),
)

/**
 * Build the evaluated prefilter string from block options,
 * matching @Human's prepRecordList() logic.
 *
 * - Evaluates template expressions (${recordID}, ${ownerID}, ${userID})
 * - Handles refField for parent record linking
 */
function buildPrefilter() {
  const { prefilter } = options.value
  const refField = parentRefField.value
  const mod = recordListModule.value
  const filterParts = []

  if (prefilter && !prefilterUnresolved.value) {
    const record = props.record
    const user = $Auth?.user || {}
    const pf = evaluatePrefilter(prefilter, {
      record,
      user,
      recordID: record?.recordID || '0',
      ownerID: record?.ownedBy || '0',
      userID: user?.userID || '0',
    })
    filterParts.push(`(${pf})`)
  }

  // Handle refField — links to parent record
  if (refField && props.record) {
    const refFieldObj = mod?.fields?.find(f => f.name === refField)
    if (refFieldObj && refFieldObj.isMulti) {
      filterParts.push(getFieldFilter(refField, 'Record', props.record.recordID, 'IN'))
    } else {
      filterParts.push(getFieldFilter(refField, 'Record', props.record.recordID, '='))
    }
  }

  if (drillDown.value?.prefilter) {
    filterParts.push(`(${drillDown.value.prefilter})`)
  }

  return filterParts.filter(Boolean).join(' AND ')
}

const selectedAllRecords = ref(false)

watch(selectedRecords, newVal => {
  if (newVal.length === 0 || newVal.length < records.value.length) {
    selectedAllRecords.value = false
  }
})

function clearSelection() {
  selectedRecords.value = []
  selectedAllRecords.value = false
}

const currentQuery = computed(() => {
  if (!recordListModule.value) return ''

  // An unresolvable record prefilter must not degrade into "no prefilter": every
  // consumer of this query (export, bulk actions, navigation) has to see an empty
  // set, not the whole module. recordID '0' is NoID, so nothing matches.
  if (prefilterUnresolved.value) return "recordID = '0'"

  const evaluatedPrefilter = buildPrefilter()

  let searchFields = []
  const searchableFieldConfig = options.value.searchableFields || []
  if (searchableFieldConfig.length > 0 && recordListModule.value.filterFields) {
    searchFields = recordListModule.value.filterFields(searchableFieldConfig)
  } else {
    searchFields = columns.value
  }

  const filterGroups = recordListFilter.value
    .map(g => ({ ...g, filter: convertRecordListFilter(g.filter || []) }))
    .filter(g => g.filter?.length)

  return queryToFilter(
    searchQuery.value || '',
    evaluatedPrefilter,
    searchFields,
    filterGroups,
    pathFilterOperators(recordListModule.value, findModule),
  )
})

// What a bulk action works on: the selected rows by ID, or everything the list's
// query matches once the whole result is selected. Unsaved rows have no ID.
const bulkTarget = computed(() =>
  selectedAllRecords.value
    ? { query: currentQuery.value }
    : {
        recordID: selectedRecords.value.map(r => r.recordID).filter(id => id && id !== '0'),
      },
)

// Bulk edit and delete send, of the selected rows, only those the person may
// change or delete; the whole result goes as its query, for the server to judge.
const bulkEditTarget = computed(() =>
  selectedAllRecords.value
    ? bulkTarget.value
    : { recordID: updatableSelected.value.map(r => r.recordID) },
)
const bulkDeleteTarget = computed(() =>
  selectedAllRecords.value
    ? bulkTarget.value
    : { recordID: deletableSelected.value.map(r => r.recordID) },
)

// What names a record in a sentence: its first text column's value, if any.
const recordName = r => {
  const col = columns.value.find(
    c => c.kind === 'String' && !c.isPath && String(r.values?.[c.name] ?? '').trim(),
  )
  return col ? String(r.values[col.name]).trim() : ''
}

// The confirmation of a bulk delete: how many go and, of the selected rows,
// which stay because the person may not delete them.
const bulkDeleteMessage = () => {
  const B = 'block.recordList.bulkDelete'
  if (selectedAllRecords.value) return t(`${B}.allPages`)
  const count = deletableSelected.value.length
  const selected = selectedRecords.value.filter(savedRow)
  const kept = selected.filter(r => !r.canDeleteRecord)
  if (!kept.length) return t(`${B}.restore`, { count }, count)
  const names = kept.map(recordName)
  const named =
    kept.length <= 3 && names.every(Boolean)
      ? t(`${B}.keptNamed`, { names: names.map(n => `“${n}”`).join(', ') }, kept.length)
      : t(`${B}.keptCount`, { count: kept.length }, kept.length)
  return [
    t(`${B}.someKept`, { count, selected: selected.length }),
    named,
    t(`${B}.restoreOthers`, { count }, count),
  ].join(' ')
}

// Fetch a flat list of record IDs for prev/next navigation (mirrors @Human's loadPaginationRecords)
async function loadNavigationIDs() {
  if (!recordListModule.value || prefilterUnresolved.value) return
  try {
    const sort = sortExpression(multiSortMeta.value, options.value.presort)
    const response = await $ComposeAPI.recordList({
      namespaceID: props.namespace.namespaceID,
      moduleID: recordListModule.value.moduleID,
      query: currentQuery.value,
      sort,
      limit: 50,
    })
    const ids = (response.set || []).map(r => r.recordID)
    recordStore.setNavigationIDs(ids)
  } catch {
    // non-critical, ignore
  }
}

// Linked records and users in the shown columns, fetched before the rows are
// swapped in so a page draws once, with labels, rather than as IDs first
async function resolveLabels(set, exp) {
  const waits = columns.value.map(field => {
    if (field.isPath) return null
    const ids = set.flatMap(r => {
      const v = field.isSystem ? r[field.name] : r.values?.[field.name]
      return (Array.isArray(v) ? v : [v]).filter(Boolean)
    })
    if (!ids.length) return null

    if (field.kind === 'Record' && field.options?.moduleID) {
      return recordStore.resolveRecordLabels({
        namespaceID: props.namespace.namespaceID,
        moduleID: field.options.moduleID,
        recordIDs: ids,
      })
    }
    if (field.kind === 'User') return resolveUsers(ids)
    return null
  })

  // Path columns whose target is itself a reference show labels too
  const targets = pathLabelTargets(exp, columns.value)
  for (const { moduleID, recordIDs } of targets.records) {
    waits.push(
      recordStore.resolveRecordLabels({
        namespaceID: props.namespace.namespaceID,
        moduleID,
        recordIDs,
      }),
    )
  }
  if (targets.users.length) waits.push(resolveUsers(targets.users))

  await Promise.allSettled(waits)
}

// Work a full refresh would throw away: selected rows, cells open for editing,
// unsaved values and files staged for upload.
function hasPendingWork() {
  return (
    selectedRecords.value.length > 0 ||
    activeInlineEdits.value.size > 0 ||
    dirtyRecordsCount.value > 0 ||
    stagedFiles.size > 0
  )
}

// The block's refresh: a timed one is skipped while there is pending work,
// the refresh button always reloads.
function onRefreshBlock({ manual = false } = {}) {
  if (!manual && hasPendingWork()) return
  fetchRecords(true)
}

// Fetch records with cancellation support
async function fetchRecords(resetCursor = false) {
  if (!recordListModule.value) return
  const seq = ++fetchSeq

  if (prefilterUnresolved.value) {
    console.warn(
      'Skipping record list: prefilter uses record variables outside a record page',
      options.value.prefilter,
    )
    abortPendingRequest()
    records.value = []
    expanded.value = {}
    totalRecords.value = 0
    nextPageCursor.value = null
    pageCursors.value = []
    pageNavigation.value = []
    summaryValues.value = {}
    currentPageIndex.value = 0
    loading.value = false
    return
  }

  abortPendingRequest()
  loading.value = true

  if (resetCursor) {
    pageCursors.value = []
    nextPageCursor.value = null
    currentPageIndex.value = 0
    selectedRecords.value = []
    // Clear inline editing state on full refresh
    Object.keys(dirtyRecords).forEach(k => delete dirtyRecords[k])
    Object.keys(rowErrors).forEach(k => delete rowErrors[k])
    activeInlineEdits.value.clear()
    stagedFiles.clear()
    Object.keys(processingRecords).forEach(k => delete processingRecords[k])
  }

  try {
    const sort = sortExpression(multiSortMeta.value, options.value.presort)

    // Build query using computed property
    const query = currentQuery.value

    // The current page's cursor; none on the first page
    const pageCursor = pageCursors.value.at(-1)

    // Page cursors and summaries come with the first page and hold for the rest
    const firstPage = !pageCursor
    const incPageNavigation = firstPage && !!options.value.fullPageNavigation
    const summaries = firstPage
      ? listSummaries.value.map(s => ({ name: s.metric, field: s.field }))
      : []

    const { response, cancel } = $ComposeAPI.recordListCancellable({
      namespaceID: props.namespace.namespaceID,
      moduleID: recordListModule.value.moduleID,
      query,
      sort,
      limit: currentPerPage.value,
      pageCursor,
      // deleted: 0 = only existing, 2 = only deleted
      deleted: showingDeletedRecords.value ? DELETED_ONLY : 0,
      // incTotal is only supported on the first page (no cursor); sending it with a
      // cursor causes a server error. Keep the total from the first page on subsequent pages.
      incTotal: !pageCursor,
      ...(incPageNavigation ? { incPageNavigation } : {}),
      ...(summaries.length ? { summaries: JSON.stringify(summaries) } : {}),
      ...(expandPaths.value ? { expand: expandPaths.value } : {}),
    })

    cancelPendingRequest = cancel
    const result = await response()
    cancelPendingRequest = null

    const mod = recordListModule.value
    const set = (result.set || []).map(r => new compose.Record(mod, r))

    const exp = result.expanded || {}
    await resolveLabels(set, exp)
    if (seq !== fetchSeq) return

    records.value = set
    expanded.value = exp
    if (result.filter?.total !== undefined) {
      totalRecords.value = result.filter.total
    } else if (!pageCursor) {
      totalRecords.value = set.length
    }

    if (firstPage) {
      pageNavigation.value = incPageNavigation ? result.filter?.pageNavigation || [] : []
      summaryValues.value = result.summaries || {}
    }

    // Store next page cursor
    nextPageCursor.value = result.filter?.nextPage || null
    loading.value = false
  } catch (error) {
    if (!axios.isCancel(error)) {
      console.error('Failed to fetch records for RecordList block:', error)
      $toast?.toastDanger(error?.message || t('notification.record.loadFailed'))
      records.value = []
      expanded.value = {}
      totalRecords.value = 0
      loading.value = false
    }
  }
}

const searchSubmittable = computed(
  () => (props.block.options?.searchSubmitMode || 'submit') !== 'typing',
)

const commitSearch = () => {
  if (searchQuery.value === searchInput.value) return
  searchQuery.value = searchInput.value
  fetchRecords(true)
}

// Search watcher — debounced commit in typing mode; in submit mode only commit on clear
let searchDebounceTimer = null
watch(searchInput, newVal => {
  if (searchSubmittable.value) {
    if (newVal === '') commitSearch()
    return
  }
  if (searchDebounceTimer) clearTimeout(searchDebounceTimer)
  searchDebounceTimer = setTimeout(commitSearch, 300)
})

// What a metric tile asked this list to show: its filter, the record state it
// counted, and the label to say so with. Held whole so the list can draw a chip
// for it and put itself back when the chip goes.
const drillDown = ref(null)

const offDrillDown = $eventBus?.on(`drill-down-recordList:${props.block.blockID}`, payload => {
  const prefilter = payload?.prefilter || ''
  const deleted = payload?.deleted || 0

  // A tile that narrows by nothing is asking for the whole module, which is
  // what clearing does — the "all records" tile reads as a reset, the chosen
  // record state included.
  if (!prefilter && !deleted) {
    chosenDeleted.value = false
    persistRecordState()
    clearDrillDown()
    return
  }

  // A tile that narrows by state alone is the switch's own choice; the switch
  // already shows what is on the list.
  if (!prefilter) {
    drillDown.value = null
    onRecordStateChange('deleted')
    return
  }

  drillDown.value = { label: payload?.name || payload?.value || '', prefilter, deleted }
  showingDeletedRecords.value = deleted === DELETED_ONLY
  fetchRecords(true)
})

function clearDrillDown() {
  drillDown.value = null
  showingDeletedRecords.value = chosenDeleted.value
  fetchRecords(true)
}

// Cleanup on unmount
onBeforeUnmount(() => {
  abortPendingRequest()
  if (searchDebounceTimer) clearTimeout(searchDebounceTimer)
  offDrillDown?.()
})

function onSort(event) {
  // In multiple mode the sort event names no column, so the header says which
  const field = event.originalEvent?.target?.closest('th')?.dataset.field
  let next = (event.multiSortMeta ?? []).map(m => ({ ...m }))

  // From the default sort, a click on a column it sorts descending would run past
  // descending and clear it on the first click: sort by it instead
  if (multiSortMeta.value === null && !next.length && field) next = [{ field, order: 1 }]

  multiSortMeta.value = next
  fetchRecords(true)
  sortStarted(field)
}

function resetSort() {
  multiSortMeta.value = null
  fetchRecords(true)
}

function onPageSizeChange() {
  fetchRecords(true)
}

function goToNextPage() {
  if (!nextPageCursor.value) return
  pageCursors.value.push(nextPageCursor.value)
  currentPageIndex.value++
  fetchRecords()
}

function goToPrevPage() {
  if (pageCursors.value.length === 0) return
  pageCursors.value.pop()
  currentPageIndex.value = Math.max(0, currentPageIndex.value - 1)
  fetchRecords()
}

// A numbered page: the cursors of the pages before it make the back stack
function goToPage(page) {
  const pages = pageNavigation.value
  if (page < 1 || page > pages.length || page - 1 === currentPageIndex.value) return
  pageCursors.value = pages.slice(1, page).map(p => p.cursor)
  currentPageIndex.value = page - 1
  fetchRecords()
}

function goToFirstPage() {
  if (pageCursors.value.length === 0) return
  pageCursors.value = []
  currentPageIndex.value = 0
  fetchRecords()
}

function onRowClick(event) {
  const record = event.data
  if (!record?.recordID) return

  // Don't navigate in inline editing mode — fields are edited in-place
  if (options.value.editable) return

  // Don't navigate if clicking on a checkbox or action button, or on a linked
  // record's value, which opens that record itself
  const target = event.originalEvent?.target
  if (target?.closest('.p-checkbox') || target?.closest('button')) return
  if (target?.closest('[data-record-link]')) return

  if (!recordPageID.value) return

  const displayOption = options.value.recordDisplayOption || 'sameTab'
  if (displayOption === 'doNothing') return

  const isEditMode = options.value.openRecordInEditMode && record.canUpdateRecord

  if (options.value.enableRecordPageNavigation !== false) {
    loadNavigationIDs()
  }

  if (displayOption === 'modal' && !$recordRoutes) {
    const query = {
      ...route.query,
      recordPageID: recordPageID.value,
      recordID: record.recordID,
    }
    if (isEditMode) {
      query.edit = '1'
    }
    router.push({ query })
    return
  }

  let routeObj
  if ($recordRoutes) {
    if (isEditMode && $recordRoutes.edit) {
      routeObj = $recordRoutes.edit(recordListModule.value.moduleID, record.recordID)
    } else {
      routeObj = $recordRoutes.view(recordListModule.value.moduleID, record.recordID)
      if (isEditMode) {
        routeObj.query = { ...(routeObj.query || {}), edit: '1' }
      }
    }
  } else {
    routeObj = {
      name: 'page.record',
      params: {
        pageID: recordPageID.value,
        recordID: record.recordID,
      },
    }
    if (isEditMode) {
      routeObj.query = { edit: '1' }
    }
  }

  if (displayOption === 'newTab') {
    const resolved = router.resolve(routeObj)
    window.open(resolved.href, '_blank')
  } else {
    router.push(routeObj)
  }
}

// Row actions
function openRowMenu(event, record) {
  activeRowRecord.value = record
  rowMenuKey.value++
  nextTick(() => {
    rowMenuRef.value.show(event)
  })
}

function buildRecordCreatePrefillQuery() {
  if (!parentRefField.value || !props.record?.recordID) return {}
  return {
    refField: parentRefField.value,
    refValue: props.record.recordID,
  }
}

function handleAddRecord() {
  if (!recordPageID.value) return

  const displayOption = options.value.addRecordDisplayOption || 'sameTab'
  const refQuery = buildRecordCreatePrefillQuery()

  if (displayOption === 'modal' && !$recordRoutes) {
    router.push({
      query: {
        ...route.query,
        recordPageID: recordPageID.value,
        recordID: '0',
        ...refQuery,
      },
    })
    return
  }

  const routeObj = $recordRoutes
    ? $recordRoutes.create(recordListModule.value.moduleID)
    : {
        name: 'page.record',
        params: {
          pageID: recordPageID.value,
          recordID: '0',
        },
      }

  if (Object.keys(refQuery).length > 0) {
    routeObj.query = { ...(routeObj.query || {}), ...refQuery }
  }

  if (displayOption === 'newTab') {
    const resolved = router.resolve(routeObj)
    window.open(resolved.href, '_blank')
  } else {
    router.push(routeObj)
  }
}

function handleCloneRecord(record) {
  if (!record || !recordPageID.value) return

  const displayOption = options.value.addRecordDisplayOption || 'sameTab'

  if (displayOption === 'modal' && !$recordRoutes) {
    router.push({
      query: {
        ...route.query,
        recordPageID: recordPageID.value,
        recordID: '0',
        cloneFromID: record.recordID,
      },
    })
    return
  }

  const routeObj = $recordRoutes
    ? $recordRoutes.create(recordListModule.value.moduleID, record.recordID)
    : {
        name: 'page.record',
        params: {
          pageID: recordPageID.value,
          recordID: '0',
        },
        query: { cloneFromID: record.recordID },
      }

  if (displayOption === 'newTab') {
    const resolved = router.resolve(routeObj)
    window.open(resolved.href, '_blank')
  } else {
    router.push(routeObj)
  }
}

// What a record with nothing in its columns is called: its module and the
// tail of its ID, "Ticket …4012".
function untitledRecordLabel(record) {
  const module = recordListModule.value?.name || recordListModule.value?.handle
  if (!module) return t('reminder.recordPageLink')
  return `${module} …${String(record.recordID).slice(-4)}`
}

function createReminder(record) {
  if (!record?.recordID) return

  const sourceField = (options.value.fields || [])
    .map(f => f.name ?? f)
    .find(name => {
      const value = record.values?.[name]
      return Array.isArray(value) ? value.length > 0 : !!value
    })

  const fieldValue = sourceField ? record.values?.[sourceField] : null
  const title = Array.isArray(fieldValue) ? fieldValue.join(', ') : fieldValue || ''
  const payload = {
    title,
  }

  if (recordPageID.value) {
    payload.link = {
      name: 'page.record',
      label: title || untitledRecordLabel(record),
      params: {
        slug: props.namespace.slug || props.namespace.namespaceID,
        pageID: recordPageID.value,
        recordID: record.recordID,
      },
    }
  }

  reminderStore.startCreate({
    resource: `compose:record:${record.recordID}`,
    payload,
  })
}

function confirmDeleteRecord(record) {
  if (!record?.recordID) return

  confirmDelete({
    message: t('block.record.confirmDelete'),
    header: t('block.recordList.record.tooltip.delete'),
    onConfirm: async () => {
      try {
        await recordStore.delete({
          namespaceID: props.namespace.namespaceID,
          moduleID: recordListModule.value.moduleID,
          recordID: record.recordID,
        })
        fetchRecords(true)
      } catch (e) {
        console.error('Failed to delete record:', e)
      }
    },
  })
}

async function restoreRecord(record) {
  if (!record?.recordID) return

  try {
    await recordStore.undelete({
      namespaceID: props.namespace.namespaceID,
      moduleID: recordListModule.value.moduleID,
      recordID: record.recordID,
    })
    $toast?.toastSuccess(t('notification.record.restoreSuccess'))
    fetchRecords(true)
  } catch (e) {
    console.error('Failed to restore record:', e)
    $toast?.toastErrorHandler(t('notification.record.restoreFailed'))(e)
  }
}

async function restoreSelected() {
  if (!selectedRecords.value.length && !selectedAllRecords.value) return
  loading.value = true
  try {
    await recordStore.bulkUndelete({
      namespaceID: props.namespace.namespaceID,
      moduleID: recordListModule.value.moduleID,
      ...bulkTarget.value,
    })
    selectedAllRecords.value = false
    selectedRecords.value = []
    $toast?.toastSuccess(t('notification.record.restoreBulkSuccess'))
    fetchRecords(true)
  } catch (e) {
    console.error('Failed to restore selected records:', e)
    $toast?.toastErrorHandler(t('notification.record.restoreBulkFailed'))(e)
  } finally {
    loading.value = false
  }
}

// Asks first, naming how many go; then deletes the rows the person may delete.
function deleteSelected() {
  if (!selectedRecords.value.length && !selectedAllRecords.value) return
  const all = selectedAllRecords.value
  const selected = all ? totalRecords.value : selectedRecords.value.filter(savedRow).length
  const count = all ? totalRecords.value : deletableSelected.value.length
  if (!count) return
  confirmDelete({
    header: t('block.recordList.bulkDelete.header', { count: selected }, selected),
    message: bulkDeleteMessage(),
    acceptProps: { label: t('block.recordList.bulkDelete.accept', { count }, count) },
    onConfirm: () => runBulkDelete(all),
  })
}

async function runBulkDelete(all) {
  loading.value = true
  try {
    await recordStore.bulkDelete({
      namespaceID: props.namespace.namespaceID,
      moduleID: recordListModule.value.moduleID,
      ...bulkDeleteTarget.value,
    })
    selectedRecords.value = []
    selectedAllRecords.value = false
    fetchRecords(true)
  } catch (e) {
    console.error('Failed to delete selected records:', e)
    loading.value = false
    $toast?.toastErrorHandler(
      t(all ? 'block.recordList.bulkDelete.refused' : 'notification.record.deleteBulkFailed'),
    )(e)
  }
}

$eventBus?.on('refetch-records', () => fetchRecords(true))

// Reload when module changes
watch(
  () => recordListModule.value?.moduleID,
  () => {
    // Load persisted filters when module changes
    loadStoredFilter()
    fetchRecords(true)
  },
  { immediate: true },
)

// Reload when the page record changes — the block stays mounted across record
// swaps, so a query built from the record (prefilter variables, refField) would
// otherwise keep showing the previous record's rows. This is also what recovers
// the list once a record arrives and prefilterUnresolved clears.
watch(
  () => props.record?.recordID,
  () => {
    if (!parentRefField.value && !usesRecordVariables(options.value.prefilter || '')) return
    fetchRecords(true)
  },
)

// --- Filter logic ---

const showFilterButton = computed(() => {
  if (options.value.hideFiltering) return false
  if (!recordListModule.value) return false
  return filterableFields.value.length > 0 || filterablePathColumns.value.length > 0
})

const filterableFields = computed(() => {
  if (!recordListModule.value) return []
  return (recordListModule.value.fields || []).filter(
    f => f.isFilterable && f.canReadRecordValue !== false,
  )
})

const filtersActive = computed(() => activeFilterDisplay.value.length > 0 || !!drillDown.value)

// Active filters display
const activeFilterDisplay = computed(() => {
  return (recordListFilter.value || []).filter(g => g.filter?.some(f => f.name))
})

const groupedActiveFilters = computed(() => {
  const groups = activeFilterDisplay.value.map((g, idx) => ({
    ...g,
    originalIndex: idx,
  }))

  // Segment groups by OR/AND connectors for display
  const segments = []
  let current = { groups: [], connector: null }
  for (let i = 0; i < groups.length; i++) {
    const g = groups[i]
    if (i > 0 && g.groupCondition === 'OR') {
      current.connector = 'OR'
      segments.push(current)
      current = { groups: [], connector: null }
    }
    current.groups.push(g)
  }
  if (current.groups.length) segments.push(current)
  return segments
})

// Resolves a filtered field for the active-filter chips.
//
// The filter builder offers system fields alongside the module's own
// (RecordListFilter.vue builds its list from both), so looking only at
// module.fields left every createdAt/ownedBy filter unresolved: the chip fell
// back to the raw field name and the raw stored value, showing
// "createdAt >= 2024-06-29T12:30:00.000Z" where a module field showed
// "Status = Open". System labels are translated the same way the builder does.
function getField(name) {
  if (!recordListModule.value) return null
  if (compose.isFieldPath(name)) return resolvePath(name)?.target || null

  return (
    recordListModule.value.fields.find(f => f.name === name) ||
    (recordListModule.value.systemFields?.() || []).find(f => f.name === name) ||
    null
  )
}

// The field instance is returned as-is above rather than copied with a
// translated label: a spread would drop its prototype, and with it formatValue()
// and isSystem, which are exactly what the viewer needs to render the value.
// The system-field label is translated here instead, as the builder does for its
// own picker.
function resolvePath(name) {
  return compose.resolveFieldPath(recordListModule.value, name, findModule)
}

function getFieldLabel(f) {
  if (compose.isFieldPath(f.name)) {
    const path = resolvePath(f.name)
    return path ? pathLabel(path, t) : f.label || f.name
  }

  const field = getField(f.name)
  if (!field) return f.label || f.name

  if (field.isSystem) {
    return t(`field.system.${field.name}`, field.label || field.name)
  }

  return field.label || field.name
}

function getFilterMockRecord(f, val) {
  const base = getField(f.name)

  // A path's value is drawn through the target field, which reads it by its own name
  if (compose.isFieldPath(f.name)) return { values: { [base?.name]: val } }

  let value = val
  if (base?.isMulti && !Array.isArray(value)) {
    value = value != null && value !== '' ? [value] : []
  }

  // A system field is read off the record itself, not out of values
  // (CFieldDateTimeViewer, CFieldUserViewer both branch on field.isSystem), so
  // the mock has to carry it in both places for the viewer to find it.
  const mock = { values: { [f.name]: value } }
  if (base?.isSystem) {
    mock[f.name] = value
  }

  return new compose.Record(recordListModule.value, mock)
}

function getOperatorLabel(op) {
  const key = formatActiveFilterOperator(op)
  return t(`block.recordList.filter.operatorLabels.${key}`)
}

function formatFilterValue(f) {
  if (isBetweenOperator(f.operator) && f.value) {
    return `${f.value.start || '?'} – ${f.value.end || '?'}`
  }
  if (Array.isArray(f.value)) return f.value.join(', ')
  return String(f.value ?? '')
}

function removeFilter(groupIndex, filterIndex) {
  const updated = JSON.parse(JSON.stringify(recordListFilter.value))
  updated[groupIndex].filter.splice(filterIndex, 1)
  if (!updated[groupIndex].filter.length) {
    updated.splice(groupIndex, 1)
  }
  recordListFilter.value = updated
  persistFilter()
  fetchRecords(true)
}

function onFilterChange(newFilter) {
  recordListFilter.value = newFilter
  persistFilter()
  fetchRecords(true)
}

function onFilterReset() {
  recordListFilter.value = []
  persistFilter()

  if (drillDown.value) {
    clearDrillDown()
    return
  }

  fetchRecords(true)
}

// --- Record state: existing or deleted records ---
function onRecordStateChange(state) {
  chosenDeleted.value = state === 'deleted'
  showingDeletedRecords.value = chosenDeleted.value
  persistRecordState()

  // A chip that asked for deleted records no longer describes what is on
  // screen once the state is changed by hand.
  if (drillDown.value?.deleted) drillDown.value = null

  fetchRecords(true)
}

// --- Inline value filtering ---

function showInlineActions(col, data) {
  return (
    (options.value.inlineRecordEditEnabled && canInlineEdit(data, col)) ||
    showInlineFilter(col) ||
    showCopyFieldButton(data, col)
  )
}

function showCopyFieldButton(data, col) {
  if (!options.value.inlineRecordCopyEnabled) return false
  if (!data) return false
  if (col.isPath) return false
  if (col.canReadRecordValue === false) return false
  if (shouldShowEditor(data, col)) return false
  const val = data.values?.[col.name]
  if (val === undefined || val === null) return false
  if (Array.isArray(val) && val.length === 0) return false
  if (val === '') return false
  return true
}

function formatFieldValueForClipboard(record, col) {
  const val = record?.values?.[col.name]
  if (val === undefined || val === null) return ''
  if (Array.isArray(val)) return val.map(v => (v == null ? '' : String(v))).join('\n')
  return String(val)
}

async function copyFieldValue(record, col) {
  const text = formatFieldValueForClipboard(record, col)
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
    } else {
      const ta = document.createElement('textarea')
      ta.value = text
      ta.style.position = 'fixed'
      ta.style.opacity = '0'
      document.body.appendChild(ta)
      ta.select()
      document.execCommand('copy')
      document.body.removeChild(ta)
    }
    $toast?.toastSuccess(t('block.recordList.tooltip.copySuccess'))
  } catch (e) {
    console.error('Failed to copy field value:', e)
    $toast?.toastErrorHandler(
      t('block.recordList.tooltip.copyError'),
      t('block.recordList.tooltip.copyErrorSummary'),
    )(e)
  }
}

function showInlineFilter(col) {
  if (options.value.hideFiltering) return false
  if (!options.value.inlineValueFiltering) return false
  if (col.isPath) return false
  return col.isFilterable !== false
}

function filterByValue(record, col) {
  const value = record.values?.[col.name]
  const newFilter = {
    name: col.name,
    kind: col.kind,
    operator: col.isMulti ? 'IN' : '=',
    value: Array.isArray(value) ? value[0] : value,
    condition: '',
  }

  // Add to existing filter or create a new group
  const updated = JSON.parse(JSON.stringify(recordListFilter.value))
  if (updated.length) {
    updated[0].filter.push(newFilter)
  } else {
    updated.push({ filter: [newFilter], groupCondition: 'OR' })
  }
  recordListFilter.value = updated
  persistFilter()
  fetchRecords(true)
}

// --- Filter persistence (localStorage) ---

// Scoped to the page as well as the block — see recordListFilterStorageKey.
//
// A function, not a computed: the moduleID watcher below runs with
// `immediate: true` from higher up in this setup block, so a `const` declared
// down here is still in its temporal dead zone when loadStoredFilter() first
// runs. The ReferenceError that produces lands in that function's catch —
// written for "localStorage not available" — and the saved filter silently
// never loads. A function declaration hoists, so the first call works.
function filterStorageKey() {
  return recordListFilterStorageKey(props.page?.pageID, props.block.blockID)
}

function persistFilter() {
  try {
    const key = filterStorageKey()
    if (recordListFilter.value.length) {
      localStorage.setItem(key, JSON.stringify(recordListFilter.value))
    } else {
      localStorage.removeItem(key)
    }
  } catch {
    // localStorage not available
  }
}

function loadStoredFilter() {
  try {
    const key = filterStorageKey()
    const stored = localStorage.getItem(key)
    if (stored) {
      recordListFilter.value = JSON.parse(stored)
    }
  } catch {
    // localStorage not available or invalid data
  }
  loadStoredRecordState()
}

function recordStateStorageKey() {
  return recordListRecordStateStorageKey(props.page?.pageID, props.block.blockID)
}

// Stored only while it differs from the block's own initial state
function persistRecordState() {
  try {
    const key = recordStateStorageKey()
    if (chosenDeleted.value !== initiallyShowingDeleted) {
      localStorage.setItem(key, chosenDeleted.value ? 'deleted' : 'existing')
    } else {
      localStorage.removeItem(key)
    }
  } catch {
    // localStorage not available
  }
}

function loadStoredRecordState() {
  if (!props.block.options?.showDeletedRecordsOption) return
  try {
    const stored = localStorage.getItem(recordStateStorageKey())
    if (stored === 'deleted' || stored === 'existing') {
      chosenDeleted.value = stored === 'deleted'
      showingDeletedRecords.value = chosenDeleted.value
    }
  } catch {
    // localStorage not available
  }
}

// --- Filter presets ---

// Page-scoped for the same reason the filter key is — see the helper's comment.
const userPresetsKey = computed(() =>
  recordListPresetsStorageKey(props.page?.pageID, props.block.blockID),
)
const userPresets = ref([])

// Load user presets from localStorage on init
try {
  const stored = localStorage.getItem(userPresetsKey.value)
  if (stored) userPresets.value = JSON.parse(stored)
} catch {
  // ignore
}

// Whether the user is in one of the roles; no roles means everyone.
function isUserRoleMember(roles = []) {
  if (!roles?.length) return true
  const userRoles = $Auth?.user?.roles || []
  return userRoles.some(roleID => roles.includes(roleID))
}

const allPresets = computed(() => {
  const adminPresets = (options.value.filterPresets || []).filter(
    p => p.name && isUserRoleMember(p.roles),
  )
  return [...adminPresets, ...userPresets.value.filter(p => p.name)]
})

const visiblePresets = computed(() => allPresets.value)

const presetMenuItems = computed(() => {
  return visiblePresets.value.map(preset => ({
    label: preset.name,
    command: () => onLoadFilterPreset(preset),
  }))
})

function onLoadFilterPreset(preset) {
  if (!preset.filter) return
  if (Array.isArray(preset.filter)) {
    recordListFilter.value = JSON.parse(JSON.stringify(preset.filter))
  } else {
    recordListFilter.value = []
  }
  persistFilter()
  fetchRecords(true)
}

function onSaveFilterPreset({ name, filter }) {
  if (!name) return
  userPresets.value = [...userPresets.value, { name, filter }]
  persistUserPresets()
}

function onDeleteFilterPreset(index) {
  // Admin presets come first in the combined list, so offset for user presets
  const adminCount = (options.value.filterPresets || []).filter(p => p.name).length
  const userIndex = index - adminCount
  if (userIndex >= 0 && userIndex < userPresets.value.length) {
    const updated = [...userPresets.value]
    updated.splice(userIndex, 1)
    userPresets.value = updated
    persistUserPresets()
  }
}

function persistUserPresets() {
  try {
    if (userPresets.value.length) {
      localStorage.setItem(userPresetsKey.value, JSON.stringify(userPresets.value))
    } else {
      localStorage.removeItem(userPresetsKey.value)
    }
  } catch {
    // localStorage not available
  }
}
</script>

<style scoped>
.record-list-table :deep(.p-datatable-tbody > tr) {
  cursor: pointer;
}

.record-list-table :deep(.p-datatable-tbody > tr > td) {
  vertical-align: top;
}

/* Data columns sit at their content's width, with room after it */
.record-list-table :deep(:is(th, td)[data-field]) {
  padding-inline-end: 3rem;
}

.record-list-table :deep(.row-action-btn) {
  opacity: 0;
  transition: opacity 0.15s ease;
}

.record-list-table :deep(.p-datatable-tbody > tr:hover .row-action-btn) {
  opacity: 1;
}

:deep(.p-datatable-gridlines .p-datatable-paginator-bottom) {
  border-width: 0;
}

:deep(.p-datatable-gridlines :is(.p-datatable-thead, .p-datatable-tbody) tr > :first-child) {
  border-inline-start: 0;
}

:deep(.p-datatable-gridlines :is(.p-datatable-thead, .p-datatable-tbody) tr > :last-child) {
  border-inline-end: 0;
}

:deep(.p-datatable-gridlines .p-datatable-thead > tr > th) {
  border-top: 0;
}

/* The sorted column's label reads primary, as in CResourceList */
.record-list-table :deep(th.p-datatable-column-sorted) {
  color: var(--p-primary-color);
}

:deep(.p-datatable-mask) {
  background: color-mix(in srgb, var(--p-content-background) 80%, transparent) !important;
}

:deep(.p-datatable-mask .p-icon-spin) {
  color: var(--p-primary-color);
}
</style>
