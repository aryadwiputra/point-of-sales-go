import { Head } from '@inertiajs/react';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Item {
    id: number;
    product_id: number;
    qty_received: number;
    notes: string | null;
}

interface Receiving {
    id: number;
    document_number: string;
    purchase_order_id: number;
    supplier_id: number | null;
    received_at: string | null;
}

interface Props {
    receiving: Receiving;
    items: Item[];
}

export default function Show({ receiving, items }: Props) {
    return (
        <>
            <Head title={receiving.document_number} />
            <PageHeader
                title={receiving.document_number}
                description={`PO ${receiving.purchase_order_id} · diterima ${receiving.received_at ?? '-'}`}
            />

            <div className="mt-6">
                <Table.Card title="Item diterima" description={`${items.length} item`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Produk</Table.Th>
                                <Table.Th align="right">Qty diterima</Table.Th>
                                <Table.Th>Catatan</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {items.length === 0 ? (
                                <Table.Empty colSpan={3} message="Belum ada item." />
                            ) : (
                                items.map((item) => (
                                    <Table.Tr key={item.id}>
                                        <Table.Td>#{item.product_id}</Table.Td>
                                        <Table.Td align="right">{item.qty_received}</Table.Td>
                                        <Table.Td>{item.notes ?? '-'}</Table.Td>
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