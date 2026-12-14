import { Head, Link } from '@inertiajs/react';
import { useTranslation } from 'react-i18next';
import LocaleSwitcher from '../components/LocaleSwitcher';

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
    user: { name: string; email: string };
    memberships: Membership[];
}

export default function Dashboard({ tenant, user, memberships }: Props) {
    const { t } = useTranslation();
    const others = memberships.filter((m) => m.tenant_id !== tenant.id && m.tenant);

    return (
        <>
            <Head title={t('dashboard.title')} />
            <div className="p-6">
                <div className="flex items-center justify-between">
                    <h1 className="text-xl font-medium">{t('dashboard.title')}</h1>
                    <LocaleSwitcher />
                </div>
                <p className="mt-2 text-sm text-zinc-500">
                    {tenant.name} · {user.name}
                </p>

                {others.length > 0 && (
                    <div className="mt-6">
                        <h2 className="text-sm font-medium">{t('dashboard.switch_tenant')}</h2>
                        <ul className="mt-2 space-y-1">
                            {others.map((m) => (
                                <li key={m.tenant_id}>
                                    <Link
                                        href={`/switch-tenant/${m.tenant_id}`}
                                        className="text-sm text-zinc-700 underline hover:text-zinc-900"
                                    >
                                        {m.tenant!.name}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </div>
                )}
            </div>
        </>
    );
}
