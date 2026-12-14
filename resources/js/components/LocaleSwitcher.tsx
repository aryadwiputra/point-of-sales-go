import { useTranslation } from 'react-i18next';
import { setLocale } from '../i18n';

// LocaleSwitcher toggles the UI language (ID/EN); the choice persists in
// localStorage.
export default function LocaleSwitcher() {
    const { i18n } = useTranslation();

    const toggle = () => {
        setLocale(i18n.language === 'id' ? 'en' : 'id');
    };

    return (
        <button
            type="button"
            onClick={toggle}
            className="rounded border px-2 py-1 text-xs"
            title={i18n.language === 'id' ? 'Switch to English' : 'Ganti ke Bahasa Indonesia'}
        >
            {i18n.language === 'id' ? 'EN' : 'ID'}
        </button>
    );
}
