import type { SignupProgress } from './progress';

export type View = 'waiting' | 'delayed' | 'ready' | 'rejected' | 'unknown';

export const viewOf = ({ state }: SignupProgress, stopped: boolean): View => {
  if (state === 'active') return 'ready';
  if (state === 'rejected' || state === 'unknown') return state;
  return stopped ? 'delayed' : 'waiting';
};

const createAccount = { href: '/signup', label: 'Create account' };

export const copy: Record<
  View,
  { title: string; text: string; link?: { href: string; label: string } }
> = {
  waiting: {
    title: 'Setting up your account',
    text: 'This usually takes a few seconds. This page updates by itself.',
  },
  delayed: {
    title: 'Still working on it',
    text: 'This is taking longer than usual, and we cannot confirm your account yet.',
  },
  ready: {
    title: 'Your account is ready',
    text: 'You can sign in now.',
    link: { href: '/signin?registered=1', label: 'Sign in' },
  },
  rejected: {
    title: 'We could not complete your registration',
    text: 'No account was created, and you can use the same email again.',
    link: createAccount,
  },
  unknown: {
    title: 'We could not find that registration',
    text: 'The link may be incomplete or out of date.',
    link: createAccount,
  },
};
