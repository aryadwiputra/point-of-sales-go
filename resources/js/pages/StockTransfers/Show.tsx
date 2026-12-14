import { Head } from '@inertiajs/react';
import { useForm } from '@inertiajs/react';
import Badge, { type BadgeTone } from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Transfer {
    id: number;
    document_number: string;
    status: string;
    source_warehouse_id: number;
    destination_warehouse_id: number;
}

interface Item {
    id: number;
    product_id: number;
    qty: number;
}

interface Props {
    transfer: Transfer;
    items: Item[];
}

const tone: Record<string, BadgeTone> = {
    draft: 'warning',
    in_transit: 'primary',
    completed: 'success',
    cancelled: 'danger',
};

export default function Show({ transfer, items }: Props) {
    const act = (path: string) =>
        useForm({}).post(path, { preserveScroll: true });

    return (
        <>
            <Head title={transfer.document_number} />
            <PageHeader
                title={
                    <span className="flex items-center gap-3">
                        {transfer.document_number}
                        <Badge tone={tone[transfer.status] ?? 'slate'}>{transfer.status}</Badge>
                    </span>
                }
                description={`Gudang ${transfer.source_warehouse_id} → ${transfer.destination_warehouse_id}`}
            />

            <div className="mt-6 space-y-6">
                <Table.Card title="Item" description={`${items.length} item`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Produk</Table.Th>
                                <Table.Th align="right">Qty</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {items.length === 0 ? (
                                <Table.Empty colSpan={2} message="Belum ada item." />
                            ) : (
                                items.map((item) => (
                                    <Table.Tr key={item.id}>
                                        <Table.Td>#{item.product_id}</Table.Td>
                                        <Table.Td align="right">{item.qty}</Table.Td>
                                    </Table.Tr>
                                ))
                            )}
                        </Table.Tbody>
                    </Table>
                </Table.Card>

                <div className="flex gap-2">
                    {transfer.status === 'draft' && (
                        <Button
                            onClick={() => act(`/stock-transfers/${transfer.id}/send`)}
                        >
                            Kirim
                        </Button>
                    )}
                    {transfer.status === 'in_transit' && (
                        <Button
                            onClick={() => act(`/stock-transfers/${transfer.id}/receive`)}
                        >
                            Terima
                        </Button>
                    )}
                    {(transfer.status === 'draft' || transfer.status === 'in_transit') && (
                        <Button
                            variant="secondary"
                            onClick={() => act(`/stock-transfers/${transfer.id}/cancel`)}
                        >
                            Batalkan
                        </Button>
                    )}
                </div>
            </div>
        </>
    );
}