<template>
  <CFormGroup>
    <template #label>
      <span class="inline-flex items-center gap-1">
        {{ $t('module.edit.config.uniqueValues.duplicationDetection') }}
        <i
          class="pi pi-info-circle text-orange-400 normal-case"
          v-tooltip="$t('module.edit.config.uniqueValues.tooltip.performance')"
        />
      </span>
    </template>
    <template #actions>
      <Button
        :label="$t('general.label.add')"
        icon="pi pi-plus"
        severity="secondary"
        size="small"
        @click="addNewConstraint"
      />
    </template>

    <CListDetail
      v-model="rules"
      v-model:selected="selectedRule"
      :empty-message="$t('module.edit.config.uniqueValues.empty')"
    >
      <template #item="{ item: rule, index, selected }">
        <span
          class="block w-full text-sm whitespace-normal break-words"
          :class="selected ? 'text-primary font-medium' : ''"
        >
          {{ ruleLabel(rule, index) }}
        </span>
      </template>

      <template #detail="{ item: rule, index }">
        <div class="flex flex-wrap items-end justify-between gap-4 mb-4">
          <CFormGroup :name="`rule_${index}_field`" class="flex-grow max-w-sm">
            <CInputSelect
              v-model="rule.currentField"
              :placeholder="$t('module.edit.config.uniqueValues.searchFields')"
              :options="filterFieldOptions(rule)"
              optionLabel="name"
              optionValue="name"
              class="w-full"
              @change="updateRuleConstraint(rule)"
            >
              <template #option="{ option }">
                {{ getOptionLabel(option) }}
              </template>
              <template #value="{ value, placeholder }">
                <span v-if="value">{{ getOptionLabel(getField(value)) }}</span>
                <span v-else class="text-muted-color">{{ placeholder }}</span>
              </template>
            </CInputSelect>
          </CFormGroup>

          <FormField :name="`rule_${index}_strict`" class="flex items-center gap-3">
            <label class="font-medium text-color mb-0">
              {{ $t('module.edit.config.uniqueValues.preventRecordsSave') }}
            </label>
            <ToggleSwitch v-model="rule.strict" />
          </FormField>
        </div>

        <p
          v-if="rule.constraints && rule.constraints.length > 1"
          class="text-sm text-muted-color mb-3 mt-0"
        >
          {{ $t('module.edit.config.uniqueValues.allFieldsMustMatch') }}
        </p>

        <DataTable
          v-if="rule.constraints && rule.constraints.length > 0"
          :value="rule.constraints"
          size="small"
          responsiveLayout="scroll"
          class="border border-surface"
        >
          <Column :header="$t('module.edit.config.uniqueValues.field')">
            <template #body="{ data }">
              {{ getOptionLabel(getField(data.attribute)) }}
            </template>
          </Column>

          <Column :header="$t('module.edit.config.uniqueValues.type')">
            <template #body="{ data }">
              {{ getField(data.attribute).kind }}
            </template>
          </Column>

          <Column :header="$t('module.edit.config.uniqueValues.valueModifiers')">
            <template #body="{ data }">
              <CInputSelect
                v-model="data.modifier"
                :options="modifierOptions"
                optionLabel="text"
                optionValue="value"
                size="small"
                class="w-full"
              />
            </template>
          </Column>

          <Column :header="$t('module.edit.config.uniqueValues.multiValues')">
            <template #body="{ data }">
              <CInputSelect
                v-model="data.multiValue"
                :options="multiValueOptions"
                optionLabel="text"
                optionValue="value"
                :disabled="!getField(data.attribute).isMulti"
                size="small"
                class="w-full"
              />
            </template>
          </Column>

          <Column headerStyle="width: 4rem" bodyClass="text-right">
            <template #body="{ index: cIndex }">
              <Button
                icon="pi pi-times"
                severity="secondary"
                text
                size="small"
                @click="rule.constraints.splice(cIndex, 1)"
              />
            </template>
          </Column>
        </DataTable>
      </template>
    </CListDetail>
  </CFormGroup>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { CInputSelect } = components

const module = inject('moduleDraft')

const { t } = useI18n()

// Safely ensure config paths exist
if (!module.value.config) module.value.config = {}
if (!module.value.config.recordDeDup) {
  module.value.config.recordDeDup = { enabled: false, rules: [] }
}

const selectedRule = ref(0)

const rules = computed({
  get() {
    return module.value.config.recordDeDup.rules || []
  },
  set(value) {
    module.value.config.recordDeDup.rules = value
  },
})

const modifierOptions = computed(() => {
  const ruleModifiers = rules.value.reduce((acc, { constraints }) => {
    if (!constraints) return acc
    constraints.forEach(({ modifier }) => {
      if (!acc.includes(modifier)) acc.push(modifier)
    })
    return acc
  }, [])

  return [
    { value: 'ignore-case', text: t('module.edit.config.uniqueValues.ignoreCase') },
    { value: 'fuzzy-match', text: t('module.edit.config.uniqueValues.fuzzyMatch'), legacy: true },
    { value: 'sounds-like', text: t('module.edit.config.uniqueValues.soundsLike'), legacy: true },
    { value: 'case-sensitive', text: t('module.edit.config.uniqueValues.caseSensitive') },
  ].filter(({ value, legacy }) => !legacy || ruleModifiers.includes(value))
})

const multiValueOptions = computed(() => {
  return [
    { value: 'one-of', text: t('module.edit.config.uniqueValues.oneOf') },
    { value: 'equal', text: t('module.edit.config.uniqueValues.equal') },
  ]
})

function addNewConstraint() {
  if (!module.value.config.recordDeDup.rules) {
    module.value.config.recordDeDup.rules = []
  }
  module.value.config.recordDeDup.rules.push({
    name: '',
    strict: true,
    constraints: [],
  })
  selectedRule.value = module.value.config.recordDeDup.rules.length - 1
}

// A rule is named by the fields it checks, or by its position until it has any.
function ruleLabel(rule, index) {
  const fields = (rule.constraints || []).map(c => getOptionLabel(getField(c.attribute)))
  return fields.length
    ? fields.join(', ')
    : t('module.edit.config.uniqueValues.uniqueValueConstraint', { index: index + 1 })
}

function updateRuleConstraint(rule) {
  const currentFieldName = rule.currentField
  const fieldObj = module.value.fields.find(({ name }) => name === currentFieldName)

  if (!fieldObj) {
    rule.currentField = undefined
    return
  }

  if (!rule.constraints) {
    rule.constraints = []
  }

  rule.constraints.push({
    attribute: fieldObj.name,
    modifier: 'case-sensitive',
    multiValue: 'equal',
    type: fieldObj.kind,
    isMulti: fieldObj.isMulti,
  })

  // Reset the selector UI state
  rule.currentField = undefined
}

function filterFieldOptions(rule) {
  const selectedFields = rule.constraints ? rule.constraints.map(({ attribute }) => attribute) : []
  return module.value.fields.filter(({ name }) => !selectedFields.includes(name))
}

function getField(attribute) {
  const field = module.value.fields.find(({ name }) => name === attribute)
  return field || {}
}

function getOptionLabel(fieldObj) {
  if (!fieldObj) return ''
  return fieldObj.label || fieldObj.name || fieldObj.kind || ''
}
</script>
