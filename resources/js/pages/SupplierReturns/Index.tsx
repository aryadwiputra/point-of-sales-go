import { Head } from '@inertiajs/react';
import { IconArrowBadgeLeft } from '@tabler/icons-react';
import Badge from '@/components/ui/Badge';
import type { BadgeTone } from '@/components/ui/Badge';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Doc {
    id: number;
    document_number: string;
    supplier_id: number | null;
    status: string;
    returned_at: string | null;
}

interface Props {
    returns: Doc[];
}

const statusTone = (status: string): BadgeTone =>
    status === 'received' || status === 'completed' ? 'success' : status === 'cancelled' ? 'danger' : status === 'pending' ? 'warning' : 'slate';

const statusLabel = (status: string) =>
    ({
        draft: 'Draft',
        pending: 'Menunggu',
        received: 'Diterima',
        completed: 'Selesai',
        cancelled: 'Dibatalkan',
    } as Record<string, string>)[status] ?? status;

export default function Index({ returns }: Props) {
    return (
        <>
            <Head title="Retur Supplier" />
            <PageHeader title="Retur Supplier" description="Dokumen retur barang ke supplier." />

            <div className="mt-6">
                <Table.Card icon={<IconArrowBadgeLeft size={18} />} title="Retur supplier" description={`${returns.length} dokumen`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Dokumen</Table.Th>
                                <Table.Th>Supplier</Table.Th>
                                <Table.Th>Status</Table.Th>
                                <Table.Th>Dikembalikan</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {returns.length === 0 ? (
                                <Table.Empty colSpan={4} message="Belum ada retur." />
                            ) : (
                                returns.map((doc) => (
                                    <Table.Tr key={doc.id}>
                                        <Table.Td>{doc.document_number}</Table.Td>
                                        <Table.Td>{doc.supplier_id ?? '-'}</Table.Td>
                                        <Table.Td>
                                            <Badge tone={statusTone(doc.status)}>{statusLabel(doc.status)}</Badge>
                                        </Table.Td>
                                        <Table.Td>{doc.returned_at ?? '-'}</Table.Td>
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