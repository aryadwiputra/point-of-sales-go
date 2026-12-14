import { Head, useForm } from '@inertiajs/react';
import { IconUsers } from '@tabler/icons-react';
import Card from '@/components/ui/Card';
import Field from '@/components/ui/Field';
import Input from '@/components/ui/Input';
import Button from '@/components/ui/Button';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Customer {
    id: number;
    name: string;
    no_telp: string | null;
}

interface Props {
    customers: Customer[];
}

export default function Index({ customers }: Props) {
    const form = useForm({ name: '', no_telp: '' });

    return (
        <>
            <Head title="Pelanggan" />
            <PageHeader title="Pelanggan" description="Daftar pelanggan tenant ini." />

            <div className="mt-6 space-y-6">
                <Card title="Tambah pelanggan">
                    <form
                        className="flex flex-wrap items-end gap-3"
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.post('/customers', { preserveScroll: true, onSuccess: () => form.reset() });
                        }}
                    >
                        <Field label="Nama pelanggan">
                            <Input value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} placeholder="Nama pelanggan" />
                        </Field>
                        <Field label="No. telp">
                            <Input value={form.data.no_telp} onChange={(e) => form.setData('no_telp', e.target.value)} placeholder="No. telp" className="w-36" />
                        </Field>
                        <Button type="submit" loading={form.processing}>
                            Tambah
                        </Button>
                    </form>
                </Card>

                <Table.Card icon={<IconUsers size={18} />} title="Pelanggan" description={`${customers.length} pelanggan`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Nama</Table.Th>
                                <Table.Th>No. telp</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {customers.length === 0 ? (
                                <Table.Empty colSpan={2} message="Belum ada pelanggan." />
                            ) : (
                                customers.map((customer) => (
                                    <Table.Tr key={customer.id}>
                                        <Table.Td>{customer.name}</Table.Td>
                                        <Table.Td>{customer.no_telp ?? '-'}</Table.Td>
                                    </Table.Tr>
                                ))
                            )}
                        </Table.Tbody>
                    </Table>
                </Table.Card>
            </div>
        </>
    );
}