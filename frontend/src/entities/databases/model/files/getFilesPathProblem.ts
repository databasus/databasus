import type { TranslationKey } from '@/shared/i18n';

// The form checks only what a user commonly gets wrong; the server checks the rest and names the
// path in its refusal.
export const getFilesPathProblem = (path: string): TranslationKey | undefined =>
  path.trim() !== '' && !path.startsWith('/') ? 'databases.files.paths.mustBeAbsolute' : undefined;
