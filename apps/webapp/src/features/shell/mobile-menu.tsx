'use client';

import { Menu } from 'lucide-react';
import { usePathname } from 'next/navigation';
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from '@/components/ui/sheet';
import { SidebarNav } from './sidebar-nav';

export function MobileMenu() {
  const pathname = usePathname();
  // Remembering where it was opened closes it on any navigation, history included.
  const [openedAt, setOpenedAt] = useState<string>();

  return (
    <Sheet
      open={openedAt === pathname}
      onOpenChange={(open) => setOpenedAt(open ? pathname : undefined)}
    >
      <SheetTrigger render={<Button variant="ghost" size="icon" className="size-10 lg:hidden" />}>
        <Menu className="size-5" aria-hidden />
        <span className="sr-only">Open navigation</span>
      </SheetTrigger>
      <SheetContent side="left">
        <SheetHeader className="border-b">
          <SheetTitle>Navigation</SheetTitle>
        </SheetHeader>
        <SidebarNav onNavigate={() => setOpenedAt(undefined)} />
      </SheetContent>
    </Sheet>
  );
}
