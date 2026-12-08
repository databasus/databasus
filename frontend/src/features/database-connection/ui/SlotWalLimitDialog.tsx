import { Alert, Button, Divider, Loader, Radio } from '@mantine/core';
import { CircleAlert, TriangleAlert } from 'lucide-react';
import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';

import {
  type DatabaseSettingsTarget,
  type SlotWalLimitCheck,
  databaseApi,
} from '@/entities/databases';
import {
  CLOUDNATIVEPG_NAME,
  CLOUD_PROVIDER_EXAMPLES,
  PATRONI_NAME,
  buildCloudNativePgSlotWalLimitManifest,
  buildPatroniSlotWalLimitCommand,
  buildSingleServerSlotWalLimitCommand,
  toSlotWalLimitSetting,
} from '@/features/database-connection/lib/slotWalLimitCommands';
import type { SlotWalLimitPlatform } from '@/features/database-connection/model/SlotWalLimitPlatform';
import { CopyableCommand } from '@/features/database-connection/ui/CopyableCommand';
import { ApiError, useSessionMutation } from '@/shared/api';
import { useSessionGuard } from '@/shared/auth';
import { useLatestRef } from '@/shared/hooks';
import { TransByKey, translateApiError, useLocale } from '@/shared/i18n';
import { formatBytes } from '@/shared/lib';
import { Dialog, InlineCodeComponent } from '@/shared/ui';

interface Props {
  target: DatabaseSettingsTarget;
  // Reruns the owner's connection test. The owner closes the dialog unless the test still fails
  // for a missing slot WAL limit.
  onCheckAgain: () => Promise<void>;
  onClose: () => void;
}

type CheckState =
  | { kind: 'pending' }
  | { kind: 'failed'; error: unknown }
  | { kind: 'loaded'; check: SlotWalLimitCheck };

const isSetRefusal = (error: unknown) =>
  error instanceof ApiError && error.code === 'slot_wal_limit_not_settable';

export const SlotWalLimitDialog = ({ target, onCheckAgain, onClose }: Props) => {
  const { t } = useTranslation();
  const { formatNumber } = useLocale();
  const isActive = useSessionGuard();
  const latestTarget = useLatestRef(target);

  const checkMutation = useSessionMutation({
    mutationFn: (parameters: Parameters<typeof databaseApi.checkSlotWalLimit>) =>
      databaseApi.checkSlotWalLimit(...parameters),
  });
  const setMutation = useSessionMutation({
    mutationFn: (parameters: Parameters<typeof databaseApi.setSlotWalLimit>) =>
      databaseApi.setSlotWalLimit(...parameters),
  });

  const [checkState, setCheckState] = useState<CheckState>({ kind: 'pending' });
  const [selectedPlatform, setSelectedPlatform] = useState<SlotWalLimitPlatform>();
  const [isCheckingAgain, setIsCheckingAgain] = useState(false);
  const [isStillMissing, setIsStillMissing] = useState(false);
  const [isSetRefused, setIsSetRefused] = useState(false);
  const [setFailure, setSetFailure] = useState<unknown>();
  const isRequestPending = useRef(false);
  const isMounted = useRef(false);

  const isSetting = setMutation.isPending;
  const isBusy = isCheckingAgain || isSetting;

  // A recheck after "Check again" keeps the shown content when it fails, so only the first check
  // reports its own failure.
  const loadCheck = async (isFirstCheck: boolean) => {
    try {
      const check = await checkMutation.mutateAsync([latestTarget.current]);
      if (isActive()) setCheckState({ kind: 'loaded', check });
    } catch (e) {
      if (isActive() && isFirstCheck) setCheckState({ kind: 'failed', error: e });
    }
  };

  const startFirstCheck = useEffectEvent(() => void loadCheck(true));

  useEffect(() => {
    isMounted.current = true;
    startFirstCheck();

    return () => {
      isMounted.current = false;
    };
  }, []);

  const checkAgain = async () => {
    isRequestPending.current = true;
    setIsCheckingAgain(true);
    setSetFailure(undefined);

    try {
      await onCheckAgain();
    } finally {
      isRequestPending.current = false;
      if (isActive()) setIsCheckingAgain(false);
    }

    // The owner closes the dialog when the test passes or fails for another reason.
    if (!isActive() || !isMounted.current) return;

    setIsStillMissing(true);
    void loadCheck(false);
  };

  const requestCheckAgain = () => {
    if (isRequestPending.current) return;

    void checkAgain();
  };

  const setLimit = async () => {
    if (isRequestPending.current) return;

    isRequestPending.current = true;
    setSetFailure(undefined);

    try {
      await setMutation.mutateAsync([target]);
    } catch (e) {
      isRequestPending.current = false;
      setMutation.reset();
      if (!isActive()) return;

      if (isSetRefusal(e)) {
        setIsSetRefused(true);
      } else {
        setSetFailure(e);
      }

      return;
    }

    setMutation.reset();
    if (!isActive()) {
      isRequestPending.current = false;
      return;
    }

    await checkAgain();
  };

  const loadedCheck =
    checkState.kind === 'loaded' && !checkState.check.isLimitSet ? checkState.check : undefined;
  const platform: SlotWalLimitPlatform =
    selectedPlatform ?? (loadedCheck?.isManagedService ? 'cloudProvider' : 'singleServer');
  const isSetOffered =
    !!loadedCheck &&
    platform === 'singleServer' &&
    loadedCheck.canSetLimit &&
    !loadedCheck.isOtherSlotAboveProposedLimit &&
    !isSetRefused;

  const renderStatus = () => {
    if (checkState.kind === 'pending') {
      return (
        <div className="mt-4 flex items-center gap-3">
          <Loader size="sm" role="status" aria-label={t('databases.slotWalLimit.checking')} />
          <span>{t('databases.slotWalLimit.checking')}</span>
        </div>
      );
    }

    if (checkState.kind === 'failed') {
      return (
        <p className="mt-4">
          {t('databases.slotWalLimit.checkFailed', {
            reason: translateApiError(checkState.error, t),
          })}
        </p>
      );
    }

    return <p className="mt-4">{t('databases.slotWalLimit.limitAlreadySet')}</p>;
  };

  const renderReplicaMessage = (check: SlotWalLimitCheck, size: string) => {
    if (!check.hasOtherSlots && !check.isOtherSlotAboveProposedLimit) return null;

    const messageKey = check.isOtherSlotAboveProposedLimit
      ? 'databases.slotWalLimit.replicaAboveLimit'
      : 'databases.slotWalLimit.replicaWarning';

    return (
      <Alert color="warning" icon={<TriangleAlert aria-hidden size={16} />} className="mt-4">
        {t(messageKey, { size })}
      </Alert>
    );
  };

  const renderInstructions = (setting: string) => {
    switch (platform) {
      case 'singleServer': {
        const command = <CopyableCommand command={buildSingleServerSlotWalLimitCommand(setting)} />;

        if (isSetOffered && loadedCheck) {
          return (
            <>
              <p>{t('databases.slotWalLimit.instructions.setByDatabasus')}</p>
              <Button
                className="mt-3 !h-auto min-h-8 max-w-full !whitespace-normal"
                variant="filled"
                loading={isSetting}
                disabled={isBusy}
                aria-busy={isSetting}
                onClick={() => void setLimit()}
              >
                {t('databases.slotWalLimit.setLimit', {
                  size: formatBytes(loadedCheck.proposedLimitBytes, formatNumber),
                })}
              </Button>

              <Divider my="md" labelPosition="center" label={t('databases.slotWalLimit.or')} />

              <p>{t('databases.slotWalLimit.instructions.runManually')}</p>
              {command}
            </>
          );
        }

        return (
          <>
            <p>
              {t(
                isSetRefused
                  ? 'errors.slotWalLimitNotSettable'
                  : 'databases.slotWalLimit.instructions.runAsSuperuser',
              )}
            </p>
            {command}
          </>
        );
      }
      case 'patroni':
        return (
          <>
            <p>{t('databases.slotWalLimit.instructions.patroni')}</p>
            <CopyableCommand command={buildPatroniSlotWalLimitCommand(setting)} />
          </>
        );
      case 'cloudNativePg':
        return (
          <>
            <p>{t('databases.slotWalLimit.instructions.cloudNativePg')}</p>
            <CopyableCommand command={buildCloudNativePgSlotWalLimitManifest(setting)} />
          </>
        );
      case 'cloudProvider':
        return (
          <p>
            <TransByKey
              i18nKey="databases.slotWalLimit.instructions.cloudProvider"
              values={{ value: setting }}
              components={{ code: <InlineCodeComponent /> }}
            />
          </p>
        );
    }
  };

  const renderCheck = (check: SlotWalLimitCheck) => {
    const size = formatBytes(check.proposedLimitBytes, formatNumber);
    const setting = toSlotWalLimitSetting(check.proposedLimitBytes);

    return (
      <>
        <p className="mt-4">{t('databases.slotWalLimit.recommendation', { size })}</p>

        {renderReplicaMessage(check, size)}

        <Radio.Group
          className="mt-4"
          label={t('databases.slotWalLimit.platformLabel')}
          value={platform}
          onChange={(value) => setSelectedPlatform(value as SlotWalLimitPlatform)}
        >
          <div className="mt-2 flex flex-col gap-2">
            {[
              { value: 'singleServer', label: t('databases.slotWalLimit.platforms.singleServer') },
              { value: 'patroni', label: PATRONI_NAME },
              { value: 'cloudNativePg', label: CLOUDNATIVEPG_NAME },
              {
                value: 'cloudProvider',
                label: `${t('databases.slotWalLimit.platforms.cloudProvider')} (${CLOUD_PROVIDER_EXAMPLES})`,
              },
            ].map((option) => (
              <Radio.Card
                key={option.value}
                value={option.value}
                aria-label={option.label}
                className="rounded-xl border border-border bg-surface p-3 transition hover:border-accent data-[checked]:border-accent data-[checked]:bg-selected"
              >
                <div className="flex items-center gap-3">
                  <Radio.Indicator />
                  <span className="text-sm">{option.label}</span>
                </div>
              </Radio.Card>
            ))}
          </div>
        </Radio.Group>

        <div className="mt-4">{renderInstructions(setting)}</div>

        {isStillMissing && (
          <Alert
            color="warning"
            icon={<TriangleAlert aria-hidden size={16} />}
            className="mt-4"
            title={t('databases.slotWalLimit.stillMissing')}
          />
        )}

        {setFailure !== undefined && (
          <Alert
            color="danger"
            icon={<CircleAlert aria-hidden size={16} />}
            className="mt-4"
            title={translateApiError(setFailure, t)}
          />
        )}
      </>
    );
  };

  return (
    <Dialog opened size="lg" title={t('databases.slotWalLimit.title')} onClose={onClose}>
      <p>{t('databases.slotWalLimit.explanation')}</p>

      {loadedCheck ? renderCheck(loadedCheck) : renderStatus()}

      <div className="mt-5 flex flex-wrap justify-end gap-2">
        <Button className="!h-auto min-h-8 max-w-full !whitespace-normal" onClick={onClose}>
          {t('common.actions.close')}
        </Button>

        <Button
          className="!h-auto min-h-8 max-w-full !whitespace-normal"
          variant={isSetOffered ? 'outline' : 'filled'}
          loading={isCheckingAgain}
          disabled={isBusy}
          aria-busy={isCheckingAgain}
          onClick={requestCheckAgain}
        >
          {t('databases.slotWalLimit.checkAgain')}
        </Button>
      </div>
    </Dialog>
  );
};
