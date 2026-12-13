<script lang="ts">
  import { auth } from '../state/auth.svelte';

  let { pendingInviteCode = '' }: { pendingInviteCode?: string } = $props();

  let mode = $state<'login' | 'register'>('login');
  let displayName = $state('');
  let email = $state('');
  let password = $state('');
  let submitting = $state(false);
  let errorMessage = $state('');

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault();
    errorMessage = '';
    submitting = true;

    try {
      if (mode === 'login') {
        await auth.login(email, password);
      } else {
        await auth.register(email, password, displayName);
      }
    } catch (err) {
      errorMessage = err instanceof Error ? err.message : 'Authentication failed.';
    } finally {
      submitting = false;
    }
  }
</script>

<main class="mx-auto flex min-h-screen max-w-md flex-col justify-center px-6 py-12">
  <div class="rounded-2xl border border-stone-200 bg-white p-8 shadow-sm">
    <h1 class="text-2xl font-semibold tracking-tight text-stone-900">FamilyTree</h1>
    <p class="mt-1 text-sm text-stone-600">
      {#if pendingInviteCode}
        Sign in or create an account to join your family tree.
      {:else if mode === 'login'}
        Sign in to explore your family trees and portrait album.
      {:else}
        Create an account to start or join a family tree.
      {/if}
    </p>

    <div class="mt-6 grid grid-cols-2 rounded-lg bg-stone-100 p-1 text-sm font-medium">
      <button
        type="button"
        class="rounded-md py-1.5 transition {mode === 'login'
          ? 'bg-white text-stone-900 shadow-xs'
          : 'text-stone-600 hover:text-stone-900'}"
        onclick={() => {
          mode = 'login';
          errorMessage = '';
        }}
      >
        Sign in
      </button>
      <button
        type="button"
        class="rounded-md py-1.5 transition {mode === 'register'
          ? 'bg-white text-stone-900 shadow-xs'
          : 'text-stone-600 hover:text-stone-900'}"
        onclick={() => {
          mode = 'register';
          errorMessage = '';
        }}
      >
        Create account
      </button>
    </div>

    <form class="mt-6 space-y-4" onsubmit={handleSubmit}>
      {#if mode === 'register'}
        <div>
          <label for="auth-name" class="block text-sm font-medium text-stone-700">Name</label>
          <input
            id="auth-name"
            type="text"
            required
            autocomplete="name"
            bind:value={displayName}
            placeholder="e.g. Maya Patel"
            class="mt-1 block w-full rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
          />
        </div>
      {/if}

      <div>
        <label for="auth-email" class="block text-sm font-medium text-stone-700">Email</label>
        <input
          id="auth-email"
          type="email"
          required
          autocomplete="email"
          bind:value={email}
          placeholder="you@example.com"
          class="mt-1 block w-full rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
        />
      </div>

      <div>
        <label for="auth-password" class="block text-sm font-medium text-stone-700">Password</label>
        <input
          id="auth-password"
          type="password"
          required
          minlength={8}
          autocomplete={mode === 'login' ? 'current-password' : 'new-password'}
          bind:value={password}
          class="mt-1 block w-full rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-emerald-600 focus:outline-none focus:ring-2 focus:ring-emerald-600/20"
        />
      </div>

      {#if errorMessage}
        <p role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">
          {errorMessage}
        </p>
      {/if}

      <button
        type="submit"
        disabled={submitting}
        class="w-full rounded-lg bg-emerald-700 px-4 py-2.5 text-sm font-medium text-white transition hover:bg-emerald-800 disabled:opacity-50"
      >
        {#if submitting}
          Please wait...
        {:else if mode === 'login'}
          Sign in
        {:else}
          Create account
        {/if}
      </button>
    </form>
  </div>
</main>
