import { useSyncExternalStore } from 'react';

const systemTheme = '(prefers-color-scheme: dark)';
const storageKey = 'signal-theme';

function subscribe(onChange: () => void) {
    const system = window.matchMedia(systemTheme);
    const observer = new MutationObserver(onChange);
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
    system.addEventListener('change', onChange);
    return () => {
        observer.disconnect();
        system.removeEventListener('change', onChange);
    };
}

function isDark() {
    const theme = document.documentElement.dataset.theme;
    return theme ? theme === 'dark' : window.matchMedia(systemTheme).matches;
}

function setDarkMode(dark: boolean) {
    const root = document.documentElement;
    const theme = dark === window.matchMedia(systemTheme).matches ? undefined : dark ? 'dark' : 'light';

    if (theme) root.dataset.theme = theme;
    else delete root.dataset.theme;

    try {
        if (theme) localStorage.setItem(storageKey, theme);
        else localStorage.removeItem(storageKey);
    } catch {
        // Keep the selected theme for this page when browser storage is blocked.
    }
}

export function useDarkMode() {
    const dark = useSyncExternalStore(subscribe, isDark, () => false);
    return { dark, setDarkMode };
}
