const format = new Intl.DateTimeFormat('en-US', { dateStyle: 'long', timeZone: 'UTC' });

export const memberSince = (iso: string) => format.format(new Date(iso));
