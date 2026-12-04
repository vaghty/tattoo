import type { AuthProfile, Workspace } from '@/lib/api/contract';
export type Snapshot = {
  status: 'unknown' | 'authenticated' | 'anonymous' | 'error';
  profile: AuthProfile | null;
  workspace: Workspace | null;
  error: Error | null;
  suspended: boolean;
};
export const initial: Snapshot = { status: 'unknown', profile: null, workspace: null, error: null, suspended: false };
