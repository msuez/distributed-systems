import { UserStatus } from '@ds/contracts/auth/v1/auth_service_pb.js';

const names = {
  [UserStatus.UNSPECIFIED]: 'pending',
  [UserStatus.PENDING]: 'pending',
  [UserStatus.ACTIVE]: 'active',
  [UserStatus.REJECTED]: 'rejected',
} as const;

export const statusName = (status: UserStatus) => names[status];
