import { Head, Link } from '@inertiajs/react';
import Badge, { type BadgeTone } from '@/components/ui/Badge';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Order {
    id: number;
    dine_table_id: number;
    status: string;
    subtotal: number;
    item_count: number;
    submitted_at: string | null;
}

interface Props {
    orders: Order[];
}

const tone: Record<string, BadgeTone> = {
    submitted: 'warning',
    accepted: 'primary',
    rejected: 'danger',
    settled: 'success',
};

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Orders({ orders }: Props) {
    return (
        <>
            <Head title="Dine-In" />
            <PageHeader title="Pesanan Dine-In" description="Daftar pesanan makan di tempat." />

            <div className="mt-6">
                <Table.Card title="Pesanan" description={`${orders.length} pesanan`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Meja</Table.Th>
                                <Table.Th>Status</Table.Th>
                                <Table.Th align="right">Item</Table.Th>
                                <Table.Th align="right">Subtotal</Table.Th>
                                <Table.Th>Dikirim</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {orders.length === 0 ? (
                                <Table.Empty colSpan={5} message="Belum ada pesanan." />
                            ) : (
                                orders.map((order) => (
                                    <Table.Tr key={order.id}>
                                        <Table.Td>
                                            <Link href={`/dine/${order.dine_table_id}`} className="underline">
                                                #{order.dine_table_id}
                                            </Link>
                                        </Table.Td>
                                        <Table.Td>
                                            <Badge tone={tone[order.status] ?? 'slate'}>{order.status}</Badge>
                                        </Table.Td>
                                        <Table.Td align="right">{order.item_count}</Table.Td>
                                        <Table.Td align="right">{rupiah(order.subtotal)}</Table.Td>
                                        <Table.Td>{order.submitted_at ?? '-'}</Table.Td>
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