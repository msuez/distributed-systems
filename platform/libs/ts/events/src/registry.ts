import { UserRegisteredSchema } from '@ds/contracts/identity/v1/user_registered_pb.js';

/** Every domain event: the topic it travels on and the shape of its value. */
export const EVENTS = {
  'identity.user.registered.v1': UserRegisteredSchema,
} as const;

export type EventTopic = keyof typeof EVENTS;

/** Whoever uses a topic first creates it with this many partitions. */
export const PARTITIONS = 3;
