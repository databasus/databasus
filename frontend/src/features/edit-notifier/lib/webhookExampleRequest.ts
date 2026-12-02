/* eslint-disable i18next/no-literal-string -- a sample HTTP request carrying the English text the backend sends */
import type { WebhookHeader } from '@/entities/notifiers';

const EXAMPLE_HEADING = '✅ Backup completed for database "my-database" (workspace "Production")';

const EXAMPLE_MESSAGE =
  'Backup completed successfully in 1m 23s.\nCompressed backup size: 256.00 MB';

export const EXAMPLE_GET_QUERY =
  '?heading=✅ Backup completed for database "my-database" (workspace "Production")&message=Backup completed successfully in 1m 23s.%0ACompressed backup size: 256.00 MB';

export const getExamplePostHeaderLines = (headers: WebhookHeader[]): string => {
  const contentTypeLine = headers.some((header) => header.name.toLowerCase() === 'content-type')
    ? ''
    : 'Content-Type: application/json';

  const customHeaderLines = headers
    .filter((header) => header.name)
    .map((header) => `\n${header.name}: ${header.value ?? ''}`)
    .join('');

  return `${contentTypeLine}${customHeaderLines}`;
};

// Matches the backend's escaping of the variables, so the preview shows the body it sends.
const escapeJsonStringContent = (text: string): string => JSON.stringify(text).slice(1, -1);

export const getExamplePostBody = (bodyTemplate: string | undefined): string =>
  bodyTemplate
    ? bodyTemplate
        .replace(/\{\{heading\}\}/g, () => escapeJsonStringContent(EXAMPLE_HEADING))
        .replace(/\{\{message\}\}/g, () => escapeJsonStringContent(EXAMPLE_MESSAGE))
    : JSON.stringify({ heading: EXAMPLE_HEADING, message: EXAMPLE_MESSAGE }, null, 2);
