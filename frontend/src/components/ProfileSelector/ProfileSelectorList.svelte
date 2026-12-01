<!--
This file is part of eLabFTW Desktop.

@author Nicolas CARPi / Deltablot
@author Moustapha Camara / Deltablot
@copyright 2026 Deltablot
@see https://www.elabftw.net Official website
SPDX-License-Identifier: GPL-3.0-or-later
-->

<script lang='ts'>
  import type * as main from '../../../bindings/elabftw-lite/models';
  import ProfileSelectorUnlockForm from './ProfileSelectorUnlockForm.svelte';

  type Props = {
    profiles: main.ProfileEntry[];
    activeProfile: string | null;
    busy: boolean;
    managing: boolean;
    openAddProfile: () => void;
    openManageProfiles: () => void;
    closeManageProfiles: () => void;
    selectProfile: (uuid: string) => void;
    unlock: (passphrase: string) => void | Promise<void>;
    deleteSelectedProfile: (passphrase: string) => void | Promise<void>;
  };

  let {
    profiles,
    activeProfile,
    busy,
    managing,
    openAddProfile,
    openManageProfiles,
    closeManageProfiles,
    selectProfile,
    unlock,
    deleteSelectedProfile
  }: Props = $props();

  const selected = $derived(profiles.find((profile) => profile.uuid === activeProfile));
  const initials = $derived((selected?.display_name?.trim() || selected?.uuid || '').slice(0, 2).toUpperCase());
</script>

<section class='auth-card' aria-labelledby='auth-title'>
  <header class='auth-heading'>
    <h1 id='auth-title'>{managing ? 'Manage profiles' : 'Sign in'}</h1>
    {#if !managing}<p>Welcome back</p>{/if}
  </header>

  <div class='auth-field'>
    <label for='auth-profile'>Profile</label>
    <div class='auth-profile-picker'>
      <span class='auth-avatar' aria-hidden='true'>{initials}</span>
      <select
        id='auth-profile'
        class='input'
        value={activeProfile ?? ''}
        disabled={busy}
        onchange={(event) => selectProfile(event.currentTarget.value)}
      >
        {#each profiles as profile (profile.uuid)}
          <option value={profile.uuid}>{profile.display_name?.trim() || profile.uuid}</option>
        {/each}
      </select>
    </div>
  </div>

  {#if managing}
    <p class='auth-delete-warning'>Deleting a profile permanently removes all its local entries. Enter its passphrase to continue.</p>
  {/if}

  <!-- Reset the passphrase when switching profiles or authentication modes. -->
  {#key `${activeProfile}:${managing}`}
    <ProfileSelectorUnlockForm
      {busy}
      {managing}
      submit={managing ? deleteSelectedProfile : unlock}
    />
  {/key}

  <footer class='auth-footer'>
    {#if managing}
      <button class='auth-link' type='button' disabled={busy} onclick={closeManageProfiles}>Back to sign in</button>
    {:else}
      <span>New here?</span>
      <button class='auth-link' type='button' disabled={busy} onclick={openAddProfile}>Create a profile</button>
    {/if}
  </footer>
</section>

{#if !managing}
  <button class='auth-manage' type='button' disabled={busy} onclick={openManageProfiles}>
    <svg xmlns='http://www.w3.org/2000/svg' width='17' height='17' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round' aria-hidden='true'>
      <path d='M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8zM12 2v3m0 14v3M2 12h3m14 0h3M4.9 4.9l2.1 2.1m10 10 2.1 2.1m0-14.2L17 7M7 17l-2.1 2.1' />
    </svg>
    Manage profiles
  </button>
{/if}
