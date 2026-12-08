<template>
  <b-tab :title="$t('comment.label')">
    <b-form-group
      label-class="text-primary"
      :label="$t('general.module')"
    >
      <c-input-select
        v-model="options.moduleID"
        :options="filterModulesByRecord"
        label="name"
        :reduce="m => m.moduleID"
        :placeholder="$t('comment.module.placeholder')"
        default-value="0"
        required
      />
    </b-form-group>

    <div v-if="selectedModule">
      <b-form-group
        :label="$t('recordList.record.prefilterLabel')"
        label-class="text-primary"
      >
        <c-input-expression
          v-model.trim="options.filter"
          min-height="3.688rem"
          :suggestion-params="recordAutoCompleteParams"
          :placeholder="$t('recordList.record.prefilterPlaceholder')"
        />

        <i18next
          path="recordList.record.prefilterFootnote"
          tag="small"
          class="text-muted"
        >
          <code>${record.values.fieldName}</code>
          <code>${recordID}</code>
          <code>${ownerID}</code>
          <span><code>${userID}</code>, <code>${user.name}</code></span>
        </i18next>
      </b-form-group>

      <b-row>
        <b-col
          cols="12"
          lg="6"
        >
          <b-form-group
            :label="$t('comment.titleField.label')"
            label-class="text-primary"
            :description="$t('comment.titleField.footnote')"
          >
            <c-input-select
              v-model="options.titleField"
              :options="selectedModuleFieldsByType('String')"
              :get-option-label="f => `${f.label || f.name} (${f.kind})`"
              :reduce="f => f.name"
              :placeholder="$t('general.label.none')"
            />
          </b-form-group>
        </b-col>

        <b-col
          cols="12"
          lg="6"
        >
          <b-form-group
            :label="$t('comment.contentField.label')"
            label-class="text-primary"
            :description="$t('comment.contentField.footnote')"
          >
            <c-input-select
              v-model="options.contentField"
              :options="selectedModuleFieldsByType('String')"
              :get-option-label="f => `${f.label || f.name} (${f.kind})`"
              :reduce="f => f.name"
              :placeholder="$t('general.label.none')"
            />
          </b-form-group>
        </b-col>

        <b-col
          cols="12"
          lg="6"
        >
          <b-form-group
            :label="$t('comment.replyField.label')"
            label-class="text-primary"
            :description="$t('comment.replyField.footnote')"
          >
            <c-input-select
              v-model="options.replyField"
              :options="selectedModuleFieldsByType('Record')"
              :get-option-label="f => `${f.label || f.name} (${f.kind})`"
              :reduce="f => f.name"
              :placeholder="$t('general.label.none')"
            />
          </b-form-group>
        </b-col>

        <b-col
          cols="12"
          lg="6"
        >
          <b-form-group
            :label="$t('comment.referenceField.label')"
            label-class="text-primary"
            :description="$t('comment.referenceField.footnote')"
          >
            <c-input-select
              v-model="options.referenceField"
              :options="selectedModuleFieldsByType('Record')"
              :get-option-label="f => `${f.label || f.name} (${f.kind})`"
              :reduce="f => f.name"
              :placeholder="$t('general.label.none')"
            />
          </b-form-group>
        </b-col>

        <b-col
          cols="12"
          lg="6"
        >
          <b-form-group
            :label="$t('comment.attachmentField.label')"
            label-class="text-primary"
            :description="$t('comment.attachmentField.footnote')"
          >
            <c-input-select
              v-model="options.attachmentField"
              :options="selectedModuleFieldsByType('File', { includeMulti: true })"
              :get-option-label="f => `${f.label || f.name} (${f.kind})`"
              :reduce="f => f.name"
              :placeholder="$t('general.label.none')"
            />
          </b-form-group>
        </b-col>

        <b-col
          cols="12"
          lg="6"
        >
          <b-form-group
            :label="$t('comment.sortDirection.label')"
            label-class="text-primary"
            :description="$t('comment.sortDirection.footnote')"
          >
            <c-input-select
              v-model="options.sortDirection"
              :options="sortDirections"
              label="label"
              :clearable="false"
              :reduce="o => o.value"
            />
          </b-form-group>
        </b-col>

        <b-col
          cols="12"
          lg="6"
        >
          <b-form-group
            :label="$t('comment.reactionsField.label')"
            label-class="text-primary"
            :description="$t('comment.reactionsField.footnote')"
          >
            <c-input-select
              v-model="options.reactionsField"
              :options="selectedModuleFieldsByType('String')"
              :get-option-label="f => `${f.label || f.name} (${f.kind})`"
              :reduce="f => f.name"
              :placeholder="$t('general.label.none')"
            />
          </b-form-group>
        </b-col>
      </b-row>
    </div>
  </b-tab>
</template>
<script>
import { mapGetters } from 'vuex'
import { components } from '@cortezaproject/corteza-vue'
import autocomplete from 'corteza-webapp-compose/src/mixins/autocomplete.js'
import base from '../base'

const { CInputExpression } = components

export default {
  i18nOptions: {
    namespaces: 'block',
  },

  name: 'CommentConfigurator',

  components: {
    CInputExpression,
  },

  extends: base,

  mixins: [autocomplete],

  data () {
    return {
      referenceList: [
        { label: this.$t('block:comment.recordReference', { defaultValue: 'Record ID (recordID)' }), value: 'recordID' },
        { label: this.$t('block:comment.pageReference', { defaultValue: 'Page ID (pageID)' }), value: 'pageID' },
      ],

      sortDirections: [
        { label: this.$t('comment.sortDirection.asc'), value: 'asc' },
        { label: this.$t('comment.sortDirection.desc'), value: 'desc' },
      ],
    }
  },

  computed: {
    ...mapGetters({
      modules: 'module/set',
    }),

    filterModulesByRecord () {
      if (this.record) {
        return this.modules.filter(module => {
          return module.fields.some(f => {
            if (f.kind === 'Record') {
              if (f.options.moduleID === this.options.moduleID) {
                return false
              }
            }
            return true
          })
        })
      }
      return this.modules
    },

    selectedModule () {
      return this.modules.find(m => m.moduleID === this.options.moduleID)
    },

    selectedModuleFields () {
      if (this.selectedModule) {
        return [...this.selectedModule.fields].sort((a, b) => a.label.localeCompare(b.label))
      }
      return []
    },

    allFields () {
      if (this.options.moduleID) {
        return [
          ...this.selectedModuleFields,
          ...this.selectedModule.systemFields().map(sf => {
            sf.label = this.$t(`field:system.${sf.name}`)
            return sf
          }),
        ]
      }
      return []
    },

    recordAutoCompleteParams () {
      return this.processRecordAutoCompleteParams({ module: this.selectedModule, operators: true })
    },
  },

  watch: {
    'options.moduleID': {
      handler () {
        this.options.titleField = ''
        this.options.contentField = ''
        this.options.referenceField = ''
        this.options.attachmentField = ''
        this.selectedModuleFields.forEach(f => {
          if (f.name === 'Reference') {
            this.options.referenceField = 'Reference'
          }
          if (f.name === 'Content') {
            this.options.contentField = 'Content'
          }
          if (f.name === 'Attachments') {
            this.options.attachmentField = 'Attachments'
          }
        })
      },
    },
  },

  created () {
    if (!this.options.sortDirection) {
      this.options.sortDirection = 'desc'
    }
  },

  beforeDestroy () {
    this.referenceList = []
    this.sortDirections = []
  },

  methods: {
    selectedModuleFieldsByType (type, { includeMulti = false } = {}) {
      return (this.selectedModuleFields || []).filter((f) => {
        if (f.kind !== type) return false
        if (!includeMulti && f.isMulti) return false
        return true
      })
    },
  },
}
</script>
<style lang="scss" scoped>
.fields {
  height: 150px;
  overflow-y: auto;
  cursor: default;
}
</style>
