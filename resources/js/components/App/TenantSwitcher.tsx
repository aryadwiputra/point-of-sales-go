import { router } from '@inertiajs/react';
import { Menu, Transition } from '@headlessui/react';
import { IconBuildingStore, IconChevronDown } from '@tabler/icons-react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/components/ui/cn';

interface Tenant {
    id: number;
    name: string;
}

interface Membership {
    tenant_id: number;
    is_default: boolean;
    tenant?: Tenant;
}

interface Props {
    tenant: Tenant;
    memberships: Membership[];
}

// TenantSwitcher switches the active tenant for users who belong to more than
// one; hidden when the user has only a single tenant.
export default function TenantSwitcher({ tenant, memberships }: Props) {
    const { t } = useTranslation();
    const others = memberships.filter((m) => m.tenant_id !== tenant.id && m.tenant);

    if (others.length === 0) {
        return (
            <div className="hidden items-center gap-2 md:flex">
                <IconBuildingStore size={18} strokeWidth={1.5} className="text-slate-400" />
                <span className="max-w-40 truncate text-sm font-semibold text-slate-700 dark:text-slate-200">
                    {tenant.name}
                </span>
            </div>
        );
    }

    return (
        <Menu as="div" className="relative">
            <Menu.Button className="flex items-center gap-2 rounded-lg border border-slate-200 px-3 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800">
                <IconBuildingStore size={16} strokeWidth={1.5} />
                <span className="max-w-40 truncate">{tenant.name}</span>
                <IconChevronDown size={14} strokeWidth={1.5} />
            </Menu.Button>
            <Transition
                enter="transition duration-100 ease-out"
                enterFrom="transform scale-95 opacity-0"
                enterTo="transform scale-100 opacity-100"
                leave="transition duration-75 ease-out"
                leaveFrom="transform scale-100 opacity-100"
                leaveTo="transform scale-95 opacity-0"
            >
                <Menu.Items className="absolute right-0 z-50 mt-2 w-52 rounded-lg border border-slate-200 bg-white py-1 shadow-lg dark:border-slate-800 dark:bg-slate-900">
                    <p className="px-3 py-1.5 text-[10px] font-bold uppercase tracking-wider text-slate-400">
                        {t('dashboard.switch_tenant')}
                    </p>
                    {others.map((m) => (
                        <Menu.Item key={m.tenant_id}>
                            {({ focus }) => (
                                <button
                                    type="button"
                                    onClick={() => router.get(`/switch-tenant/${m.tenant_id}`)}
                                    className={cn(
                                        'block w-full px-3 py-2 text-left text-sm',
                                        focus ? 'bg-slate-100 dark:bg-slate-800' : '',
                                        'text-slate-700 dark:text-slate-200',
                                    )}
                                >
                                    {m.tenant?.name}
                                </button>
                            )}
                        </Menu.Item>
                    ))}
                </Menu.Items>
            </Transition>
        </Menu>
    );
}