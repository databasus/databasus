import type { AnimationClock } from '@/pages/master-key-onboarding/lib/animationClock';

export interface RecoverySceneLabels {
  databaseBackups: string;
  databasusBackups: string;
  storages: string;
  server: string;
  newServer: string;
  masterKey: string;
  serverLost: string;
  serverRestored: string;
  databaseRunning: string;
  databaseRestored: string;
  cloudLost: string;
  clouds: CloudLabels[];
}

export interface CloudLabels {
  title: string;
  region: string;
  example: string;
}

export type SceneLayout = 'wide' | 'compact';

// The stage list follows the stages the scene reports rather than a timer of its own, so the two
// never drift apart.
export interface RecoveryScene {
  viewBox: string;
  drawStart(): void;
  drawStill(): void;
  playPass(clock: AnimationClock, onStage: (stageIndex: number) => void): Promise<void>;
}

export type CreateRecoveryScene = (
  svg: SVGSVGElement,
  labels: RecoverySceneLabels,
  layout: SceneLayout,
) => RecoveryScene;

// A stage lasts its budget even when its animation ends sooner, so one pass keeps its length.
export const playStage = (
  clock: AnimationClock,
  budgetSeconds: number,
  animations: Promise<unknown>[],
): Promise<unknown> => Promise.all([clock.wait(budgetSeconds), ...animations]);
