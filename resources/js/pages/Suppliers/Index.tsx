import { Head, useForm } from '@inertiajs/react';
import { IconTruckDelivery } from '@tabler/icons-react';
import Card from '@/components/ui/Card';
import Field from '@/components/ui/Field';
import Input from '@/components/ui/Input';
import Button from '@/components/ui/Button';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Supplier {
    id: number;
    name: string;
    phone: string | null;
    email: string | null;
}

interface Props {
    suppliers: Supplier[];
}

export default function Index({ suppliers }: Props) {
    const form = useForm({ name: '', phone: '', email: '' });

    return (
        <>
            <Head title="Supplier" />
            <PageHeader title="Supplier" description="Daftar supplier tenant ini." />

            <div className="mt-6 space-y-6">
                <Card title="Tambah supplier">
                    <form
                        className="flex flex-wrap items-end gap-3"
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.post('/suppliers', { preserveScroll: true, onSuccess: () => form.reset() });
                        }}
                    >
                        <Field label="Nama supplier">
                            <Input value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} placeholder="Nama supplier" />
                        </Field>
                        <Field label="Telepon">
                            <Input value={form.data.phone} onChange={(e) => form.setData('phone', e.target.value)} placeholder="Telepon" className="w-36" />
                        </Field>
                        <Field label="Email">
                            <Input value={form.data.email} onChange={(e) => form.setData('email', e.target.value)} placeholder="Email" className="w-48" />
                        </Field>
                        <Button type="submit" loading={form.processing}>
                            Tambah
                        </Button>
                    </form>
                </Card>

                <Table.Card icon={<IconTruckDelivery size={18} />} title="Supplier" description={`${suppliers.length} supplier`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Nama</Table.Th>
                                <Table.Th>Telepon</Table.Th>
                                <Table.Th>Email</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {suppliers.length === 0 ? (
                                <Table.Empty colSpan={3} message="Belum ada supplier." />
                            ) : (
                                suppliers.map((supplier) => (
                                    <Table.Tr key={supplier.id}>
                                        <Table.Td>{supplier.name}</Table.Td>
                                        <Table.Td>{supplier.phone ?? '-'}</Table.Td>
                                        <Table.Td>{supplier.email ?? '-'}</Table.Td>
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