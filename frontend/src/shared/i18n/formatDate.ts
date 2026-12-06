// The month is a word in the selected language and the day comes before it where the language
// allows, as in "14 Nov 2025".
export const formatDate = (instant: string, dateLanguageTag: string): string =>
  new Intl.DateTimeFormat(dateLanguageTag, {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  }).format(new Date(instant));
