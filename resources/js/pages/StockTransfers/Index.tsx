import { Head, Link } from '@inertiajs/react';
import { useForm } from '@inertiajs/react';
import Badge, { type BadgeTone } from '@/components/ui/Badge';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Transfer {
    id: number;
    document_number: string;
    status: string;
    source_warehouse_id: number;
    destination_warehouse_id: number;
}

interface Warehouse {
    id: number;
    code: string;
    name: string;
}

interface Props {
    transfers: Transfer[];
    warehouses: Warehouse[];
}

const tone: Record<string, BadgeTone> = {
    draft: 'warning',
    in_transit: 'primary',
    completed: 'success',
    cancelled: 'danger',
};

export default function Index({ transfers, warehouses }: Props) {
    const form = useForm({
        source_warehouse_id: 0,
        destination_warehouse_id: 0,
        items: [] as { product_id: number; qty: number }[],
    });

    return (
        <>
            <Head title="Transfer Stok" />
            <PageHeader title="Transfer Stok" description="Riwayat transfer stok antar gudang." />

            <div className="mt-6">
                <Table.Card title="Dokumen transfer" description={`${transfers.length} dokumen`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Dokumen</Table.Th>
                                <Table.Th>Status</Table.Th>
                                <Table.Th>Asal → Tujuan</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {transfers.length === 0 ? (
                                <Table.Empty colSpan={3} message="Belum ada transfer." />
                            ) : (
                                transfers.map((transfer) => (
                                    <Table.Tr key={transfer.id}>
                                        <Table.Td>
                                            <Link href={`/stock-transfers/${transfer.id}`} className="underline">
                                                {transfer.document_number}
                                            </Link>
                                        </Table.Td>
                                        <Table.Td>
                                            <Badge tone={tone[transfer.status] ?? 'slate'}>{transfer.status}</Badge>
                                        </Table.Td>
                                        <Table.Td>
                                            {transfer.source_warehouse_id} → {transfer.destination_warehouse_id}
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