// Only the shape the contract gives the parameter. Whether it names a page is the API's call.
const MAX_LENGTH = 128;

export type CursorParam = { valid: true; cursor?: string } | { valid: false };

export const readCursor = (value: string | string[] | undefined): CursorParam => {
  if (value === undefined) return { valid: true };
  if (typeof value !== 'string' || value.length === 0 || value.length > MAX_LENGTH) {
    return { valid: false };
  }
  return { valid: true, cursor: value };
};

export const usersHref = (cursor?: string) =>
  cursor ? `/users?${new URLSearchParams({ cursor })}` : '/users';
