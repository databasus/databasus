import type { Notifier } from '@/entities/notifiers/model/Notifier';
import type { NotifierSettings } from '@/entities/notifiers/model/NotifierSettings';
import type { NotifierTestResult } from '@/entities/notifiers/model/NotifierTestResult';
import type { ReadOptions } from '@/shared/api';
import { getApiClient, requireData, requireSuccess } from '@/shared/api';
import { trimTextValues } from '@/shared/lib';
import { collectCursorPages } from '@/shared/lib/collectCursorPages';

// The largest page the contract serves, so a workspace's notifiers arrive in as few requests as
// possible.
const NOTIFIER_PAGE_LIMIT = 100;

// A webhook body template is the message itself, so its leading and trailing lines stay as typed.
const BODY_TEMPLATE_KEYS: ReadonlySet<string> = new Set(['bodyTemplate']);

export const notifierApi = {
  // The notifier screen and the database forms need every notifier of the workspace, so this
  // follows the cursor to the last page.
  async listAllNotifiers(workspaceId: string, options: ReadOptions = {}): Promise<Notifier[]> {
    return collectCursorPages(
      async (after: string | undefined) =>
        requireData(
          await getApiClient(options).GET('/notifiers', {
            params: { query: { workspaceId, limit: NOTIFIER_PAGE_LIMIT, after } },
          }),
        ),
      options,
    );
  },

  async getNotifier(notifierId: string, options: ReadOptions = {}): Promise<Notifier> {
    return requireData(
      await getApiClient(options).GET('/notifiers/{notifierId}', {
        params: { path: { notifierId } },
      }),
    );
  },

  async createNotifier(
    workspaceId: string,
    name: string,
    settings: NotifierSettings,
  ): Promise<Notifier> {
    return requireData(
      await getApiClient().POST('/notifiers', {
        body: { workspaceId, name, settings: trimTextValues(settings, BODY_TEMPLATE_KEYS) },
      }),
    );
  },

  // A secret the settings leave out keeps its stored value while the resource address stays the
  // stored one.
  async updateNotifier(
    notifierId: string,
    name: string,
    settings: NotifierSettings,
  ): Promise<Notifier> {
    return requireData(
      await getApiClient().PUT('/notifiers/{notifierId}', {
        params: { path: { notifierId } },
        body: { name, settings: trimTextValues(settings, BODY_TEMPLATE_KEYS) },
      }),
    );
  },

  async deleteNotifier(notifierId: string): Promise<void> {
    requireSuccess(
      await getApiClient().DELETE('/notifiers/{notifierId}', {
        params: { path: { notifierId } },
      }),
    );
  },

  async testNotifier(notifierId: string): Promise<NotifierTestResult> {
    return requireData(
      await getApiClient().POST('/notifiers/{notifierId}/test', {
        params: { path: { notifierId } },
      }),
    );
  },

  // A secret the settings leave out is taken from the saved notifier the test names.
  async testNotifierSettings(
    workspaceId: string,
    settings: NotifierSettings,
    notifierId?: string,
  ): Promise<NotifierTestResult> {
    return requireData(
      await getApiClient().POST('/notifier-tests', {
        body: { workspaceId, notifierId, settings: trimTextValues(settings, BODY_TEMPLATE_KEYS) },
      }),
    );
  },

  async transferNotifier(notifierId: string, targetWorkspaceId: string): Promise<void> {
    requireSuccess(
      await getApiClient().POST('/notifiers/{notifierId}/transfer', {
        params: { path: { notifierId } },
        body: { targetWorkspaceId },
      }),
    );
  },
};
