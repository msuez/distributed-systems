import { LoaderCircle } from 'lucide-react';
import { Button } from '@/components/ui/button';

type Props = { pending: boolean; label: string; pendingLabel: string };

export function SubmitButton({ pending, label, pendingLabel }: Props) {
  return (
    <Button type="submit" className="h-11 w-full" disabled={pending}>
      {pending && <LoaderCircle className="animate-spin" aria-hidden />}
      {pending ? pendingLabel : label}
    </Button>
  );
}
