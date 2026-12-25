import type { GroupAssignment } from '@platformatic/kafka';

const nameOf = (topic: string, partition: number) => `${topic}/${partition}`;

interface Fetched {
  topic: string;
  partition: number;
  /** The generation of the group in which it was fetched. */
  generation: number;
}

/**
 * The partitions this member holds, and since which generation of the group without a break. The
 * client still hands out records it fetched before a partition moved away. Taking one after the
 * partition came back would skip those before it.
 */
export function createOwnership() {
  const since = new Map<string, number>();
  return {
    update(assignments: readonly GroupAssignment[], generation: number) {
      const held = new Set(
        assignments.flatMap(({ topic, partitions }) => partitions.map((p) => nameOf(topic, p))),
      );
      for (const name of since.keys()) if (!held.has(name)) since.delete(name);
      for (const name of held) if (!since.has(name)) since.set(name, generation);
    },
    holds: (topic: string, partition: number) => since.has(nameOf(topic, partition)),
    accepts({ topic, partition, generation }: Fetched) {
      const from = since.get(nameOf(topic, partition));
      return from !== undefined && generation >= from;
    },
  };
}
