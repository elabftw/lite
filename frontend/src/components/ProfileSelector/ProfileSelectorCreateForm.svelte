<!--
This file is part of eLabFTW Desktop.

@author Nicolas CARPi / Deltablot
@author Moustapha Camara / Deltablot
@copyright 2026 Deltablot
@see https://www.elabftw.net Official website
SPDX-License-Identifier: GPL-3.0-or-later
-->

<script lang='ts'>
  import { preventDefaultSubmit } from '../../utils/helpers';
  import PasswordInput from '../PasswordInput.svelte';

  type Props = {
    firstProfile: boolean;
    busy: boolean;
    closeAddProfile: () => void;
    confirmAddProfile: (name: string, passphrase: string) => void | Promise<void>;
  };

  let {firstProfile, busy, closeAddProfile, confirmAddProfile}: Props = $props();
  let name = $state('');
  let passphrase = $state('');
  let confirmation = $state('');
  let attempted = $state(false);
  const mismatch = $derived(attempted && passphrase !== confirmation);

  const handleSubmit = preventDefaultSubmit(() => {
    attempted = true;
    if (passphrase !== confirmation) return;
    return confirmAddProfile(name, passphrase);
  });
</script>

<section class='auth-card' aria-labelledby='auth-create-title'>
  <header class='auth-heading'>
    <h1 id='auth-create-title'>{firstProfile ? 'Get started' : 'Create a profile'}</h1>
    {#if firstProfile}<p>Create your first local profile.</p>{/if}
  </header>

  <form class='auth-form' onsubmit={handleSubmit}>
    <fieldset class='auth-fields' disabled={busy}>
      <div class='auth-field'>
        <label for='profileName'>Profile name</label>
        <input required placeholder='Enter your name' class='input' id='profileName' bind:value={name} />
      </div>
      <div class='auth-field'>
        <label for='profilePassphrase'>Passphrase</label>
        <PasswordInput id='profilePassphrase' bind:value={passphrase} required placeholder='Choose a passphrase' />
      </div>
      <div class='auth-field'>
        <label for='confirmPassphrase'>Confirm passphrase</label>
        <PasswordInput id='confirmPassphrase' bind:value={confirmation} required placeholder='Repeat your passphrase' />
        {#if mismatch}<p class='auth-error' role='alert'>Passphrases do not match.</p>{/if}
      </div>
      <button type='submit' class='btn btn-primary'>{busy ? 'Creating…' : 'Create profile'}</button>
    </fieldset>
  </form>

  {#if !firstProfile}
    <footer class='auth-footer'>
      <span>Already have a profile?</span>
      <button class='auth-link' type='button' disabled={busy} onclick={closeAddProfile}>Sign in</button>
    </footer>
  {/if}
</section>
