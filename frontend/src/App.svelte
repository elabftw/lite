<!--
This file is part of eLabFTW Desktop.

@author Nicolas CARPi / Deltablot
@author Moustapha Camara / Deltablot
@copyright 2026 Deltablot
@see https://www.elabftw.net Official website
SPDX-License-Identifier: GPL-3.0-or-later
-->

<script>
  import { onMount } from 'svelte';
  import { installMobileKeyboard } from './utils/mobileKeyboard';
  import ProfileSelector from './components/ProfileSelector/ProfileSelector.svelte';
  import MainApp from './components/MainApp.svelte';
  import Alert from './components/Alert.svelte';

  let appState = $state('select-profile');
  let activeProfile = $state(null);
  let activeProfileName = $state(null);

  onMount(installMobileKeyboard);
</script>

<main>
  <Alert />
  {#if appState === 'select-profile'}
    <ProfileSelector
      onUnlocked={(uuid, name) => {
        activeProfile = uuid;
        activeProfileName = name;
        appState = 'unlocked';
      }}
    />
  {:else if appState === 'unlocked'}
    <MainApp
      profileUuid={activeProfile}
      profileName={activeProfileName}
      onLogout={() => {
        activeProfile = null;
        appState = 'select-profile';
      }}
    />
  {/if}
</main>
