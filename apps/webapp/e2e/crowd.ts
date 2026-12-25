// A directory with the names that are hardest to lay out.
import type { FakeListedUser } from './fake-directory.ts';

const names = [
  'Ada Lovelace',
  'Wolfeschlegelsteinhausenbergerdorffwelchevoralternwarengewissenhaftschaferswessen',
  'Prince',
  '👩🏽‍💻 Grace 🚀',
  'محمد عبد الله الخوارزمي',
  'דוד בן גוריון',
  '李小龙',
  'María José de la Santísima Trinidad Fernández de Córdoba y Álvarez de Toledo',
];

export const crowd = (count: number): FakeListedUser[] =>
  Array.from({ length: count }, (_, index) => ({
    id: `00000000-0000-4000-8000-${String(index).padStart(12, '0')}`,
    name: names[index % names.length] ?? 'Ada',
    createdAt: new Date(Date.UTC(2026, 11, 24) - index * 86_400_000).toISOString(),
  }));
