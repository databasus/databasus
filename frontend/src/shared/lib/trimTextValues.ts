// Surrounding spaces in a host, a path or a pasted key are always a typo, and a masked secret
// field hides them, so settings go to the server without them. Keys in untrimmedKeys hold content
// whose edges matter, such as a message template.
export const trimTextValues = <T>(value: T, untrimmedKeys: ReadonlySet<string> = new Set()): T =>
  trimValue(value, untrimmedKeys) as T;

const trimValue = (value: unknown, untrimmedKeys: ReadonlySet<string>): unknown => {
  if (typeof value === 'string') return value.trim();

  if (Array.isArray(value)) return value.map((item) => trimValue(item, untrimmedKeys));

  if (value !== null && typeof value === 'object') {
    return Object.fromEntries(
      Object.entries(value).map(([key, fieldValue]) => [
        key,
        untrimmedKeys.has(key) ? fieldValue : trimValue(fieldValue, untrimmedKeys),
      ]),
    );
  }

  return value;
};
