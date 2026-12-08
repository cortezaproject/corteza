<template>
  <b-card
    body-class="p-0"
    class="shadow-sm mt-3 overflow-hidden"
  >
    <b-table
      id="trigger-list"
      :items="triggers"
      :fields="triggerFields"
      hover
      responsive
      head-variant="light"
      class="mb-0"
    >
      <template #cell(constraints)="trigger">
        <samp
          v-for="(c, index) in trigger.item.constraints"
          :key="index"
        >
          <template
            v-if="c.name"
          >
            {{ $t(`automation.workflows:eventLabels.constraints.${c.name.replace(/\./g, '-')}`, { defaultValue: c.name }) }}
            {{ c.op }} "{{ c.values.join(' ' + $t('or', { defaultValue: 'or' }) + ' ') }}"
          </template>
          <code
            v-if="index < trigger.item.constraints.length - 1"
          >
            {{ $t('and') }}
          </code>
        </samp>
      </template>
    </b-table>

    <template #header>
      <h4 class="m-0">
        {{ $t('title') }}
      </h4>
    </template>
  </b-card>
</template>

<script>
export default {
  name: 'CWorkflowEditorTriggers',

  i18nOptions: {
    namespaces: 'automation.workflows',
    keyPrefix: 'editor.triggers',
  },

  props: {
    triggers: {
      type: Array,
      required: true,
    },

    processing: {
      type: Boolean,
      value: false,
    },

    success: {
      type: Boolean,
      value: false,
    },
  },

  computed: {
    triggerFields () {
      return [
        {
          key: 'resourceType',
          label: this.$t('columns.resourceType'),
          formatter: value => this.$t(`automation.workflows:eventLabels.resources.${value.replace(/:/g, '-')}`, { defaultValue: value }),
        },
        {
          key: 'eventType',
          label: this.$t('columns.eventType'),
          formatter: value => this.$t(`automation.workflows:eventLabels.events.${value}`, { defaultValue: value }),
        },
        {
          key: 'constraints',
          label: this.$t('columns.constraints'),
        },
      ]
    },
  },
}
</script>
