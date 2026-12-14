const THEME_KEY = 'pos.theme';

export type Theme = 'light' | 'dark';

// currentTheme reads the persisted theme; dark is the stored preference.
export function currentTheme(): Theme {
    return localStorage.getItem(THEME_KEY) === 'dark' ? 'dark' : 'light';
}

// applyTheme toggles the html class that Tailwind's dark: variant keys on.
export function applyTheme(theme: Theme) {
    document.documentElement.classList.toggle('dark', theme === 'dark');
    localStorage.setItem(THEME_KEY, theme);
}

// Boot applies the stored theme before the first paint (module import).
applyTheme(currentTheme());
