import { computed, inject, provide, unref } from 'vue'
import { useI18n } from 'vue-i18n'
import { regimeOf } from '../config/comply'

const T = 'project.console.comply'
const REGIME = Symbol('complyRegime')

// The regime a Comply page works in, by its section key, for every component
// under it.
export const provideComplyRegime = section => provide(REGIME, section)

// A Comply message in the regime's own words: its entry under
// `regimes.<section>` when it has one, the shared one otherwise. The page that
// provides the regime names its section; the components under it inherit it.
export const useComplyWords = own => {
  const { t, te } = useI18n()
  const section = own || inject(REGIME, 'euAiAct')
  const regime = computed(() => regimeOf(unref(section)))
  const w = (path, ...args) => {
    const key = `${T}.regimes.${regime.value.key}.${path}`
    return t(te(key) ? key : `${T}.${path}`, ...args)
  }
  return { w, regime }
}

// useComplyWords for a page that shows several regimes: the regime's section
// key comes with each message.
export const useComplyWordsFor = () => {
  const { t, te } = useI18n()
  return (section, path, ...args) => {
    const key = `${T}.regimes.${regimeOf(section).key}.${path}`
    return t(te(key) ? key : `${T}.${path}`, ...args)
  }
}
