import { Head, useForm } from '@inertiajs/react';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Input from '@/components/ui/Input';
import PageHeader from '@/components/ui/PageHeader';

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
            className="mt-3 flex gap-2"
            onSubmit={(event) => {
                event.preventDefault();
                form.post(`/platform/${tenant.id}/members`, { preserveScroll: true });
            }}
        >
            <Input
                type="email"
                placeholder="email"
                value={form.data.email}
                onChange={(event) => form.setData('email', event.target.value)}
            />
            <Button type="submit" variant="secondary" disabled={!form.data.email} loading={form.processing}>
                Tambah member
            </Button>
        </form>
    );
}

export default function Tenants({ tenants }: Props) {
    return (
        <>
            <Head title="Platform — Tenants" />
            <PageHeader title="Tenants" description={`${tenants.length} tenant`} />

            <div className="mt-6 grid gap-4 lg:grid-cols-2">
                {tenants.map((tenant) => (
                    <Card key={tenant.id} title={tenant.name}>
                        <MemberForm tenant={tenant} />
                    </Card>
                ))}
            </div>
        </>
    );
}