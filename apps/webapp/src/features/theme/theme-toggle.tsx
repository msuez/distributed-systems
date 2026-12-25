'use client';

import { Moon, Sun } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { themeCookie } from './theme';

const toggle = () => {
  const dark = document.documentElement.classList.toggle('dark');
  // biome-ignore lint/suspicious/noDocumentCookie: the Cookie Store API is not universal yet
  document.cookie = themeCookie(dark ? 'dark' : 'light');
};

// The label and icon follow the class on <html>, so there is no state to get out of step.
export function ThemeToggle() {
  return (
    <Button variant="ghost" size="icon" className="size-10" onClick={toggle}>
      <Sun className="hidden size-5 dark:block" aria-hidden />
      <Moon className="size-5 dark:hidden" aria-hidden />
      <span className="sr-only dark:hidden">Switch to dark theme</span>
      <span className="sr-only hidden dark:inline">Switch to light theme</span>
    </Button>
  );
}
