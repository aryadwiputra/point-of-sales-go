import { Head } from '@inertiajs/react';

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

export default function Show({ transaction, details, tenders }: Props) {
    return (
        <>
            <Head title={transaction.invoice} />
            <div className="mx-auto max-w-lg p-6">
                <h1 className="text-xl font-medium">{transaction.invoice}</h1>
                <p className="mt-1 text-sm text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                    {transaction.payment_method} · {transaction.payment_status} · {transaction.created_at}
                </p>

                <table className="mt-4 w-full text-sm">
                    <tbody>
                        {details.map((detail) => (
                            <tr key={detail.id} className="border-b">
                                <td className="py-2">#{detail.product_id} × {detail.qty}</td>
                                <td className="py-2 text-right">{rupiah(detail.qty * detail.price)}</td>
                            </tr>
                        ))}
                        {transaction.discount > 0 && (
                            <tr>
                                <td className="py-2 text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">Diskon</td>
                                <td className="py-2 text-right">-{rupiah(transaction.discount)}</td>
                            </tr>
                        )}
                        {transaction.credit_used > 0 && (
                            <tr>
                                <td className="py-2 text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">Kredit pelanggan</td>
                                <td className="py-2 text-right">-{rupiah(transaction.credit_used)}</td>
                            </tr>
                        )}
                        <tr className="font-medium">
                            <td className="py-2">Total</td>
                            <td className="py-2 text-right">{rupiah(transaction.grand_total)}</td>
                        </tr>
                        {transaction.cash > 0 && (
                            <>
                                <tr>
                                    <td className="py-2 text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">Tunai diterima</td>
                                    <td className="py-2 text-right">{rupiah(transaction.cash)}</td>
                                </tr>
                                <tr>
                                    <td className="py-2 text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">Kembalian</td>
                                    <td className="py-2 text-right">{rupiah(transaction.change)}</td>
                                </tr>
                            </>
                        )}
                    </tbody>
                </table>

                <h2 className="mt-6 text-sm font-medium">Pembayaran</h2>
                <ul className="mt-2 text-sm">
                    {tenders.map((tender) => (
                        <li key={tender.id} className="border-b py-2">
                            {tender.method} · {rupiah(tender.amount)} · {tender.payment_status}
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
                            {tender.qr_string && <div className="mt-1 text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">{tender.qr_string}</div>}
                        </li>
                    ))}
                </ul>
            </div>
        </>
    );
}
