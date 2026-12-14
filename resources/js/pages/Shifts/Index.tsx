import { Head } from '@inertiajs/react';

interface Shift {
    id: number;
    status: string;
    opening_cash: number;
    opened_at: string | null;
    closed_at: string | null;
    actual_cash: number | null;
    expected_cash: number;
    cash_difference: number;
}

interface Props {
    shifts: Shift[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Index({ shifts }: Props) {
    return (
        <>
            <Head title="Shift Kasir" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Shift Kasir</h1>

                <ul className="mt-4 space-y-2 text-sm">
                    {shifts.map((shift) => (
                        <li key={shift.id} className="rounded border p-3">
                            <div className="font-medium">
                                {shift.status} · dibuka {shift.opened_at ?? '-'}
                            </div>
                            <div className="text-zinc-500">
                                Kas awal {rupiah(shift.opening_cash)}
                                {shift.closed_at && ` · ditutup ${shift.closed_at}`}
                                {shift.actual_cash !== null && ` · kas fisik ${rupiah(shift.actual_cash)}`}
                                {shift.expected_cash > 0 && ` · seharusnya ${rupiah(shift.expected_cash)}`}
                            </div>
                        </li>
                    ))}
                    {shifts.length === 0 && <li className="text-zinc-500">Belum ada shift.</li>}
                </ul>
            </div>
        </>
    );
}
