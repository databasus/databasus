import type { ConnectionErrorCode } from '@/entities/databases/model/postgresql/ConnectionErrorCode';
import type { TranslationKey } from '@/shared/i18n';

export type FilesConnectionFailure = Extract<
  ConnectionErrorCode,
  | 'CONNECTION_FAILED'
  | 'BAD_CREDENTIALS'
  | 'SFTP_UNAVAILABLE'
  | 'FILE_NOT_FOUND'
  | 'FILE_NOT_READABLE'
>;

interface FilesConnectionFailureContent {
  stepKey: TranslationKey;
  hintKey: TranslationKey;
  // Only a server Databasus could not reach may be behind an IP allow list.
  isIpAllowListHintShown: boolean;
}

export const filesConnectionFailureContent: Record<
  FilesConnectionFailure,
  FilesConnectionFailureContent
> = {
  CONNECTION_FAILED: {
    stepKey: 'databases.filesConnectionErrors.connectionFailed.step',
    hintKey: 'databases.filesConnectionErrors.connectionFailed.hint',
    isIpAllowListHintShown: true,
  },
  BAD_CREDENTIALS: {
    stepKey: 'databases.filesConnectionErrors.badCredentials.step',
    hintKey: 'databases.filesConnectionErrors.badCredentials.hint',
    isIpAllowListHintShown: false,
  },
  SFTP_UNAVAILABLE: {
    stepKey: 'databases.filesConnectionErrors.sftpUnavailable.step',
    hintKey: 'databases.filesConnectionErrors.sftpUnavailable.hint',
    isIpAllowListHintShown: false,
  },
  FILE_NOT_FOUND: {
    stepKey: 'databases.filesConnectionErrors.fileNotFound.step',
    hintKey: 'databases.filesConnectionErrors.fileNotFound.hint',
    isIpAllowListHintShown: false,
  },
  FILE_NOT_READABLE: {
    stepKey: 'databases.filesConnectionErrors.fileNotReadable.step',
    hintKey: 'databases.filesConnectionErrors.fileNotReadable.hint',
    isIpAllowListHintShown: false,
  },
};

export const isFilesConnectionFailure = (
  reason: ConnectionErrorCode,
): reason is FilesConnectionFailure => reason in filesConnectionFailureContent;
