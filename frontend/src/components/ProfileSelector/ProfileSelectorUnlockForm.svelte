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
    busy: boolean;
    managing: boolean;
    submit: (passphrase: string) => void | Promise<void>;
  };

  let {busy, managing, submit}: Props = $props();
  let passphrase = $state('');

  const handleSubmit = preventDefaultSubmit(() => submit(passphrase));
  // Do not automatically open the software keyboard on touch devices.
  const focusOnMount = typeof window !== 'undefined' && window.matchMedia('(pointer: fine)').matches;
</script>

<form class='auth-form' onsubmit={handleSubmit}>
  <fieldset class='auth-fields' disabled={busy}>
    <div class='auth-field'>
      <label for='unlockPassphrase'>Passphrase</label>
      <PasswordInput
        autofocus={!managing && focusOnMount}
        id='unlockPassphrase'
        bind:value={passphrase}
        required
        placeholder='Enter your passphrase'
      />
    </div>
    <button class={managing ? 'btn btn-danger' : 'btn btn-primary'} type='submit'>
      {managing ? (busy ? 'Deleting…' : 'Delete profile') : (busy ? 'Signing in…' : 'Sign in')}
    </button>
  </fieldset>
</form>
