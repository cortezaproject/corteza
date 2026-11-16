// Theme, Language and Text direction as the user sets them: in the profile
// menu's submenus and on the sign-in profile page, each defaulting to the
// system's.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/display-settings.mjs
//
// The checks change the signed-in user's own settings and put back what they
// found, whatever happens in between.
import { drive, check } from '../drive.mjs'
import { stack } from '../stack.mjs'

const { HUMAN_AUTH } = stack()

const raw = p => p.raw

// The signed-in user's display settings, read from the running app.
const settingsOf = p =>
  raw(p).evaluate(() => {
    const app = [...document.querySelectorAll('*')].find(e => e.__vue_app__)?.__vue_app__
    const { meta } = app.config.globalProperties.$Auth.user
    return {
      theme: meta.theme || '',
      preferredLanguage: meta.languageSetting || '',
      textDirection: meta.textDirection || '',
      inForce: meta.preferredLanguage,
    }
  })

// Saves settings straight through the API, as the app does.
const save = (p, meta) =>
  raw(p).evaluate(meta => {
    const app = [...document.querySelectorAll('*')].find(e => e.__vue_app__)?.__vue_app__
    const { $SystemAPI, $Auth } = app.config.globalProperties
    return $SystemAPI.userUpdate({ ...$Auth.user, meta }).then(() => true)
  }, meta)

async function withSettingsRestored(p, body) {
  await p.open('/')
  const { theme, preferredLanguage, textDirection } = await settingsOf(p)
  try {
    await body()
  } finally {
    if (!raw(p).url().startsWith(HUMAN_AUTH)) await p.open('/')
    else await p.open('/')
    await save(p, { theme, preferredLanguage, textDirection })
  }
}

// A menu row by its label; 'System' also matches its entry naming what it
// resolves to, such as 'System (Light)'.
const menuRow = (p, label) =>
  raw(p)
    .locator('[data-pc-section="itemlink"]')
    .filter({
      has: raw(p).locator('[data-pc-section="itemlabel"]', {
        hasText: new RegExp(`^${label}( \\(.*\\))?$`),
      }),
    })

async function pick(p, setting, choice) {
  await raw(p).locator('[data-test-id="dropdown-profile"]').click()
  await menuRow(p, setting).click()
  await menuRow(p, choice).click()
  await raw(p).waitForTimeout(500)
}

// Submits the profile form and waits for the page it redirects to.
const submit = page =>
  Promise.all([
    page.waitForNavigation({ waitUntil: 'domcontentloaded' }),
    page.locator('[data-test-id="button-submit"]').click(),
  ])

const htmlState = p =>
  raw(p).evaluate(() => ({
    dir: document.documentElement.dir,
    dark: document.documentElement.classList.contains('dark'),
    lang: document.documentElement.lang,
  }))

drive(
  'the Text direction setting overrides the system locale and survives a reload',
  async p => {
    await withSettingsRestored(p, async () => {
      await pick(p, 'Text direction', 'Right to left')
      check('picking it turns the page rtl', (await htmlState(p)).dir === 'rtl')

      await raw(p).reload()
      await raw(p).waitForSelector('[data-test-id="dropdown-profile"]')
      check('it is still rtl after a reload', (await htmlState(p)).dir === 'rtl')

      await pick(p, 'Text direction', 'System')
      check('System goes back to the English locale, ltr', (await htmlState(p)).dir === 'ltr')
    })
  },
  { locale: 'en-US' },
)

drive('the System theme follows the colour scheme as it changes', async p => {
  await withSettingsRestored(p, async () => {
    await raw(p).emulateMedia({ colorScheme: 'light' })
    await pick(p, 'Theme', 'System')
    check('light while the system is light', !(await htmlState(p)).dark)

    await raw(p).emulateMedia({ colorScheme: 'dark' })
    await raw(p).waitForTimeout(300)
    check('dark as soon as the system turns dark', (await htmlState(p)).dark)

    await pick(p, 'Theme', 'Light')
    check('an explicit Light stays light on a dark system', !(await htmlState(p)).dark)
  })
})

drive(
  'the System language falls back to English for a language not on offer',
  async p => {
    await withSettingsRestored(p, async () => {
      await save(p, { preferredLanguage: '' })
      await raw(p).reload()
      await raw(p).waitForSelector('[data-test-id="dropdown-profile"]')
      const got = await settingsOf(p)
      check('the setting reads as System', got.preferredLanguage === '', JSON.stringify(got))
      check('English is in force', got.inForce === 'en', JSON.stringify(got))
      check('the page says so', (await htmlState(p)).lang === 'en')
    })
  },
  { locale: 'ar' },
)

drive(
  'the sign-in profile page saves all three and the sign-in pages follow them',
  async p => {
    await withSettingsRestored(p, async () => {
      const page = raw(p)
      await page.goto(HUMAN_AUTH)
      await page.selectOption('[data-test-id="select-theme"]', 'dark')
      await page.selectOption('[data-test-id="select-language"]', '')
      await page.selectOption('[data-test-id="select-text-direction"]', 'rtl')
      await submit(page)

      await page.goto(HUMAN_AUTH)
      const form = await page.evaluate(() => ({
        theme: document.querySelector('[data-test-id="select-theme"]').value,
        language: document.querySelector('[data-test-id="select-language"]').value,
        dir: document.querySelector('[data-test-id="select-text-direction"]').value,
        htmlDir: document.documentElement.dir,
        mode: document.documentElement.dataset.colorMode,
      }))
      check('the form shows Dark', form.theme === 'dark', JSON.stringify(form))
      check('the form shows System for the language', form.language === '', JSON.stringify(form))
      check('the form shows Right to left', form.dir === 'rtl', JSON.stringify(form))
      check('the page runs rtl', form.htmlDir === 'rtl', JSON.stringify(form))
      check('the page is dark', form.mode === 'dark', JSON.stringify(form))

      await page.selectOption('[data-test-id="select-theme"]', '')
      await page.selectOption('[data-test-id="select-text-direction"]', '')
      await submit(page)

      await page.emulateMedia({ colorScheme: 'dark' })
      await page.goto(HUMAN_AUTH)
      const system = await page.evaluate(() => ({
        dir: document.documentElement.dir,
        mode: document.documentElement.dataset.colorMode,
      }))
      check(
        'System direction follows the English locale',
        system.dir === 'ltr',
        JSON.stringify(system),
      )
      check('System theme follows a dark system', system.mode === 'dark', JSON.stringify(system))

      await page.emulateMedia({ colorScheme: 'light' })
      await page.waitForTimeout(200)
      const light = await page.evaluate(() => document.documentElement.dataset.colorMode)
      check('and turns light with it', light === 'light', light)
    })
  },
  { locale: 'en-US' },
)

drive(
  "the sign-in pages run in an Arabic system locale's direction when none is picked",
  async p => {
    await p.open('/')
    const { textDirection } = await settingsOf(p)
    check('the user picked no direction', textDirection === '', textDirection)
    await raw(p).goto(HUMAN_AUTH)
    const dir = await raw(p).evaluate(() => document.documentElement.dir)
    check('the page runs rtl', dir === 'rtl', dir)
  },
  { locale: 'ar' },
)
