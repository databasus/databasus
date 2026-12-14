import { spawn } from 'node:child_process';
import { mkdtemp, mkdir, writeFile, readFile, readdir, rm, cp } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';
import { describe, expect, it } from 'vitest';

const runFixture = async ({
  mode,
  isInterrupt = false,
  architecture = process.arch,
  args = ['--project=ui'],
  isCi = false,
  processorCount = 4,
}: {
  mode: string;
  isInterrupt?: boolean;
  architecture?: string;
  args?: string[];
  isCi?: boolean;
  processorCount?: number;
}) => {
  const directory = await mkdtemp(join(tmpdir(), 'databasus-browser-fixture-'));
  const root = join(directory, 'frontend');
  const markers = join(directory, 'containers');
  const binary = join(directory, 'bin');

  try {
    await Promise.all([
      mkdir(join(root, 'browser'), { recursive: true }),
      mkdir(join(directory, 'tools/pnpm'), { recursive: true }),
      mkdir(markers),
      mkdir(binary),
    ]);

    for (const file of [
      'browser/Dockerfile',
      'browser/environment.json',
      'package.json',
      'pnpm-lock.yaml',
      'pnpm-workspace.yaml',
    ])
      await cp(resolve(file), join(root, file));
    await cp(resolve('../mise.toml'), join(directory, 'mise.toml'));
    for (const file of ['package.json', 'package-lock.json'])
      await cp(resolve('../tools/pnpm', file), join(directory, 'tools/pnpm', file));

    const docker = `const fs = require('node:fs');
const path = require('node:path');
const http = require('node:http');
const args = process.argv.slice(2);
const directory = process.env.FIXTURE_CONTAINERS;
if(args[0] === 'build') { console.log('BUILD_ARGS '+JSON.stringify(args)); if(process.env.FIXTURE_MODE === 'checksum') { console.error('sha256sum: WARNING: computed checksum did NOT match'); process.exit(9); } process.exit(0); }
if(args[0] === 'rm') { const marker=path.join(directory,args.at(-1)); if(fs.existsSync(marker)){ const pid=Number(fs.readFileSync(marker)); try { process.kill(pid,'SIGTERM'); } catch {} fs.unlinkSync(marker); } process.exit(0); }
console.log('RUN_ARGS '+JSON.stringify(args));
const name = args[args.indexOf('--name')+1];
const mount = args[args.indexOf('--volume')+1].split(':/work')[0];
fs.writeFileSync(path.join(directory,name),String(process.pid));
console.log('OWNED_READY '+mount);
if(process.env.FIXTURE_MODE === 'scenario') { console.error('deliberate scenario failure'); process.exit(17); }
if(process.env.FIXTURE_MODE === 'child-exit') { console.error('deliberate child exit'); process.exit(23); }
if(process.env.FIXTURE_MODE === 'success') process.exit(0);
http.createServer((request,response)=>response.end()).listen(0,'127.0.0.1');
`;
    const client = join(binary, 'docker.cjs');
    await writeFile(client, docker);

    const entry = join(directory, 'fixture.mjs');
    await writeFile(
      entry,
      `import { runBrowser } from ${JSON.stringify(pathToFileURL(resolve('tooling/runBrowser.ts')).href)}; process.once('message',()=>process.emit('SIGINT')); process.exitCode = await runBrowser({docker:[process.execPath,${JSON.stringify(client)}], frontendRoot: ${JSON.stringify(root)}, args: ${JSON.stringify(args)}, architecture: ${JSON.stringify(architecture)}, isCi: ${JSON.stringify(isCi)}, processorCount: ${JSON.stringify(processorCount)} }); process.disconnect();`,
    );

    const child = spawn(process.execPath, [entry], {
      env: {
        ...process.env,
        FIXTURE_CONTAINERS: markers,
        FIXTURE_MODE: mode,
      },
      stdio: ['ignore', 'pipe', 'pipe', 'ipc'],
    });

    let output = '';
    let runRoot: string | undefined;
    const deadline = setTimeout(() => child.kill('SIGTERM'), 45_000);

    try {
      const exitCode = await new Promise<number | null>((resolveExit, reject) => {
        child.once('error', reject);
        child.stdout!.on('data', (chunk) => {
          output += chunk;
          const ready = output.match(/OWNED_READY ([^\n]+)/);
          if (ready && !runRoot) {
            runRoot = ready[1].trimEnd();
            if (isInterrupt) {
              if (process.platform === 'win32') child.send('interrupt');
              else child.kill('SIGINT');
            }
          }
        });
        child.stderr!.on('data', (chunk) => {
          output += chunk;
        });
        child.once('exit', resolveExit);
      });

      expect(await readdir(markers)).toEqual([]);
      if (mode === 'checksum') expect(runRoot).toBeUndefined();
      else {
        expect(runRoot).toBeTruthy();
        await expect(readdir(runRoot!)).rejects.toMatchObject({ code: 'ENOENT' });
      }

      return { exitCode, output };
    } finally {
      clearTimeout(deadline);
      if (child.exitCode === null && child.signalCode === null) child.kill('SIGTERM');
    }
  } finally {
    await rm(directory, { recursive: true, force: true });
  }
};

const browserEnvironment: { nodeArchiveSha256: { x64: string; arm64: string } } = JSON.parse(
  await readFile('browser/environment.json', 'utf8'),
);

describe('Browser runner resource ownership', () => {
  it('rejects mismatching pnpm versions before starting Docker', async () => {
    const directory = await mkdtemp(join(tmpdir(), 'databasus-browser-version-'));
    const frontendRoot = join(directory, 'frontend');

    try {
      await mkdir(join(frontendRoot, 'browser'), { recursive: true });
      const environment = JSON.parse(await readFile('browser/environment.json', 'utf8'));
      await writeFile(
        join(directory, 'mise.toml'),
        `\n[tools]\nnode = "${environment.nodeVersion}"\npnpm = "0.0.1"\n`,
      );
      await writeFile(join(frontendRoot, 'browser/environment.json'), JSON.stringify(environment));
      const { runBrowser } = await import('./runBrowser.ts');

      await expect(runBrowser({ frontendRoot, args: ['--project=ui'] })).rejects.toThrow(
        'Browser tool versions disagree with mise.toml',
      );
    } finally {
      await rm(directory, { recursive: true, force: true });
    }
  });

  it.each([
    {
      architecture: 'x64',
      platform: 'linux/amd64',
      checksum: browserEnvironment.nodeArchiveSha256.x64,
    },
    {
      architecture: 'arm64',
      platform: 'linux/arm64',
      checksum: browserEnvironment.nodeArchiveSha256.arm64,
    },
  ])(
    'selects native tools when running on $architecture',
    async ({ architecture, platform, checksum }) => {
      const nativeRun = await runFixture({ mode: 'success', architecture });

      expect(nativeRun.exitCode).toBe(0);
      expect(nativeRun.output).toContain(platform);
      expect(nativeRun.output).toContain(`NODE_ARCH=${architecture}`);
      expect(nativeRun.output).toContain(`NODE_ARCHIVE_SHA256=${checksum}`);
      const otherRun = await runFixture({
        mode: 'success',
        architecture: architecture === 'x64' ? 'arm64' : 'x64',
      });
      const imageTag = (output: string) => output.match(/databasus-browser-ui:[a-f0-9]+/)?.[0];
      expect(imageTag(nativeRun.output)).toBeTruthy();
      expect(imageTag(nativeRun.output)).not.toBe(imageTag(otherRun.output));
    },
  );
  it('requires actual inner runner coverage before starting the UI suite', async () => {
    const execution = await runFixture({ mode: 'success' });

    expect(execution.exitCode).toBe(0);
    expect(execution.output).toContain(
      'node tooling/verifyBrowserShardExecution.ts && node tooling/browserInside.ts',
    );
  });
  it('fails before scenarios when the downloaded Node archive fails checksum validation', async () => {
    const failedBuild = await runFixture({ mode: 'checksum' });

    expect(failedBuild.exitCode).toBe(9);
    expect(failedBuild.output).toContain('checksum did NOT match');
  });
  it('rejects an unsupported architecture before starting Docker', async () => {
    const { runBrowser } = await import('./runBrowser.ts');

    await expect(
      runBrowser({ frontendRoot: resolve('.'), args: ['--project=ui'], architecture: 'riscv64' }),
    ).rejects.toThrow('Unsupported browser architecture: riscv64');
  });
  it.each([
    { mode: 'scenario', status: 17, diagnostic: 'deliberate scenario failure' },
    { mode: 'child-exit', status: 23, diagnostic: 'deliberate child exit' },
  ])(
    'propagates failure and removes owned resources when $mode fails',
    async ({ mode, status, diagnostic }) => {
      const failure = await runFixture({ mode });
      expect(failure.exitCode).toBe(status);
      expect(failure.output).toContain(diagnostic);
      expect((await runFixture({ mode: 'success' })).exitCode).toBe(0);
    },
  );
  it('cleans owned containers and temporary state when the runner is interrupted', async () => {
    const interrupted = await runFixture({ mode: 'pending', isInterrupt: true });
    expect(interrupted.exitCode).toBe(130);
    expect((await runFixture({ mode: 'success' })).exitCode).toBe(0);
  });
  it('rejects unknown projects when no supported project is selected', async () => {
    const { runBrowser } = await import('./runBrowser.ts');
    await expect(
      runBrowser({ frontendRoot: resolve('.'), args: ['--project=unknown'] }),
    ).rejects.toThrow('Select exactly');
  });
});

describe('Browser worker count', () => {
  it('passes two workers to the owned browser container in CI', async () => {
    const execution = await runFixture({ mode: 'success', isCi: true, processorCount: 32 });

    expect(execution.exitCode).toBe(0);
    expect(execution.output).toContain('BROWSER_WORKERS=2"');
  });

  it('passes half the host processors to the owned browser container locally', async () => {
    const execution = await runFixture({ mode: 'success', processorCount: 32 });

    expect(execution.exitCode).toBe(0);
    expect(execution.output).toContain('BROWSER_WORKERS=16"');
  });

  it('passes more workers than CI on a host with more than four processors', async () => {
    const execution = await runFixture({ mode: 'success', processorCount: 5 });

    expect(execution.exitCode).toBe(0);
    expect(execution.output).toContain('BROWSER_WORKERS=3"');
  });

  it('passes no fewer workers than CI on a small host', async () => {
    const execution = await runFixture({ mode: 'success', processorCount: 2 });

    expect(execution.exitCode).toBe(0);
    expect(execution.output).toContain('BROWSER_WORKERS=2"');
  });
});

describe('Browser shard selection', () => {
  it.each(['1/3', '2/3', '3/3'])('forwards %s to the owned browser container', async (shard) => {
    const execution = await runFixture({
      mode: 'success',
      args: ['--project=ui', `--shard=${shard}`],
    });
    expect(execution.exitCode).toBe(0);
    expect(execution.output).toContain(`BROWSER_SHARD=${shard}`);
  });
  it.each(['0/3', '4/3', '1/0', '-1/3', '1.5/3', '1/3/4', '01/3', '1/9007199254740992', ''])(
    'rejects invalid shard %s before Docker work',
    async (shard) => {
      const { runBrowser } = await import('./runBrowser.ts');
      await expect(
        runBrowser({
          frontendRoot: '/missing-browser-fixture',
          args: ['--project=ui', `--shard=${shard}`],
        }),
      ).rejects.toThrow('Invalid browser shard');
    },
  );
  it.each([
    ['--shard=1/3', '--shard=1/3'],
    ['--shard=1/3', '--shard=2/3'],
    ['--shard=1/3', '--update-references'],
    ['--shard=1/3', '--unknown'],
  ])('rejects unsupported shard combinations %j before Docker work', async (...options) => {
    const { runBrowser } = await import('./runBrowser.ts');
    await expect(
      runBrowser({ frontendRoot: '/missing-browser-fixture', args: ['--project=ui', ...options] }),
    ).rejects.toThrow(/Invalid browser shard|complete UI suite|Unsupported browser argument/);
  });
  it.each([
    ['the complete suite', ['--project=ui']],
    ['shard 1/3', ['--project=ui', '--shard=1/3']],
  ])('runs the runner self-checks before %s', async (_, args) => {
    const execution = await runFixture({ mode: 'success', args });

    expect(execution.exitCode).toBe(0);
    expect(execution.output).toContain('BROWSER_SELF_CHECKS=1');
    expect(execution.output).toContain(
      'node tooling/verifyBrowserShardExecution.ts && node tooling/browserInside.ts',
    );
  });
  it.each(['2/3', '3/3'])('starts shard %s without the runner self-checks', async (shard) => {
    const execution = await runFixture({
      mode: 'success',
      args: ['--project=ui', `--shard=${shard}`],
    });

    expect(execution.exitCode).toBe(0);
    expect(execution.output).toContain('BROWSER_SELF_CHECKS=0');
    expect(execution.output).not.toContain('verifyBrowserShardExecution');
    expect(execution.output).toContain('node tooling/browserInside.ts');
  });
  it('preserves failures and cleanup for a shard', async () => {
    const failure = await runFixture({ mode: 'scenario', args: ['--project=ui', '--shard=2/3'] });
    expect(failure.exitCode).toBe(17);
    const interrupted = await runFixture({
      mode: 'pending',
      isInterrupt: true,
      args: ['--project=ui', '--shard=2/3'],
    });
    expect(interrupted.exitCode).toBe(130);
  });
});
