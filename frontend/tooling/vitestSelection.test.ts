import { execFile } from 'node:child_process';
import { cp, readFile, mkdir, mkdtemp, rm, symlink, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { promisify } from 'node:util';
import { expect, it, onTestFinished } from 'vitest';

it('limits Vitest discovery to the selected file or directory', async () => {
  const root = await mkdtemp(join(tmpdir(), 'vitest-selection-'));
  onTestFinished(() => rm(root, { recursive: true, force: true }));
  await symlink(
    resolve('node_modules'),
    join(root, 'node_modules'),
    process.platform === 'win32' ? 'junction' : 'dir',
  );
  for (const name of ['package.json', 'vitest.config.ts'])
    await cp(resolve(name), join(root, name));
  for (const name of ['src/shared/lib/test', 'tooling/checks', 'src/tooling/checks'])
    await mkdir(join(root, name), { recursive: true });
  for (const name of ['browserPlatform', 'conditionWait'])
    await writeFile(join(root, 'src/shared/lib/test', name + '.ts'), '');
  for (const name of ['src/example.test.ts', 'tooling/checks/example.test.ts'])
    await writeFile(join(root, name), "import {it} from 'vitest'; it('selected',()=>{});");
  for (const name of ['src/example.test.tsx', 'src/tooling/checks/example.test.ts'])
    await writeFile(join(root, name), "throw new Error('outside selection');");
  for (const path of ['src/example.test.ts', 'tooling/checks/']) {
    await promisify(execFile)(
      process.execPath,
      [
        resolve('node_modules/vitest/vitest.mjs'),
        'run',
        '--reporter=json',
        '--outputFile=selection.json',
        path,
      ],
      { cwd: root, env: { ...process.env, DATABASUS_VITEST_PATH: path } },
    );
    expect(JSON.parse(await readFile(join(root, 'selection.json'), 'utf8'))).toMatchObject({
      numPassedTests: 1,
      numTotalTestSuites: 1,
    });
  }
});
