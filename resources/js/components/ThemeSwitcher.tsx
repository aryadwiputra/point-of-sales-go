import { useState } from 'react';
import { applyTheme, currentTheme } from '../theme';

// ThemeSwitcher toggles light/dark mode (persisted in localStorage).
export default function ThemeSwitcher() {
    const [dark, setDark] = useState(() => currentTheme() === 'dark');

    const toggle = () => {
        const next = dark ? 'light' : 'dark';
        applyTheme(next);
        setDark(next === 'dark');
    };

    return (
        <button
            type="button"
            onClick={toggle}
            className="rounded border px-2 py-1 text-xs"
            title={dark ? 'Mode terang' : 'Mode gelap'}
        >
            {dark ? '☀' : '☾'}
        </button>
    );
}
