import { Head, router } from '@inertiajs/react';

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
            <div className="p-6">
                <h1 className="text-xl font-medium">Laporan Penjualan</h1>

                <form
                    className="mt-4 flex flex-wrap items-end gap-3"
                    onSubmit={(event) => {
                        event.preventDefault();
                        submit(event.currentTarget as HTMLFormElement);
                    }}
                >
                    <label className="text-xs">
                        Dari
                        <input
                            type="date"
                            name="from"
                            defaultValue={filters.from}
                            className="mt-1 block rounded border dark:border-zinc-700 p-2 text-sm"
                        />
                    </label>
                    <label className="text-xs">
                        Sampai
                        <input
                            type="date"
                            name="to"
                            defaultValue={filters.to}
                            className="mt-1 block rounded border dark:border-zinc-700 p-2 text-sm"
                        />
                    </label>
                    <label className="text-xs">
                        Kasir
                        <select name="cashier_id" defaultValue={filters.cashier_id} className="mt-1 block rounded border dark:border-zinc-700 p-2 text-sm">
                            <option value="">Semua</option>
                            {cashiers.map((cashier) => (
                                <option key={cashier.id} value={cashier.id}>
                                    {cashier.name}
                                </option>
                            ))}
                        </select>
                    </label>
                    <label className="text-xs">
                        Pelanggan
                        <input
                            type="text"
                            name="customer_id"
                            defaultValue={filters.customer_id}
                            placeholder="id"
                            className="mt-1 block rounded border dark:border-zinc-700 p-2 text-sm"
                        />
                    </label>
                    <button type="submit" className="rounded border dark:border-zinc-700 px-3 py-2 text-sm">
                        Filter
                    </button>
                </form>

                <div className="mt-4 flex gap-6 text-sm">
                    <div>
                        <span className="text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">Transaksi:</span> {summary.transactions}
                    </div>
                    <div>
                        <span className="text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">Total kotor:</span> {rupiah(summary.gross_total)}
                    </div>
                    <div>
                        <span className="text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">Diskon:</span> {rupiah(summary.discount)}
                    </div>
                    <div>
                        <span className="text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">Kredit:</span> {rupiah(summary.credit)}
                    </div>
                    <a href="/reports/sales/export" className="underline">
                        Export CSV
                    </a>
                </div>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Invoice</th>
                            <th className="py-2">Tanggal</th>
                            <th className="py-2">Kasir</th>
                            <th className="py-2">Pelanggan</th>
                            <th className="py-2 text-right">Total</th>
                            <th className="py-2">Status</th>
                        </tr>
                    </thead>
                    <tbody>
                        {transactions.map((transaction) => (
                            <tr key={transaction.id} className="border-b">
                                <td className="py-2">{transaction.invoice}</td>
                                <td className="py-2">{transaction.created_at}</td>
                                <td className="py-2">{transaction.cashier?.name ?? '-'}</td>
                                <td className="py-2">{transaction.customer?.name ?? '-'}</td>
                                <td className="py-2 text-right">{rupiah(transaction.grand_total)}</td>
                                <td className="py-2">{transaction.payment_status}</td>
                            </tr>
                        ))}
                        {transactions.length === 0 && (
                            <tr>
                                <td colSpan={6} className="py-4 text-center text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                                    Tidak ada transaksi.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </>
    );
}
