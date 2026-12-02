import { describe, expect, it } from 'vitest';

import { getExamplePostBody } from '@/features/edit-notifier/lib/webhookExampleRequest';

const SAMPLE_HEADING = '✅ Backup completed for database "my-database" (workspace "Production")';
const SAMPLE_MESSAGE =
  'Backup completed successfully in 1m 23s.\nCompressed backup size: 256.00 MB';

describe('getExamplePostBody', () => {
  it('returns valid JSON with the sample heading and message without a body template', () => {
    const defaultBody = JSON.parse(getExamplePostBody(undefined)) as Record<string, string>;

    expect(defaultBody).toEqual({ heading: SAMPLE_HEADING, message: SAMPLE_MESSAGE });
  });

  // https://github.com/databasus/databasus/issues/940
  it('escapes quotes and newlines when the template places the variables inside JSON strings', () => {
    const pagerDutyTemplate = `{
  "summary": "{{heading}}",
  "source": "Databasus",
  "custom_details": {
    "Description": "{{message}}"
  }
}`;

    const pagerDutyBody = JSON.parse(getExamplePostBody(pagerDutyTemplate)) as {
      summary: string;
      custom_details: { Description: string };
    };

    expect(pagerDutyBody.summary).toBe(SAMPLE_HEADING);
    expect(pagerDutyBody.custom_details.Description).toBe(SAMPLE_MESSAGE);
  });

  it('fills every occurrence when a variable appears twice in the template', () => {
    const repeatingTemplate = '{"title":"{{heading}}","text":"{{heading}}: {{message}}"}';

    const repeatingBody = JSON.parse(getExamplePostBody(repeatingTemplate)) as Record<
      string,
      string
    >;

    expect(repeatingBody).toEqual({
      title: SAMPLE_HEADING,
      text: `${SAMPLE_HEADING}: ${SAMPLE_MESSAGE}`,
    });
  });
});
