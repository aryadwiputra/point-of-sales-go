import { Head } from '@inertiajs/react';

interface Payment {
    id: number;
    amount: number;
    paid_at: string | null;
}

interface Payable {
    id: number;
    document_number: string;
    total: number;
    paid: number;
    status: string;
    due_date: string | null;
}

interface Props {
    payable: Payable;
    payments: Payment[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Show({ payable, payments }: Props) {
    return (
        <>
            <Head title={payable.document_number} />
            <div className="mx-auto max-w-lg p-6">
                <h1 className="text-xl font-medium">{payable.document_number}</h1>
                <p className="mt-1 text-sm text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                    {payable.status} · jatuh tempo {payable.due_date ?? '-'}
                </p>

                <div className="mt-4 flex justify-between text-sm">
                    <span>Total</span>
                    <span>{rupiah(payable.total)}</span>
                </div>
                <div className="flex justify-between text-sm">
                    <span>Terbayar</span>
                    <span>{rupiah(payable.paid)}</span>                </div>
                <div className="flex justify-between border-t pt-2 text-sm font-medium">
                    <span>Sisa</span>
                    <span>{rupiah(payable.total - payable.paid)}</span>
                </div>

                <h2 className="mt-6 text-sm font-medium">Pembayaran</h2>
                <ul className="mt-2 text-sm">
                    {payments.map((payment) => (
                        <li key={payment.id} className="flex justify-between border-b py-2">
                            <span>{rupiah(payment.amount)}</span>
                            <span className="text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">{payment.paid_at ?? '-'}</span>
                        </li>
                    ))}
                </ul>
            </div>
        </>
    );
}
