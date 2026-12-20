import { Alert, Button } from '@mantine/core';
import { CircleAlert } from 'lucide-react';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';

import { translateApiError } from '@/shared/i18n';

export interface StepProgress {
  stepNumber: number;
  stepCount: number;
  isLast: boolean;
  isCompleting: boolean;
  completionError: unknown;
  onComplete: () => void;
}

interface Props {
  progress: StepProgress;
  title: string;
  isTitleNarrow?: boolean;
  description?: string;
  isWide: boolean;
  actionLabel: string;
  isActionDisabled: boolean;
  children?: ReactNode;
  secondaryAction?: ReactNode;
}

export function OnboardingStepFrame({
  progress,
  title,
  isTitleNarrow = false,
  description,
  isWide,
  actionLabel,
  isActionDisabled,
  secondaryAction,
  children,
}: Props) {
  const { t } = useTranslation();

  return (
    <main className="mt-8 flex flex-col items-center px-4 pb-8 sm:mt-[10vh]">
      {progress.stepCount > 1 && (
        <p className="mb-2 text-xs font-medium text-muted">
          {t('masterKey.onboarding.stepOf', {
            step: progress.stepNumber,
            total: progress.stepCount,
          })}
        </p>
      )}

      <h1
        className={`${isTitleNarrow ? 'max-w-[350px]' : 'max-w-[480px]'} text-center text-xl font-semibold`}
      >
        {title}
      </h1>
      {description && (
        <p className="mt-3 max-w-[560px] text-center text-sm text-balance text-muted">
          {description}
        </p>
      )}

      <div className={`mt-6 w-full ${isWide ? 'max-w-[1080px]' : 'max-w-[460px]'}`}>
        {children}

        {progress.completionError !== undefined && (
          <Alert
            className="mt-4"
            color="danger"
            icon={<CircleAlert aria-hidden size={16} />}
            title={translateApiError(progress.completionError, t)}
          />
        )}

        {/* A locked action keeps the primary color, so the way forward stays obvious. */}
        <Button
          className={`mt-6 data-disabled:opacity-50 ${isWide ? 'mx-auto block w-full max-w-[460px]' : ''}`}
          style={{
            '--mantine-color-disabled': 'var(--button-bg)',
            '--mantine-color-disabled-color': 'var(--button-color)',
          }}
          styles={{
            root: { height: 'auto', minHeight: '2.25rem', paddingBlock: '0.5rem' },
            inner: { height: 'auto' },
            label: { whiteSpace: 'normal', overflowWrap: 'anywhere', lineHeight: 1.4 },
          }}
          variant="filled"
          fullWidth
          disabled={isActionDisabled}
          loading={progress.isCompleting}
          onClick={progress.onComplete}
        >
          {actionLabel}
        </Button>
        {secondaryAction}
      </div>
    </main>
  );
}
