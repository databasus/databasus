import { useEffect, useState } from 'react';

export interface StepWait {
  appearedAt: number;
  secondsLeft: number;
}

// The seconds left come from the clock rather than from counting ticks, so a throttled background
// tab or a test clock that jumps ahead still unlocks the action on time.
export const useStepWait = (waitMilliseconds: number): StepWait => {
  const [appearedAt] = useState(() => Date.now());
  const [now, setNow] = useState(appearedAt);

  const secondsLeft = Math.max(0, Math.ceil((appearedAt + waitMilliseconds - now) / 1000));
  const isWaiting = secondsLeft > 0;

  useEffect(() => {
    if (!isWaiting) return;

    const interval = setInterval(() => setNow(Date.now()), 1000);

    return () => clearInterval(interval);
  }, [isWaiting]);

  return { appearedAt, secondsLeft };
};
