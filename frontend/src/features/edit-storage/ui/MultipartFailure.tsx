import { Alert } from '@mantine/core';
import { useTranslation } from 'react-i18next';

import type { StorageTestResult } from '@/entities/storages';

type Stage = NonNullable<StorageTestResult['multipartStage']>;
const messages = {
  INITIATE: 'storages.multipart.initiate',
  UPLOAD_PART: 'storages.multipart.part',
  COMPLETE: 'storages.multipart.complete',
  READ_BACK: 'storages.multipart.read',
} as const satisfies Record<Stage, string>;

export function MultipartFailure({ stage, diagnostic }: { stage: Stage; diagnostic: string }) {
  const { t } = useTranslation();
  return (
    <Alert color="danger" role="alert" className="w-full min-w-0 wrap-anywhere">
      <p>{t(messages[stage])}</p>
      <MultipartDiagnostic diagnostic={diagnostic} />
    </Alert>
  );
}

export function MultipartDiagnostic({ diagnostic }: { diagnostic?: string }) {
  const { t } = useTranslation();
  return diagnostic ? (
    <div className="mt-2 wrap-anywhere">
      <p>{t('storages.multipart.details')}</p>
      <code>{diagnostic}</code>
    </div>
  ) : null;
}
