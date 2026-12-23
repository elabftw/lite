export const themes = [
  {value: 'light', label: 'Light'},
  {value: 'dark', label: 'Dark'},
  {value: 'midnight', label: 'Midnight'},
] as const;

export type Theme = typeof themes[number]['value'];
