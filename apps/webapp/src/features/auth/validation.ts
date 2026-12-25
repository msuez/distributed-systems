// Shape checks for immediate feedback, mirroring the contract. The server's answer wins.
export type FieldErrors = Partial<Record<'name' | 'email' | 'password', string>>;

const emailShape = /^[^\s@]+@[^\s@]+$/;
// biome-ignore lint/suspicious/noControlCharactersInRegex: the contract forbids them in names
const controlCharacters = /[\x00-\x1F\x7F]/;

const nameError = (name: string) => {
  if (!name) return 'Enter your name.';
  if (name.length > 80) return 'Use 80 characters or fewer.';
  if (controlCharacters.test(name)) return 'Remove tabs or other control characters.';
};

const emailError = (email: string) => {
  if (!email) return 'Enter your email address.';
  if (email.length > 254 || !emailShape.test(email)) {
    return 'Enter a valid email address, like ada@example.com.';
  }
};

const newPasswordError = (password: string) => {
  if (password.length < 10) return 'Use at least 10 characters.';
  if (password.length > 128) return 'Use 128 characters or fewer.';
};

const collect = (errors: Record<string, string | undefined>): FieldErrors =>
  Object.fromEntries(Object.entries(errors).filter(([, message]) => message));

export const validateSignup = (values: { name: string; email: string; password: string }) =>
  collect({
    name: nameError(values.name),
    email: emailError(values.email),
    password: newPasswordError(values.password),
  });

export const validateNewPassword = (password: string) =>
  collect({ password: newPasswordError(password) });

export const validateEmail = (email: string) => collect({ email: emailError(email) });

export const validateSignin = (values: { email: string; password: string }) =>
  collect({
    email: values.email ? undefined : 'Enter your email address.',
    password: values.password ? undefined : 'Enter your password.',
  });
