export type Easing = (progress: number) => number;

export const easeInOut: Easing = (progress) =>
  progress < 0.5
    ? 2 * progress * progress
    : 1 - Math.pow(-2 * progress + 2, 2) / 2;

export const easeOut: Easing = (progress) => 1 - Math.pow(1 - progress, 2);

export const easeIn: Easing = (progress) => progress * progress;

export interface TweenSpec {
  duration: number;
  delay?: number;
  ease?: Easing;
  onUpdate: (progress: number) => void;
}

export interface AnimationClock {
  wait(seconds: number): Promise<void>;
  tween(spec: TweenSpec): Promise<void>;
  stop(): void;
}

// After stop() the pending promises never settle, so a story awaiting them ends where it is.
export function createAnimationClock(): AnimationClock {
  const timers = new Set<number>();
  const frames = new Set<number>();
  let isStopped = false;

  function wait(seconds: number): Promise<void> {
    return new Promise((resolve) => {
      if (isStopped) return;

      const timer = window.setTimeout(() => {
        timers.delete(timer);
        resolve();
      }, seconds * 1000);
      timers.add(timer);
    });
  }

  async function tween({
    duration,
    delay = 0,
    ease = easeInOut,
    onUpdate,
  }: TweenSpec): Promise<void> {
    if (delay > 0) await wait(delay);

    return new Promise((resolve) => {
      if (isStopped) return;

      const startedAt = performance.now();
      const step = (now: number) => {
        const progress = Math.min(1, (now - startedAt) / (duration * 1000));
        onUpdate(ease(progress));

        if (progress < 1) {
          const frame = requestAnimationFrame((next) => {
            frames.delete(frame);
            step(next);
          });
          frames.add(frame);
        } else {
          resolve();
        }
      };

      step(startedAt);
    });
  }

  function stop() {
    isStopped = true;
    timers.forEach((timer) => window.clearTimeout(timer));
    frames.forEach((frame) => cancelAnimationFrame(frame));
    timers.clear();
    frames.clear();
  }

  return { wait, tween, stop };
}
