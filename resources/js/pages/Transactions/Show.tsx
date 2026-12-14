import { Head } from '@inertiajs/react';
import Badge from '@/components/ui/Badge';
import Card from '@/components/ui/Card';
import PageHeader from '@/components/ui/PageHeader';
import Table from '@/components/ui/Table';

interface Detail {
    id: number;
    product_id: number;
    qty: number;
    price: number;
}

interface Tender {
    id: number;
    method: string;
    amount: number;
    cash_received: number | null;
    change: number;
    payment_status: string;
    payment_url: string | null;
    qr_string: string | null;
}

interface Transaction {
    id: number;
    invoice: string;
    grand_total: number;
    discount: number;
    credit_used: number;
    cash: number;
    change: number;
    payment_method: string;
    payment_status: string;
    order_type: string;
    created_at: string;
}

interface Props {
    transaction: Transaction;
    details: Detail[];
    tenders: Tender[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

const statusTone = (status: string) =>
    status === 'paid' || status === 'settled' || status === 'completed'
        ? 'success'
        : status === 'failed' || status === 'cancelled'
          ? 'danger'
          : 'warning';

export default function Show({ transaction, details, tenders }: Props) {
    return (
        <>
            <Head title={transaction.invoice} />
            <PageHeader
                title={transaction.invoice}
                description={`${transaction.payment_method} · ${transaction.payment_status} · ${transaction.created_at}`}
                actions={<Badge tone={statusTone(transaction.payment_status)}>{transaction.payment_status}</Badge>}
            />

            <div className="mt-6 space-y-6">
                <Card title="Item transaksi">
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Item</Table.Th>
                                <Table.Th align="right">Subtotal</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {details.map((detail) => (
                                <Table.Tr key={detail.id}>
                                    <Table.Td>
                                        #{detail.product_id} × {detail.qty}
                                    </Table.Td>
                                    <Table.Td align="right">{rupiah(detail.qty * detail.price)}</Table.Td>
                                </Table.Tr>
                            ))}
                            {transaction.discount > 0 && (
                                <Table.Tr>
                                    <Table.Td className="text-slate-500 dark:text-slate-400">Diskon</Table.Td>
                                    <Table.Td align="right">-{rupiah(transaction.discount)}</Table.Td>
                                </Table.Tr>
                            )}
                            {transaction.credit_used > 0 && (
                                <Table.Tr>
                                    <Table.Td className="text-slate-500 dark:text-slate-400">Kredit pelanggan</Table.Td>
                                    <Table.Td align="right">-{rupiah(transaction.credit_used)}</Table.Td>
                                </Table.Tr>
                            )}
                            <Table.Tr className="font-semibold">
                                <Table.Td>Total</Table.Td>
                                <Table.Td align="right">{rupiah(transaction.grand_total)}</Table.Td>
                            </Table.Tr>
                            {transaction.cash > 0 && (
                                <>
                                    <Table.Tr>
                                        <Table.Td className="text-slate-500 dark:text-slate-400">Tunai diterima</Table.Td>
                                        <Table.Td align="right">{rupiah(transaction.cash)}</Table.Td>
                                    </Table.Tr>
                                    <Table.Tr>
                                        <Table.Td className="text-slate-500 dark:text-slate-400">Kembalian</Table.Td>
                                        <Table.Td align="right">{rupiah(transaction.change)}</Table.Td>
                                    </Table.Tr>
                                </>
                            )}
                        </Table.Tbody>
                    </Table>
                </Card>

                <Table.Card title="Pembayaran" description={`${tenders.length} pembayaran`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Metode</Table.Th>
                                <Table.Th align="right">Jumlah</Table.Th>
                                <Table.Th>Status</Table.Th>
                                <Table.Th>QR</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {tenders.length === 0 ? (
                                <Table.Empty colSpan={4} message="Belum ada pembayaran." />
                            ) : (
                                tenders.map((tender) => (
                                    <Table.Tr key={tender.id}>
                                        <Table.Td>
                                            {tender.method}
                                            {tender.payment_url && (
                                                <a
                                                    href={tender.payment_url}
                                                    target="_blank"
                                                    rel="noreferrer"
                                                    className="ml-2 underline"
                                                >
                                                    bayar
                                                </a>
                                            )}
                                        </Table.Td>
                                        <Table.Td align="right">{rupiah(tender.amount)}</Table.Td>
                                        <Table.Td>
                                            <Badge tone={statusTone(tender.payment_status)}>
                                                {tender.payment_status}
                                            </Badge>
                                        </Table.Td>
                                        <Table.Td className="text-slate-500 dark:text-slate-400">
                                            {tender.qr_string ?? '-'}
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