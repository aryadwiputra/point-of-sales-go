import { Head, Link, useForm } from '@inertiajs/react';
import { IconReceipt } from '@tabler/icons-react';
import Badge from '@/components/ui/Badge';
import type { BadgeTone } from '@/components/ui/Badge';
import Input from '@/components/ui/Input';
import Button from '@/components/ui/Button';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Payable {
    id: number;
    document_number: string;
    total: number;
    paid: number;
    status: string;
    due_date: string | null;
}

interface Props {
    payables: Payable[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

const statusTone = (status: string): BadgeTone =>
    status === 'paid' ? 'success' : status === 'partial' ? 'warning' : status === 'overdue' ? 'danger' : 'slate';

const statusLabel = (status: string) =>
    ({ paid: 'Lunas', partial: 'Sebagian', unpaid: 'Belum bayar', overdue: 'Terlambat' } as Record<string, string>)[status] ?? status;

export default function Index({ payables }: Props) {
    const pay = useForm({ payable_id: 0, amount: 0 });

    return (
        <>
            <Head title="Hutang" />
            <PageHeader title="Hutang Supplier" description="Tagihan supplier yang belum lunas." />

            <div className="mt-6">
                <Table.Card icon={<IconReceipt size={18} />} title="Hutang supplier" description={`${payables.length} hutang`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Dokumen</Table.Th>
                                <Table.Th align="right">Total</Table.Th>
                                <Table.Th align="right">Terbayar</Table.Th>
                                <Table.Th>Status</Table.Th>
                                <Table.Th>Jatuh tempo</Table.Th>
                                <Table.Th align="right" />
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {payables.length === 0 ? (
                                <Table.Empty colSpan={6} message="Belum ada hutang." />
                            ) : (
                                payables.map((payable) => (
                                    <Table.Tr key={payable.id}>
                                        <Table.Td>
                                            <Link href={`/payables/${payable.id}`} className="underline">
                                                {payable.document_number}
                                            </Link>
                                        </Table.Td>
                                        <Table.Td align="right">{rupiah(payable.total)}</Table.Td>
                                        <Table.Td align="right">{rupiah(payable.paid)}</Table.Td>
                                        <Table.Td>
                                            <Badge tone={statusTone(payable.status)}>{statusLabel(payable.status)}</Badge>
                                        </Table.Td>
                                        <Table.Td>{payable.due_date ?? '-'}</Table.Td>
                                        <Table.Td align="right">
                                            <form
                                                className="flex items-center justify-end gap-1"
                                                onSubmit={(e) => {
                                                    e.preventDefault();
                                                    pay.setData('payable_id', payable.id);
                                                    pay.setData('amount', payable.total - payable.paid);
                                                    pay.post('/payables/pay');
                                                }}
                                            >
                                                <Input
                                                    type="number"
                                                    className="w-24 text-right"
                                                    defaultValue={payable.total - payable.paid}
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