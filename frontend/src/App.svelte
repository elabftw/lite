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
  import { GetPreferredTheme } from '../bindings/elabftw-lite/app';
  import { applyTheme, normalizeTheme } from './utils/theme';
  import { installMobileKeyboard } from './utils/mobileKeyboard';
  import ProfileSelector from './components/ProfileSelector/ProfileSelector.svelte';
  import MainApp from './components/MainApp.svelte';
  import Alert from './components/Alert.svelte';

  let appState = $state('select-profile');
  let activeProfile = $state(null);
  let activeProfileName = $state(null);
  let preferredTheme = $state('light');

  onMount(installMobileKeyboard);
</script>

<main>
  <Alert />
  {#if appState === 'select-profile'}
    <ProfileSelector
      onUnlocked={async (uuid, name) => {
        activeProfile = uuid;
        activeProfileName = name;
        try {
          preferredTheme = normalizeTheme(await GetPreferredTheme(uuid));
        } catch (error) {
          console.error('Could not load preferred theme:', error);
          preferredTheme = 'light';
        }
        applyTheme(preferredTheme);
        appState = 'unlocked';
      }}
    />
  {:else if appState === 'unlocked'}
    <MainApp
      profileUuid={activeProfile}
      profileName={activeProfileName}
      {preferredTheme}
      onThemeChanged={(uuid, theme) => {
        if (uuid !== activeProfile || appState !== 'unlocked') return;
        preferredTheme = theme;
        applyTheme(theme);
      }}
      onLogout={() => {
        activeProfile = null;
        preferredTheme = 'light';
        applyTheme('light');
        appState = 'select-profile';
      }}
    />
  {/if}
</main>
