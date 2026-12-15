import { fileURLToPath, URL } from 'node:url';
import { defineConfig } from 'vitest/config';

const getTestPaths = () => {
  const path = process.env.DATABASUS_VITEST_PATH;
  if (!path) return ['src/**/*.test.{ts,tsx}', 'tooling/**/*.test.ts'];

  // Vitest treats positional paths as substrings, even for complete filenames.
  const literal = path.replace(/[\\*?{}[\]()!+@]/g, '\\$&');
  if (path.endsWith('/'))
    return [literal + (path.startsWith('src/') ? '**/*.test.{ts,tsx}' : '**/*.test.ts')];
  return /\.test\.ts$/.test(path) || (path.startsWith('src/') && path.endsWith('.test.tsx'))
    ? [literal]
    : [];
};

export default defineConfig({
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
  server: {
    fs: {
      // websitePages.test.ts reads ../website/app/i18n.ts to check the application's links to
      // website pages against the pages the website translates.
      allow: ['..'],
    },
  },
  test: {
    environment: 'node',
    include: getTestPaths(),
    setupFiles: ['src/shared/lib/test/browserPlatform.ts', 'src/shared/lib/test/conditionWait.ts'],
    // The only time limit of a test. Its waits follow conditions, so this bounds a hung test and
    // does not pace a healthy one, however loaded the machine is.
    testTimeout: 60_000,
    hookTimeout: 60_000,
  },
});
