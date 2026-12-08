import { Alert, Button } from '@mantine/core';
import { TriangleAlert } from 'lucide-react';
import { useTranslation } from 'react-i18next';

interface Props {
  onOpenDialog: () => void;
}

export const MissingSlotWalLimitNotice = ({ onOpenDialog }: Props) => {
  const { t } = useTranslation();

  return (
    <Alert
      color="warning"
      icon={<TriangleAlert aria-hidden size={16} />}
      className="mt-3"
      title={t('databases.slotWalLimit.formNotice')}
    >
      <Button size="xs" variant="outline" onClick={onOpenDialog}>
        {t('databases.slotWalLimit.howToSet')}
      </Button>
    </Alert>
  );
};
