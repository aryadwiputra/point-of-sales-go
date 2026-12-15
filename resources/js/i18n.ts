import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';
import id from './locales/id.json';
import en from './locales/en.json';

const LOCALE_KEY = 'pos.locale';

export const defaultLocale = 'id';

export function currentLocale(): string {
    return typeof localStorage === 'undefined' ? defaultLocale : localStorage.getItem(LOCALE_KEY) ?? defaultLocale;
}

export function setLocale(locale: string) {
    localStorage.setItem(LOCALE_KEY, locale);
    i18n.changeLanguage(locale);
}

i18n.use(initReactI18next).init({
    resources: {
        id: { translation: id },
        en: { translation: en },
    },
    lng: currentLocale(),
    fallbackLng: defaultLocale,
    interpolation: { escapeValue: false },
});

export default i18n;
