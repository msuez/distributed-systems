const placeholders = ['a', 'b', 'c', 'd', 'e', 'f'];

export function DirectorySkeleton() {
  return (
    <div role="status" className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
      <span className="sr-only">Loading users</span>
      {placeholders.map((key) => (
        <div key={key} className="h-19 animate-pulse rounded-xl bg-muted" />
      ))}
    </div>
  );
}
