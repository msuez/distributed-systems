// What makes a string safe to export: no query, no token in a path, no address.

/** Segments that are fixed words or route placeholders. Anything else is a value. */
const fixed = /^(_?[a-z][a-z-]{0,23}|[[{][a-z_A-Z]+[\]}])?$/;

/** The route template of a path: the query goes, and so does every segment that holds a value. */
export function templatePath(path: string) {
  const [pathname = ''] = path.split(/[?#]/, 1);
  const segments = pathname.split('/');
  return segments
    .map((segment, at) => {
      const after = segments[at - 1];
      if (after === 'recovery' && segment) return '{rescue_token}';
      // What follows these is an id that a visitor can type, so even a plain word is one.
      if ((after === 'users' || after === 'signup') && segment && segment !== 'me') return '{id}';
      return fixed.test(segment) ? segment : '{id}';
    })
    .join('/');
}

const url = /\b(https?:\/\/)(?:[^/\s"'@]*@)?([^/\s"'?#]+)([^\s"']*)/g;
// Every quantifier is bounded or cannot overlap the next, so that no text takes long.
const address =
  /[^\s"'/=?&:@]{1,64}(?:@|%40)[^\s"'/=?&:@%.]{1,63}(?:\.[^\s"'/=?&:@%.]{1,63}){0,4}\.[a-z]{2,}/gi;
const secret =
  /((?:password|token)\\{0,2}["']?\s{0,2}(?:[:=]|%3d)\s{0,2})(?:\\{0,2}"[^"]*"?|'[^']*'?|[^\s"'&,;}]+)/gi;
/** As long as a rescue token or longer. Ids, hashes of traces and names are all shorter. */
const opaque = /[\w-]{43,}/g;
const jwt = /eyJ[\w-]+\.[\w-]+\.[\w-]*/g;

/** Longer texts are cut: this runs inside the call that logs or ends a span. */
const MAX_LENGTH = 4096;

function shorten(text: string) {
  if (text.length <= MAX_LENGTH) return text;
  const start = text.slice(0, MAX_LENGTH);
  // Up to a whole word: half a secret would not be recognized.
  return `${start.slice(0, start.lastIndexOf(' ') + 1)}[cut]`;
}

export const scrub = (text: string) =>
  shorten(text)
    .replace(url, (_, scheme, host, path) => `${scheme}${host}${templatePath(path)}`)
    .replace(/(\/[^\s"'?]*)\?[^\s"']*/g, '$1')
    .replace(/\/auth\/recovery\/[^/\s"']+/gi, '/auth/recovery/{rescue_token}')
    .replace(secret, '$1[redacted]')
    .replace(jwt, '[redacted]')
    .replace(opaque, '[redacted]')
    .replace(address, '[email]');
