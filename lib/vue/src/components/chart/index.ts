import { defineAsyncComponent } from 'vue'

// echarts loads with the first chart drawn, never with the app.
export const CChart = defineAsyncComponent(() => import('./CChart.vue'))
export { registerAllEchartsModules } from './registerAll'
