import { Alert, Button } from '@mantine/core';
import { TriangleAlert } from 'lucide-react';
import { useTranslation } from 'react-i18next';

interface Props {
  isEditor: boolean;
  onOpenDialog: () => void;
}

// Backups keep running without the limit, so a viewer, who cannot change the server, gets a calm
// hint instead of a warning.
export const SlotWalLimitSettingsNotice = ({ isEditor, onOpenDialog }: Props) => {
  const { t } = useTranslation();

  if (!isEditor) {
    return <p className="mt-4 text-sm text-muted">{t('databases.slotWalLimit.viewerHint')}</p>;
  }

  return (
    <Alert
      className="mt-4"
      color="warning"
      icon={<TriangleAlert aria-hidden size={16} className="inline-block shrink-0 align-middle" />}
      title={t('databases.slotWalLimit.settingsNotice')}
    >
      <Button size="xs" variant="outline" onClick={onOpenDialog}>
        {t('databases.slotWalLimit.howToSet')}
      </Button>
    </Alert>
  );
};
