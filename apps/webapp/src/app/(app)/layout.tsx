import { redirect } from 'next/navigation';
import { readSessionToken } from '@/features/session/token';
import { Navbar } from '@/features/shell/navbar';
import { SidebarNav } from '@/features/shell/sidebar-nav';

// Turns away visitors with no cookie before anything renders. Each page still asks the API.
export default async function AppLayout({ children }: { children: React.ReactNode }) {
  if (!(await readSessionToken())) redirect('/signin');

  return (
    <div className="flex min-h-dvh flex-col">
      <Navbar />
      <div className="flex flex-1">
        <aside className="hidden w-60 shrink-0 border-r bg-card lg:block">
          <div className="sticky top-16">
            <SidebarNav />
          </div>
        </aside>
        <main className="glow min-w-0 flex-1 px-4 py-8 sm:px-8">
          <div className="mx-auto grid max-w-3xl gap-6">{children}</div>
        </main>
      </div>
    </div>
  );
}
