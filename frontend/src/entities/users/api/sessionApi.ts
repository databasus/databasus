import type { Session } from '@/entities/users/model/Session';
import type { ReadOptions } from '@/shared/api';
import { getApiClient, requireData, requireSuccess } from '@/shared/api';
import { collectCursorPages } from '@/shared/lib/collectCursorPages';

export const sessionApi = {
  async listSessions(options: ReadOptions = {}): Promise<Session[]> {
    return collectCursorPages(
      async (after: string | undefined) =>
        requireData(
          await getApiClient(options).GET('/sessions', {
            params: { query: { limit: 100, after } },
          }),
        ),
      options,
    );
  },

  async signOut(): Promise<void> {
    requireSuccess(await getApiClient().POST('/sign-outs'));
  },

  async signOutEverywhere(): Promise<void> {
    requireSuccess(await getApiClient().DELETE('/sessions'));
  },
};
