import { Head, Link, useForm } from '@inertiajs/react';

interface Receivable {
    id: number;
    invoice: string;
    total: number;
    paid: number;
    status: string;
    due_date: string | null;
}

interface Props {
    receivables: Receivable[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Index({ receivables }: Props) {
    const pay = useForm({ receivable_id: 0, amount: 0 });

    return (
        <>
            <Head title="Piutang" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Piutang</h1>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Invoice</th>
                            <th className="py-2 text-right">Total</th>
                            <th className="py-2 text-right">Terbayar</th>
                            <th className="py-2">Status</th>
                            <th className="py-2">Jatuh tempo</th>
                            <th className="py-2" />
                        </tr>
                    </thead>
                    <tbody>
                        {receivables.map((receivable) => (
                            <tr key={receivable.id} className="border-b">
                                <td className="py-2">
                                    <Link href={`/receivables/${receivable.id}`} className="underline">
                                        {receivable.invoice}
                                    </Link>
                                </td>
                                <td className="py-2 text-right">{rupiah(receivable.total)}</td>
                                <td className="py-2 text-right">{rupiah(receivable.paid)}</td>
                                <td className="py-2">{receivable.status}</td>
                                <td className="py-2">{receivable.due_date ?? '-'}</td>
                                <td className="py-2 text-right">
                                    <form
                                        className="flex justify-end gap-1"
                                        onSubmit={(e) => {
                                            e.preventDefault();
                                            pay.setData('receivable_id', receivable.id);
                                            pay.setData('amount', receivable.total - receivable.paid);
                                            pay.post('/receivables/pay');
                                        }}
                                    >
                                        <input
                                            type="number"
                                            className="w-24 rounded border dark:border-zinc-700 px-2 py-1 text-right"
                                            defaultValue={receivable.total - receivable.paid}
                                            onChange={(e) => pay.setData('amount', Number(e.target.value))}
                                        />
                                        <button
                                            type="submit"
                                            className="rounded border dark:border-zinc-700 px-2 py-1"
                                        >
                                            Bayar
                                        </button>
                                    </form>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}
