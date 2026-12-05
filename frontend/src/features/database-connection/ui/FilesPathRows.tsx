import { ActionIcon, Button, TextInput } from '@mantine/core';
import { Plus, X } from 'lucide-react';
import type { ClipboardEvent } from 'react';
import { useTranslation } from 'react-i18next';

import { getFilesPathProblem } from '@/entities/databases';

// The server refuses more, so the form stops offering rows there.
const MAX_PATHS = 50;

interface Props {
  controlId: string;
  paths: string[];
  onChange: (paths: string[]) => void;
}

// A pasted list becomes one row per line. A line keeps its spaces, because they may be part of a
// file name; a line of nothing but spaces is dropped.
const toPastedLines = (pastedText: string): string[] =>
  pastedText.split(/\r?\n/).filter((line) => line.trim() !== '');

export const FilesPathRows = ({ controlId, paths, onChange }: Props) => {
  const { t } = useTranslation();

  const changeRow = (rowIndex: number, path: string) =>
    onChange(paths.map((existingPath, index) => (index === rowIndex ? path : existingPath)));

  const pasteIntoRow = (rowIndex: number, event: ClipboardEvent<HTMLInputElement>) => {
    // eslint-disable-next-line i18next/no-literal-string -- clipboard media type
    const pastedText = event.clipboardData.getData('text/plain');
    if (!/\r?\n/.test(pastedText)) return;

    event.preventDefault();

    const pastedLines = toPastedLines(pastedText);
    if (pastedLines.length === 0) return;

    onChange([...paths.slice(0, rowIndex), ...pastedLines, ...paths.slice(rowIndex + 1)]);
  };

  const removeRow = (rowIndex: number) => onChange(paths.filter((_, index) => index !== rowIndex));

  return (
    <div className="flex w-full max-w-[420px] flex-col gap-1">
      {paths.map((path, rowIndex) => {
        const problemKey = getFilesPathProblem(path);
        const rowNumber = String(rowIndex + 1);

        return (
          <div key={rowIndex} className="flex items-start gap-1">
            <TextInput
              id={rowIndex === 0 ? controlId : undefined}
              aria-label={t('databases.files.paths.rowLabel', { number: rowNumber })}
              value={path}
              onChange={(e) => changeRow(rowIndex, e.target.value)}
              onPaste={(e) => pasteIntoRow(rowIndex, e)}
              error={problemKey && t(problemKey)}
              size="xs"
              className="w-full font-mono"
              // eslint-disable-next-line i18next/no-literal-string -- example directory path
              placeholder="/srv/app/uploads"
            />

            {paths.length > 1 && (
              <ActionIcon
                variant="subtle"
                size="md"
                aria-label={t('databases.files.paths.remove', { number: rowNumber })}
                onClick={() => removeRow(rowIndex)}
              >
                <X aria-hidden size={14} />
              </ActionIcon>
            )}
          </div>
        );
      })}

      {paths.length < MAX_PATHS && (
        <Button
          variant="subtle"
          size="compact-xs"
          className="self-start"
          leftSection={<Plus aria-hidden size={14} />}
          onClick={() => onChange([...paths, ''])}
        >
          {t('databases.files.paths.add')}
        </Button>
      )}
    </div>
  );
};
