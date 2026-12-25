'use client';

import { useEffect, useState } from 'react';
import { checkProgress } from './check-progress';
import { createPoller } from './poller';
import { isFinal, type SignupProgress } from './progress';

export const useSignupProgress = (id: string, initial: SignupProgress, exhausted: boolean) => {
  const [progress, setProgress] = useState(initial);
  const [stopped, setStopped] = useState(exhausted);
  const [attempt, setAttempt] = useState(0);
  const settled = isFinal(initial);

  useEffect(() => {
    if (settled || (exhausted && attempt === 0)) return;
    const poller = createPoller({
      check: () => checkProgress(id),
      report: setProgress,
      giveUp: () => setStopped(true),
    });
    const follow = () => (document.visibilityState === 'hidden' ? poller.pause() : poller.resume());
    follow();
    poller.start(attempt > 0);
    document.addEventListener('visibilitychange', follow);
    return () => {
      poller.stop();
      document.removeEventListener('visibilitychange', follow);
    };
  }, [id, settled, exhausted, attempt]);

  const checkAgain = () => {
    setStopped(false);
    setAttempt((previous) => previous + 1);
  };

  return { progress, stopped: stopped && !isFinal(progress), checkAgain };
};
