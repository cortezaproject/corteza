import * as charts from 'echarts/charts'
import * as components from 'echarts/components'
import * as features from 'echarts/features'
import barRange from '@echarts-x/custom-bar-range'
import liquidFill from '@echarts-x/custom-liquid-fill'
import segmentedDoughnut from '@echarts-x/custom-segmented-doughnut'
import stage from '@echarts-x/custom-stage'
import violin from '@echarts-x/custom-violin'
import wordCloud from '@echarts-x/custom-word-cloud'

// Every series type, component and feature echarts ships, for an option the
// app did not write itself. Reached only through registerAllEchartsModules.
// The @echarts-x installers add custom series a `"type": "custom"` series
// draws by name: `"renderItem": "barRange"`, "liquidFill", "segmentedDoughnut",
// "stage", "violin" or "wordCloud".
export const allEchartsModules = [
  ...Object.values(charts),
  ...Object.values(components),
  ...Object.values(features),
  barRange,
  liquidFill,
  segmentedDoughnut,
  stage,
  violin,
  wordCloud,
]
