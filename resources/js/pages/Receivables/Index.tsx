import { Head, Link, useForm } from '@inertiajs/react';
import { IconReceipt } from '@tabler/icons-react';
import Badge from '@/components/ui/Badge';
import type { BadgeTone } from '@/components/ui/Badge';
import Input from '@/components/ui/Input';
import Button from '@/components/ui/Button';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Receivable {
    id: number;
    invoice: string;
    total: number;
    paid: number;
    status: string;
    due_date: string | null;
}

interface Props {
    receivables: Receivable[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

const statusTone = (status: string): BadgeTone =>
    status === 'paid' ? 'success' : status === 'partial' ? 'warning' : status === 'overdue' ? 'danger' : 'slate';

const statusLabel = (status: string) =>
    ({ paid: 'Lunas', partial: 'Sebagian', unpaid: 'Belum bayar', overdue: 'Terlambat' } as Record<string, string>)[status] ?? status;

export default function Index({ receivables }: Props) {
    const pay = useForm({ receivable_id: 0, amount: 0 });

    return (
        <>
            <Head title="Piutang" />
            <PageHeader title="Piutang" description="Tagihan pelanggan yang belum lunas." />

            <div className="mt-6">
                <Table.Card icon={<IconReceipt size={18} />} title="Piutang" description={`${receivables.length} piutang`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Invoice</Table.Th>
                                <Table.Th align="right">Total</Table.Th>
                                <Table.Th align="right">Terbayar</Table.Th>
                                <Table.Th>Status</Table.Th>
                                <Table.Th>Jatuh tempo</Table.Th>
                                <Table.Th align="right" />
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {receivables.length === 0 ? (
                                <Table.Empty colSpan={6} message="Belum ada piutang." />
                            ) : (
                                receivables.map((receivable) => (
                                    <Table.Tr key={receivable.id}>
                                        <Table.Td>
                                            <Link href={`/receivables/${receivable.id}`} className="underline">
                                                {receivable.invoice}
                                            </Link>
                                        </Table.Td>
                                        <Table.Td align="right">{rupiah(receivable.total)}</Table.Td>
                                        <Table.Td align="right">{rupiah(receivable.paid)}</Table.Td>
                                        <Table.Td>
                                            <Badge tone={statusTone(receivable.status)}>{statusLabel(receivable.status)}</Badge>
                                        </Table.Td>
                                        <Table.Td>{receivable.due_date ?? '-'}</Table.Td>
                                        <Table.Td align="right">
                                            <form
                                                className="flex items-center justify-end gap-1"
                                                onSubmit={(e) => {
                                                    e.preventDefault();
                                                    pay.setData('receivable_id', receivable.id);
                                                    pay.setData('amount', receivable.total - receivable.paid);
                                                    pay.post('/receivables/pay');
                                                }}
                                            >
                                                <Input
                                                    type="number"
                                                    className="w-24 text-right"
                                                    defaultValue={receivable.total - receivable.paid}
                                                    onChange={(e) => pay.setData('amount', Number(e.target.value))}
                                                />
                                                <Button type="submit" variant="secondary" size="sm">
                                                    Bayar
                                                </Button>
                                            </form>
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