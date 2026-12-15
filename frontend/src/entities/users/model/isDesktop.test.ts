import { expect, it } from 'vitest';

import { isDesktop } from '@/entities/users/model/isDesktop';

it.each(['desktop-arm64-rpm', 'desktop-x64-windows'])('recognizes %s', (type) => {
  expect(isDesktop(type)).toBe(true);
});

it.each(['server-arm64-helm', 'server-x64-docker'])('recognizes %s as a server', (type) => {
  expect(isDesktop(type)).toBe(false);
});
