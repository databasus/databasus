import type { VerificationSubject } from '@/pages/databases/verification/model/verificationContract';
import { type ReadOptions, getApiClient, requireData } from '@/shared/api';

export const verificationRunsApi = {
  async listByDatabase(databaseId: string, limit?: number, after?: string) {
    return requireData(
      await getApiClient().GET('/verifications', {
        params: { query: { databaseId, limit, after } },
      }),
    );
  },
  async getById(verificationId: string, options: ReadOptions = {}) {
    return requireData(
      await getApiClient(options).GET('/verifications/{verificationId}', {
        params: { path: { verificationId } },
      }),
    );
  },
  async startVerification(subject: VerificationSubject) {
    return requireData(await getApiClient().POST('/verifications', { body: subject }));
  },
  async cancel(verificationId: string) {
    return requireData(
      await getApiClient().POST('/verifications/{verificationId}/cancel', {
        params: { path: { verificationId } },
      }),
    );
  },
};
