import { defineConfig, devices } from '@playwright/test'
import { existsSync, readFileSync } from 'node:fs'

// Local config comes from .env.e2e (gitignored — see .env.e2e.example).
// E2E attaches to an already-running dev stack (make dev-all); it never seeds
// anything itself. CI boot story: see .intent/TODO.md.
if (existsSync(new URL('./.env.e2e', import.meta.url))) {
  for (const line of readFileSync(new URL('./.env.e2e', import.meta.url), 'utf8').split('\n')) {
    const m = line.match(/^([A-Z0-9_]+)=(.*)$/)
    if (m && process.env[m[1]] === undefined) process.env[m[1]] = m[2]
  }
}

// Two ways to run. Named specs go to this checkout's dev server with one
// worker. The whole suite (`make e2e`, dev_e2e_run 'all') runs through
// dev/agent/e2e-stack.sh: a production build of the webapp, which boots the
// app fast enough for several workers, against the run's own API on an empty
// database. The script passes the build's address and the API's.
const built = process.env.E2E_BUILD === '1'
const baseURL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const apiURL = process.env.E2E_API_URL
if (built && !apiURL)
  throw new Error('a whole-suite run goes through dev/agent/e2e-stack.sh (make e2e)')
const web = new URL(baseURL)

// Specs nothing may run beside: one asserts on data every other spec writes to
// (the instance's event log).
const ALONE = [/admin\/event-log-chain\.spec\.ts/]

// Specs that share something only one of them may work on at a time, each
// group its own project with one worker, beside the rest of the suite:
// messaging, on one live list of the e2e user's (the room list, which every
// room and message of theirs redraws); and the Corredor specs, on the
// agent-sandbox fixture's few contacts, which their scripts change.
const ONE_AT_A_TIME = {
  messaging: /sections\/messaging\//,
  corredor: /sections\/.*corredor-[a-z-]+\.spec\.ts/,
}

const chromium = { ...devices['Desktop Chrome'] }

export default defineConfig({
  testDir: './e2e',
  outputDir: './e2e/.results',
  fullyParallel: false, // a file's tests run in order, on one worker
  retries: 0,
  workers: built ? Number(process.env.E2E_WORKERS || 4) : 1,
  reporter: [['list']],
  // Beside other workers a screen's first load can pass five seconds.
  expect: { timeout: built ? 10000 : 5000 },
  use: {
    baseURL,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  webServer: built
    ? {
        // The build's config.js names the run's API, not the checkout's.
        command:
          `npx vite build --outDir e2e/.build && ` +
          `echo "window.HumanAPI = '${apiURL}'" > e2e/.build/config.js && ` +
          `npx vite preview --outDir e2e/.build --port ${web.port} --strictPort`,
        url: web.origin,
        reuseExistingServer: false,
        timeout: 180000,
      }
    : undefined,
  projects: [
    // With several workers, the specs that must run alone are the setup's
    // teardown: they start once everything else has finished, passed or not.
    {
      name: 'setup',
      testMatch: /auth\.setup\.ts/,
      teardown: built ? 'alone' : undefined,
    },
    {
      name: 'chromium',
      use: chromium,
      testIgnore: built ? [...ALONE, ...Object.values(ONE_AT_A_TIME)] : undefined,
      dependencies: ['setup'],
    },
    ...(built
      ? Object.entries(ONE_AT_A_TIME).map(([name, testMatch]) => ({
          name,
          use: chromium,
          testMatch,
          workers: 1,
          dependencies: ['setup'],
        }))
      : []),
    ...(built ? [{ name: 'alone', use: chromium, testMatch: ALONE, workers: 1 }] : []),
  ],
})
