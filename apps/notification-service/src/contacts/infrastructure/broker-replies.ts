import { ContactRejectionReason } from '@ds/contracts/auth/v1/auth_command_service_pb.js';
import type { Messaging } from '@ds/messaging';
import type { Replies } from '../application/ports.ts';

const reasons = {
  'undeliverable-email': ContactRejectionReason.UNDELIVERABLE_EMAIL,
  'contact-deleted': ContactRejectionReason.CONTACT_DELETED,
} as const;

export const brokerReplies = (messaging: Messaging): Replies => ({
  async send(reply) {
    const options = { messageId: reply.id };
    if (reply.key === 'auth:contact-created') {
      return messaging.rpcAsyncRequest(reply.key, reply.payload, options);
    }
    const { userId, reason } = reply.payload;
    await messaging.rpcAsyncRequest(reply.key, { userId, reason: reasons[reason] }, options);
  },
});
