"use client";

import { useEffect, useRef, useState, type CSSProperties } from "react";
import { createAnimationClock, type AnimationClock } from "./animationClock";
import type {
  RecoveryCloud,
  RecoveryStage,
  RecoveryStageLabels,
  RescueServerState,
} from "./recoveryStage";
import {
  COMPACT_RECOVERY_LAYOUT,
  type RecoveryLayout,
  getRecoveryStageSize,
  WIDE_RECOVERY_LAYOUT,
} from "./recoveryStageLayout";

export interface BackupRecoveryLabels {
  cloudTitle: string;
  providerExample: string;
  steps: {
    backupCopy: string;
    outage: string;
    namedOutage: string;
    newServer: string;
    namedNewServer: string;
    databasusRestore: string;
    databaseRestore: string;
  };
  regions: { america: string; europe: string };
  stage: RecoveryStageLabels;
}

interface RecoveryStep {
  seconds: number;
  tone: string;
  namedCloud?: "home" | "rescue";
  isHomeLost: boolean;
  rescueServer: RescueServerState;
  getText(labels: BackupRecoveryLabels, cloudNumber?: number): string;
  play(stage: RecoveryStage, homeId: string, rescueId: string): Promise<void>;
}

// A step index equal to RECOVERY_STEPS.length means the pause after the last step, while the lost cloud comes back.
interface StoryPosition {
  homeIndex: number;
  stepIndex: number;
}

const CLOUDS = [
  { id: "first", provider: "AWS", region: "america", storageName: "S3" },
  {
    id: "second",
    provider: "Hetzner",
    region: "europe",
    storageName: "Object Storage",
  },
] as const;

// The floating navbar covers the top of the viewport, so the stage counts as visible only below it.
const NAVBAR_HEIGHT = 80;

const START_DELAY_MS = 1500;

// Matches Tailwind's lg breakpoint, where the steps move to the left of the stage.
const WIDE_SCREEN_QUERY = "(min-width: 1024px)";

const getAspectRatio = (layout: RecoveryLayout) => {
  const size = getRecoveryStageSize(layout, CLOUDS.length);

  return `${size.width} / ${size.height}`;
};

// The stage is drawn only after it scrolls into view, so its box reserves the final height up front.
const STAGE_BOX_STYLE = {
  "--recovery-compact-ratio": getAspectRatio(COMPACT_RECOVERY_LAYOUT),
  "--recovery-wide-ratio": getAspectRatio(WIDE_RECOVERY_LAYOUT),
} as CSSProperties;

const RETURN_SECONDS = 2.4;

// Every step lasts a fixed time that is at least as long as its animation, so the steps keep an even pace.
// The flags describe the stage at the moment the step starts, so the story can be restarted from any step.
const RECOVERY_STEPS: RecoveryStep[] = [
  {
    seconds: 3.2,
    tone: "bg-blue-600",
    isHomeLost: false,
    rescueServer: "none",
    getText: (labels) => labels.steps.backupCopy,
    play: (stage, homeId) => stage.backUpDatabase(homeId),
  },
  {
    seconds: 2.6,
    tone: "bg-red-500",
    namedCloud: "home",
    isHomeLost: false,
    rescueServer: "none",
    getText: (labels, cloudNumber) =>
      cloudNumber
        ? labels.steps.namedOutage.replace("{number}", String(cloudNumber))
        : labels.steps.outage,
    play: (stage, homeId) => stage.loseCloud(homeId),
  },
  {
    seconds: 1.8,
    tone: "bg-blue-600",
    namedCloud: "rescue",
    isHomeLost: true,
    rescueServer: "none",
    getText: (labels, cloudNumber) =>
      cloudNumber
        ? labels.steps.namedNewServer.replace("{number}", String(cloudNumber))
        : labels.steps.newServer,
    play: (stage, _homeId, rescueId) => stage.buildServer(rescueId),
  },
  {
    seconds: 3.4,
    tone: "bg-blue-600",
    isHomeLost: true,
    rescueServer: "new",
    getText: (labels) => labels.steps.databasusRestore,
    play: (stage, _homeId, rescueId) => stage.restoreDatabasus(rescueId),
  },
  {
    seconds: 5.5,
    tone: "bg-blue-600",
    isHomeLost: true,
    rescueServer: "running",
    getText: (labels) => labels.steps.databaseRestore,
    play: (stage, _homeId, rescueId) => stage.restoreDatabase(rescueId),
  },
];

const getRescueIndex = (homeIndex: number) => (homeIndex + 1) % CLOUDS.length;

function getStepStart(position: StoryPosition): StoryPosition {
  return position.stepIndex < RECOVERY_STEPS.length
    ? position
    : { homeIndex: getRescueIndex(position.homeIndex), stepIndex: 0 };
}

function describeClouds(labels: BackupRecoveryLabels): RecoveryCloud[] {
  return CLOUDS.map((cloud, index) => ({
    id: cloud.id,
    title: labels.cloudTitle.replace("{number}", String(index + 1)),
    region: labels.regions[cloud.region],
    example: labels.providerExample.replace("{provider}", cloud.provider),
    storageName: cloud.storageName,
  }));
}

// The clouds fail in turn: everything comes back in the other cloud, which becomes the home of the next run,
// and the lost cloud returns with its stored backups but without its server.
async function playRecoveryFrom(
  clock: AnimationClock,
  stage: RecoveryStage,
  start: StoryPosition,
  showPosition: (position: StoryPosition) => void,
) {
  let { homeIndex, stepIndex } = start;

  for (;;) {
    const homeId = CLOUDS[homeIndex].id;
    const rescueId = CLOUDS[getRescueIndex(homeIndex)].id;

    for (; stepIndex < RECOVERY_STEPS.length; stepIndex++) {
      const step = RECOVERY_STEPS[stepIndex];
      showPosition({ homeIndex, stepIndex });
      await Promise.all([
        step.play(stage, homeId, rescueId),
        clock.wait(step.seconds),
      ]);
    }

    showPosition({ homeIndex, stepIndex });
    await Promise.all([stage.returnCloud(homeId), clock.wait(RETURN_SECONDS)]);

    homeIndex = getRescueIndex(homeIndex);
    stepIndex = 0;
  }
}

export default function BackupRecoveryComponent({
  labels,
}: {
  labels: BackupRecoveryLabels;
}) {
  const stageRef = useRef<HTMLDivElement>(null);
  const jumpToStepRef = useRef<(stepIndex: number) => void>(() => {});
  const [position, setPosition] = useState<StoryPosition | null>(null);

  useEffect(() => {
    const mount = stageRef.current;
    if (!mount) return;

    const wideScreen = window.matchMedia(WIDE_SCREEN_QUERY);
    let createStage: (() => RecoveryStage) | null = null;
    let stage: RecoveryStage | null = null;
    let story: AnimationClock | null = null;
    let current: StoryPosition = { homeIndex: 0, stepIndex: 0 };
    let isFullyVisible = false;
    let isStageLoading = false;
    let isDisposed = false;
    let startTimer: number | undefined;

    const showPosition = (next: StoryPosition) => {
      current = next;
      setPosition(next);
    };

    const showStepStart = (target: RecoveryStage, start: StoryPosition) => {
      const step = RECOVERY_STEPS[start.stepIndex];
      target.showScene({
        homeId: CLOUDS[start.homeIndex].id,
        rescueId: CLOUDS[getRescueIndex(start.homeIndex)].id,
        isHomeLost: step.isHomeLost,
        rescueServer: step.rescueServer,
      });
    };

    const cancelStart = () => {
      window.clearTimeout(startTimer);
      startTimer = undefined;
    };

    const playFrom = (start: StoryPosition) => {
      if (!stage) return;

      cancelStart();
      const from = getStepStart(start);
      story?.stop();
      showStepStart(stage, from);
      story = createAnimationClock();
      void playRecoveryFrom(story, stage, from, showPosition);
    };

    // The pause gives the reader a moment to look at the clouds before anything moves.
    const scheduleStart = () => {
      if (!stage || story || startTimer !== undefined) return;

      startTimer = window.setTimeout(() => {
        startTimer = undefined;
        if (isFullyVisible) playFrom(current);
      }, START_DELAY_MS);
    };

    const drawStage = () => {
      if (!createStage) return;

      const wasPlaying = story !== null;
      story?.stop();
      story = null;
      stage?.stop();
      stage = createStage();

      if (wasPlaying) {
        playFrom(current);
      } else {
        showStepStart(stage, getStepStart(current));
        if (isFullyVisible) scheduleStart();
      }
    };

    // The drawing code is loaded only when the section scrolls into view, so it costs nothing on the first paint.
    const loadStage = async () => {
      isStageLoading = true;
      const { createRecoveryStage } = await import("./recoveryStage");
      if (isDisposed) return;

      createStage = () =>
        createRecoveryStage(
          mount,
          describeClouds(labels),
          labels.stage,
          wideScreen.matches ? WIDE_RECOVERY_LAYOUT : COMPACT_RECOVERY_LAYOUT,
        );
      drawStage();
    };

    wideScreen.addEventListener("change", drawStage);

    // The story starts shortly after the whole stage is on screen, below the floating navbar, so no step is missed.
    // It pauses when the stage leaves the screen and restarts from the beginning of its current step on return.
    // A stage taller than the screen counts as fully visible when it fills the screen.
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (!entry.isIntersecting) {
          isFullyVisible = false;
          cancelStart();
          story?.stop();
          story = null;
          return;
        }

        if (!stage) {
          if (!isStageLoading) void loadStage();
        }

        const visibleLimit = Math.min(
          entry.boundingClientRect.height,
          entry.rootBounds?.height ?? Infinity,
        );
        isFullyVisible = entry.intersectionRect.height >= visibleLimit - 2;
        if (isFullyVisible) scheduleStart();
        else cancelStart();
      },
      {
        rootMargin: `-${NAVBAR_HEIGHT}px 0px 0px 0px`,
        threshold: Array.from({ length: 21 }, (_, index) => index / 20),
      },
    );
    observer.observe(mount);

    jumpToStepRef.current = (stepIndex) => {
      current = { homeIndex: getStepStart(current).homeIndex, stepIndex };
      playFrom(current);
    };

    return () => {
      isDisposed = true;
      cancelStart();
      jumpToStepRef.current = () => {};
      wideScreen.removeEventListener("change", drawStage);
      observer.disconnect();
      story?.stop();
      stage?.stop();
    };
  }, [labels]);

  const activeIndex =
    position && position.stepIndex < RECOVERY_STEPS.length
      ? position.stepIndex
      : null;

  const getCloudNumber = (step: RecoveryStep, index: number) => {
    if (!position || index !== activeIndex || !step.namedCloud) return;

    const cloudIndex =
      step.namedCloud === "home"
        ? position.homeIndex
        : getRescueIndex(position.homeIndex);

    return cloudIndex + 1;
  };

  return (
    <div className="grid grid-cols-1 lg:grid-cols-[300px_minmax(0,1fr)] 2xl:grid-cols-[340px_minmax(0,1fr)] gap-4 lg:gap-8 items-start">
      {/* On wide screens the top padding matches the stage's own top margin, so the first step lines up with the cloud panels. */}
      <ol className="flex flex-col gap-1 lg:gap-1.5 lg:pt-[17px] 2xl:pt-[21px]">
        {RECOVERY_STEPS.map((step, index) => {
          const isActive = index === activeIndex;

          return (
            <li key={index}>
              <button
                type="button"
                aria-current={isActive ? "step" : undefined}
                onClick={() => jumpToStepRef.current(index)}
                className={`flex w-full items-center gap-3 min-h-11 lg:min-h-[52px] rounded-lg px-3 py-1.5 lg:py-2 text-left text-sm 2xl:text-base transition-colors cursor-pointer ${
                  isActive
                    ? "bg-[#ffffff12] text-white font-medium"
                    : "text-gray-500 hover:bg-[#ffffff08] hover:text-gray-300"
                }`}
              >
                <span
                  className={`grid place-items-center w-7 h-7 shrink-0 rounded-full text-sm font-semibold ${
                    isActive
                      ? `${step.tone} text-white`
                      : "bg-[#ffffff10] text-gray-400"
                  }`}
                >
                  {index + 1}
                </span>
                {step.getText(labels, getCloudNumber(step, index))}
              </button>
            </li>
          );
        })}
      </ol>

      <div
        ref={stageRef}
        style={STAGE_BOX_STYLE}
        className="aspect-(--recovery-compact-ratio) lg:aspect-(--recovery-wide-ratio)"
      />
    </div>
  );
}
