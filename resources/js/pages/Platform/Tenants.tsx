import { Head, useForm } from '@inertiajs/react';

interface Tenant {
    id: number;
    name: string;
}

interface Props {
    tenants: Tenant[];
}

function MemberForm({ tenant }: { tenant: Tenant }) {
    const form = useForm({ email: '', role: 'member' });

    return (
        <form
            className="mt-1 flex gap-2"
            onSubmit={(event) => {
                event.preventDefault();
                form.post(`/platform/${tenant.id}/members`, { preserveScroll: true });
            }}
        >
            <input
                type="email"
                placeholder="email"
                className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                value={form.data.email}
                onChange={(event) => form.setData('email', event.target.value)}
            />
            <button
                type="submit"
                disabled={form.processing || !form.data.email}
                className="rounded border dark:border-zinc-700 px-2 py-1 text-sm disabled:opacity-50"
            >
                Tambah member
            </button>
        </form>
    );
}

export default function Tenants({ tenants }: Props) {
    return (
        <>
            <Head title="Platform — Tenants" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Tenants</h1>
                <ul className="mt-4 space-y-4">
                    {tenants.map((tenant) => (
                        <li key={tenant.id} className="text-sm">
                            <span className="font-medium">{tenant.name}</span>
                            <MemberForm tenant={tenant} />
                        </li>
                    ))}
                </ul>
            </div>
        </>
    );
}
