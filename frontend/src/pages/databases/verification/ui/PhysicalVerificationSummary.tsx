import dayjs from 'dayjs';
import type { JSX } from 'react';
import { useTranslation } from 'react-i18next';

import { VERIFICATION_CHECKSUMS_STATUS_LABEL_KEYS } from '@/pages/databases/verification/model/VerificationChecksumsStatus';
import type { Verification } from '@/pages/databases/verification/model/verificationContract';
import { formatSizeBytes } from '@/pages/databases/verification/ui/formatSizeBytes';
import { useLocale } from '@/shared/i18n';
import { getUserTimeFormat } from '@/shared/time';

interface Props {
  verification: Verification;
}

export const PhysicalVerificationSummary = ({ verification }: Props): JSX.Element => {
  const { t } = useTranslation();
  const { formatNumber } = useLocale();

  const { restoredToAt, databaseCount, checksumsStatus } = verification.physical ?? {};

  if (restoredToAt === undefined) return <span>-</span>;

  return (
    <div className="text-sm">
      <div>
        {t('verification.runs.restoredTo', {
          time: dayjs.utc(restoredToAt).local().format(getUserTimeFormat().format),
        })}
      </div>
      {databaseCount !== undefined && (
        <div className="text-xs text-muted">
          {t('verification.runs.databaseCount', { count: databaseCount })}
          {t('common.listSeparator')}
          {formatSizeBytes(verification.restoredDatabaseSizeBytes, formatNumber)}
        </div>
      )}
      {checksumsStatus !== undefined && (
        <div className="text-xs text-muted">
          {t(VERIFICATION_CHECKSUMS_STATUS_LABEL_KEYS[checksumsStatus])}
        </div>
      )}
    </div>
  );
};
