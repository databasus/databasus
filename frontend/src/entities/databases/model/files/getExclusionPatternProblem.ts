import type { TranslationKey } from '@/shared/i18n';

const MAX_PATTERN_BYTES = 1024;
const ANY_SEGMENTS_WILDCARD = '**';

export interface ExclusionPatternProblem {
  key: TranslationKey;
  values?: Record<string, string>;
}

const hasControlCharacter = (pattern: string) => /\p{Cc}/u.test(pattern);

const getLastSegment = (pattern: string) => pattern.split('/').filter(Boolean).pop() ?? pattern;

// The rules of the server's pattern check, so a chip is marked before any request. The server stays
// the authority and names a pattern it refuses in its answer.
export const getExclusionPatternProblem = (
  pattern: string,
): ExclusionPatternProblem | undefined => {
  if (new TextEncoder().encode(pattern).length > MAX_PATTERN_BYTES) {
    return { key: 'databases.files.patterns.problems.tooLong' };
  }

  if (hasControlCharacter(pattern)) {
    return { key: 'databases.files.patterns.problems.controlCharacter' };
  }

  if (pattern.includes('[') || pattern.includes('\\')) {
    return { key: 'databases.files.patterns.problems.reservedCharacter' };
  }

  const isWholePath = pattern.startsWith('/');

  if (!isWholePath && pattern.includes('/')) {
    return {
      key: 'databases.files.patterns.problems.relativeWithSlash',
      values: { name: getLastSegment(pattern), wholePath: `/srv/${pattern}` },
    };
  }

  if (!pattern.includes(ANY_SEGMENTS_WILDCARD)) return undefined;

  if (!isWholePath) return { key: 'databases.files.patterns.problems.anySegmentsInName' };

  const hasPartialWildcard = pattern
    .slice(1)
    .split('/')
    .some(
      (segment) => segment !== ANY_SEGMENTS_WILDCARD && segment.includes(ANY_SEGMENTS_WILDCARD),
    );

  return hasPartialWildcard
    ? { key: 'databases.files.patterns.problems.anySegmentsNotWhole' }
    : undefined;
};
