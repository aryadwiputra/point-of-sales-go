import { Menu, Transition } from '@headlessui/react';
import { router, usePage } from '@inertiajs/react';
import { IconLogout } from '@tabler/icons-react';
import { useTranslation } from 'react-i18next';

interface AuthUser {
    name?: string;
    email?: string;
    role?: string;
}

interface Props {
    user: AuthUser;
}

// AuthDropdown shows the signed-in user with a logout action, mirroring the
// Dikasir auth dropdown (avatar initial + menu).
export default function AuthDropdown({ user }: Props) {
    const { t } = useTranslation();

    const logout = (e: React.MouseEvent) => {
        e.preventDefault();
        router.post('/logout');
    };

    const initial = user.name?.charAt(0)?.toUpperCase() ?? user.email?.charAt(0)?.toUpperCase() ?? '?';

    return (
        <Menu as="div" className="relative z-10">
            <Menu.Button className="flex items-center rounded-full">
                <div className="flex h-10 w-10 items-center justify-center rounded-full bg-primary-100 font-semibold text-primary-700 dark:bg-primary-900/50 dark:text-primary-300">
                    {initial}
                </div>
            </Menu.Button>
            <Transition
                enter="transition duration-100 ease-out"
                enterFrom="transform scale-95 opacity-0"
                enterTo="transform scale-100 opacity-100"
                leave="transition duration-75 ease-out"
                leaveFrom="transform scale-100 opacity-100"
                leaveTo="transform scale-95 opacity-0"
            >
                <Menu.Items className="absolute right-0 z-[100] mt-2 w-48 rounded-lg border border-slate-200 bg-white py-2 dark:border-slate-900 dark:bg-slate-950">
                    <div className="px-3 pb-2 text-xs text-slate-400">{user.email}</div>
                    <Menu.Item>
                        {({ focus }) => (
                            <button
                                type="button"
                                onClick={logout}
                                className={`flex w-full items-center gap-2 px-3 py-1.5 text-sm text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-200 ${
                                    focus ? 'bg-slate-100 dark:bg-slate-800' : ''
                                }`}
                            >
                                <IconLogout strokeWidth="1.5" size="20" />
                                {t('common.logout')}
                            </button>
                        )}
                    </Menu.Item>
                </Menu.Items>
            </Transition>
        </Menu>
    );
}