<template>
  <div class="flex flex-col gap-3">
    <CFormSection :title="$t('block.navigation.appearance')">
      <CFormSection :columns="2">
        <CFormGroup :label="$t('block.navigation.appearance')">
          <CInputSelect
            v-model="appearance"
            :options="appearanceOptions"
            option-label="label"
            option-value="value"
            class="w-full"
          />
        </CFormGroup>

        <CFormGroup :label="$t('block.navigation.alignment')">
          <CInputSelect
            v-model="alignment"
            :options="alignmentOptions"
            :disabled="justify === 'justify'"
            option-label="label"
            option-value="value"
            class="w-full"
          />
        </CFormGroup>

        <CFormGroup :label="$t('block.navigation.justify')">
          <CInputSelect
            v-model="justify"
            :options="justifyOptions"
            option-label="label"
            option-value="value"
            class="w-full"
          />
        </CFormGroup>
      </CFormSection>
    </CFormSection>

    <CFormSection>
      <CFormGroup :label="$t('block.navigation.navigationItems')">
        <template #actions>
          <Button
            :label="$t('general.label.add')"
            icon="pi pi-plus"
            severity="secondary"
            size="small"
            @click="addNavItem"
          />
        </template>

        <CListDetail
          v-model="navItemsModel"
          v-model:selected="selectedNavItem"
          draggable
          :empty-message="$t('block.navigation.itemsEmpty')"
        >
          <template #item="{ item, selected }">
            <span
              class="block w-full text-sm whitespace-normal break-words"
              :class="selected ? 'text-primary font-medium' : ''"
            >
              {{ itemLabel(item) || $t('block.navigation.newItem') }}
            </span>
          </template>

          <template #detail="{ item, index }">
            <div class="flex flex-col gap-2">
              <CFormGroup :label="$t('block.navigation.fieldLabel')">
                <InputText
                  :model-value="itemLabel(item)"
                  class="w-full"
                  @update:model-value="updateItemLabel(index, $event)"
                />
              </CFormGroup>

              <CFormGroup :label="$t('block.navigation.type')">
                <CInputSelect
                  :model-value="item.type"
                  :options="typeOptions"
                  option-label="label"
                  option-value="value"
                  class="w-full"
                  @update:model-value="updateNavItem(index, 'type', $event)"
                />
              </CFormGroup>

              <template v-if="item.type === 'url'">
                <CFormGroup :label="$t('block.navigation.url')">
                  <CInputExpression
                    :ref="el => (urlInputs[index] = el)"
                    :model-value="item.options?.item?.url || ''"
                    dialect="interpolation"
                    :scope="scope"
                    placeholder="https://"
                    @update:model-value="updateNavItemOption(index, 'url', $event)"
                  />
                  <CExpressionHint :scope="scope" @insert="urlInputs[index]?.insert($event)" />
                </CFormGroup>
                <CFormGroup :label="$t('block.navigation.target')">
                  <CInputSelect
                    :model-value="item.options?.item?.target || 'sameTab'"
                    :options="targetOptions"
                    option-label="label"
                    option-value="value"
                    class="w-full"
                    @update:model-value="updateNavItemOption(index, 'target', $event)"
                  />
                </CFormGroup>
              </template>

              <template v-else-if="item.type === 'compose'">
                <CFormGroup :label="$t('block.navigation.composePage')">
                  <CInputSelect
                    :model-value="item.options?.item?.pageID || null"
                    :options="pageOptions"
                    option-label="label"
                    option-value="value"
                    :placeholder="$t('block.navigation.selectPage')"
                    :hide-search="false"
                    show-clear
                    class="w-full"
                    @update:model-value="selectComposePage(index, $event)"
                  />
                </CFormGroup>
                <CFormGroup :label="$t('block.navigation.pageLayout')">
                  <CInputSelect
                    :model-value="item.options?.item?.pageLayoutID || null"
                    :options="layoutOptions(item.options?.item?.pageID)"
                    option-label="label"
                    option-value="value"
                    :placeholder="$t('block.navigation.defaultLayout')"
                    show-clear
                    :disabled="!item.options?.item?.pageID"
                    class="w-full"
                    @update:model-value="updateNavItemOption(index, 'pageLayoutID', $event || '')"
                  />
                </CFormGroup>
                <CFormGroup :label="$t('block.navigation.target')">
                  <CInputSelect
                    :model-value="item.options?.item?.target || 'sameTab'"
                    :options="targetOptions"
                    option-label="label"
                    option-value="value"
                    class="w-full"
                    @update:model-value="updateNavItemOption(index, 'target', $event)"
                  />
                </CFormGroup>
                <CInputToggleCard
                  v-if="subPages(item.options?.item?.pageID).length"
                  :model-value="!!item.options?.item?.displaySubPages"
                  :label="$t('block.navigation.displaySubPages')"
                  :description="$t('block.navigation.displaySubPagesDescription')"
                  @update:model-value="updateNavItemOption(index, 'displaySubPages', $event)"
                />
              </template>

              <template v-else-if="item.type === 'dropdown'">
                <CFormGroup :label="$t('block.navigation.drop')">
                  <CInputSelect
                    :model-value="item.options?.item?.align || 'bottom'"
                    :options="alignOptions"
                    option-label="label"
                    option-value="value"
                    class="w-full"
                    @update:model-value="updateNavItemOption(index, 'align', $event)"
                  />
                </CFormGroup>

                <CFormGroup :label="$t('block.navigation.dropdownItems')">
                  <template #actions>
                    <Button
                      :label="$t('general.label.add')"
                      icon="pi pi-plus"
                      size="small"
                      severity="secondary"
                      text
                      @click="addDropdownItem(index)"
                    />
                  </template>

                  <div
                    v-for="(dItem, dIndex) in item.options?.item?.dropdown?.items || []"
                    :key="dIndex"
                    class="border border-surface rounded-border p-2 flex flex-col gap-2"
                  >
                    <div class="flex items-center justify-between">
                      <CInputToggleCard
                        :model-value="!!dItem.delimiter"
                        :label="$t('block.navigation.delimiter')"
                        :description="$t('block.navigation.delimiterDescription')"
                        @update:model-value="updateDropdownItem(index, dIndex, 'delimiter', $event)"
                      />
                      <Button
                        icon="pi pi-trash"
                        text
                        rounded
                        size="small"
                        severity="danger"
                        @click="removeDropdownItem(index, dIndex)"
                      />
                    </div>

                    <InputText
                      :model-value="dItem.label || ''"
                      :placeholder="$t('block.navigation.fieldLabel')"
                      class="w-full"
                      size="small"
                      @update:model-value="updateDropdownItem(index, dIndex, 'label', $event)"
                    />
                    <CInputExpression
                      :ref="el => (dropdownUrlInputs[`${index}-${dIndex}`] = el)"
                      :model-value="dItem.url || ''"
                      dialect="interpolation"
                      :scope="scope"
                      placeholder="https://"
                      @update:model-value="updateDropdownItem(index, dIndex, 'url', $event)"
                    />
                    <CExpressionHint
                      :scope="scope"
                      @insert="dropdownUrlInputs[`${index}-${dIndex}`]?.insert($event)"
                    />
                    <CInputSelect
                      :model-value="dItem.target || 'sameTab'"
                      :options="targetOptions"
                      option-label="label"
                      option-value="value"
                      class="w-full"
                      size="small"
                      @update:model-value="updateDropdownItem(index, dIndex, 'target', $event)"
                    />
                  </div>
                </CFormGroup>
              </template>

              <CInputToggleCard
                :model-value="item.options?.enabled !== false"
                :label="$t('block.navigation.enabled')"
                :description="$t('block.navigation.enabledDescription')"
                @update:model-value="updateNavItemSetting(index, 'enabled', $event)"
              />

              <div class="grid grid-cols-2 gap-2">
                <CFormGroup :label="$t('block.navigation.textColor')">
                  <CInputColorPicker
                    :model-value="item.options?.textColor || ''"
                    show-text
                    @update:model-value="updateNavItemSetting(index, 'textColor', $event)"
                  />
                </CFormGroup>
                <CFormGroup :label="$t('block.navigation.backgroundColor')">
                  <CInputColorPicker
                    :model-value="item.options?.backgroundColor || ''"
                    show-text
                    @update:model-value="updateNavItemSetting(index, 'backgroundColor', $event)"
                  />
                </CFormGroup>
              </div>
            </div>
          </template>
        </CListDetail>
      </CFormGroup>
    </CFormSection>
  </div>
</template>

<script setup>
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { usePageLayoutStore, usePageStore } from '@planetcrust/human-vue'
import { NoID } from '@planetcrust/human-js'
import { useExpressionScope } from '@/sections/compose/composables/useExpressionScope'

const { CInputColorPicker, CInputExpression, CInputSelect, CInputToggleCard } = components

const { t } = useI18n()

const props = defineProps({
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
})

const urlInputs = ref([])
const dropdownUrlInputs = ref({})
const { scope } = useExpressionScope({ page: computed(() => props.page) })

const block = inject('blockDraft')

const pageStore = usePageStore()
const pageLayoutStore = usePageLayoutStore()

const typeOptions = [
  { value: 'url', label: t('block.navigation.url') },
  { value: 'compose', label: t('block.navigation.composePage') },
  { value: 'dropdown', label: t('block.navigation.dropdown') },
  { value: 'text-section', label: t('block.navigation.textSection') },
]

const appearanceOptions = [
  { value: 'tabs', label: t('block.navigation.tabs') },
  { value: 'pills', label: t('block.navigation.pills') },
  { value: 'small', label: t('block.navigation.small') },
]

const alignmentOptions = [
  { value: 'left', label: t('block.navigation.left') },
  { value: 'center', label: t('block.navigation.center') },
  { value: 'right', label: t('block.navigation.right') },
]

const justifyOptions = [
  { value: 'justify', label: t('block.navigation.justify') },
  { value: 'none', label: t('block.navigation.none') },
]

// Which side of its trigger a dropdown opens on.
const alignOptions = [
  { value: 'bottom', label: t('block.navigation.bottom') },
  { value: 'top', label: t('block.navigation.top') },
  { value: 'left', label: t('block.navigation.left') },
  { value: 'right', label: t('block.navigation.right') },
]

const targetOptions = [
  { value: 'sameTab', label: t('block.navigation.sameTab') },
  { value: 'newTab', label: t('block.navigation.newTab') },
]

const pageOptions = computed(() => {
  return (pageStore.set || []).map(p => ({
    value: p.pageID,
    label: p.title || p.handle || p.pageID,
  }))
})

// The layouts a chosen page can be opened on. Leaving it unset opens the one
// the page itself decides on.
function layoutOptions(pageID) {
  if (!pageID) return []
  return (pageLayoutStore.getByPageID?.(pageID) || []).map(l => ({
    value: l.pageLayoutID,
    label: l.meta?.title || l.handle || l.pageLayoutID,
  }))
}

// Sub-pages are what the display-sub-pages toggle would list; a page with none
// is not offered it.
function subPages(pageID) {
  if (!pageID) return []
  return (pageStore.set || []).filter(p => p.selfID === pageID && p.moduleID === NoID)
}

const navItems = computed(() => block.value.options?.navigationItems || [])

const navItemsModel = computed({
  get: () => navItems.value,
  set: items => updateOptions('navigationItems', items),
})

const selectedNavItem = ref(0)

const appearance = computed({
  get: () => block.value.options?.display?.appearance || 'tabs',
  set: v => updateOptions('display', { ...block.value.options?.display, appearance: v }),
})

const alignment = computed({
  get: () => block.value.options?.display?.alignment || 'left',
  set: v => updateOptions('display', { ...block.value.options?.display, alignment: v }),
})

const justify = computed({
  get: () => block.value.options?.display?.justify || 'none',
  set: v => updateOptions('display', { ...block.value.options?.display, justify: v }),
})

function updateOptions(key, value) {
  if (!block.value.options) block.value.options = {}
  block.value.options[key] = value
}

function addNavItem() {
  const items = [
    ...navItems.value,
    {
      type: 'url',
      options: { enabled: true, textColor: '', backgroundColor: '', item: { label: '', url: '' } },
    },
  ]
  updateOptions('navigationItems', items)
  selectedNavItem.value = items.length - 1
}

function updateNavItem(index, key, value) {
  const items = [...navItems.value]
  items[index] = { ...items[index], [key]: value }
  updateOptions('navigationItems', items)
}

// A dropdown keeps its label on the dropdown, every other item on the item.
function itemLabel(item) {
  const options = item.options?.item
  return (item.type === 'dropdown' ? options?.dropdown?.label : options?.label) || ''
}

function updateItemLabel(index, label) {
  const item = navItems.value[index]
  if (item?.type === 'dropdown') {
    const dropdown = item.options?.item?.dropdown || { items: [] }
    patchNavItemOption(index, { dropdown: { ...dropdown, label } })
  } else {
    patchNavItemOption(index, { label })
  }
}

// Colours and enabled sit on item.options, not inside item.options.item
function updateNavItemSetting(index, key, value) {
  const items = [...navItems.value]
  items[index] = { ...items[index], options: { ...items[index].options, [key]: value } }
  updateOptions('navigationItems', items)
}

// Update a field inside item.options.item
function updateNavItemOption(index, key, value) {
  patchNavItemOption(index, { [key]: value })
}

function patchNavItemOption(index, patch) {
  const items = [...navItems.value]
  items[index] = {
    ...items[index],
    options: {
      ...items[index].options,
      item: { ...items[index].options?.item, ...patch },
    },
  }
  updateOptions('navigationItems', items)
}

// Picking a page names the item after it, so a navigation item is never a
// blank link. A label the author typed is theirs and stays. The layout belongs
// to the page that was chosen, so it does not survive choosing another.
function selectComposePage(index, pageID) {
  const patch = { pageID, pageLayoutID: '' }
  const page = pageID ? pageStore.getByID?.(pageID) : null

  if (page && !navItems.value[index]?.options?.item?.label) {
    patch.label = page.title || page.handle || ''
  }
  if (!pageID) patch.displaySubPages = false

  patchNavItemOption(index, patch)
}

function addDropdownItem(index) {
  const items = [...navItems.value]
  const dropdown = items[index].options?.item?.dropdown || { items: [] }
  const dItems = [
    ...(dropdown.items || []),
    { label: '', url: '', target: 'sameTab', delimiter: false },
  ]
  items[index] = {
    ...items[index],
    options: {
      ...items[index].options,
      item: {
        ...items[index].options?.item,
        dropdown: { ...dropdown, items: dItems },
      },
    },
  }
  updateOptions('navigationItems', items)
}

function removeDropdownItem(index, dIndex) {
  const items = [...navItems.value]
  const dropdown = items[index].options?.item?.dropdown || {}
  const dItems = [...(dropdown.items || [])]
  dItems.splice(dIndex, 1)
  items[index] = {
    ...items[index],
    options: {
      ...items[index].options,
      item: {
        ...items[index].options?.item,
        dropdown: { ...dropdown, items: dItems },
      },
    },
  }
  updateOptions('navigationItems', items)
}

function updateDropdownItem(index, dIndex, key, value) {
  const items = [...navItems.value]
  const dropdown = items[index].options?.item?.dropdown || {}
  const dItems = [...(dropdown.items || [])]
  dItems[dIndex] = { ...dItems[dIndex], [key]: value }
  items[index] = {
    ...items[index],
    options: {
      ...items[index].options,
      item: {
        ...items[index].options?.item,
        dropdown: { ...dropdown, items: dItems },
      },
    },
  }
  updateOptions('navigationItems', items)
}
</script>
