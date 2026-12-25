import { loadProgress } from '@/features/signup-status/load-progress';

export async function GET(_request: Request, { params }: RouteContext<'/signup/[id]/status'>) {
  const progress = await loadProgress((await params).id);
  return Response.json(progress, { headers: { 'Cache-Control': 'no-store' } });
}
