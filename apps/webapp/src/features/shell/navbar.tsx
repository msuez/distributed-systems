import { LogOut } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { ThemeToggle } from '@/features/theme/theme-toggle';
import { Brand } from './brand';
import { MobileMenu } from './mobile-menu';

export function Navbar() {
  return (
    <header className="sticky top-0 z-40 flex h-16 items-center gap-2 border-b bg-card px-3 sm:px-5">
      <MobileMenu />
      <Brand href="/dashboard" />
      <div className="ml-auto flex items-center gap-1">
        <ThemeToggle />
        <form action="/signout" method="post">
          <Button type="submit" variant="ghost" className="h-10 min-w-10">
            <LogOut aria-hidden />
            <span className="sr-only sm:not-sr-only">Sign out</span>
          </Button>
        </form>
      </div>
    </header>
  );
}
