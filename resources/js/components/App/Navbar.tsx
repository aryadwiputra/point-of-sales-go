import { usePage } from '@inertiajs/react';
import { IconMenu2 } from '@tabler/icons-react';
import { useTranslation } from 'react-i18next';
import AuthDropdown from '@/components/App/AuthDropdown';
import LocaleSwitcher from '@/components/LocaleSwitcher';
import TenantSwitcher from '@/components/App/TenantSwitcher';
import ThemeSwitcher from '@/components/ThemeSwitcher';
import { IconButton } from '@/components/ui/Button';
import { currentTheme } from '@/theme';

interface AuthUser {
    id: number;
    name?: string;
    email?: string;
    role?: string;
}

interface Tenant {
    id: number;
    name: string;
}

interface Membership {
    tenant_id: number;
    is_default: boolean;
    tenant?: Tenant;
}

interface PageProps {
    tenant?: Tenant;
    memberships?: Membership[];
    auth?: { user?: AuthUser };
}

// Navbar is the top chrome: tenant switcher, locale/theme toggles and the
// auth dropdown. Mirrors the Dikasir Navbar minus the tour/notification.
export default function Navbar({ toggleSidebar }: { toggleSidebar: () => void }) {
    const { t } = useTranslation();
    const { tenant, memberships, auth } = usePage().props as unknown as PageProps;
    const user = auth?.user;

    return (
        <header className="sticky top-0 z-30 flex h-16 items-center justify-between border-b border-slate-200 bg-white px-4 transition-colors duration-200 dark:border-slate-800 dark:bg-slate-900 md:px-6">
            <div className="flex items-center gap-4">
                <IconButton
                    type="button"
                    variant="ghost"
                    label={t('common.toggle_sidebar', 'Toggle sidebar')}
                    onClick={toggleSidebar}
                >
                    <IconMenu2 size={20} strokeWidth={1.5} />
                </IconButton>
                <div className="hidden items-center md:flex">
                    <div className="mr-4 h-6 w-px bg-slate-200 dark:bg-slate-700" />
                    <span className="text-base font-semibold text-slate-800 dark:text-slate-200">
                        {tenant?.name ?? 'Dikasir Go'}
                    </span>
                </div>
            </div>

            <div className="flex items-center gap-2">
                {tenant && memberships && <TenantSwitcher tenant={tenant} memberships={memberships} />}
                <LocaleSwitcher />
                <ThemeSwitcher />
                {user && <AuthDropdown user={user} />}
            </div>
        </header>
    );
}