import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { loadProgress } from '@/features/signup-status/load-progress';
import { isFinal } from '@/features/signup-status/progress';
import { isExhausted, REFRESH_SECONDS, refreshCount } from '@/features/signup-status/refresh';
import { SignupStatus } from '@/features/signup-status/signup-status';

export const metadata: Metadata = { title: 'Your registration' };

export default async function SignupStatusPage({
  params,
  searchParams,
}: PageProps<'/signup/[id]'>) {
  const { id } = await params;
  const count = refreshCount((await searchParams).check);
  const progress = await loadProgress(id);
  if (progress.state === 'unknown') notFound();
  const exhausted = !isFinal(progress) && isExhausted(count);

  return (
    <>
      {!isFinal(progress) && !exhausted && (
        <noscript>
          <meta
            httpEquiv="refresh"
            content={`${REFRESH_SECONDS};url=/signup/${id}?check=${count + 1}`}
          />
        </noscript>
      )}
      <SignupStatus key={id} id={id} initial={progress} exhausted={exhausted} />
    </>
  );
}
