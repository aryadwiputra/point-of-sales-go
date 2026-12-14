import { Head, router } from '@inertiajs/react';
import Badge from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import DateInput from '@/components/ui/DateInput';
import Field from '@/components/ui/Field';
import Input from '@/components/ui/Input';
import PageHeader from '@/components/ui/PageHeader';
import Select from '@/components/ui/Select';
import StatCard from '@/components/ui/StatCard';
import Table from '@/components/ui/Table';

interface Transaction {
    id: number;
    invoice: string;
    created_at: string;
    grand_total: number;
    discount: number;
    credit_used: number;
    payment_method: string;
    payment_status: string;
    customer: { name: string } | null;
    cashier: { name: string } | null;
}

interface Cashier {
    id: number;
    name: string;
}

interface Filters {
    from: string;
    to: string;
    cashier_id: string;
    customer_id: string;
}

interface Props {
    transactions: Transaction[];
    summary: { transactions: number; gross_total: number; discount: number; credit: number };
    filters: Filters;
    cashiers: Cashier[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Sales({ transactions, summary, filters, cashiers }: Props) {
    const submit = (form: HTMLFormElement) => {
        const data = new FormData(form);

        router.get('/reports/sales', {
            from: data.get('from') ?? '',
            to: data.get('to') ?? '',
            cashier_id: data.get('cashier_id') ?? '',
            customer_id: data.get('customer_id') ?? '',
        }, { preserveScroll: true });
    };

    return (
        <>
            <Head title="Laporan Penjualan" />
            <PageHeader
                title="Laporan Penjualan"
                actions={
                    <a
                        href="/reports/sales/export"
                        className="text-sm font-medium text-primary-600 underline hover:text-primary-700 dark:text-primary-400"
                    >
                        Export CSV
                    </a>
                }
            />

            <div className="mt-6 space-y-6">
                <Card title="Filter">
                    <form
                        className="flex flex-wrap items-end gap-3"
                        onSubmit={(event) => {
                            event.preventDefault();
                            submit(event.currentTarget as HTMLFormElement);
                        }}
                    >
                        <Field label="Dari">
                            <DateInput name="from" defaultValue={filters.from} />
                        </Field>
                        <Field label="Sampai">
                            <DateInput name="to" defaultValue={filters.to} />
                        </Field>
                        <Field label="Kasir" className="w-44">
                            <Select name="cashier_id" defaultValue={filters.cashier_id} fullWidth={false}>
                                <option value="">Semua</option>
                                {cashiers.map((cashier) => (
                                    <option key={cashier.id} value={cashier.id}>
                                        {cashier.name}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                        <Field label="Pelanggan">
                            <Input name="customer_id" defaultValue={filters.customer_id} placeholder="id" className="w-32" />
                        </Field>
                        <Button type="submit" variant="secondary">
                            Filter
                        </Button>
                    </form>
                </Card>

                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <StatCard title="Transaksi" value={summary.transactions} tone="slate" />
                    <StatCard title="Total kotor" value={rupiah(summary.gross_total)} tone="primary" />
                    <StatCard title="Diskon" value={rupiah(summary.discount)} tone="warning" />
                    <StatCard title="Kredit" value={rupiah(summary.credit)} tone="danger" />
                </div>

                <Table.Card title="Transaksi" description={`${transactions.length} transaksi`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Invoice</Table.Th>
                                <Table.Th>Tanggal</Table.Th>
                                <Table.Th>Kasir</Table.Th>
                                <Table.Th>Pelanggan</Table.Th>
                                <Table.Th align="right">Total</Table.Th>
                                <Table.Th>Status</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {transactions.length === 0 ? (
                                <Table.Empty colSpan={6} message="Tidak ada transaksi." />
                            ) : (
                                transactions.map((transaction) => (
                                    <Table.Tr key={transaction.id}>
                                        <Table.Td>{transaction.invoice}</Table.Td>
                                        <Table.Td>{transaction.created_at}</Table.Td>
                                        <Table.Td>{transaction.cashier?.name ?? '-'}</Table.Td>
                                        <Table.Td>{transaction.customer?.name ?? '-'}</Table.Td>
                                        <Table.Td align="right">{rupiah(transaction.grand_total)}</Table.Td>
                                        <Table.Td>
                                            <Badge tone={transaction.payment_status === 'paid' ? 'success' : 'warning'}>
                                                {transaction.payment_status}
                                            </Badge>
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