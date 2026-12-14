import { Head, useForm } from '@inertiajs/react';
import { IconTicket } from '@tabler/icons-react';
import Badge from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Field from '@/components/ui/Field';
import Input from '@/components/ui/Input';
import PageHeader from '@/components/ui/PageHeader';
import Select from '@/components/ui/Select';
import Table from '@/components/ui/Table';

interface Voucher {
    id: number;
    code: string;
    name: string;
    discount_type: string;
    discount_value: number;
    is_used: boolean;
    expires_at: string | null;
}

interface Props {
    vouchers: Voucher[];
}

export default function Index({ vouchers }: Props) {
    const form = useForm({
        customer_id: 0,
        code: '',
        name: '',
        discount_type: 'fixed',
        discount_value: 0,
        minimum_order: 0,
    });

    return (
        <>
            <Head title="Voucher" />
            <PageHeader title="Voucher" description="Terbitkan dan pantau voucher diskon pelanggan." />

            <div className="mt-6 space-y-6">
                <Card title="Terbitkan voucher">
                    <form
                        className="flex flex-wrap items-end gap-3"
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.post('/vouchers', { preserveScroll: true, onSuccess: () => form.reset() });
                        }}
                    >
                        <Field label="Customer ID">
                            <Input
                                value={form.data.customer_id}
                                onChange={(e) => form.setData('customer_id', Number(e.target.value))}
                                placeholder="Customer ID"
                                className="w-32"
                            />
                        </Field>
                        <Field label="Kode">
                            <Input value={form.data.code} onChange={(e) => form.setData('code', e.target.value)} placeholder="Kode" />
                        </Field>
                        <Field label="Nama">
                            <Input value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} placeholder="Nama" />
                        </Field>
                        <Field label="Tipe diskon">
                            <Select value={form.data.discount_type} onChange={(e) => form.setData('discount_type', e.target.value)} className="w-36">
                                <option value="fixed">Nominal</option>
                                <option value="percent">Persen</option>
                            </Select>
                        </Field>
                        <Field label="Nilai">
                            <Input
                                value={form.data.discount_value}
                                onChange={(e) => form.setData('discount_value', Number(e.target.value))}
                                placeholder="Nilai"
                                className="w-28"
                            />
                        </Field>
                        <Button type="submit" loading={form.processing}>
                            Terbitkan
                        </Button>
                    </form>
                </Card>

                <Table.Card icon={<IconTicket size={18} />} title="Daftar voucher" description={`${vouchers.length} voucher`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Kode</Table.Th>
                                <Table.Th>Nama</Table.Th>
                                <Table.Th align="right">Diskon</Table.Th>
                                <Table.Th>Status</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {vouchers.length === 0 ? (
                                <Table.Empty colSpan={4} message="Belum ada voucher." />
                            ) : (
                                vouchers.map((voucher) => (
                                    <Table.Tr key={voucher.id}>
                                        <Table.Td>{voucher.code}</Table.Td>
                                        <Table.Td>{voucher.name}</Table.Td>
                                        <Table.Td align="right">
                                            {voucher.discount_type === 'percent'
                                                ? `${voucher.discount_value}%`
                                                : voucher.discount_value}
                                        </Table.Td>
                                        <Table.Td>
                                            <Badge tone={voucher.is_used ? 'slate' : 'success'}>
                                                {voucher.is_used ? 'Terpakai' : 'Aktif'}
                                            </Badge>
                                        </Table.Td>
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