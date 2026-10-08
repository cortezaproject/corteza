import * as charts from 'echarts/charts'
import * as components from 'echarts/components'
import * as features from 'echarts/features'
import liquidFill from '@echarts-x/custom-liquid-fill'
import segmentedDoughnut from '@echarts-x/custom-segmented-doughnut'
import stage from '@echarts-x/custom-stage'
import wordCloud from '@echarts-x/custom-word-cloud'
import { barRangeSeries, violinSeries } from './customSeries'

// Every series type, component and feature echarts ships, for an option the
// app did not write itself. Reached only through registerAllEchartsModules.
// The custom series a `"type": "custom"` series draws by name: `"renderItem":
// "barRange"` and "violin" from ./customSeries, "liquidFill",
// "segmentedDoughnut", "stage" and "wordCloud" from @echarts-x.
export const allEchartsModules = [
  ...Object.values(charts),
  ...Object.values(components),
  ...Object.values(features),
  barRangeSeries,
  liquidFill,
  segmentedDoughnut,
  stage,
  violinSeries,
  wordCloud,
]
