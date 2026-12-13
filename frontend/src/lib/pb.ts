import PocketBase, { type RecordModel } from 'pocketbase';

// Uses relative URL in dev (proxied by Vite to :8090) and in prod when served from PocketBase.
export const pb = new PocketBase('/');

// PocketBase file tokens default to 120s TTL; refresh proactively after 90s.
const FILE_TOKEN_TTL_MS = 90_000;

let cachedFileToken: string | null = null;
let cachedFileTokenExpiresAt = 0;

export async function getFileToken(forceRefresh = false): Promise<string> {
  const now = Date.now();
  if (!forceRefresh && cachedFileToken && now < cachedFileTokenExpiresAt) {
    return cachedFileToken;
  }
  cachedFileToken = await pb.files.getToken();
  cachedFileTokenExpiresAt = now + FILE_TOKEN_TTL_MS;
  return cachedFileToken;
}

export function clearFileToken(): void {
  cachedFileToken = null;
  cachedFileTokenExpiresAt = 0;
}

export function buildPortraitUrl(
  record: Pick<RecordModel, 'id' | 'collectionId' | 'collectionName'>,
  filename: string,
  token: string,
  thumb?: string,
): string {
  return pb.files.getURL(record, filename, thumb ? { token, thumb } : { token });
}
