import { Button } from '@mantine/core';
import { useTranslation } from 'react-i18next';

interface Props {
  isDisabled: boolean;
  isTesting: boolean;
  onTest: () => void;
}

export function TestStorageButton({ isDisabled, isTesting, onTest }: Props) {
  const { t } = useTranslation();
  return (
    <Button
      disabled={isDisabled || isTesting}
      loading={isTesting}
      variant="filled"
      aria-label={t('storages.actions.testConnection')}
      aria-busy={isTesting}
      onClick={onTest}
    >
      {t('storages.actions.testConnection')}
    </Button>
  );
}
