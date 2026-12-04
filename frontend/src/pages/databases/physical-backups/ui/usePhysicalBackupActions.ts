import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import {
  type TriggerPhysicalBackupType,
  physicalBackupsApi,
} from '@/pages/databases/physical-backups/api/physicalBackupsApi';
import type { PhysicalBackupListItem } from '@/pages/databases/physical-backups/model/PhysicalBackupListItem';
import { PhysicalBackupType } from '@/pages/databases/physical-backups/model/PhysicalBackupType';
import { verificationRunsApi } from '@/pages/databases/verification/api/verificationRunsApi';
import type { VerificationSubject } from '@/pages/databases/verification/model/verificationContract';
import { useSessionMutation } from '@/shared/api';
import { useSessionGuard } from '@/shared/auth';
import { translateApiError } from '@/shared/i18n';
import { useFeedback } from '@/shared/lib/feedback';

interface Params {
  databaseId: string;
  refreshBackups: () => Promise<void>;
  reloadBackups: () => Promise<void>;
  onNavigateToVerifications?: () => void;
}

// A WAL range has no backup of its own: its verification names the range's last segment, and the
// server restores the cluster to the last transaction that segment holds.
const getVerificationSubject = (backup: PhysicalBackupListItem): VerificationSubject =>
  backup.type === PhysicalBackupType.WAL
    ? { walSegmentId: backup.lastWalSegmentId }
    : { backupId: backup.id };

export const usePhysicalBackupActions = ({
  databaseId,
  refreshBackups,
  reloadBackups,
  onNavigateToVerifications,
}: Params) => {
  const triggerPhysicalBackupMutation = useSessionMutation({
    mutationFn: (parameters: Parameters<typeof physicalBackupsApi.triggerPhysicalBackup>) =>
      physicalBackupsApi.triggerPhysicalBackup(...parameters),
  });
  const cancelPhysicalBackupMutation = useSessionMutation({
    mutationFn: (parameters: Parameters<typeof physicalBackupsApi.cancelPhysicalBackup>) =>
      physicalBackupsApi.cancelPhysicalBackup(...parameters),
  });
  const deletePhysicalBackupMutation = useSessionMutation({
    mutationFn: (parameters: Parameters<typeof physicalBackupsApi.deletePhysicalBackup>) =>
      physicalBackupsApi.deletePhysicalBackup(...parameters),
  });
  const startVerificationMutation = useSessionMutation({
    mutationFn: (parameters: Parameters<typeof verificationRunsApi.startVerification>) =>
      verificationRunsApi.startVerification(...parameters),
  });

  const { t } = useTranslation();
  const notify = useFeedback();
  const isActive = useSessionGuard();

  const isStartingBackup = triggerPhysicalBackupMutation.isPending;
  const [cancellingBackupId, setCancellingBackupId] = useState<string | undefined>();
  const [deletingBackupId, setDeletingBackupId] = useState<string | undefined>();
  const [verifyingBackupId, setVerifyingBackupId] = useState<string | undefined>();

  const showFailure = (error: unknown) => {
    if (isActive()) notify({ kind: 'error', title: translateApiError(error, t) });
  };

  // The server only records the request and answers with no body, so the new backup reaches the
  // list through its poll once the scheduler creates it.
  const startBackup = async (kind: TriggerPhysicalBackupType) => {
    try {
      await triggerPhysicalBackupMutation.mutateAsync([databaseId, kind]);
    } catch (error) {
      showFailure(error);
    }

    triggerPhysicalBackupMutation.reset();
  };

  const cancelBackup = async (backupId: string) => {
    if (cancellingBackupId) return;

    setCancellingBackupId(backupId);

    try {
      await cancelPhysicalBackupMutation.mutateAsync([backupId]);
      if (isActive()) await refreshBackups();
    } catch (error) {
      showFailure(error);
    }

    setCancellingBackupId(undefined);
  };

  const deleteBackup = async (backupId: string) => {
    setDeletingBackupId(backupId);

    try {
      await deletePhysicalBackupMutation.mutateAsync([backupId]);
      if (isActive()) await reloadBackups();
    } catch (error) {
      showFailure(error);
    }

    setDeletingBackupId(undefined);
  };

  const startVerification = async (backup: PhysicalBackupListItem) => {
    setVerifyingBackupId(backup.id);

    try {
      await startVerificationMutation.mutateAsync([getVerificationSubject(backup)]);
      if (isActive()) {
        notify({ kind: 'success', title: t('backups.physical.list.verifyRestore.queued') });
        onNavigateToVerifications?.();
      }
    } catch (error) {
      showFailure(error);
    }

    setVerifyingBackupId(undefined);
  };

  return {
    isStartingBackup,
    cancellingBackupId,
    deletingBackupId,
    verifyingBackupId,
    startBackup,
    cancelBackup,
    deleteBackup,
    startVerification,
  };
};
