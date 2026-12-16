import { Head, router } from '@inertiajs/react';
import Badge from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import DateInput from '@/components/ui/DateInput';
import Field from '@/components/ui/Field';
import PageHeader from '@/components/ui/PageHeader';
import StatCard from '@/components/ui/StatCard';
import Table from '@/components/ui/Table';

interface ProfitRow {
    invoice: string;
    created_at: string;
    cashier: string;
    customer: string;
    revenue: number;
    profit: number;
    margin: number;
    items_sold: number;
}

interface Props {
    rows: ProfitRow[];
    summary: { orders_count: number; profit_total: number; revenue_total: number; average_profit: number; margin: number };
    filters: { from: string; to: string; cashier_id: string; customer_id: string };
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Profit({ rows, summary, filters }: Props) {
    const submit = (form: HTMLFormElement) => {
        const data = new FormData(form);

        router.get('/reports/profits', {
            from: data.get('from') ?? '',
            to: data.get('to') ?? '',
            cashier_id: data.get('cashier_id') ?? '',
            customer_id: data.get('customer_id') ?? '',
        }, { preserveScroll: true });
    };

    return (
        <>
            <Head title="Laporan Laba" />
            <PageHeader
                title="Laporan Laba"
                actions={
                    <a
                        href="/reports/profits/export"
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
                        <Field label="Kasir">
                            <input name="cashier_id" defaultValue={filters.cashier_id} placeholder="id" className="w-32" />
                        </Field>
                        <Field label="Pelanggan">
                            <input name="customer_id" defaultValue={filters.customer_id} placeholder="id" className="w-32" />
                        </Field>
                        <Button type="submit" variant="secondary">
                            Filter
                        </Button>
                    </form>
                </Card>

                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <StatCard title="Transaksi" value={summary.orders_count} tone="slate" />
                    <StatCard title="Total pendapatan" value={rupiah(summary.revenue_total)} tone="primary" />
                    <StatCard title="Total laba" value={rupiah(summary.profit_total)} tone="success" />
                    <StatCard title="Margin" value={`${summary.margin}%`} tone="warning" />
                </div>

                <Table.Card title="Transaksi" description={`${rows.length} transaksi`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Invoice</Table.Th>
                                <Table.Th>Tanggal</Table.Th>
                                <Table.Th>Kasir</Table.Th>
                                <Table.Th>Pelanggan</Table.Th>
                                <Table.Th align="right">Pendapatan</Table.Th>
                                <Table.Th align="right">Laba</Table.Th>
                                <Table.Th align="right">Margin</Table.Th>
                                <Table.Th align="right">Item</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {rows.length === 0 ? (
                                <Table.Empty colSpan={8} message="Tidak ada transaksi." />
                            ) : (
                                rows.map((row) => (
                                    <Table.Tr key={row.invoice}>
                                        <Table.Td>{row.invoice}</Table.Td>
                                        <Table.Td>{row.created_at}</Table.Td>
                                        <Table.Td>{row.cashier || '-'}</Table.Td>
                                        <Table.Td>{row.customer || '-'}</Table.Td>
                                        <Table.Td align="right">{rupiah(row.revenue)}</Table.Td>
                                        <Table.Td align="right">
                                            <Badge tone={row.profit >= 0 ? 'success' : 'danger'}>{rupiah(row.profit)}</Badge>
                                        </Table.Td>
                                        <Table.Td align="right">{row.margin}%</Table.Td>
                                        <Table.Td align="right">{row.items_sold}</Table.Td>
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