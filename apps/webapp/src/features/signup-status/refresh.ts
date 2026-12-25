// Without JavaScript the page reloads itself, a limited number of times (about 90 seconds).
export const REFRESH_SECONDS = 5;
const MAX_REFRESHES = 18;

export const refreshCount = (param: string | string[] | undefined) => {
  const count = Number(param);
  return Number.isInteger(count) && count > 0 ? Math.min(count, MAX_REFRESHES) : 0;
};

export const isExhausted = (count: number) => count >= MAX_REFRESHES;
