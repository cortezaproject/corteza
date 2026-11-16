<template>
  <!-- A picture: the card around it takes every click and hover. -->
  <div ref="el" dir="ltr" class="w-full h-24 pointer-events-none" aria-hidden="true" />
</template>

<script setup>
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { init, use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { compose } from '@planetcrust/human-js'
import { registerAllEchartsModules, useIsDark } from '@planetcrust/human-vue'
import { starterPreview, thumbnailOption } from '../../../lib/custom-chart'

use([CanvasRenderer])

const props = defineProps({
  // One of customChartStarters, drawn over made-up rows.
  starter: {
    type: Object,
    required: true,
  },
})

const el = ref(null)
const isDark = useIsDark()
let chart

async function draw() {
  await registerAllEchartsModules()
  if (!el.value) return

  const { report, rows } = starterPreview(props.starter)
  const option = props.starter.build(compose.customChartColumns(report))
  const custom = new compose.CustomChart({ config: { reports: [report], custom: { option } } })
  const surface = getComputedStyle(document.documentElement)
    .getPropertyValue('--p-content-background')
    .trim()

  chart ??= init(el.value, null, { renderer: 'canvas' })
  chart.setOption(
    thumbnailOption(
      custom.makeOptions({
        rows: [rows],
        darkMode: isDark.value,
        themeVariables: { white: surface || undefined },
      }),
    ),
    true,
  )
}

onMounted(draw)
watch(isDark, draw)

onBeforeUnmount(() => {
  chart?.dispose()
  chart = undefined
})
</script>
