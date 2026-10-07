import * as charts from 'echarts/charts'
import * as components from 'echarts/components'
import * as features from 'echarts/features'

// Every series type, component and feature echarts ships, for an option the
// app did not write itself. Reached only through registerAllEchartsModules.
export const allEchartsModules = [
  ...Object.values(charts),
  ...Object.values(components),
  ...Object.values(features),
]
