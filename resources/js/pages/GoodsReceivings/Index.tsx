import { Head, Link } from '@inertiajs/react';
import { IconTruckDelivery } from '@tabler/icons-react';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Receiving {
    id: number;
    document_number: string;
    purchase_order_id: number;
    supplier_id: number | null;
    received_at: string | null;
}

interface Props {
    receivings: Receiving[];
}

export default function Index({ receivings }: Props) {
    return (
        <>
            <Head title="Penerimaan Barang" />
            <PageHeader title="Penerimaan Barang" description="Barang masuk dari purchase order supplier." />

            <div className="mt-6">
                <Table.Card icon={<IconTruckDelivery size={18} />} title="Penerimaan barang" description={`${receivings.length} dokumen`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Dokumen</Table.Th>
                                <Table.Th>PO</Table.Th>
                                <Table.Th>Supplier</Table.Th>
                                <Table.Th>Diterima</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {receivings.length === 0 ? (
                                <Table.Empty colSpan={4} message="Belum ada penerimaan." />
                            ) : (
                                receivings.map((receiving) => (
                                    <Table.Tr key={receiving.id}>
                                        <Table.Td>
                                            <Link href={`/goods-receivings/${receiving.id}`} className="underline">
                                                {receiving.document_number}
                                            </Link>
                                        </Table.Td>
                                        <Table.Td>{receiving.purchase_order_id}</Table.Td>
                                        <Table.Td>{receiving.supplier_id ?? '-'}</Table.Td>
                                        <Table.Td>{receiving.received_at ?? '-'}</Table.Td>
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