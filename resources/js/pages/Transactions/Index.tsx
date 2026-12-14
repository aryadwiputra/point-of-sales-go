import { Head, Link } from '@inertiajs/react';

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

export default function Index({ transactions }: Props) {
    return (
        <>
            <Head title="Transaksi" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Transaksi</h1>
                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Invoice</th>
                            <th className="py-2">Metode</th>
                            <th className="py-2">Status</th>
                            <th className="py-2 text-right">Total</th>
                            <th className="py-2 text-right">Waktu</th>
                        </tr>
                    </thead>
                    <tbody>
                        {transactions.map((transaction) => (
                            <tr key={transaction.id} className="border-b">
                                <td className="py-2">
                                    <Link href={`/transactions/${transaction.id}`} className="underline">
                                        {transaction.invoice}
                                    </Link>
                                </td>
                                <td className="py-2">{transaction.payment_method}</td>
                                <td className="py-2">{transaction.payment_status}</td>
                                <td className="py-2 text-right">{rupiah(transaction.grand_total)}</td>
                                <td className="py-2 text-right">{transaction.created_at}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}
