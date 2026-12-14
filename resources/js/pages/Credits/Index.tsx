import { Head } from '@inertiajs/react';
import { IconCreditCard } from '@tabler/icons-react';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Credit {
    id: number;
    amount: number;
    balance: number;
    notes: string | null;
    customer: { id: number; name: string } | null;
}

interface Props {
    credits: Credit[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Index({ credits }: Props) {
    return (
        <>
            <Head title="Kredit Pelanggan" />
            <PageHeader title="Kredit Pelanggan" description="Pengajuan kredit untuk pelanggan." />

            <div className="mt-6">
                <Table.Card icon={<IconCreditCard size={18} />} title="Kredit pelanggan" description={`${credits.length} kredit`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Pelanggan</Table.Th>
                                <Table.Th align="right">Nominal</Table.Th>
                                <Table.Th align="right">Saldo</Table.Th>
                                <Table.Th>Catatan</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {credits.length === 0 ? (
                                <Table.Empty colSpan={4} message="Belum ada kredit." />
                            ) : (
                                credits.map((credit) => (
                                    <Table.Tr key={credit.id}>
                                        <Table.Td>{credit.customer?.name ?? '-'}</Table.Td>
                                        <Table.Td align="right">{rupiah(credit.amount)}</Table.Td>
                                        <Table.Td align="right">{rupiah(credit.balance)}</Table.Td>
                                        <Table.Td>{credit.notes ?? '-'}</Table.Td>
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