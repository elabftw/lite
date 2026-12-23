<!--
This file is part of eLabFTW Desktop.

@author Nicolas CARPi / Deltablot
@author Moustapha Camara / Deltablot
@copyright 2026 Deltablot
@see https://www.elabftw.net Official website
SPDX-License-Identifier: GPL-3.0-or-later
-->

<script lang='ts'>
  import { onMount } from 'svelte';
  import {
    GetProfileIndex,
    AddProfile,
    UnlockProfile,
    DeleteProfile
  } from '../../../bindings/elabftw-lite/app';
  import type * as main from '../../../bindings/elabftw-lite/models';
  import { showAlert } from '../stores/alert.svelte';
  import { openPrivacyPolicy } from '../../utils/helpers';
  import logo from '../../assets/images/elabftw-logo-white-800px.png';
  import ProfileSelectorList from './ProfileSelectorList.svelte';
  import ProfileSelectorCreateForm from './ProfileSelectorCreateForm.svelte';

  type Props = {
    onUnlocked?: (profileUuid: string, profileName: string) => void | Promise<void>;
  };

  const lastProfileKey = 'elabftw-lite.last-profile';
  let view = $state<'signin' | 'create' | 'manage'>('signin');
  let profiles = $state<main.ProfileEntry[]>([]);
  let activeProfile = $state<string | null>(null);
  let loading = $state(true);
  let loadFailed = $state(false);
  let busy = $state(false);
  let {onUnlocked}: Props = $props();

  // This preference is optional. Never persist passphrases or encryption keys.
  function readLastProfile(): string | null {
    try {
      return localStorage.getItem(lastProfileKey);
    } catch {
      return null;
    }
  }

  function rememberProfile(uuid: string | null): void {
    try {
      if (uuid === null) localStorage.removeItem(lastProfileKey);
      else localStorage.setItem(lastProfileKey, uuid);
    } catch {
      // Sign-in must still work if webview storage is unavailable.
    }
  }

  function selectAvailableProfile(preferred: string | null): void {
    activeProfile = profiles.find((profile) => profile.uuid === preferred)?.uuid ?? profiles[0]?.uuid ?? null;
  }

  async function refreshIndex(): Promise<void> {
    loading = true;
    loadFailed = false;
    showAlert(null);

    try {
      const index = await GetProfileIndex();
      profiles = index?.profiles ?? [];
      const lastProfile = readLastProfile();
      if (lastProfile && !profiles.some((profile) => profile.uuid === lastProfile)) {
        rememberProfile(null);
      }
      selectAvailableProfile(lastProfile);
      view = profiles.length > 0 ? 'signin' : 'create';
    } catch (e: unknown) {
      loadFailed = true;
      showAlert({type: 'error', message: String(e)});
    } finally {
      loading = false;
    }
  }

  function changeView(next: 'signin' | 'create' | 'manage'): void {
    if (busy) return;
    showAlert(null);
    view = next;
  }

  function selectProfile(uuid: string): void {
    if (busy) return;
    activeProfile = uuid;
    showAlert(null);
  }

  async function confirmAddProfile(name: string, passphrase: string): Promise<void> {
    if (busy) return;
    name = name.trim();

    if (!name) {
      showAlert({type: 'error', message: 'Please enter a profile name.'});
      return;
    }
    if (!passphrase.trim()) {
      showAlert({type: 'error', message: 'Please enter a passphrase.'});
      return;
    }

    busy = true;
    showAlert(null);
    try {
      const previousIds = new Set(profiles.map((profile) => profile.uuid));
      const index = await AddProfile(name, passphrase);
      profiles = index?.profiles ?? [];
      // Select the newly created profile, even if its name is not unique.
      const created = profiles.find((profile) => !previousIds.has(profile.uuid));
      selectAvailableProfile(created?.uuid ?? activeProfile);
      view = profiles.length > 0 ? 'signin' : 'create';
    } catch (e: unknown) {
      showAlert({type: 'error', message: String(e)});
    } finally {
      busy = false;
    }
  }

  async function deleteSelectedProfile(passphrase: string): Promise<void> {
    const profile = profiles.find((entry) => entry.uuid === activeProfile);
    if (busy || !profile) return;
    if (!passphrase.trim()) {
      showAlert({type: 'error', message: 'Please enter the profile passphrase before deleting.'});
      return;
    }

    if (!confirm(`Delete "${profile.display_name}" and all its local entries? This cannot be undone.`)) return;

    busy = true;
    showAlert(null);
    try {
      const index = await DeleteProfile(profile.uuid, passphrase);
      profiles = index?.profiles ?? [];
      if (readLastProfile() === profile.uuid) rememberProfile(null);
      selectAvailableProfile(readLastProfile());
      view = profiles.length > 0 ? 'manage' : 'create';
    } catch (e: unknown) {
      console.error('Delete failed:', e);
      showAlert({type: 'error', message: String(e)});
    } finally {
      busy = false;
    }
  }

  async function unlock(passphrase: string): Promise<void> {
    const profile = profiles.find((entry) => entry.uuid === activeProfile);
    if (busy || !profile) return;
    if (!passphrase.trim()) {
      showAlert({type: 'error', message: 'Please enter your passphrase.'});
      return;
    }

    busy = true;
    showAlert(null);
    try {
      await UnlockProfile(profile.uuid, passphrase);
      rememberProfile(profile.uuid);
      await onUnlocked?.(profile.uuid, profile.display_name);
    } catch (e: unknown) {
      showAlert({type: 'error', message: String(e)});
    } finally {
      busy = false;
    }
  }

  onMount(() => {
    void refreshIndex();
  });
</script>

<div class='auth-shell'>
  <div class='auth-brand'>
    <img alt='eLabFTW' src={logo} />
    <span>lite</span>
  </div>

  {#if loading}
    <p class='auth-status' role='status'>Loading profiles…</p>
  {:else if loadFailed}
    <section class='auth-card'>
      <h1>Unable to load profiles</h1>
      <button class='btn btn-primary' type='button' onclick={refreshIndex}>Try again</button>
    </section>
  {:else if view === 'create'}
    <ProfileSelectorCreateForm
      firstProfile={profiles.length === 0}
      {busy}
      closeAddProfile={() => changeView('signin')}
      {confirmAddProfile}
    />
  {:else}
    <ProfileSelectorList
      {profiles}
      {activeProfile}
      {busy}
      managing={view === 'manage'}
      openAddProfile={() => changeView('create')}
      openManageProfiles={() => changeView('manage')}
      closeManageProfiles={() => changeView('signin')}
      {selectProfile}
      {unlock}
      {deleteSelectedProfile}
    />
  {/if}
  <button type='button' class='auth-link' onclick={openPrivacyPolicy}>Privacy Policy</button>
</div>
