import { CircleAlert } from 'lucide-react';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

type Props = React.ComponentProps<'input'> & {
  name: string;
  label: string;
  hint?: string;
  error?: string | undefined;
};

export function FormField({ label, hint, error, defaultValue, ...input }: Props) {
  const messageId = `${input.name}-message`;
  const message = error ?? hint;

  return (
    <div className="grid gap-2">
      <Label htmlFor={input.name}>{label}</Label>
      <Input
        // Remounts when the value to restore changes: an input keeps its first default.
        key={String(defaultValue ?? '')}
        id={input.name}
        className="h-10"
        defaultValue={defaultValue}
        aria-invalid={error ? true : undefined}
        aria-describedby={message ? messageId : undefined}
        {...input}
      />
      {message && (
        <p
          id={messageId}
          className={`flex items-center gap-1.5 text-sm ${error ? 'text-destructive' : 'text-muted-foreground'}`}
        >
          {error && <CircleAlert className="size-4 shrink-0" aria-hidden />}
          {message}
        </p>
      )}
    </div>
  );
}
