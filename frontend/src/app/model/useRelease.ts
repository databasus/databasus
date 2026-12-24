import { useEffect, useState } from 'react';

import { useFixedQueryPolling, useSessionQuery } from '@/shared/api';
import { APP_VERSION } from '@/shared/config';
import { compareVersions, parseGitHubTag } from '@/shared/lib';

const GITHUB_RELEASES_API = 'https://api.github.com/repos/databasus/databasus/releases/latest';
const GITHUB_RELEASE_CHECK_INTERVAL_MS = 60 * 60 * 1000;

export type Release = {
  version: string;
  status: 'ready' | 'opening' | 'openFailed' | 'unavailable' | 'downloading';
  percent?: number;
};

declare global {
  interface Window {
    watchDesktopUpdate?: (listener: (release: Release | null) => void) => () => void;
  }
}

export function useRelease() {
  const [desktopRelease, setDesktopRelease] = useState<Release | null>(null);

  useEffect(() => window.watchDesktopUpdate?.(setDesktopRelease), []);

  const isEnabled = APP_VERSION !== 'dev' && !window.watchDesktopUpdate;
  const query = useSessionQuery({
    queryKey: ['github-release'],
    enabled: isEnabled,
    queryFn: async (signal) => {
      const response = await fetch(GITHUB_RELEASES_API, {
        signal,
        headers: { Accept: 'application/vnd.github+json' },
      });
      if (!response.ok) return null;

      const release = (await response.json()) as { tag_name?: string };

      return typeof release.tag_name === 'string' && /^v\d+\.\d+\.\d+$/.test(release.tag_name)
        ? parseGitHubTag(release.tag_name)
        : null;
    },
  });

  useFixedQueryPolling({
    query,
    intervalMs: GITHUB_RELEASE_CHECK_INTERVAL_MS,
    isEnabled,
    shouldRunInBackground: true,
  });

  if (!isEnabled) return desktopRelease;

  return query.data && compareVersions(query.data, APP_VERSION) > 0
    ? { version: query.data, status: 'unavailable' as const }
    : null;
}
