import { getApiClient, requireData, requireSuccess, type ApiComponents } from '@/shared/api';
import { collectCursorPages } from '@/shared/lib/collectCursorPages';

export const apiTokens = {
  list(signal: AbortSignal) {
    return collectCursorPages<ApiComponents['schemas']['ApiToken'], string>(
      async (after) =>
        requireData(
          await getApiClient({ signal }).GET('/api-tokens', {
            params: { query: { limit: 100, after } },
          }),
        ),
      { signal },
    );
  },

  async create(name: string) {
    return requireData(await getApiClient().POST('/api-tokens', { body: { name } })).token;
  },

  async delete(apiTokenId: string) {
    requireSuccess(
      await getApiClient().DELETE('/api-tokens/{apiTokenId}', {
        params: { path: { apiTokenId } },
      }),
    );
  },
};
