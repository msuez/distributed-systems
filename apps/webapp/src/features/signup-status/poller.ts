import { isFinal, type SignupProgress } from './progress';
import { nextDelay } from './schedule';

type Options = {
  check: () => Promise<SignupProgress>; // must not reject
  report: (progress: SignupProgress) => void;
  giveUp: () => void;
};

/** Asks one request at a time until the answer is final or the visible time runs out. */
export const createPoller = ({ check, report, giveUp }: Options) => {
  let timer: ReturnType<typeof setTimeout> | undefined;
  let busy = false;
  let done = false;
  let paused = false;
  let spent = 0;
  let since = Date.now();
  let retryAfter: number | undefined;

  const elapsed = () => spent + (paused ? 0 : Date.now() - since);

  const run = async () => {
    busy = true;
    const progress = await check();
    busy = false;
    if (done) return;
    done = isFinal(progress);
    retryAfter = progress.retryAfter;
    report(progress);
    schedule();
  };

  const schedule = () => {
    if (done || paused) return;
    const delay = nextDelay(elapsed(), retryAfter);
    if (delay !== null) {
      timer = setTimeout(run, delay);
      return;
    }
    done = true;
    giveUp();
  };

  return {
    start: (now = false) => {
      since = Date.now();
      if (now && !paused) void run();
      else schedule();
    },
    pause: () => {
      if (paused) return;
      spent = elapsed();
      paused = true;
      clearTimeout(timer);
    },
    resume: () => {
      if (!paused) return;
      paused = false;
      since = Date.now();
      if (done || busy) return;
      if (retryAfter) schedule();
      else void run();
    },
    stop: () => {
      done = true;
      clearTimeout(timer);
    },
  };
};
