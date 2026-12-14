import { Head } from '@inertiajs/react';

interface Credit {
    id: number;
    amount: number;
    balance: number;
    notes: string | null;
    customer: { id: number; name: string } | null;
}

interface Props {
    credits: Credit[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Index({ credits }: Props) {
    return (
        <>
            <Head title="Kredit Pelanggan" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Kredit Pelanggan</h1>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Pelanggan</th>
                            <th className="py-2">Nominal</th>
                            <th className="py-2">Saldo</th>
                            <th className="py-2">Catatan</th>
                        </tr>
                    </thead>
                    <tbody>
                        {credits.map((credit) => (
                            <tr key={credit.id} className="border-b">
                                <td className="py-2">{credit.customer?.name ?? '-'}</td>
                                <td className="py-2">{rupiah(credit.amount)}</td>
                                <td className="py-2">{rupiah(credit.balance)}</td>
                                <td className="py-2">{credit.notes ?? '-'}</td>
                            </tr>
                        ))}
                        {credits.length === 0 && (
                            <tr>
                                <td colSpan={4} className="py-4 text-center text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                                    Belum ada kredit.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </>
    );
}
