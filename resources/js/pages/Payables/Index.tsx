import { Head, Link, useForm } from '@inertiajs/react';

interface Payable {
    id: number;
    document_number: string;
    total: number;
    paid: number;
    status: string;
    due_date: string | null;
}

interface Props {
    payables: Payable[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Index({ payables }: Props) {
    const pay = useForm({ payable_id: 0, amount: 0 });

    return (
        <>
            <Head title="Hutang" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Hutang Supplier</h1>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Dokumen</th>
                            <th className="py-2 text-right">Total</th>
                            <th className="py-2 text-right">Terbayar</th>
                            <th className="py-2">Status</th>
                            <th className="py-2">Jatuh tempo</th>
                            <th className="py-2" />
                        </tr>
                    </thead>
                    <tbody>
                        {payables.map((payable) => (
                            <tr key={payable.id} className="border-b">
                                <td className="py-2">
                                    <Link href={`/payables/${payable.id}`} className="underline">
                                        {payable.document_number}
                                    </Link>
                                </td>
                                <td className="py-2 text-right">{rupiah(payable.total)}</td>
                                <td className="py-2 text-right">{rupiah(payable.paid)}</td>
                                <td className="py-2">{payable.status}</td>
                                <td className="py-2">{payable.due_date ?? '-'}</td>
                                <td className="py-2 text-right">
                                    <form
                                        className="flex justify-end gap-1"
                                        onSubmit={(e) => {
                                            e.preventDefault();
                                            pay.setData('payable_id', payable.id);
                                            pay.setData('amount', payable.total - payable.paid);
                                            pay.post('/payables/pay');
                                        }}
                                    >
                                        <input
                                            type="number"
                                            className="w-24 rounded border dark:border-zinc-700 px-2 py-1 text-right"
                                            defaultValue={payable.total - payable.paid}
                                            onChange={(e) => pay.setData('amount', Number(e.target.value))}
                                        />
                                        <button type="submit" className="rounded border dark:border-zinc-700 px-2 py-1">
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
