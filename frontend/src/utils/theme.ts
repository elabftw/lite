export type Theme = 'light' | 'dark' | 'midnight';

export function normalizeTheme(value: string): Theme {
  return value === 'dark' || value === 'midnight' ? value : 'light';
}

export function applyTheme(theme: Theme): void {
  document.documentElement.dataset.theme = theme;
}
