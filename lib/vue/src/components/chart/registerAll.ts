let registered: Promise<void> | undefined

/**
 * Registers every echarts series type, component and feature, once. The
 * modules load as their own chunk on the first call, so a page drawing only
 * the built-in chart types never downloads them.
 */
export function registerAllEchartsModules(): Promise<void> {
  registered ??= Promise.all([import('echarts/core'), import('./echartsModules')])
    .then(([{ use }, { allEchartsModules }]) => use(allEchartsModules as Parameters<typeof use>[0]))
    .catch(e => {
      registered = undefined
      throw e
    })

  return registered
}
