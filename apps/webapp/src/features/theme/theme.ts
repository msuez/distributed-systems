export const THEME_COOKIE = 'theme';

export type Theme = 'dark' | 'light';

export const parseTheme = (value: string | undefined): Theme =>
  value === 'light' ? 'light' : 'dark';

export const themeCookie = (theme: Theme) =>
  `${THEME_COOKIE}=${theme}; Path=/; Max-Age=31536000; SameSite=Lax`;
