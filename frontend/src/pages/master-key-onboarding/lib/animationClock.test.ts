// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { createAnimationClock } from '@/pages/master-key-onboarding/lib/animationClock';

beforeEach(() => {
  vi.useFakeTimers({
    toFake: [
      'setTimeout',
      'clearTimeout',
      'requestAnimationFrame',
      'cancelAnimationFrame',
      'performance',
    ],
  });
});

afterEach(() => {
  vi.useRealTimers();
});

describe('Animation clock', () => {
  it('resolves a wait after its seconds pass', async () => {
    const clock = createAnimationClock();
    const onWaited = vi.fn();
    void clock.wait(2).then(onWaited);

    await vi.advanceTimersByTimeAsync(1_999);
    expect(onWaited).not.toHaveBeenCalled();

    await vi.advanceTimersByTimeAsync(1);
    expect(onWaited).toHaveBeenCalledTimes(1);
  });

  it('reports a tween from start to end and resolves at the end', async () => {
    const clock = createAnimationClock();
    const reportedProgress: number[] = [];
    const onFinished = vi.fn();
    void clock
      .tween({
        durationSeconds: 1,
        ease: (progress) => progress,
        onUpdate: (progress) => reportedProgress.push(progress),
      })
      .then(onFinished);

    await vi.advanceTimersByTimeAsync(500);
    expect(onFinished).not.toHaveBeenCalled();
    expect(reportedProgress[0]).toBe(0);
    expect(reportedProgress[reportedProgress.length - 1]).toBeGreaterThan(0.4);
    expect(reportedProgress[reportedProgress.length - 1]).toBeLessThan(0.6);

    await vi.advanceTimersByTimeAsync(600);
    expect(reportedProgress[reportedProgress.length - 1]).toBe(1);
    expect(onFinished).toHaveBeenCalledTimes(1);
  });

  it('starts a tween only after its delay', async () => {
    const clock = createAnimationClock();
    const onUpdate = vi.fn();
    void clock.tween({ durationSeconds: 1, delaySeconds: 1, onUpdate });

    await vi.advanceTimersByTimeAsync(900);
    expect(onUpdate).not.toHaveBeenCalled();

    await vi.advanceTimersByTimeAsync(200);
    expect(onUpdate).toHaveBeenCalled();
  });

  it('leaves waits and tweens unsettled after a stop', async () => {
    const clock = createAnimationClock();
    const onWaited = vi.fn();
    const onUpdate = vi.fn();
    void clock.wait(1).then(onWaited);
    void clock.tween({ durationSeconds: 1, onUpdate });
    const updatesBeforeStop = onUpdate.mock.calls.length;

    clock.stop();
    await vi.advanceTimersByTimeAsync(5_000);

    expect(onWaited).not.toHaveBeenCalled();
    expect(onUpdate).toHaveBeenCalledTimes(updatesBeforeStop);
  });
});
