import { Head } from '@inertiajs/react';
import Badge from '@/components/ui/Badge';
import type { BadgeTone } from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Item {
    id: number;
    product_id: number;
    qty_ordered: number;
    qty_received: number;
    unit_price: number;
}

interface Order {
    id: number;
    document_number: string;
    status: string;
    supplier_id: number | null;
    warehouse_id: number | null;
}

interface Props {
    order: Order;
    items: Item[];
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

export default function Show({ order, items }: Props) {
    return (
        <>
            <Head title={order.document_number} />
            <PageHeader
                title={order.document_number}
                actions={<Badge tone={statusTone(order.status)}>{statusLabel(order.status)}</Badge>}
            />

            <div className="mt-6 space-y-6">
                <Table.Card title="Item pesanan" description={`${items.length} item`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Produk</Table.Th>
                                <Table.Th align="right">Dipesan</Table.Th>
                                <Table.Th align="right">Diterima</Table.Th>
                                <Table.Th align="right">Harga</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {items.length === 0 ? (
                                <Table.Empty colSpan={4} message="Belum ada item." />
                            ) : (
                                items.map((item) => (
                                    <Table.Tr key={item.id}>
                                        <Table.Td>#{item.product_id}</Table.Td>
                                        <Table.Td align="right">{item.qty_ordered}</Table.Td>
                                        <Table.Td align="right">{item.qty_received}</Table.Td>
                                        <Table.Td align="right">{item.unit_price}</Table.Td>
                                    </Table.Tr>
                                ))
                            )}
                        </Table.Tbody>
                    </Table>
                </Table.Card>

                {(order.status === 'draft' || order.status === 'ordered') && (
                    <Card>
                        <div className="flex flex-wrap gap-2">
                            {order.status === 'draft' && (
                                <form method="post" action={`/purchase-orders/${order.id}/place`}>
                                    <Button type="submit">Pesan ke supplier</Button>
                                </form>
                            )}
                            {(order.status === 'draft' || order.status === 'ordered') && (
                                <form method="post" action={`/purchase-orders/${order.id}/cancel`}>
                                    <Button type="submit" variant="secondary">
                                        Batalkan
                                    </Button>
                                </form>
                            )}
                        </div>
                    </Card>
                )}
            </div>
        </>
    );
}