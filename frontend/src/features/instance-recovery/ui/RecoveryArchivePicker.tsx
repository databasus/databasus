import { ActionIcon, FileButton, ThemeIcon, UnstyledButton } from '@mantine/core';
import { FileArchive, Upload, X } from 'lucide-react';
import { type DragEvent, useId, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { getWebsitePageUrl, useLocale } from '@/shared/i18n';
import { formatBytes } from '@/shared/lib';

interface Props {
  isOnboarding: boolean;
  archive: File | null;
  isDisabled: boolean;
  onChange: (archive: File | null) => void;
}

export function RecoveryArchivePicker({ isOnboarding, archive, isDisabled, onChange }: Props) {
  const { t } = useTranslation();
  const { locale, formatNumber } = useLocale();
  const labelId = useId();
  const contentId = useId();
  const hintId = useId();
  const resetRef = useRef<() => void>(null);
  const [isDraggedOver, setIsDraggedOver] = useState(false);

  const drop = (event: DragEvent) => {
    event.preventDefault();
    setIsDraggedOver(false);

    const droppedArchive = event.dataTransfer.files[0];
    if (droppedArchive && !isDisabled) onChange(droppedArchive);
  };

  const clear = () => {
    resetRef.current?.();
    onChange(null);
  };

  return (
    <div>
      <p id={labelId} className="mb-1 font-medium">
        {t('instanceRecovery.form.archive')}
      </p>
      <div className="relative">
        <FileButton resetRef={resetRef} disabled={isDisabled} onChange={onChange}>
          {(props) => (
            <UnstyledButton
              {...props}
              disabled={isDisabled}
              aria-labelledby={`${labelId} ${contentId}`}
              aria-describedby={!archive ? hintId : undefined}
              className={`flex w-full items-center gap-3 rounded-md border border-dashed px-4 py-3 pe-12 text-start text-sm transition-colors hover:bg-hover disabled:cursor-not-allowed disabled:opacity-60 ${
                isDraggedOver ? 'border-accent bg-hover' : 'border-border'
              }`}
              onDragOver={(event) => {
                event.preventDefault();
                setIsDraggedOver(true);
              }}
              onDragLeave={() => setIsDraggedOver(false)}
              onDrop={drop}
            >
              <ThemeIcon variant="light" color="accent" size={40} radius="xl">
                {archive ? <FileArchive aria-hidden size={20} /> : <Upload aria-hidden size={20} />}
              </ThemeIcon>
              <span id={contentId} className="min-w-0 flex-1">
                <span className="block font-medium wrap-anywhere">
                  {archive ? archive.name : t('instanceRecovery.form.archivePlaceholder')}
                </span>
                <span className="block text-xs text-muted">
                  {archive
                    ? formatBytes(archive.size, formatNumber)
                    : isOnboarding
                      ? t('setupChoice.fileHint')
                      : t('instanceRecovery.form.archiveHint')}
                </span>
              </span>
            </UnstyledButton>
          )}
        </FileButton>

        {archive && !isDisabled && (
          <ActionIcon
            className="absolute end-3 top-1/2 -translate-y-1/2"
            variant="subtle"
            aria-label={t('instanceRecovery.form.archiveClear')}
            onClick={clear}
          >
            <X aria-hidden size={16} />
          </ActionIcon>
        )}
      </div>
      {!archive && isOnboarding && (
        <a
          className="mt-1 inline-block text-xs text-accent underline"
          href={getWebsitePageUrl('faqRecovery', locale)}
          target="_blank"
          rel="noopener noreferrer"
        >
          {t('setupChoice.combine')}
        </a>
      )}
      {!archive && (
        <p id={hintId} className="mt-1 text-xs text-muted">
          {t('instanceRecovery.form.archiveMissing')}
        </p>
      )}
    </div>
  );
}
