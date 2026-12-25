import Link from 'next/link';
import { Card, CardContent } from '@/components/ui/card';

type Props = {
  title: string;
  prompt: string;
  link: { href: string; label: string };
  children: React.ReactNode;
};

export function AuthCard({ title, prompt, link, children }: Props) {
  return (
    <div className="mx-auto grid w-full max-w-sm gap-5">
      <h1 className="text-center text-2xl font-semibold tracking-tight">{title}</h1>
      <Card className="[--card-spacing:--spacing(6)]">
        <CardContent className="grid gap-5">{children}</CardContent>
      </Card>
      <p className="text-center text-sm text-muted-foreground">
        {prompt}{' '}
        <Link href={link.href} className="font-medium text-primary underline underline-offset-4">
          {link.label}
        </Link>
      </p>
    </div>
  );
}
