import type { DescMethodUnary, MessageInitShape, MessageShape } from '@bufbuild/protobuf';
import { AuthCommandService } from '@ds/contracts/auth/v1/auth_command_service_pb.js';
import { NotificationCommandService } from '@ds/contracts/notification/v1/notification_command_service_pb.js';

/**
 * Every asynchronous method, as `<service>:<action>`. Add one line per contract command. They are
 * kept apart from `methods`, so rpcRequest cannot send one.
 */
export const commands = {
  'notification:create-contact': NotificationCommandService.method.createContact,
  'notification:delete-contact': NotificationCommandService.method.deleteContact,
  'notification:send-recovery': NotificationCommandService.method.sendRecovery,
  'auth:contact-created': AuthCommandService.method.contactCreated,
  'auth:contact-rejected': AuthCommandService.method.contactRejected,
} as const satisfies Record<`${string}:${string}`, DescMethodUnary>;

export type CommandKey = keyof typeof commands;
export type CommandTarget = CommandKey extends `${infer T}:${string}` ? T : never;
/** What a sender passes. */
export type CommandBody<K extends CommandKey> = MessageInitShape<(typeof commands)[K]['input']>;
/** What a handler receives. */
export type CommandMessage<K extends CommandKey> = MessageShape<(typeof commands)[K]['input']>;

/** The schema that encodes and decodes the body of a command. */
export const commandSchema = <K extends CommandKey>(key: K): (typeof commands)[K]['input'] =>
  commands[key].input;
export const commandTargetOf = (key: CommandKey) => key.slice(0, key.indexOf(':')) as CommandTarget;
