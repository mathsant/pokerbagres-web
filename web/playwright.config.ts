import { defineConfig, devices } from '@playwright/test'

// The server embeds the built front, so run `pnpm run build` first
// (`pnpm e2e` does it). Short times make timeouts testable.
const PORT = 8090
// The fake Google, fixed in e2e/fakegoogle.
const GOOGLE_PORT = 8091
// The fake mail server, fixed in e2e/fakemail: messages over HTTP, and SMTP.
const MAIL_PORT = 8092
const SMTP_PORT = 8093
const database =
  process.env.TEST_DATABASE_URL ??
  'postgres://pokerbagres:pokerbagres@localhost:5432/pokerbagres?sslmode=disable'

export default defineConfig({
  testDir: './e2e',
  timeout: 120_000,
  fullyParallel: false,
  workers: 1,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : 'list',
  use: {
    baseURL: `http://127.0.0.1:${PORT}`,
    trace: 'retain-on-failure',
    ...devices['Desktop Chrome'],
  },
  webServer: [
    {
      command: 'go run ./web/e2e/fakegoogle',
      cwd: '..',
      url: `http://127.0.0.1:${GOOGLE_PORT}/.well-known/openid-configuration`,
      reuseExistingServer: !process.env.CI,
      timeout: 180_000,
    },
    {
      command: 'go run ./web/e2e/fakemail',
      cwd: '..',
      url: `http://127.0.0.1:${MAIL_PORT}`,
      reuseExistingServer: !process.env.CI,
      timeout: 180_000,
    },
    {
      command: 'go run ./cmd/server',
      cwd: '..',
      url: `http://127.0.0.1:${PORT}/healthz`,
      reuseExistingServer: !process.env.CI,
      timeout: 180_000,
      env: {
        ADDR: `127.0.0.1:${PORT}`,
        // Only for the preview of a shared link.
        PUBLIC_URL: 'https://pokerbagres.example',
        DATABASE_URL: database,
        GUEST_COOKIE_SECRET: 'e2e-secret-e2e-secret-e2e-secret-e2e',
        TURN_TIME: '5s',
        RESERVE_TIME: '2s',
        DEAL_GRACE: '500ms',
        // Long enough for the result to appear after the animation of the end.
        FOLD_PAUSE: '2200ms',
        SHOWDOWN_PAUSE: '4500ms',
        REACTION_INTERVAL: '1s',
        RECAP_MIN_HANDS: '4',
        BOT_THINK_MIN: '100ms',
        BOT_THINK_MAX: '200ms',
        PUBLIC_TABLES: 'true',
        PUBLIC_ABSENCE_LIMIT: '6s',
        // Longer than the absence, so a lost seat can be seen before the end.
        PUBLIC_IDLE_CLOSE: '15s',
        ACCOUNTS: 'true',
        OIDC_ISSUER: `http://127.0.0.1:${GOOGLE_PORT}`,
        GOOGLE_CLIENT_ID: 'e2e',
        GOOGLE_CLIENT_SECRET: 'e2e',
        GOOGLE_REDIRECT_URL: `http://127.0.0.1:${PORT}/api/auth/google/callback`,
        REFILL_INTERVAL: '20s',
        PASSWORD_LOGIN: 'true',
        SMTP_ADDR: `127.0.0.1:${SMTP_PORT}`,
        MAIL_FROM: 'PokerBagres <no-reply@localhost>',
        // Shorter than the way from one code to the next in email-login.spec.ts.
        EMAIL_CODE_INTERVAL: '100ms',
        SIT_AND_GO: 'true',
        // One queue, for two people.
        SIT_AND_GO_MENU: '1000x2',
        SIT_AND_GO_START_DELAY: '3s',
        SIT_AND_GO_QUEUE_GRACE: '3s',
        LEAGUES: 'true',
        LEAGUE_START_GRACE: '20s',
        // Every run comes from this computer.
        SIGNUPS_PER_ADDRESS: '1000',
        PRIVATE_TABLES_PER_ADDRESS: '1000',
        EMAIL_CODES_PER_ADDRESS: '1000',
      },
    },
  ],
})
