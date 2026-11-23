import { compose } from '@planetcrust/human-js'

/**
 * What a starter reads off report 0's columns: its dimension columns, and the
 * value columns — every metric alias, or `count` when there is none.
 * @param {Array<string>} columns
 */
export function columnRoles(columns = []) {
  const dimensions = columns.filter(c => c.startsWith('dimension_'))
  const metrics = columns.filter(c => !c.startsWith('dimension_') && c !== 'count')
  const values = metrics.length ? metrics : ['count']

  return { dimensions, values }
}

// A series per value of the second dimension, along the first, from the
// `series` shaper: the author never types a value the rows hold.
const splitSeries = ([index, split], value, template) => ({
  $report: 0,
  as: 'series',
  index,
  split,
  value,
  template,
})

/** The families the template picker groups starters under, in its order. */
export const customChartStarterFamilies = [
  'compare',
  'trend',
  'part',
  'relation',
  'distribution',
  'single',
]

/**
 * A page of the ECharts option reference: `anchor` is its path there, such as
 * "series-bar" or "series-bar.stack".
 * @param {string} anchor
 */
export function echartsOptionDocs(anchor = '') {
  return `https://echarts.apache.org/en/option.html${anchor ? `#${anchor}` : ''}`
}

/**
 * The starter options a custom chart can begin from, each written against the
 * columns of report 0. `dimensions` is how many dimensions a starter needs to
 * draw anything meaningful, and `maxDimensions` how many it can show before
 * rows start drawing over each other; `values`, when set, is how many value
 * columns it reads (one otherwise). `family` groups it in the picker, and
 * `docs` is its page of the ECharts option reference. `build` takes the
 * columns and `label`, which puts a column in words where echarts cannot do it
 * by itself (an axis name, a radar indicator); a series is left unnamed, so
 * the chart names it by its column's label when it draws.
 */
export const customChartStarters = [
  {
    id: 'barLine',
    family: 'compare',
    docs: 'series-bar',
    icon: 'pi pi-chart-bar',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'axis' },
        legend: {},
        xAxis: { type: 'category' },
        yAxis: { type: 'value' },
        series: values.map((v, i) => ({
          type: i === 0 ? 'bar' : 'line',
          encode: { x: dimensions[0], y: v },
        })),
      }
    },
  },
  {
    id: 'stackedBar',
    family: 'compare',
    docs: 'series-bar.stack',
    icon: 'pi pi-server',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'axis' },
        legend: {},
        xAxis: { type: 'category' },
        yAxis: { type: 'value' },
        series: splitSeries(dimensions, values[0], { type: 'bar', stack: 'total' }),
      }
    },
  },
  {
    id: 'groupedBar',
    family: 'compare',
    docs: 'series-bar',
    icon: 'pi pi-pause',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'axis' },
        legend: {},
        xAxis: { type: 'category' },
        yAxis: { type: 'value' },
        series: splitSeries(dimensions, values[0], { type: 'bar' }),
      }
    },
  },
  {
    id: 'horizontalBar',
    family: 'compare',
    docs: 'series-bar',
    icon: 'pi pi-align-left',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'axis' },
        // Sorted ascending, so the largest bar is drawn at the top.
        dataset: [
          {
            id: 'sorted',
            fromDatasetIndex: 0,
            transform: { type: 'sort', config: { dimension: values[0], order: 'asc' } },
          },
        ],
        grid: { top: 10, bottom: 10, left: 16, right: 80, containLabel: true },
        // The bars carry their values, so the value axis shows none.
        xAxis: { type: 'value', axisLabel: { show: false }, splitLine: { show: false } },
        yAxis: { type: 'category' },
        series: [
          {
            type: 'bar',
            datasetId: 'sorted',
            encode: { y: dimensions[0], x: values[0] },
            label: { show: true, position: 'right' },
          },
        ],
      }
    },
  },
  {
    id: 'stackedArea',
    family: 'trend',
    docs: 'series-line.areaStyle',
    icon: 'pi pi-chart-line',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'axis' },
        legend: {},
        xAxis: { type: 'category', boundaryGap: false },
        yAxis: { type: 'value' },
        series: splitSeries(dimensions, values[0], {
          type: 'line',
          stack: 'total',
          areaStyle: {},
          emphasis: { focus: 'series' },
        }),
      }
    },
  },
  {
    id: 'dualAxis',
    family: 'compare',
    docs: 'yAxis',
    icon: 'pi pi-wave-pulse',
    dimensions: 1,
    maxDimensions: 1,
    build: (columns, label = c => c) => {
      const { dimensions, values } = columnRoles(columns)
      const [bar, line = values[0] === 'count' ? undefined : 'count'] = values
      return {
        tooltip: { trigger: 'axis' },
        legend: {},
        xAxis: { type: 'category' },
        yAxis: [
          { type: 'value', name: label(bar) },
          ...(line ? [{ type: 'value', name: label(line) }] : []),
        ],
        series: [
          { type: 'bar', encode: { x: dimensions[0], y: bar } },
          ...(line ? [{ type: 'line', yAxisIndex: 1, encode: { x: dimensions[0], y: line } }] : []),
        ],
      }
    },
  },
  {
    id: 'scatter',
    family: 'relation',
    docs: 'series-scatter',
    icon: 'pi pi-chart-scatter',
    dimensions: 1,
    build: (columns, label = c => c) => {
      const { dimensions, values } = columnRoles(columns)
      const [x, y = values[0] === 'count' ? values[0] : 'count'] = values
      return {
        tooltip: {},
        xAxis: { type: 'value', name: label(x), scale: true },
        yAxis: { type: 'value', name: label(y), scale: true },
        series: [
          {
            type: 'scatter',
            encode: { x, y, tooltip: [...dimensions, x, y] },
          },
        ],
      }
    },
  },
  {
    id: 'pie',
    family: 'part',
    docs: 'series-pie',
    icon: 'pi pi-chart-pie',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'item' },
        legend: {},
        series: [
          {
            type: 'pie',
            radius: ['35%', '60%'],
            encode: { itemName: dimensions[0], value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'heatmap',
    family: 'relation',
    docs: 'series-heatmap',
    icon: 'pi pi-th-large',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: {},
        xAxis: { type: 'category' },
        yAxis: { type: 'category' },
        // No min or max: the chart takes the range of the values it colours.
        visualMap: {
          calculable: true,
          orient: 'vertical',
          right: 0,
          top: 'middle',
        },
        grid: { right: 120, bottom: 40 },
        series: [
          {
            // A heatmap reads x, y and value by position, not through encode.
            type: 'heatmap',
            label: { show: true },
            data: {
              $report: 0,
              as: 'rows',
              columns: [dimensions[1] || dimensions[0], dimensions[0], values[0]],
            },
          },
        ],
      }
    },
  },
  {
    id: 'funnel',
    family: 'part',
    docs: 'series-funnel',
    icon: 'pi pi-filter',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'item' },
        legend: {},
        series: [
          {
            // Unsorted: stages keep the order the rows come in.
            type: 'funnel',
            sort: 'none',
            gap: 2,
            minSize: '18%',
            // Outlined, so a label reads on a pale stage as well as a dark one.
            label: {
              position: 'inside',
              formatter: `{b}: {@${values[0]}}`,
              color: '#fff',
              textBorderColor: 'rgba(0, 0, 0, 0.55)',
              textBorderWidth: 2,
            },
            encode: { itemName: dimensions[0], value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'radar',
    family: 'compare',
    docs: 'series-radar',
    icon: 'pi pi-bullseye',
    dimensions: 1,
    maxDimensions: 1,
    build: (columns, label = c => c) => {
      const { dimensions, values } = columnRoles(columns)
      const axes = values.includes('count') ? values : [...values, 'count']
      return {
        tooltip: {},
        legend: { bottom: 0 },
        radar: { radius: '62%', indicator: axes.map(c => ({ name: label(c) })) },
        series: [
          {
            type: 'radar',
            areaStyle: { opacity: 0.1 },
            data: { $report: 0, as: 'items', name: dimensions[0], value: axes },
          },
        ],
      }
    },
  },
  {
    id: 'sunburst',
    family: 'part',
    docs: 'series-sunburst',
    icon: 'pi pi-sun',
    dimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: {},
        series: [
          {
            type: 'sunburst',
            radius: [0, '90%'],
            label: { rotate: 'radial', minAngle: 12 },
            data: { $report: 0, as: 'tree', levels: dimensions, value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'calendar',
    family: 'trend',
    docs: 'calendar',
    icon: 'pi pi-calendar',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: {},
        // No range: the chart takes the span of the dates it draws.
        visualMap: { calculable: true, orient: 'horizontal', left: 'center', bottom: 0 },
        calendar: { cellSize: ['auto', 16], top: 30, left: 50, right: 20 },
        series: [
          {
            // A calendar heatmap reads the date and the value by position.
            type: 'heatmap',
            coordinateSystem: 'calendar',
            data: { $report: 0, as: 'rows', columns: [dimensions[0], values[0]] },
          },
        ],
      }
    },
  },
  {
    id: 'sankey',
    family: 'relation',
    docs: 'series-sankey',
    icon: 'pi pi-share-alt',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      const [source, target = source] = dimensions
      return {
        tooltip: {},
        series: [
          {
            type: 'sankey',
            data: { $report: 0, as: 'nodes', columns: [source, target] },
            links: { $report: 0, as: 'links', source, target, value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'treemap',
    family: 'part',
    docs: 'series-treemap',
    icon: 'pi pi-objects-column',
    dimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: {},
        series: [
          {
            type: 'treemap',
            data: { $report: 0, as: 'tree', levels: dimensions, value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'gauge',
    family: 'single',
    docs: 'series-gauge',
    icon: 'pi pi-gauge',
    dimensions: 0,
    maxDimensions: 0,
    build: columns => {
      const { values } = columnRoles(columns)
      return {
        series: [
          {
            // No max: the chart rounds one up from the value.
            type: 'gauge',
            startAngle: 210,
            endAngle: -30,
            progress: { show: true, width: 16, roundCap: true },
            axisLine: { lineStyle: { width: 16 } },
            pointer: { show: false },
            axisTick: { show: false },
            splitLine: { show: false },
            axisLabel: { show: false },
            title: { show: false },
            detail: { offsetCenter: [0, 0], fontSize: 28 },
            // A gauge reads its first column as the value, whatever encode says.
            data: { $report: 0, as: 'rows', columns: [values[0]] },
          },
        ],
      }
    },
  },
  {
    id: 'polarBar',
    family: 'compare',
    docs: 'series-bar.coordinateSystem',
    icon: 'pi pi-spinner',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: {},
        // One ring per value of the dimension, as long as its value.
        polar: { radius: [24, '80%'] },
        radiusAxis: {
          type: 'category',
          axisLabel: { show: false },
          axisTick: { show: false },
          axisLine: { show: false },
        },
        angleAxis: { startAngle: 90, axisLabel: { show: false }, splitLine: { show: false } },
        series: [
          {
            type: 'bar',
            coordinateSystem: 'polar',
            roundCap: true,
            barWidth: '60%',
            showBackground: true,
            colorBy: 'data',
            label: { show: true, position: 'start', formatter: '{b}' },
            encode: { radius: dimensions[0], angle: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'pictorialBar',
    family: 'compare',
    docs: 'series-pictorialBar',
    icon: 'pi pi-bars',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: {},
        xAxis: { type: 'category' },
        yAxis: { type: 'value', splitLine: { show: false } },
        series: [
          {
            // Stacked blocks, clipped at the value.
            type: 'pictorialBar',
            symbol: 'roundRect',
            symbolRepeat: true,
            symbolSize: ['60%', 10],
            symbolMargin: 2,
            symbolClip: true,
            encode: { x: dimensions[0], y: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'barRace',
    family: 'trend',
    docs: 'timeline',
    icon: 'pi pi-forward',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      const [frame, name = frame] = dimensions
      return {
        tooltip: {},
        // Plays through the first dimension; the bars re-sort at every step.
        timeline: {
          axisType: 'category',
          autoPlay: true,
          playInterval: 1500,
          left: 20,
          right: 20,
          bottom: 0,
          label: { show: false },
          data: { $report: 0, as: 'values', column: frame },
        },
        title: { right: 30, bottom: 70, textStyle: { fontSize: 32, opacity: 0.5 } },
        grid: { top: 10, bottom: 60, left: 16, right: 100, containLabel: true },
        xAxis: { type: 'value', max: 'dataMax', axisLabel: { show: false } },
        yAxis: {
          type: 'category',
          inverse: true,
          max: 9,
          animationDuration: 300,
          animationDurationUpdate: 300,
          data: { $report: 0, as: 'values', column: name },
        },
        series: [
          {
            type: 'bar',
            realtimeSort: true,
            colorBy: 'data',
            label: { show: true, position: 'right', valueAnimation: true },
          },
        ],
        animationDuration: 0,
        animationDurationUpdate: 1500,
        animationEasing: 'linear',
        animationEasingUpdate: 'linear',
        // A running total per bar, one frame per value of the first dimension.
        options: {
          $report: 0,
          as: 'frames',
          index: frame,
          split: name,
          value: values[0],
          cumulative: true,
        },
      }
    },
  },
  {
    id: 'themeRiver',
    family: 'trend',
    docs: 'series-themeRiver',
    icon: 'pi pi-wave-pulse',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      const [date, stream = date] = dimensions
      return {
        tooltip: { trigger: 'axis' },
        legend: { top: 0 },
        singleAxis: { type: 'time', top: 40, bottom: 30, left: 20, right: 20 },
        series: [
          {
            // A theme river reads date, value and stream by position.
            type: 'themeRiver',
            label: { show: false },
            emphasis: { focus: 'series' },
            data: { $report: 0, as: 'rows', columns: [date, values[0], stream] },
          },
        ],
      }
    },
  },
  {
    id: 'candlestick',
    family: 'trend',
    docs: 'series-candlestick',
    icon: 'pi pi-sort-alt',
    dimensions: 1,
    maxDimensions: 1,
    values: 4,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      const [open, close = open, low = open, high = open] = values
      return {
        tooltip: { trigger: 'axis', axisPointer: { type: 'cross' } },
        xAxis: { type: 'category' },
        yAxis: { type: 'value', scale: true },
        dataZoom: [{ type: 'inside' }],
        series: [
          {
            // Opening, closing, lowest and highest, in that order.
            type: 'candlestick',
            encode: { x: dimensions[0], y: [open, close, low, high] },
          },
        ],
      }
    },
  },
  {
    id: 'stage',
    family: 'trend',
    docs: 'series-custom',
    icon: 'pi pi-clock',
    dimensions: 3,
    maxDimensions: 3,
    build: columns => {
      const { dimensions } = columnRoles(columns)
      const [start, end = start, stage = end] = dimensions
      return {
        tooltip: {},
        grid: { left: 16, right: 20, top: 10, bottom: 30, containLabel: true },
        xAxis: { type: 'time' },
        // The series writes the stage names on the grid itself.
        yAxis: { type: 'category', axisLabel: { show: false }, axisTick: { show: false } },
        series: [
          {
            // A stage reads start, end and stage by position.
            type: 'custom',
            renderItem: 'stage',
            encode: { x: [0, 1], y: 2, tooltip: [0, 1, 2] },
            data: { $report: 0, as: 'rows', columns: [start, end, stage] },
          },
        ],
      }
    },
  },
  {
    id: 'rose',
    family: 'part',
    docs: 'series-pie.roseType',
    icon: 'pi pi-star',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'item' },
        // One wedge per value can be many: the legend scrolls.
        legend: { type: 'scroll', bottom: 0 },
        series: [
          {
            // Every slice the same angle; its length is the value.
            type: 'pie',
            roseType: 'area',
            radius: [20, '72%'],
            itemStyle: { borderRadius: 4 },
            encode: { itemName: dimensions[0], value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'tree',
    family: 'part',
    docs: 'series-tree',
    icon: 'pi pi-sitemap',
    dimensions: 1,
    build: (columns, label = c => c) => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: {},
        series: [
          {
            type: 'tree',
            top: 20,
            bottom: 20,
            left: 90,
            right: 110,
            initialTreeDepth: -1,
            label: { position: 'left', verticalAlign: 'middle', align: 'right' },
            leaves: { label: { position: 'right', align: 'left' } },
            // One root, named by what the leaves add up.
            data: [
              {
                name: label(values[0]),
                children: { $report: 0, as: 'tree', levels: dimensions, value: values[0] },
              },
            ],
          },
        ],
      }
    },
  },
  {
    id: 'wordCloud',
    family: 'part',
    docs: 'series-custom',
    icon: 'pi pi-cloud',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: {},
        series: [
          {
            // Each value of the dimension as a word, as large as its value.
            type: 'custom',
            renderItem: 'wordCloud',
            coordinateSystem: 'none',
            colorBy: 'data',
            itemPayload: { sizeRange: [14, 56], rotationRange: [0, 0], shrinkToFit: true },
            data: { $report: 0, as: 'rows', columns: [dimensions[0], values[0]] },
          },
        ],
      }
    },
  },
  {
    id: 'graph',
    family: 'relation',
    docs: 'series-graph',
    icon: 'pi pi-share-alt',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      const [source, target = source] = dimensions
      return {
        tooltip: {},
        series: [
          {
            // Pulled apart by force; drag a node or zoom with the wheel.
            type: 'graph',
            layout: 'force',
            roam: true,
            draggable: true,
            force: { repulsion: 600, edgeLength: [80, 160] },
            symbolSize: 18,
            label: { show: true, position: 'right' },
            lineStyle: { opacity: 0.6, width: 2 },
            data: { $report: 0, as: 'nodes', columns: [source, target] },
            links: { $report: 0, as: 'links', source, target, value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'chord',
    family: 'relation',
    docs: 'series-chord',
    icon: 'pi pi-circle',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      const [source, target = source] = dimensions
      return {
        tooltip: {},
        series: [
          {
            type: 'chord',
            radius: ['70%', '80%'],
            label: { show: true },
            lineStyle: { color: 'source', opacity: 0.5 },
            data: { $report: 0, as: 'nodes', columns: [source, target] },
            links: { $report: 0, as: 'links', source, target, value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'bubble',
    family: 'relation',
    docs: 'visualMap',
    icon: 'pi pi-chart-scatter',
    dimensions: 1,
    values: 3,
    build: (columns, label = c => c) => {
      const { dimensions, values } = columnRoles(columns)
      const [x, y = x, size = y] = values
      return {
        tooltip: {},
        xAxis: { type: 'value', name: label(x), scale: true },
        yAxis: { type: 'value', name: label(y), scale: true },
        // The third value sizes each point; no range: the chart takes the data's.
        visualMap: { show: false, dimension: size, inRange: { symbolSize: [6, 32] } },
        series: [
          {
            type: 'scatter',
            itemStyle: { opacity: 0.6 },
            encode: { x, y, tooltip: [...dimensions, x, y, size] },
          },
        ],
      }
    },
  },
  {
    id: 'parallel',
    family: 'relation',
    docs: 'series-parallel',
    icon: 'pi pi-sliders-v',
    dimensions: 1,
    values: 2,
    build: (columns, label = c => c) => {
      const { values } = columnRoles(columns)
      return {
        tooltip: {},
        parallel: { left: 40, right: 60, top: 40, bottom: 30 },
        parallelAxis: values.map((c, dim) => ({ dim, name: label(c) })),
        series: [
          {
            // One line per row, across an axis for each value.
            type: 'parallel',
            lineStyle: { opacity: 0.4, width: 1 },
            data: { $report: 0, as: 'rows', columns: values },
          },
        ],
      }
    },
  },
  {
    id: 'boxplot',
    family: 'distribution',
    docs: 'series-boxplot',
    icon: 'pi pi-box',
    dimensions: 2,
    maxDimensions: 2,
    build: (columns, label = c => c) => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'item' },
        xAxis: { type: 'category' },
        yAxis: { type: 'value', name: label(values[0]), scale: true },
        series: [
          {
            // A box per value of the second dimension, over its rows' values.
            type: 'boxplot',
            encode: { x: 0, y: [1, 2, 3, 4, 5] },
            data: {
              $report: 0,
              as: 'boxplot',
              group: dimensions[1] || dimensions[0],
              value: values[0],
            },
          },
        ],
      }
    },
  },
  {
    id: 'violin',
    family: 'distribution',
    docs: 'series-custom',
    icon: 'pi pi-chart-line',
    dimensions: 2,
    maxDimensions: 2,
    build: (columns, label = c => c) => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: {},
        xAxis: { type: 'category' },
        yAxis: { type: 'value', name: label(values[0]), scale: true },
        series: [
          {
            // A violin per value of the second dimension, over its rows' values.
            type: 'custom',
            renderItem: 'violin',
            colorBy: 'data',
            itemPayload: { symbolSize: 4, areaOpacity: 0.4 },
            encode: { x: 0, y: 1, tooltip: 1 },
            data: {
              $report: 0,
              as: 'rows',
              columns: [dimensions[1] || dimensions[0], values[0]],
            },
          },
        ],
      }
    },
  },
  {
    id: 'barRange',
    family: 'distribution',
    docs: 'series-custom',
    icon: 'pi pi-arrows-v',
    dimensions: 1,
    maxDimensions: 1,
    values: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      const [low, high = low] = values
      return {
        tooltip: {},
        xAxis: { type: 'category' },
        yAxis: { type: 'value', scale: true },
        series: [
          {
            // From the first value to the second, such as a lowest and a highest.
            type: 'custom',
            renderItem: 'barRange',
            itemPayload: { barWidth: '50%', borderRadius: 6 },
            encode: { x: 0, y: [1, 2], tooltip: [1, 2] },
            data: { $report: 0, as: 'rows', columns: [dimensions[0], low, high] },
          },
        ],
      }
    },
  },
  {
    id: 'liquidFill',
    family: 'single',
    docs: 'series-custom',
    icon: 'pi pi-percentage',
    dimensions: 0,
    maxDimensions: 0,
    build: columns => {
      const { values } = columnRoles(columns)
      // The first value out of the second, or out of 100 without one.
      const [value, max = 100] = values
      return {
        series: [
          {
            type: 'custom',
            renderItem: 'liquidFill',
            coordinateSystem: 'none',
            itemPayload: { radius: '80%' },
            data: { $report: 0, as: 'fraction', value, max },
          },
        ],
      }
    },
  },
  {
    id: 'segmentedDoughnut',
    family: 'single',
    docs: 'series-custom',
    icon: 'pi pi-circle-fill',
    dimensions: 0,
    maxDimensions: 0,
    build: columns => {
      const { values } = columnRoles(columns)
      return {
        series: [
          {
            // The value out of five segments, such as an average rating.
            type: 'custom',
            renderItem: 'segmentedDoughnut',
            coordinateSystem: 'none',
            itemPayload: {
              segmentCount: 5,
              radius: ['55%', '75%'],
              label: { show: true, formatter: '{c}', fontSize: 28 },
            },
            data: { $report: 0, as: 'rows', columns: [values[0]] },
          },
        ],
      }
    },
  },
]

const previewIndex = ['North', 'South', 'East', 'West', 'Central']
const previewSplit = ['Hardware', 'Software', 'Services']
const previewMetrics = ['amount', 'units', 'margin', 'cost']

// A day of 2026 as YYYY-MM-DD, `n` days after the first of January.
const previewDay = n => new Date(Date.UTC(2026, 0, 1 + n)).toISOString().slice(0, 10)

// Rows for the starters whose picture needs more than one row per value:
// dates, records, frames, words or a level. `row` fills the metric columns.
const previewRows = {
  calendar: row =>
    Array.from({ length: 120 }, (_, i) => row(i * 7, { dimension_0: previewDay(i) })),
  themeRiver: row =>
    Array.from({ length: 12 }, (_, m) =>
      previewSplit.map((s, j) =>
        row(m, {
          dimension_0: previewDay(m * 30),
          dimension_1: s,
          sum_amount: 30 + 20 * Math.sin((m + j * 4) / 2) + j * 10,
        }),
      ),
    ).flat(),
  candlestick: row => {
    let close = 50
    return Array.from({ length: 24 }, (_, i) => {
      const open = close
      close = open + ((i * 37) % 11) - 5
      const [low, high] = [Math.min(open, close) - 3, Math.max(open, close) + 3]
      return row(i, {
        dimension_0: previewDay(i),
        sum_amount: open,
        sum_units: close,
        sum_margin: low,
        sum_cost: high,
      })
    })
  },
  stage: row => {
    const stages = ['Running', 'Idle', 'Setup', 'Down']
    let at = Date.UTC(2026, 0, 1, 6)
    return Array.from({ length: 16 }, (_, i) => {
      const from = at
      at += (20 + ((i * 37) % 50)) * 60000
      return row(i, {
        dimension_0: new Date(from).toISOString(),
        dimension_1: new Date(at).toISOString(),
        dimension_2: stages[(i * 3) % stages.length],
      })
    })
  },
  barRace: row =>
    ['2022', '2023', '2024', '2025'].flatMap((year, y) =>
      previewIndex.map((v, i) => row(y * 5 + i, { dimension_0: year, dimension_1: v })),
    ),
  wordCloud: row =>
    ['Invoices', 'Leads', 'Orders', 'Tickets', 'Projects', 'Contracts', 'Visits', 'Quotes']
      .concat(['Refunds', 'Renewals', 'Trials', 'Demos', 'Calls', 'Emails'])
      .map((w, i) => row(i, { dimension_0: w, sum_amount: 10 + ((i * 53) % 90) })),
  barRange: row =>
    previewIndex.map((v, i) => row(i, { dimension_0: v, sum_units: row(i).sum_amount + 25 })),
  liquidFill: row => [row(0, { dimension_0: '*', sum_amount: 62, sum_units: 100 })],
  segmentedDoughnut: row => [row(0, { dimension_0: '*', sum_amount: 3.6 })],
}

// Many records in a few groups, for a box plot or a violin: dimension 0 is
// the record and dimension 1 its group.
const previewRecords = row =>
  previewSplit.flatMap((group, g) =>
    Array.from({ length: 24 }, (_, i) =>
      row(i, {
        dimension_0: `${group} ${i}`,
        dimension_1: group,
        sum_amount: 40 + g * 15 + (((i * 37) % 23) - 11) * (1 + g / 2),
      }),
    ),
  )
previewRows.boxplot = previewRecords
previewRows.violin = previewRecords

/**
 * A made-up report and its rows for drawing a starter's thumbnail: as many
 * dimensions as the starter shows best (two where it nests or splits, dates
 * where it draws time), and as many metrics as it needs values, at least two,
 * named `sum_amount`, `sum_units`, `sum_margin` and `sum_cost`.
 * @param {object} starter
 * @returns {{ report: object, rows: Array<object> }}
 */
export function starterPreview(starter) {
  const want = Math.min(Math.max(starter.dimensions, 1), starter.maxDimensions ?? 2)
  const dims = starter.dimensions === 0 && starter.maxDimensions === 0 ? 0 : want
  const metrics = previewMetrics.slice(0, Math.max(starter.values ?? 1, 2))
  const report = {
    moduleID: 'preview',
    dimensions: Array.from({ length: dims }, (_, i) => ({ field: `d${i}` })),
    metrics: [{ field: 'count' }, ...metrics.map(field => ({ field, aggregate: 'SUM' }))],
  }

  // Deterministic, uneven numbers, so bars and slices differ.
  const value = i => 20 + ((i * 37) % 60)
  const row = (i, cells = {}) => ({
    count: (value(i) % 9) + 1,
    ...Object.fromEntries(metrics.map((m, j) => [`sum_${m}`, value(i + j * 3) / (j + 1)])),
    ...cells,
  })

  let rows
  if (previewRows[starter.id]) {
    rows = previewRows[starter.id](row)
  } else if (dims === 0) {
    rows = [row(4, { dimension_0: '*' })]
  } else if (dims === 1) {
    rows = previewIndex.map((v, i) => row(i, { dimension_0: v }))
  } else {
    rows = previewIndex
      .slice(0, 4)
      .flatMap((a, i) =>
        previewSplit.map((b, j) => row(i * 3 + j, { dimension_0: a, dimension_1: b })),
      )
  }

  return { report, rows }
}

const hideLabels = { show: false }

/**
 * An option cut down to a picture: no legend, tooltip, titles, visual map
 * controls, axis text or data labels, no animation, and a tight grid.
 * The option handed in is changed and returned.
 * @param {object} option
 */
export function thumbnailOption(option) {
  const list = v => (Array.isArray(v) ? v : v ? [v] : [])

  option.animation = false
  option.legend = { show: false }
  // A timeline's picture is its first frame, standing still.
  for (const tl of list(option.timeline)) Object.assign(tl, { show: false, autoPlay: false })
  for (const frame of list(option.options)) delete frame.title
  option.tooltip = { show: false }
  option.toolbox = { show: false }
  delete option.title
  delete option.dataZoom
  for (const vm of list(option.visualMap)) vm.show = false
  option.grid = { left: 4, right: 4, top: 6, bottom: 4, containLabel: false }

  for (const key of ['xAxis', 'yAxis', 'radiusAxis', 'angleAxis', 'singleAxis']) {
    for (const axis of list(option[key])) {
      axis.axisLabel = hideLabels
      axis.name = ''
      axis.axisTick = hideLabels
    }
  }
  for (const axis of list(option.parallelAxis)) {
    axis.axisLabel = hideLabels
    axis.name = ''
  }
  for (const p of list(option.parallel)) Object.assign(p, { left: 6, right: 6, top: 6, bottom: 6 })
  for (const a of list(option.singleAxis))
    Object.assign(a, { left: 4, right: 4, top: 6, bottom: 6 })
  for (const p of list(option.polar)) p.radius = ['12%', '92%']
  // A bar race keeps room for ten bars; the picture fills it with its five.
  for (const a of list(option.yAxis)) if (a.type === 'category') delete a.max
  for (const radar of list(option.radar)) {
    radar.axisName = hideLabels
    radar.radius = '75%'
  }
  for (const c of list(option.calendar)) {
    Object.assign(c, {
      left: 4,
      right: 4,
      top: 6,
      bottom: 4,
      cellSize: ['auto', 'auto'],
      dayLabel: hideLabels,
      monthLabel: hideLabels,
      yearLabel: hideLabels,
    })
  }

  for (const s of list(option.series)) {
    if (!s || typeof s !== 'object') continue
    s.silent = true
    s.label = { ...(s.label || {}), show: false }
    s.labelLine = { show: false }
    s.markPoint = undefined
    s.markLine = undefined
    if (s.type === 'treemap') {
      Object.assign(s, { top: 0, bottom: 0, left: 0, right: 0, roam: false })
      s.breadcrumb = { show: false }
      s.upperLabel = hideLabels
    }
    if (s.type === 'gauge') {
      s.detail = { ...(s.detail || {}), show: false }
      s.title = hideLabels
    }
    if (s.type === 'sankey' || s.type === 'graph') s.left = s.right = 4
    if (s.type === 'graph') s.force = { ...s.force, layoutAnimation: false }
    // Text a custom series writes itself: a stage's names have no switch.
    if (s.type === 'custom') {
      s.itemPayload = { ...s.itemPayload, label: hideLabels }
      if (s.renderItem === 'stage') {
        s.itemPayload.axisLabel = { color: 'transparent' }
        s.itemPayload.itemStyle = { ...s.itemPayload.itemStyle, verticalMargin: 2 }
      }
    }
    // Made-up rows come in no order; a picture of a funnel narrows.
    if (s.type === 'funnel') {
      Object.assign(s, { left: '10%', width: '80%', top: 6, bottom: 6, sort: 'descending' })
    }
  }

  return option
}

/**
 * Why a starter does not fit report 1, or '' when it does: its dimension
 * count, then how many value columns it has (its metrics, or count without
 * one). `short` gives the one-line form a template tile carries.
 * @param {(key: string, params?: object) => string} t
 * @param {object} starter
 * @param {number} count
 * @param {boolean} [short]
 * @param {number} [values]
 */
export function starterMisfit(t, starter, count, short = false, values = 1) {
  const key = (long, brief) => `chart.edit.custom.starter.${short ? `fit.${brief}` : long}`
  if (count < starter.dimensions) {
    return t(key('needsDimensions', 'needs'), { count: starter.dimensions })
  }
  if (starter.maxDimensions === 0 && count > 0) {
    return t(key('noDimensions', 'none'))
  }
  if (starter.maxDimensions !== undefined && count > starter.maxDimensions) {
    return t(key('atMostDimensions', 'atMost'), { count: starter.maxDimensions })
  }
  if (values < (starter.values ?? 1)) {
    return t(key('needsValues', 'values'), { count: starter.values })
  }
  return ''
}

/**
 * A module's fields and system fields, each system field under its translated
 * label: what `customChartColumnLabels` names columns from. None without a module.
 * @param {(key: string, params?: object) => string} t
 * @param {object} [module]
 */
export function customChartFields(t, module) {
  if (!module) return []
  const system = module.systemFields ? module.systemFields() : []
  return [...module.fields, ...system.map(sf => ({ ...sf, label: t(`field.system.${sf.name}`) }))]
}

/**
 * A report's columns in words, by column name: `customChartColumnLabels` as an
 * object, the `label` a starter's `build` takes and the labels a drawn chart
 * gives its dataset columns.
 * @param {(key: string, params?: object) => string} t
 * @param {object} report
 * @param {Array<{ name: string, label?: string }>} fields
 * @returns {{ [column: string]: string }}
 */
export function customChartColumnLabelMap(t, report = {}, fields = [], options = {}) {
  return Object.fromEntries(
    customChartColumnLabels(t, report, fields, options).map(({ column, label }) => [column, label]),
  )
}

/**
 * Every column a report's rows carry, each with what it holds in words: a
 * dimension's field (and its bucket), the record count, a metric's function and
 * field. `fields` are the module's, system fields included.
 * @param {(key: string, params?: object) => string} t
 * @param {object} report
 * @param {Array<{ name: string, label?: string }>} fields
 * @param {{ plain?: boolean }} options `plain` names a metric by its field alone
 * @returns {Array<{ column: string, label: string }>}
 */
export function customChartColumnLabels(t, report = {}, fields = [], { plain = false } = {}) {
  const fieldLabel = name => {
    const f = fields.find(f => f.name === name)
    return f?.label || name
  }
  const bucket = modifier => {
    const fn = compose.chartUtil.dimensionFunctions.find(d => d.value === modifier)
    return fn && fn.value !== compose.chartUtil.dimensionFunctions[0]?.value
      ? t(`chart.edit.dimension.function.${fn.text}`)
      : ''
  }
  const aggregate = value => {
    const fn = compose.chartUtil.aggregateFunctions.find(a => a.value === value)
    return fn ? t(`chart.edit.metric.function.${fn.text}`) : value
  }

  const dimensions = (report.dimensions || []).filter(d => d?.field)
  const metrics = (report.metrics || []).filter(m => m?.field && m.field !== 'count')

  return compose.customChartColumns(report).map(column => {
    const d = /^dimension_(\d+)$/.exec(column)
    if (d) {
      const dim = dimensions[Number(d[1])]
      if (!dim) return { column, label: t('chart.edit.custom.columns.everything') }
      const by = bucket(dim.modifier)
      return {
        column,
        label: by
          ? t('chart.edit.custom.columns.bucketed', { field: fieldLabel(dim.field), bucket: by })
          : fieldLabel(dim.field),
      }
    }
    if (column === 'count') return { column, label: t('chart.edit.custom.columns.count') }

    const m = metrics.find(m => compose.customChartColumns({ metrics: [m] }).at(-1) === column)
    return {
      column,
      label: !m
        ? column
        : plain
          ? fieldLabel(m.field)
          : t('chart.edit.custom.columns.metric', {
              function: aggregate(m.aggregate),
              field: fieldLabel(m.field),
            }),
    }
  })
}

/**
 * Whether a report is still as `newCustomReport` made it: no dimensions and
 * only the count metric. Only such a report gets an empty dimension row once it
 * has a module.
 * @param {object} report
 */
export function isUntouchedReport(report = {}) {
  const metrics = report.metrics || []
  return !(report.dimensions || []).length && metrics.length === 1 && metrics[0]?.field === 'count'
}

/**
 * An empty dimension row: no field yet, and the first modifier, no grouping.
 */
export function newCustomDimension() {
  return { field: undefined, modifier: compose.chartUtil.dimensionFunctions[0]?.value }
}

/**
 * The report a new custom chart starts with: no module yet, one count metric
 * and no dimensions.
 */
export function newCustomReport() {
  return { moduleID: undefined, filter: '', dimensions: [], metrics: [{ field: 'count' }] }
}

/**
 * A new custom chart's config: one report and the bar starter over it.
 */
export function newCustomConfig() {
  const report = newCustomReport()
  const starter = customChartStarters.find(({ id }) => id === 'barLine')

  return {
    reports: [report],
    custom: { option: starter.build(compose.customChartColumns(report)) },
  }
}

/**
 * A report's raw rows with every Select dimension in the order its field lists
 * the options, a value the field does not offer after them. Each other
 * dimension keeps the order its values first appear in, so rows the reporter
 * grouped stay grouped. Rows are not copied; the list is.
 * @param {Array<object>} rows
 * @param {Array<{ field?: string }>} dimensions
 * @param {Array<{ name: string, kind: string, options?: object }>} fields
 */
export function orderRowsBySelectOptions(rows = [], dimensions = [], fields = []) {
  const ranks = dimensions.map(({ field } = {}, i) => {
    const column = `dimension_${i}`
    const fieldObj = fields.find(({ name }) => name === field)
    const options = fieldObj?.kind === 'Select' ? fieldObj.options?.options || [] : []
    const order = new Map()

    options.forEach((o, j) => order.set(String(typeof o === 'object' ? o?.value : o), j))
    for (const r of rows) {
      const v = String(r[column] ?? '')
      if (!order.has(v)) order.set(v, order.size)
    }

    return r => order.get(String(r[column] ?? ''))
  })

  if (!dimensions.some(({ field } = {}) => fields.find(f => f.name === field)?.kind === 'Select')) {
    return rows
  }

  return rows
    .map((r, i) => ({ r, i, key: ranks.map(rank => rank(r)) }))
    .sort((a, b) => {
      for (let k = 0; k < a.key.length; k++) {
        if (a.key[k] !== b.key[k]) return a.key[k] - b.key[k]
      }
      return a.i - b.i
    })
    .map(({ r }) => r)
}

/**
 * A validator error as the author reads it.
 * @param {(key: string, params?: object) => string} t
 * @param {{ code: string, path: string, message: string, params?: object }} error
 */
export function customChartErrorText(t, { code, path, message, params = {} }) {
  const key = `chart.edit.custom.error.${code}`
  const text = t(key, { ...params, path })
  return text === key ? message : text
}

/**
 * Parses the option editor's text. An error carries the parser's message.
 * @param {string} text
 * @returns {{ option?: unknown, error?: string }}
 */
export function parseCustomOption(text) {
  try {
    return { option: JSON.parse(text) }
  } catch (e) {
    return { error: e instanceof Error ? e.message : String(e) }
  }
}

/**
 * Everything that keeps a custom chart from saving: an option that does not
 * parse, a report missing what the reporter needs, and every validator error.
 * Same shape as the validator's errors; while the text does not parse the
 * option's own checks wait, since they would describe the last version that did.
 * @param {object} config
 * @param {string} [jsonError] What the parser said about the editor's text
 */
export function customChartIssues(config = {}, jsonError) {
  const issues = []

  ;(config.reports || []).forEach((r = {}, i) => {
    const report = i + 1

    if (!r.moduleID) {
      issues.push({ code: 'missing_module', path: `reports.${i}.moduleID`, params: { report } })
    }

    ;(r.dimensions || []).forEach((d, j) => {
      if (!d?.field) {
        issues.push({
          code: 'missing_dimension_field',
          path: `reports.${i}.dimensions.${j}.field`,
          params: { report, dimension: j + 1 },
        })
      }
    })
    ;(r.metrics || []).forEach((m, j) => {
      if (!m?.field) {
        issues.push({
          code: 'missing_metric_field',
          path: `reports.${i}.metrics.${j}.field`,
          params: { report, metric: j + 1 },
        })
      } else if (m.field !== 'count' && !m.aggregate) {
        issues.push({
          code: 'missing_metric_aggregate',
          path: `reports.${i}.metrics.${j}.aggregate`,
          params: { report, metric: j + 1 },
        })
      }
    })
  })

  if (jsonError) {
    issues.push({ code: 'invalid_json', path: '', params: { error: jsonError } })
    return issues.map(withMessage)
  }

  return [...issues.map(withMessage), ...compose.validateCustomChart(config)]
}

function withMessage(issue) {
  return { message: issue.code, ...issue }
}
