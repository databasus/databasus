import type { TranslationKey } from '@/shared/i18n';

interface CommonExclusionPattern {
  pattern: string;
  descriptionKey: TranslationKey;
}

// Directories and files that are rebuilt, downloaded again or thrown away by the applications that
// make them, so a backup rarely needs them.
export const COMMON_EXCLUSION_PATTERNS: readonly CommonExclusionPattern[] = [
  { pattern: 'node_modules', descriptionKey: 'databases.files.patterns.common.nodeModules' },
  // eslint-disable-next-line i18next/no-literal-string -- a pattern the server matches, not copy
  { pattern: '.git', descriptionKey: 'databases.files.patterns.common.git' },
  // eslint-disable-next-line i18next/no-literal-string -- a pattern the server matches, not copy
  { pattern: '*.log', descriptionKey: 'databases.files.patterns.common.log' },
  // eslint-disable-next-line i18next/no-literal-string -- a pattern the server matches, not copy
  { pattern: '.cache', descriptionKey: 'databases.files.patterns.common.cache' },
  { pattern: 'tmp', descriptionKey: 'databases.files.patterns.common.tmp' },
  // eslint-disable-next-line i18next/no-literal-string -- a pattern the server matches, not copy
  { pattern: '__pycache__', descriptionKey: 'databases.files.patterns.common.pycache' },
];
