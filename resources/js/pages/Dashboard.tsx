import { Head, Link } from '@inertiajs/react';
import { useTranslation } from 'react-i18next';
import { IconBuildingStore, IconUsersGroup } from '@tabler/icons-react';
import Badge from '@/components/ui/Badge';
import Card from '@/components/ui/Card';
import PageHeader from '@/components/ui/PageHeader';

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
            <PageHeader title={t('dashboard.title')} />

            <div className="mt-6 max-w-lg space-y-6">
                <Card title="Tenant aktif" icon={<IconBuildingStore size={18} />}>
                    <div className="flex items-center gap-2 text-sm text-slate-700 dark:text-slate-300">
                        <Badge tone="primary">{tenant.name}</Badge>
                        <span className="text-slate-400 dark:text-slate-500">·</span>
                        <span>{user.name}</span>
                    </div>
                </Card>

                {others.length > 0 && (
                    <Card title={t('dashboard.switch_tenant')} icon={<IconUsersGroup size={18} />}>
                        <ul className="space-y-1.5">
                            {others.map((m) => (
                                <li key={m.tenant_id}>
                                    <Link
                                        href={`/switch-tenant/${m.tenant_id}`}
                                        className="text-sm font-medium text-primary-600 hover:text-primary-700 hover:underline dark:text-primary-400 dark:hover:text-primary-300"
                                    >
                                        {m.tenant!.name}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </Card>
                )}
            </div>
        </>
    );
}