import { Badge } from '@mantine/core';
import type { JSX } from 'react';
import { useTranslation } from 'react-i18next';

import { isWalRangeVerification } from '@/pages/databases/verification/model/isWalRangeVerification';
import type { Verification } from '@/pages/databases/verification/model/verificationContract';
import { VERIFICATION_TRIGGER_LABEL_KEYS } from '@/pages/databases/verification/model/VerificationTrigger';

interface Props {
  verification: Verification;
}

const badgeStyles = { label: { textTransform: 'none', fontWeight: 400 } } as const;

export const VerificationTriggerTag = ({ verification }: Props): JSX.Element => {
  const { t } = useTranslation();

  return (
    <span className="inline-flex flex-wrap gap-1">
      <Badge variant="default" radius="sm" size="sm" styles={badgeStyles}>
        {t(VERIFICATION_TRIGGER_LABEL_KEYS[verification.trigger])}
      </Badge>
      {isWalRangeVerification(verification) && (
        <Badge variant="default" radius="sm" size="sm" styles={badgeStyles}>
          {t('verification.runs.walRange')}
        </Badge>
      )}
    </span>
  );
};
