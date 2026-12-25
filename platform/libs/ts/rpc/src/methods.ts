import type { DescMethodUnary, MessageInitShape, MessageShape } from '@bufbuild/protobuf';
import { AuthService } from '@ds/contracts/auth/v1/auth_service_pb.js';

/** Every callable method, as `<service>:<action>`. Add one line per contract method. */
export const methods = {
  'auth:signup': AuthService.method.signup,
  'auth:signin': AuthService.method.signin,
  'auth:get-profile': AuthService.method.getProfile,
  'auth:list-users': AuthService.method.listUsers,
  'auth:get-user': AuthService.method.getUser,
  'auth:request-recovery': AuthService.method.requestRecovery,
  'auth:reset-password': AuthService.method.resetPassword,
} as const satisfies Record<`${string}:${string}`, DescMethodUnary>;

export type MethodKey = keyof typeof methods;
export type Target = MethodKey extends `${infer T}:${string}` ? T : never;
export type RequestBody<K extends MethodKey> = MessageInitShape<(typeof methods)[K]['input']>;
export type ResponseBody<K extends MethodKey> = MessageShape<(typeof methods)[K]['output']>;

export const targetOf = (key: MethodKey) => key.slice(0, key.indexOf(':')) as Target;
