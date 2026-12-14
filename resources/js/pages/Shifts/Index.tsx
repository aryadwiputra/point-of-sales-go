import { Head } from '@inertiajs/react';
import { IconClock } from '@tabler/icons-react';
import Badge from '@/components/ui/Badge';
import PageHeader from '@/components/ui/PageHeader';
import Table from '@/components/ui/Table';

interface Shift {
    id: number;
    status: string;
    opening_cash: number;
    opened_at: string | null;
    closed_at: string | null;
    actual_cash: number | null;
    expected_cash: number;
    cash_difference: number;
}

interface Props {
    shifts: Shift[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Index({ shifts }: Props) {
    return (
        <>
            <Head title="Shift Kasir" />
            <PageHeader title="Shift Kasir" description="Riwayat shift kasir dan rekonsiliasi kas." />

            <div className="mt-6">
                <Table.Card icon={<IconClock size={18} />} title="Shift" description={`${shifts.length} shift`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Status</Table.Th>
                                <Table.Th>Dibuka</Table.Th>
                                <Table.Th>Ditutup</Table.Th>
                                <Table.Th align="right">Kas awal</Table.Th>
                                <Table.Th align="right">Kas fisik</Table.Th>
                                <Table.Th align="right">Seharusnya</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {shifts.length === 0 ? (
                                <Table.Empty colSpan={6} message="Belum ada shift." />
                            ) : (
                                shifts.map((shift) => (
                                    <Table.Tr key={shift.id}>
                                        <Table.Td>
                                            <Badge tone={shift.status === 'closed' ? 'success' : 'warning'}>{shift.status}</Badge>
                                        </Table.Td>
                                        <Table.Td>{shift.opened_at ?? '-'}</Table.Td>
                                        <Table.Td>{shift.closed_at ?? '-'}</Table.Td>
                                        <Table.Td align="right">{rupiah(shift.opening_cash)}</Table.Td>
                                        <Table.Td align="right">
                                            {shift.actual_cash !== null ? rupiah(shift.actual_cash) : '-'}
                                        </Table.Td>
                                        <Table.Td align="right">
                                            {shift.expected_cash > 0 ? rupiah(shift.expected_cash) : '-'}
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