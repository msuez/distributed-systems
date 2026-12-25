/** RFC 2606 reserves `.invalid`: no mail can ever be delivered there. */
export function canNeverExist(email: string): boolean {
  const domain = email.slice(email.lastIndexOf('@') + 1).toLowerCase();
  return /(^|\.)invalid\.?$/.test(domain);
}
