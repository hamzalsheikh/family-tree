import PocketBase, { type RecordModel } from 'pocketbase';

// Uses relative URL in dev (proxied by Vite to :8090) and in prod when served from PocketBase.
export const pb = new PocketBase('/');

let cachedFileToken: string | null = null;

export async function getFileToken(forceRefresh = false): Promise<string> {
  if (!forceRefresh && cachedFileToken) {
    return cachedFileToken;
  }
  cachedFileToken = await pb.files.getToken();
  return cachedFileToken;
}

export function clearFileToken(): void {
  cachedFileToken = null;
}

export function buildPortraitUrl(
  record: Pick<RecordModel, 'id' | 'collectionId' | 'collectionName'>,
  filename: string,
  token: string,
  thumb?: string,
): string {
  return pb.files.getURL(record, filename, thumb ? { token, thumb } : { token });
}
