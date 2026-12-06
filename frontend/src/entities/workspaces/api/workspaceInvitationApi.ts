import type { CreatedWorkspaceInvitation } from '@/entities/workspaces/model/CreatedWorkspaceInvitation';
import type { WorkspaceInvitation } from '@/entities/workspaces/model/WorkspaceInvitation';
import type { WorkspaceInvitationCheck } from '@/entities/workspaces/model/WorkspaceInvitationCheck';
import type { WorkspaceInvitationCreation } from '@/entities/workspaces/model/WorkspaceInvitationCreation';
import type { ReadOptions } from '@/shared/api';
import { getApiClient, requireData, requireSuccess } from '@/shared/api';
import { collectCursorPages } from '@/shared/lib/collectCursorPages';

const INVITATION_PAGE_LIMIT = 100;

export const workspaceInvitationApi = {
  // The member screen lists every live invitation after the members, so this follows the cursor
  // to the last page.
  async listAllInvitations(
    workspaceId: string,
    options: ReadOptions = {},
  ): Promise<WorkspaceInvitation[]> {
    return collectCursorPages(
      async (after: string | undefined) =>
        requireData(
          await getApiClient(options).GET('/workspace-invitations', {
            params: { query: { workspaceId, limit: INVITATION_PAGE_LIMIT, after } },
          }),
        ),
      options,
    );
  },

  async createInvitation(
    creation: WorkspaceInvitationCreation,
  ): Promise<CreatedWorkspaceInvitation> {
    return requireData(await getApiClient().POST('/workspace-invitations', { body: creation }));
  },

  async revokeInvitation(workspaceInvitationId: string): Promise<void> {
    requireSuccess(
      await getApiClient().DELETE('/workspace-invitations/{workspaceInvitationId}', {
        params: { path: { workspaceInvitationId } },
      }),
    );
  },

  async checkInvitation(
    token: string,
    options: ReadOptions = {},
  ): Promise<WorkspaceInvitationCheck> {
    return requireData(
      await getApiClient(options).POST('/workspace-invitation-checks', { body: { token } }),
    );
  },
};
