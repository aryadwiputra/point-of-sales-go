import { Head, Link } from '@inertiajs/react';
import { IconFileText } from '@tabler/icons-react';
import Badge from '@/components/ui/Badge';
import type { BadgeTone } from '@/components/ui/Badge';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Order {
    id: number;
    document_number: string;
    status: string;
    supplier_id: number | null;
}

interface Props {
    orders: Order[];
}

const statusTone = (status: string): BadgeTone =>
    status === 'completed' ? 'success' : status === 'cancelled' ? 'danger' : status === 'partial_received' ? 'warning' : status === 'ordered' ? 'primary' : 'slate';

const statusLabel = (status: string) =>
    ({
        draft: 'Draft',
        ordered: 'Dipesan',
        partial_received: 'Sebagian diterima',
        completed: 'Selesai',
        cancelled: 'Dibatalkan',
    } as Record<string, string>)[status] ?? status;

export default function Index({ orders }: Props) {
    return (
        <>
            <Head title="Purchase Order" />
            <PageHeader title="Purchase Order" description="Pesanan pembelian ke supplier." />

            <div className="mt-6">
                <Table.Card icon={<IconFileText size={18} />} title="Purchase Order" description={`${orders.length} dokumen`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Dokumen</Table.Th>
                                <Table.Th>Status</Table.Th>
                                <Table.Th>Supplier</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {orders.length === 0 ? (
                                <Table.Empty colSpan={3} message="Belum ada purchase order." />
                            ) : (
                                orders.map((order) => (
                                    <Table.Tr key={order.id}>
                                        <Table.Td>
                                            <Link href={`/purchase-orders/${order.id}`} className="underline">
                                                {order.document_number}
                                            </Link>
                                        </Table.Td>
                                        <Table.Td>
                                            <Badge tone={statusTone(order.status)}>{statusLabel(order.status)}</Badge>
                                        </Table.Td>
                                        <Table.Td>{order.supplier_id ?? '-'}</Table.Td>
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