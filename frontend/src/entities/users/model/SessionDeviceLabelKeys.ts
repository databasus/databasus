import type { SessionDevice } from '@/entities/users/model/SessionDevice';
import type { TranslationKey } from '@/shared/i18n';

export const SESSION_DEVICE_LABEL_KEYS: Record<SessionDevice, TranslationKey> = {
  IPHONE: 'users.profile.devices.kind.iphone',
  IPAD: 'users.profile.devices.kind.ipad',
  ANDROID: 'users.profile.devices.kind.android',
  WINDOWS: 'users.profile.devices.kind.windows',
  MACOS: 'users.profile.devices.kind.macos',
  LINUX: 'users.profile.devices.kind.linux',
  OTHER: 'users.profile.devices.kind.other',
};
