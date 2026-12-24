import { HoverCard, useHoverCardContext } from '@mantine/core';
import { useRef } from 'react';
import { useTranslation } from 'react-i18next';

import type { Release } from '@/app/model/useRelease';
import { DesktopUpdate } from '@/app/ui/DesktopUpdate';
import { ServerUpdate } from '@/app/ui/ServerUpdate';
import { APP_VERSION } from '@/shared/config';

function InstallationLabel({
  installation,
  hasUpdate,
}: {
  installation?: string;
  hasUpdate: boolean;
}) {
  const [mode, architecture, method] = installation?.split('-') ?? [];

  return (
    <>
      <span className="block">{`v${APP_VERSION}`}</span>
      <span aria-label={installation} className="block min-h-[3lh] whitespace-pre">
        {installation && [mode, method, architecture].join('\n')}
        {hasUpdate && (
          <span
            aria-hidden="true"
            className="ml-1 inline-block size-2 rounded-full bg-success-fill motion-safe:animate-pulse"
          />
        )}
      </span>
    </>
  );
}

function UpdateTarget({
  trigger,
  installation,
}: {
  trigger: React.RefObject<HTMLButtonElement | null>;
  installation?: string;
}) {
  const { t } = useTranslation();
  const { openDropdown } = useHoverCardContext();

  return (
    <HoverCard.Target>
      <button
        ref={trigger}
        type="button"
        className="block w-full text-left enabled:cursor-pointer"
        disabled={!installation}
        onClick={openDropdown}
      >
        <InstallationLabel installation={installation} hasUpdate />
        <span className="sr-only">{t('app.navigation.newVersionAvailable')}</span>
      </button>
    </HoverCard.Target>
  );
}

export function UpdateCard({
  release,
  installation,
}: {
  release: Release | null;
  installation?: string;
}) {
  const trigger = useRef<HTMLButtonElement>(null);
  const { t } = useTranslation();

  if (!release) return <InstallationLabel installation={installation} hasUpdate={false} />;

  return (
    <HoverCard
      interactive
      offset={0}
      events={{ hover: true, focus: true, touch: true }}
      position="top-start"
      withinPortal={false}
      disabled={!installation}
    >
      <UpdateTarget trigger={trigger} installation={installation} />
      <HoverCard.Dropdown
        className="max-h-[70dvh] overflow-y-auto"
        aria-label={t('app.navigation.newVersionAvailable')}
        onKeyDownCapture={(event) => {
          if (event.key === 'Escape') trigger.current?.focus();
        }}
      >
        <div className="w-[28rem] max-w-[80vw] space-y-2 text-sm text-content">
          <h3 className="mb-3 text-base font-semibold">
            {t('app.navigation.newVersionAvailable')}
          </h3>
          {installation?.startsWith('server-') ? (
            <ServerUpdate version={release.version} isHelm={installation.endsWith('-helm')} />
          ) : (
            <DesktopUpdate release={release} />
          )}
        </div>
      </HoverCard.Dropdown>
    </HoverCard>
  );
}
