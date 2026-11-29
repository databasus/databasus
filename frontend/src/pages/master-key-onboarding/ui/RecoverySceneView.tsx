import { useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { createAnimationClock } from '@/pages/master-key-onboarding/lib/animationClock';
import { CLOUDS } from '@/pages/master-key-onboarding/lib/cloudPanel';
import type {
  CreateRecoveryScene,
  RecoverySceneLabels,
  SceneLayout,
} from '@/pages/master-key-onboarding/lib/recoveryScene';
import { useIsMobile, usePrefersReducedMotion } from '@/shared/hooks';

// Root admin first takes in the screen, then the story starts.
const START_DELAY_MILLISECONDS = 7_500;

interface Props {
  createScene: CreateRecoveryScene;
  getStages: (passIndex: number) => string[];
  isNarrowScene: boolean;
  appearedAt: number;
}

export function RecoverySceneView({ createScene, getStages, isNarrowScene, appearedAt }: Props) {
  const { t } = useTranslation();
  const isReducedMotion = usePrefersReducedMotion();
  const isMobile = useIsMobile();
  // The layout is chosen once per mount; a later resize only scales the drawing.
  const [layout] = useState<SceneLayout>(() => (isMobile ? 'compact' : 'wide'));
  const [markedStage, setMarkedStage] = useState<number>();
  const [passIndex, setPassIndex] = useState(0);
  const svgRef = useRef<SVGSVGElement>(null);

  const labels = useMemo<RecoverySceneLabels>(
    () => ({
      databaseBackups: t('masterKey.onboarding.legend.databaseBackups'),
      databasusBackups: t('masterKey.onboarding.legend.databasusBackups'),
      storages: t('masterKey.onboarding.scene.storages'),
      server: t('masterKey.onboarding.scene.server'),
      newServer: t('masterKey.onboarding.scene.newServer'),
      masterKey: t('masterKey.onboarding.scene.masterKey'),
      serverLost: t('masterKey.onboarding.scene.serverLost'),
      serverRestored: t('masterKey.onboarding.scene.serverRestored'),
      databaseRunning: t('masterKey.onboarding.scene.databaseRunning'),
      databaseRestored: t('masterKey.onboarding.scene.databaseRestored'),
      cloudLost: t('masterKey.onboarding.scene.cloudLost'),
      clouds: CLOUDS.map((cloud, index) => ({
        title: t('masterKey.onboarding.scene.cloud', { number: index + 1 }),
        region: t(`masterKey.onboarding.scene.regions.${cloud.region}`),
        example: t('masterKey.onboarding.scene.providerExample', { provider: cloud.provider }),
      })),
    }),
    [t],
  );

  useEffect(() => {
    const svg = svgRef.current;
    if (!svg) return;

    const scene = createScene(svg, labels, layout);
    svg.setAttribute('viewBox', scene.viewBox);
    // A one-panel scene stays near its drawn size instead of filling the wide column.
    svg.style.maxWidth = `${Number(scene.viewBox.split(' ')[2]) * 1.1}px`;

    if (isReducedMotion) {
      setMarkedStage(undefined);
      setPassIndex(0);
      scene.drawStill();
      return;
    }

    scene.drawStart();

    const clock = createAnimationClock();
    let isStopped = false;
    const startDelayMilliseconds = Math.max(0, appearedAt + START_DELAY_MILLISECONDS - Date.now());

    void (async () => {
      await clock.wait(startDelayMilliseconds / 1000);
      for (let pass = 0; !isStopped; pass++) {
        setPassIndex(pass);
        await scene.playPass(clock, setMarkedStage);
      }
    })();

    return () => {
      isStopped = true;
      clock.stop();
    };
  }, [createScene, labels, layout, isReducedMotion, appearedAt]);

  return (
    <figure
      className={`lg:grid lg:grid-cols-[320px_minmax(0,1fr)] lg:items-start lg:gap-6 ${isNarrowScene ? 'mx-auto max-w-[820px]' : ''}`}
    >
      {/* The rows of each storage name the two kinds of backups, so the scene carries its legend. */}
      <svg ref={svgRef} aria-hidden className="mx-auto block h-auto w-full" />

      <ol
        aria-label={t('masterKey.onboarding.stagesLabel')}
        className="mt-3 space-y-1 text-sm lg:order-first lg:mt-4"
      >
        {getStages(passIndex).map((stage, index) => {
          const isMarked = index === markedStage;

          return (
            <li
              key={stage}
              aria-current={isMarked ? 'step' : undefined}
              className={`flex items-center gap-3 rounded-lg px-3 py-2 transition-colors ${
                isMarked ? 'bg-page font-medium text-content' : 'text-muted'
              }`}
            >
              <span
                aria-hidden
                className={`grid size-6 shrink-0 place-items-center rounded-full border text-xs font-semibold ${
                  isMarked ? 'border-accent text-accent' : 'border-border'
                }`}
              >
                {index + 1}
              </span>
              <span>{stage}</span>
            </li>
          );
        })}
      </ol>
    </figure>
  );
}
