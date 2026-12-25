import { readSessionToken } from '@/features/session/token';
import { Brand } from '@/features/shell/brand';
import { UsersLink } from '@/features/shell/users-link';
import { ThemeToggle } from '@/features/theme/theme-toggle';

export default async function PublicLayout({ children }: { children: React.ReactNode }) {
  const home = (await readSessionToken()) ? '/dashboard' : '/';

  return (
    <div className="glow flex min-h-dvh flex-col">
      <header className="mx-auto flex h-16 w-full max-w-5xl items-center justify-between px-4 sm:px-6">
        <Brand href={home} />
        <div className="flex items-center gap-1">
          <nav aria-label="Site">
            <UsersLink />
          </nav>
          <ThemeToggle />
        </div>
      </header>
      <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col justify-center px-4 py-10 sm:px-6">
        {children}
      </main>
    </div>
  );
}
