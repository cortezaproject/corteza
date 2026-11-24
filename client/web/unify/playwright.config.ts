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

// Two ways to run. Named specs go to the dev server with one worker. The whole
// suite (E2E_BUILD=1: `make e2e`, dev_e2e_run 'all') goes to a production build,
// which boots the app fast enough for several workers; vite's dev server
// serves one boot at a time.
const built = process.env.E2E_BUILD === '1'
const baseURL = process.env.E2E_BASE_URL || 'http://localhost:5173'

// The build is served beside the dev server, a thousand ports up, and the
// browser is told the dev server's address is there. Every URL a spec sees is
// the one the stack knows: the sign-in redirect, and the links the server
// builds from DOMAIN_WEBAPP.
const dev = new URL(baseURL)
const buildPort = Number(dev.port) + 1000

// Specs nothing may run beside: one asserts on data every other spec writes to
// (the instance's event log), one exports a namespace, which the server
// refuses now and then while other specs write.
const ALONE = [/admin\/event-log-chain\.spec\.ts/, /compose\/namespace-import\.spec\.ts/]

// Specs on one live list of the e2e user's (the messaging room list, which
// every room and message of theirs redraws): one of them at a time, beside
// the rest of the suite.
const MESSAGING = /sections\/messaging\//

// The browser arguments of this run's mode, which a spec passing arguments of
// its own must keep (`browserArgs` in e2e/fixtures.ts).
process.env.E2E_BROWSER_ARGS = JSON.stringify(
  built ? [`--host-rules=MAP ${dev.host} ${dev.hostname}:${buildPort}`] : [],
)

const chromium = {
  ...devices['Desktop Chrome'],
  launchOptions: { args: JSON.parse(process.env.E2E_BROWSER_ARGS) },
}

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
        command: `npx vite build --outDir e2e/.build && npx vite preview --outDir e2e/.build --port ${buildPort} --strictPort`,
        url: `${dev.protocol}//${dev.hostname}:${buildPort}`,
        reuseExistingServer: false,
        timeout: 180000,
      }
    : undefined,
  projects: [
    // With several workers, the specs that must run alone are the setup's
    // teardown: they start once everything else has finished, passed or not.
    {
      name: 'setup',
      use: { launchOptions: chromium.launchOptions },
      testMatch: /auth\.setup\.ts/,
      teardown: built ? 'alone' : undefined,
    },
    {
      name: 'chromium',
      use: chromium,
      testIgnore: built ? [...ALONE, MESSAGING] : undefined,
      dependencies: ['setup'],
    },
    ...(built
      ? [
          {
            name: 'messaging',
            use: chromium,
            testMatch: MESSAGING,
            workers: 1,
            dependencies: ['setup'],
          },
        ]
      : []),
    ...(built ? [{ name: 'alone', use: chromium, testMatch: ALONE, workers: 1 }] : []),
  ],
})
