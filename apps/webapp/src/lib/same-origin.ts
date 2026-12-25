// `Referrer-Policy: no-referrer` also makes browsers send `Origin: null` on a plain form post,
// which Next refuses. Sec-Fetch-Site is set by the browser alone and still says where it began.
export const restoredOrigin = (headers: Headers): string | undefined => {
  if (headers.get('origin') !== 'null') return undefined;
  if (headers.get('sec-fetch-site') !== 'same-origin') return undefined;
  const host = headers.get('x-forwarded-host') ?? headers.get('host');
  // Next compares only the host of the origin.
  return host ? `http://${host}` : undefined;
};
