import { Head } from '@inertiajs/react';

interface Tenant {
    id: number;
    name: string;
}

interface Props {
    tenants: Tenant[];
}

export default function Tenants({ tenants }: Props) {
    return (
        <>
            <Head title="Platform — Tenants" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Tenants</h1>
                <ul className="mt-4 space-y-2">
                    {tenants.map((tenant) => (
                        <li key={tenant.id} className="text-sm">
                            {tenant.name}
                        </li>
                    ))}
                </ul>
            </div>
        </>
    );
}
