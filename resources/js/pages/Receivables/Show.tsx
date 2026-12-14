import { Head } from '@inertiajs/react';
import Badge from '@/components/ui/Badge';
import type { BadgeTone } from '@/components/ui/Badge';
import Card from '@/components/ui/Card';
import PageHeader from '@/components/ui/PageHeader';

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

const statusTone = (status: string): BadgeTone =>
    status === 'paid' ? 'success' : status === 'partial' ? 'warning' : status === 'overdue' ? 'danger' : 'slate';

const statusLabel = (status: string) =>
    ({ paid: 'Lunas', partial: 'Sebagian', unpaid: 'Belum bayar', overdue: 'Terlambat' } as Record<string, string>)[status] ?? status;

const approvalTone = (status: string): BadgeTone =>
    status === 'approved' ? 'success' : status === 'pending' ? 'warning' : 'slate';

export default function Show({ receivable, payments }: Props) {
    return (
        <>
            <Head title={receivable.invoice} />
            <PageHeader title={receivable.invoice} description={`Jatuh tempo ${receivable.due_date ?? '-'}`} />

            <div className="mt-6 max-w-lg space-y-6">
                <Card title="Ringkasan piutang">
                    <dl className="space-y-2 text-sm">
                        <div className="flex items-center justify-between gap-4">
                            <dt className="text-slate-500 dark:text-slate-400">Status</dt>
                            <dd>
                                <Badge tone={statusTone(receivable.status)}>{statusLabel(receivable.status)}</Badge>
                            </dd>
                        </div>
                        <div className="flex items-center justify-between gap-4">
                            <dt className="text-slate-500 dark:text-slate-400">Total</dt>
                            <dd>{rupiah(receivable.total)}</dd>
                        </div>
                        <div className="flex items-center justify-between gap-4">
                            <dt className="text-slate-500 dark:text-slate-400">Terbayar</dt>
                            <dd>{rupiah(receivable.paid)}</dd>
                        </div>
                        <div className="flex items-center justify-between gap-4 border-t border-slate-200 pt-2 font-medium text-slate-900 dark:border-slate-800 dark:text-slate-100">
                            <dt>Sisa</dt>
                            <dd>{rupiah(receivable.total - receivable.paid)}</dd>
                        </div>
                    </dl>
                </Card>

                <Card title="Pembayaran" description={`${payments.length} pembayaran`}>
                    {payments.length === 0 ? (
                        <p className="text-sm text-slate-500 dark:text-slate-400">Belum ada pembayaran.</p>
                    ) : (
                        <ul className="text-sm">
                            {payments.map((payment) => (
                                <li key={payment.id} className="flex items-center justify-between gap-4 border-b border-slate-100 py-2 last:border-0 dark:border-slate-800">
                                    <span className="flex items-center gap-2">
                                        {rupiah(payment.amount)}
                                        <Badge tone={approvalTone(payment.approval_status)}>{payment.approval_status}</Badge>
                                    </span>
                                    <span className="text-slate-500 dark:text-slate-400">{payment.paid_at ?? '-'}</span>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>
            </div>
        </>
    );
}