<template>
  <div>
    <div class="configurator-section">
      <CFormGroup :label="$t('configurator.delay.duration.label')" input-id="delay-duration">
        <div class="flex flex-col gap-2">
          <CInputDuration
            v-if="!expressionMode"
            :model-value="duration"
            input-id="delay-duration"
            :presets="['1m', '5m', '15m', '1h', '24h']"
            test-id="delay"
            @update:model-value="setDuration"
          />
          <InputText
            v-else
            id="delay-duration"
            v-model="item.config.arguments[0].expr"
            :placeholder="$t('configurator.delay.duration.placeholder')"
            data-test-id="delay-expression"
            @update:model-value="valueChanged"
          />
          <Button
            :label="
              expressionMode
                ? $t('configurator.delay.duration.pick')
                : $t('configurator.delay.duration.useExpression')
            "
            link
            size="small"
            class="self-start p-0"
            data-test-id="delay-toggle"
            @click="expressionMode = !expressionMode"
          />
        </div>
      </CFormGroup>
    </div>
  </div>
</template>

<script>
import Button from 'primevue/button'
import InputText from 'primevue/inputtext'
import { components, durationLabel, isPositiveDuration } from '@planetcrust/human-vue'
import base from './base.vue'
import eventBus from '../../lib/eventBus'

// A quoted string literal in a step expression, e.g. "5m".
const LITERAL = /^\s*"([^"]*)"\s*$/

export default {
  components: {
    Button,
    CInputDuration: components.CInputDuration,
    InputText,
  },

  extends: base,

  data() {
    return { expressionMode: false }
  },

  computed: {
    expr() {
      return this.item.config.arguments?.[0]?.expr || ''
    },

    // The delay when the expression is a plain duration literal.
    duration() {
      const m = LITERAL.exec(this.expr)
      return m && isPositiveDuration(m[1]) ? m[1] : ''
    },
  },

  watch: {
    'item.config.stepID': {
      immediate: true,
      handler() {
        let args = [
          {
            target: 'offset',
            type: 'Duration',
            expr: '',
          },
        ]

        if (this.item.config.arguments && this.item.config.arguments.length) {
          args = this.item.config.arguments.map(({ target, type, value, expr }) => {
            return {
              target,
              type,
              expr: expr || (value ? `"${value}"` : ''),
            }
          })
        }

        this.item.config['arguments'] = args
        this.expressionMode = this.expr.trim() !== '' && this.duration === ''
      },
    },
  },

  methods: {
    setDuration(value) {
      this.item.config.arguments[0].expr = value ? `"${value}"` : ''
      this.valueChanged(value ? durationLabel(value, this.$i18n.locale) : '')
    },

    valueChanged(value) {
      this.$emit('update-default-value', {
        value: `Delay workflow execution for ${value}`,
        force: !this.item.node.value,
      })

      eventBus.emit('change-detected')
    },
  },
}
</script>
