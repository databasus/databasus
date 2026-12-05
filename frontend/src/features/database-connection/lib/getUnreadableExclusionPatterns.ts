// A whole-path pattern matches exactly the file it names only when the path holds no character
// that patterns treat as special or refuse. A listed path is never excluded by a pattern at all.
const PATTERN_SPECIAL_CHARACTERS = /[[\\*?]/;

export const getUnreadableExclusionPatterns = (
  unreadablePaths: string[],
  listedPaths: string[],
): string[] =>
  unreadablePaths.filter(
    (unreadablePath) =>
      !listedPaths.includes(unreadablePath) && !PATTERN_SPECIAL_CHARACTERS.test(unreadablePath),
  );
