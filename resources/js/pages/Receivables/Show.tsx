import { Head } from '@inertiajs/react';

interface Payment {
    id: number;
    amount: number;
    approval_status: string;
    paid_at: string | null;
}

interface Receivable {
    id: number;
    invoice: string;
    total: number;
    paid: number;
    status: string;
    due_date: string | null;
}

interface Props {
    receivable: Receivable;
    payments: Payment[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Show({ receivable, payments }: Props) {
    return (
        <>
            <Head title={receivable.invoice} />
            <div className="mx-auto max-w-lg p-6">
                <h1 className="text-xl font-medium">{receivable.invoice}</h1>
                <p className="mt-1 text-sm text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                    {receivable.status} · jatuh tempo {receivable.due_date ?? '-'}
                </p>

                <div className="mt-4 flex justify-between text-sm">
                    <span>Total</span>
                    <span>{rupiah(receivable.total)}</span>
                </div>
                <div className="flex justify-between text-sm">
                    <span>Terbayar</span>
                    <span>{rupiah(receivable.paid)}</span>
                </div>
                <div className="flex justify-between border-t pt-2 text-sm font-medium">
                    <span>Sisa</span>
                    <span>{rupiah(receivable.total - receivable.paid)}</span>
                </div>

                <h2 className="mt-6 text-sm font-medium">Pembayaran</h2>
                <ul className="mt-2 text-sm">
                    {payments.map((payment) => (
                        <li key={payment.id} className="flex justify-between border-b py-2">
                            <span>
                                {rupiah(payment.amount)} · {payment.approval_status}
                            </span>
                            <span className="text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">{payment.paid_at ?? '-'}</span>
                        </li>
                    ))}
                </ul>
            </div>
        </>
    );
}
