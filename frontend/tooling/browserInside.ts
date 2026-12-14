import { execFileSync } from 'node:child_process';
import { once } from 'node:events';
import { mkdtemp, readFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { preview } from 'vite';

import { runChild } from './runChild.ts';
import { verifyBrowserProbes } from './verifyBrowserProbes.ts';

const getRequiredWorkerCount = () => {
  const workerCount = process.env.BROWSER_WORKERS;
  if (!workerCount || !/^[1-9][0-9]*$/.test(workerCount))
    throw new Error('The browser runner must pass a positive BROWSER_WORKERS count');

  return workerCount;
};

const workerCount = getRequiredWorkerCount();
const environment = JSON.parse(await readFile('browser/environment.json', 'utf8'));
if (
  process.versions.node !== environment.nodeVersion ||
  execFileSync('pnpm', ['--version'], { encoding: 'utf8' }).trim() !== environment.pnpmVersion
)
  throw new Error('Browser runtime versions disagree with the pinned environment');

const built = await runChild('pnpm', ['build']);
if (built) process.exit(built);
const releaseBuild = await runChild(
  'pnpm',
  ['exec', 'vite', 'build', '--base', '/release/', '--outDir', 'dist/release'],
  {
    env: { ...process.env, VITE_APP_VERSION: '1.0.0' },
  },
);
if (releaseBuild) process.exit(releaseBuild);

// Each run owns its container network namespace; a stable origin keeps visible URLs reproducible.
const server = await preview({ preview: { host: '127.0.0.1', port: 4173, strictPort: true } });
try {
  if (!server.httpServer.listening) await once(server.httpServer, 'listening');
  const address = server.httpServer.address();
  if (!address || typeof address === 'string')
    throw new Error('Browser preview has no bound TCP port');
  const baseURL = `http://127.0.0.1:${address.port}`;
  if (!(await fetch(baseURL, { signal: AbortSignal.timeout(10000) })).ok)
    throw new Error('Production preview readiness failed');

  process.env.BROWSER_BASE_URL = baseURL;
  if (process.env.BROWSER_SELF_CHECKS !== '0') await verifyBrowserProbes();

  // Playwright writes and deletes a trace for every test. Windows bind mounts can reject
  // its file copies, so only retained artifacts cross the mount.
  const results = await mkdtemp(join(tmpdir(), 'databasus-playwright-'));
  try {
    process.exitCode = await runChild('pnpm', [
      'exec',
      'playwright',
      'test',
      '--project=ui',
      `--output=${results}`,
      `--workers=${workerCount}`,
      ...(process.env.BROWSER_SHARD ? [`--shard=${process.env.BROWSER_SHARD}`] : []),
    ]);
    execFileSync('cp', ['-R', results, 'test-results']);
  } finally {
    await rm(results, { recursive: true, force: true });
  }
} finally {
  await new Promise<void>((resolve, reject) =>
    server.httpServer.close((error) => (error ? reject(error) : resolve())),
  );
}
