import type { S3StorageSettings } from '@/entities/storages';

export function getS3AddressError({
  s3Endpoint,
  s3Region,
  isVirtualHostedStyle,
}: S3StorageSettings) {
  if (!s3Endpoint) {
    if (s3Region && !/^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/i.test(s3Region))
      return 'storages.edit.s3.invalidRegion';

    return;
  }

  if (/[?#]/.test(s3Endpoint)) return 'storages.edit.s3.removeSuffix';

  if (/^[^/\\]+:\//.test(s3Endpoint) && !/^https?:\/\//i.test(s3Endpoint))
    return 'storages.edit.s3.invalidScheme';

  // URL parsing can discard empty credentials and normalize relative paths.
  const address = s3Endpoint.replace(/^https?:\/\//i, '');
  const boundary = address.search(/[/\\]/);
  const host = boundary < 0 ? address : address.slice(0, boundary);
  const path = address.slice(host.length);

  if (host.includes('@')) return 'storages.edit.s3.removeCredentials';

  if (!isValidHost(host)) return 'storages.edit.s3.invalidHost';

  if (!path || path === '/') return;

  const segments = path.slice(1).replace(/\/$/, '').split('/');
  if (
    !path.startsWith('/') ||
    segments.some(
      (segment) => segment === '.' || segment === '..' || !/^[a-z0-9._~-]+$/i.test(segment),
    )
  )
    return 'storages.edit.s3.invalidPath';

  if (isVirtualHostedStyle) return 'storages.edit.s3.disableVirtualHosting';
}

// Match net/url before the browser can normalize host characters or reject an IPv6 zone.
function isValidHost(authority: string) {
  const host = authority.replace(/:\d*$/, '');
  if (!host.startsWith('['))
    return /^(?:[\w.!$&'()*+,;=\]<>"~\u0080-\uffff-]|%(?:25|[89a-f][\da-f]))+$/i.test(host);

  const literal = /^\[([a-f\d:.]+)(?:%25([^[]+))?\]$/i.exec(host);
  if (!literal || !URL.canParse('https://[' + literal[1] + ']')) return false;

  const zone = literal[2];
  if (!zone) return true;

  // Go permits escaped host characters, spaces and percent signs in the zone.
  const decoded = zone.replace(/%([0-7][\da-f])/gi, (_, hex: string) =>
    hex === '20' || hex === '25' ? '_' : String.fromCharCode(parseInt(hex, 16)),
  );

  return /^[\w.!$&'()*+,;=:[\]<>"~\u0080-\uffff-]+$/.test(decoded);
}
