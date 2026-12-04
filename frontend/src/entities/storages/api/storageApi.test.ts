import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';

import { storageApi } from '@/entities/storages/api/storageApi';
import { API_BASE_PATH, type ApiComponents } from '@/shared/api';
import { buildProblem, setUpMockApi } from '@/shared/lib/test/mockApi';

const mockServer = setUpMockApi();

const buildStorage = (name: string): ApiComponents['schemas']['Storage'] => ({
  id: `${name}-id`,
  workspaceId: 'workspace-id',
  name,
  settings: { type: 'LOCAL' },
});

describe('storageApi.listAllStorages', () => {
  it('returns the storages of every page when the final page is empty', async () => {
    const requestedQueries: URLSearchParams[] = [];
    mockServer.use(
      http.get(`*${API_BASE_PATH}/storages`, ({ request }) => {
        const query = new URL(request.url).searchParams;
        requestedQueries.push(query);

        const storagePage: ApiComponents['schemas']['StoragePage'] =
          query.get('after') === null
            ? {
                items: [buildStorage('Alpha')],
                nextCursor: 'first-page-cursor',
              }
            : query.get('after') === 'first-page-cursor'
              ? { items: [buildStorage('Bravo')], nextCursor: 'last-page-cursor' }
              : { items: [] };

        return HttpResponse.json(storagePage);
      }),
    );

    const listedStorages = await storageApi.listAllStorages('workspace-id');

    expect(listedStorages.map((storage) => storage.name)).toEqual(['Alpha', 'Bravo']);
    expect(requestedQueries.map((query) => query.get('after'))).toEqual([
      null,
      'first-page-cursor',
      'last-page-cursor',
    ]);
    expect(requestedQueries.map((query) => query.get('workspaceId'))).toEqual([
      'workspace-id',
      'workspace-id',
      'workspace-id',
    ]);
  });
  it('rejects the complete list when a later page fails without retrying or changing filters', async () => {
    mockServer.use(
      http.get(`*${API_BASE_PATH}/storages`, ({ request }) => {
        const after = new URL(request.url).searchParams.get('after');
        return after === null
          ? HttpResponse.json({ items: [buildStorage('Alpha')], nextCursor: 'second-page' })
          : HttpResponse.json(buildProblem('internal', 500), { status: 500 });
      }),
    );

    await expect(storageApi.listAllStorages('workspace-id')).rejects.toMatchObject({
      code: 'internal',
      status: 500,
    });

    const requests = mockServer.getRequests();
    expect(requests.map((request) => new URL(request.url).pathname)).toEqual([
      '/api/v1/storages',
      '/api/v1/storages',
    ]);

    const queries = requests.map((request) => new URL(request.url).searchParams);
    expect(queries.map((query) => query.get('after'))).toEqual([null, 'second-page']);
    expect(queries.map((query) => query.get('limit'))).toEqual(['100', '100']);
    expect(queries.map((query) => query.get('workspaceId'))).toEqual([
      'workspace-id',
      'workspace-id',
    ]);
  });
});

describe('storageApi with entered settings', () => {
  it('sends the S3 settings without surrounding spaces, secrets included', async () => {
    const sentBodies: unknown[] = [];
    mockServer.use(
      http.post(`*${API_BASE_PATH}/storages`, async ({ request }) => {
        sentBodies.push(await request.json());
        return HttpResponse.json(buildStorage('Offsite'));
      }),
    );

    await storageApi.createStorage('workspace-id', 'Offsite', {
      type: 'S3',
      s3Bucket: ' backups ',
      s3Region: 'eu-central-1 ',
      s3Endpoint: ' https://s3.example.com',
      s3AccessKey: ' access-key ',
      s3SecretKey: 'secret-key\n',
      s3Prefix: ' databasus/ ',
      isVirtualHostedStyle: false,
      isSkipTlsVerify: false,
    });

    expect(sentBodies[0]).toMatchObject({
      settings: {
        s3Bucket: 'backups',
        s3Region: 'eu-central-1',
        s3Endpoint: 'https://s3.example.com',
        s3AccessKey: 'access-key',
        s3SecretKey: 'secret-key',
        s3Prefix: 'databasus/',
      },
    });
  });
});
