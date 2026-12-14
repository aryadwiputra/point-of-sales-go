import { Head, Link } from '@inertiajs/react';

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
    const others = memberships.filter((m) => m.tenant_id !== tenant.id && m.tenant);

    return (
        <>
            <Head title="Dashboard" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Dashboard</h1>
                <p className="mt-2 text-sm text-zinc-500">
                    {tenant.name} · {user.name}
                </p>

                {others.length > 0 && (
                    <div className="mt-6">
                        <h2 className="text-sm font-medium">Ganti tenant</h2>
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
