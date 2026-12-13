import { clearFileToken, pb } from '../pb';
import type { UserRecord } from '../types';

function readAuthUser(): UserRecord | null {
  if (!pb.authStore.isValid || !pb.authStore.record) {
    return null;
  }
  const r = pb.authStore.record;
  return {
    id: r.id,
    email: String(r.email ?? ''),
    display_name: String(r.display_name ?? ''),
  };
}

class AuthState {
  user = $state<UserRecord | null>(readAuthUser());

  constructor() {
    pb.authStore.onChange(() => {
      this.user = readAuthUser();
      if (!this.user) {
        clearFileToken();
      }
    });
  }

  get isAuthenticated(): boolean {
    return this.user !== null;
  }

  async login(email: string, password: string): Promise<void> {
    await pb.collection('users').authWithPassword(email.trim(), password);
  }

  async register(email: string, password: string, displayName: string): Promise<void> {
    const trimmedEmail = email.trim();
    await pb.collection('users').create({
      email: trimmedEmail,
      password,
      passwordConfirm: password,
      display_name: displayName.trim(),
    });
    await pb.collection('users').authWithPassword(trimmedEmail, password);
  }

  logout(): void {
    pb.authStore.clear();
    clearFileToken();
  }
}

export const auth = new AuthState();
