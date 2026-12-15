import { Head, useForm } from '@inertiajs/react';
import Badge from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import PageHeader from '@/components/ui/PageHeader';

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
    change: number;
}

interface Transaction {
    id: number;
    invoice: string;
    grand_total: number;
    discount: number;
    cash: number;
    change: number;
    payment_method: string;
    payment_status: string;
    created_at: string;
}

interface Printer {
    mode: string;
    paper_size: string;
    auto_print: boolean;
    configured: boolean;
}

interface Props {
    transaction: Transaction;
    details: Detail[];
    tenders: Tender[];
    printer: Printer;
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Print({ transaction, details, tenders, printer }: Props) {
    const printNetwork = useForm({});

    const submit = (event: React.FormEvent) => {
        event.preventDefault();
        printNetwork.post(`/transactions/${transaction.invoice}/print/network`);
    };

    return (
        <>
            <Head title={`Cetak ${transaction.invoice}`} />
            <PageHeader
                title={`Cetak ${transaction.invoice}`}
                description={`${transaction.payment_method} · ${transaction.payment_status} · ${transaction.created_at}`}
                actions={
                    <Badge tone={printer.configured ? 'success' : 'slate'}>
                        printer: {printer.mode} {printer.paper_size}
                    </Badge>
                }
            />

            <div className="mt-6 grid gap-6 lg:grid-cols-2">
                <Card title="Item transaksi">
                    <ul className="divide-y divide-slate-100 dark:divide-slate-700">
                        {details.map((detail) => (
                            <li key={detail.id} className="flex items-center justify-between py-2 text-sm">
                                <span>#{detail.product_id} × {detail.qty}</span>
                                <span>{rupiah(detail.qty * detail.price)}</span>
                            </li>
                        ))}
                    </ul>
                    <div className="mt-2 border-t border-slate-200 pt-2 text-sm dark:border-slate-700">
                        {transaction.discount > 0 && (
                            <div className="flex justify-between">
                                <span className="text-slate-500 dark:text-slate-400">Diskon</span>
                                <span>-{rupiah(transaction.discount)}</span>
                            </div>
                        )}
                        <div className="flex justify-between font-semibold">
                            <span>Total</span>
                            <span>{rupiah(transaction.grand_total)}</span>
                        </div>
                        {tenders.map((tender) => (
                            <div key={tender.id} className="flex justify-between text-slate-500 dark:text-slate-400">
                                <span>{tender.method}</span>
                                <span>
                                    {rupiah(tender.amount)}
                                    {tender.change > 0 ? ` (kembali ${rupiah(tender.change)})` : ''}
                                </span>
                            </div>
                        ))}
                    </div>
                </Card>

                <Card title="Cetak">
                    <form className="space-y-4" onSubmit={submit}>
                        <p className="text-sm text-slate-500 dark:text-slate-400">
                            {printer.configured
                                ? `Printer jaringan terkonfigurasi (${printer.mode} · ${printer.paper_size}). Struk dikirim ke printer.`
                                : 'Printer jaringan belum dikonfigurasi. Atur di Pengaturan → Printer.'}
                        </p>
                        <div className="flex items-center gap-2">
                            <Button type="submit" loading={printNetwork.processing}>
                                Cetak struk
                            </Button>
                        </div>
                        {printNetwork.recentlySuccessful && (
                            <Badge tone="success">Terkirim ke printer.</Badge>
                        )}
                    </form>
                </Card>
            </div>
        </>
    );
}