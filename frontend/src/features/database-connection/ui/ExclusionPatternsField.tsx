import { ActionIcon, Pill, Popover, TagsInput } from '@mantine/core';
import { CircleHelp } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { COMMON_EXCLUSION_PATTERNS, getExclusionPatternProblem } from '@/entities/databases';

interface Props {
  controlId: string;
  patterns: string[];
  onChange: (patterns: string[]) => void;
}

const COMMON_PATTERN_VALUES = COMMON_EXCLUSION_PATTERNS.map(({ pattern }) => pattern);

// Patterns are case-sensitive, so only an exact repeat is a duplicate.
const isExactDuplicate = (pattern: string, patterns: string[]) => patterns.includes(pattern);

export const ExclusionPatternsField = ({ controlId, patterns, onChange }: Props) => {
  const { t } = useTranslation();

  const getProblemText = (pattern: string) => {
    const problem = getExclusionPatternProblem(pattern);

    return problem && t(problem.key, problem.values);
  };

  const invalidPatterns = patterns.filter((pattern) => getProblemText(pattern));

  return (
    <div className="flex w-full max-w-[420px] items-start gap-1">
      <TagsInput
        id={controlId}
        value={patterns}
        onChange={onChange}
        data={COMMON_PATTERN_VALUES}
        splitChars={['\n', '\r']}
        isDuplicate={isExactDuplicate}
        acceptValueOnBlur
        size="xs"
        className="w-full"
        placeholder={t('databases.files.patterns.placeholder')}
        renderOption={({ option }) => {
          const commonPattern = COMMON_EXCLUSION_PATTERNS.find(
            ({ pattern }) => pattern === option.value,
          );

          return (
            <div>
              <div className="font-mono">{option.value}</div>
              {commonPattern && (
                <div className="text-xs text-muted">{t(commonPattern.descriptionKey)}</div>
              )}
            </div>
          );
        }}
        renderPill={({ value, onRemove, disabled }) => {
          const problemText = value === undefined ? undefined : getProblemText(value);

          return (
            <Pill
              withRemoveButton={!disabled}
              onRemove={onRemove}
              data-invalid={problemText ? true : undefined}
              title={problemText}
              className={problemText ? '!bg-danger/15 font-mono !text-danger' : 'font-mono'}
            >
              {value}
            </Pill>
          );
        }}
        error={
          invalidPatterns.length > 0 && (
            <ul className="m-0 list-none p-0">
              {invalidPatterns.map((pattern) => (
                <li key={pattern}>
                  <span className="font-mono">{pattern}</span>: {getProblemText(pattern)}
                </li>
              ))}
            </ul>
          )
        }
      />

      <Popover width={320} position="bottom-end" withArrow shadow="md">
        <Popover.Target>
          <ActionIcon
            variant="subtle"
            size="md"
            aria-label={t('databases.files.patterns.help.open')}
          >
            <CircleHelp aria-hidden size={14} />
          </ActionIcon>
        </Popover.Target>

        <Popover.Dropdown>
          <div className="text-sm font-bold">{t('databases.files.patterns.help.title')}</div>
          <p className="mt-2 text-sm">{t('databases.files.patterns.help.name')}</p>
          <p className="mt-2 text-sm">{t('databases.files.patterns.help.wholePath')}</p>
          <p className="mt-2 text-sm">{t('databases.files.patterns.help.anySegments')}</p>
          <p className="mt-2 text-sm text-muted">
            {t('databases.files.patterns.help.caseSensitive')}
          </p>
        </Popover.Dropdown>
      </Popover>
    </div>
  );
};
