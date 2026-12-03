import { otpPhoneMatches } from '@/lib/otp-input';
import { RequestError, type Realm } from '@/lib/api/client';
import type { AuthProfile } from '@/lib/api/contract';

export async function recoverOTPProfile(error: unknown, phone: string, realm: Realm, read: () => Promise<AuthProfile>) {
  if (!(error instanceof RequestError) || !error.outcomeUnknown) throw error;
  // The missing POST response may have installed the cookie. Don't POST again:
  // adopt a live session only when its verified phone and realm both match.
  const profile = await read().catch(() => null);
  if (!profile || profile.realm !== realm || !otpPhoneMatches(phone, profile.phone)) throw error;
  return profile;
}
