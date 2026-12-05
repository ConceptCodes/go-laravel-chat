import { defineConfig } from '@playwright/test';

export default defineConfig({
    testDir: './tests/browser',
    use: { baseURL: 'http://127.0.0.1:8010' },
    webServer: {
        command: 'go run ./tests/browser/server',
        url: 'http://127.0.0.1:8010/up',
        env: {
            QUEUE_CONNECTION: 'database',
            BROADCAST_CONNECTION: 'reverb',
            REVERB_APP_ID: 'browser-test',
            REVERB_APP_KEY: 'browser-test-key',
            REVERB_APP_SECRET: 'browser-test-secret',
            REVERB_HOST: '127.0.0.1',
            REVERB_PORT: '8011',
            REVERB_SCHEME: 'http',
            REVERB_SERVER_HOST: '127.0.0.1',
            REVERB_SERVER_PORT: '8011',
            REVERB_APP_ALLOWED_ORIGINS: '127.0.0.1',
        },
    },
});
