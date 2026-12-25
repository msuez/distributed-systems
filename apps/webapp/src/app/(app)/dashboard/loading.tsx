export default function Loading() {
  return (
    <div role="status" className="grid gap-6">
      <span className="sr-only">Loading your profile</span>
      <div className="h-9 w-48 animate-pulse rounded-lg bg-muted" />
      <div className="h-56 animate-pulse rounded-xl bg-muted" />
    </div>
  );
}
