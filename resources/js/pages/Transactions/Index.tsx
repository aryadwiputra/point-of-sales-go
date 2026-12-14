import { Head, Link } from '@inertiajs/react';
import { IconReceipt } from '@tabler/icons-react';
import Badge from '@/components/ui/Badge';
import PageHeader from '@/components/ui/PageHeader';
import Table from '@/components/ui/Table';

interface TransactionRow {
    id: number;
    invoice: string;
    grand_total: number;
    payment_method: string;
    payment_status: string;
    created_at: string;
}

interface Props {
    transactions: TransactionRow[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

const statusTone = (status: string) =>
    status === 'paid' || status === 'settled' || status === 'completed'
        ? 'success'
        : status === 'failed' || status === 'cancelled'
          ? 'danger'
          : 'warning';

export default function Index({ transactions }: Props) {
    return (
        <>
            <Head title="Transaksi" />
            <PageHeader title="Transaksi" description="Riwayat transaksi penjualan." />

            <div className="mt-6">
                <Table.Card icon={<IconReceipt size={18} />} title="Transaksi" description={`${transactions.length} transaksi`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Invoice</Table.Th>
                                <Table.Th>Metode</Table.Th>
                                <Table.Th>Status</Table.Th>
                                <Table.Th align="right">Total</Table.Th>
                                <Table.Th align="right">Waktu</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {transactions.length === 0 ? (
                                <Table.Empty colSpan={5} message="Belum ada transaksi." />
                            ) : (
                                transactions.map((transaction) => (
                                    <Table.Tr key={transaction.id}>
                                        <Table.Td>
                                            <Link href={`/transactions/${transaction.id}`} className="underline">
                                                {transaction.invoice}
                                            </Link>
                                        </Table.Td>
                                        <Table.Td>{transaction.payment_method}</Table.Td>
                                        <Table.Td>
                                            <Badge tone={statusTone(transaction.payment_status)}>
                                                {transaction.payment_status}
                                            </Badge>
                                        </Table.Td>
                                        <Table.Td align="right">{rupiah(transaction.grand_total)}</Table.Td>
                                        <Table.Td align="right">{transaction.created_at}</Table.Td>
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