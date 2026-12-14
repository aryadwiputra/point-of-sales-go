import { Head, useForm } from '@inertiajs/react';

interface Voucher {
    id: number;
    code: string;
    name: string;
    discount_type: string;
    discount_value: number;
    is_used: boolean;
    expires_at: string | null;
}

interface Props {
    vouchers: Voucher[];
}

export default function Index({ vouchers }: Props) {
    const form = useForm({
        customer_id: 0,
        code: '',
        name: '',
        discount_type: 'fixed',
        discount_value: 0,
        minimum_order: 0,
    });

    return (
        <>
            <Head title="Voucher" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Voucher</h1>

                <form
                    className="mt-4 flex flex-wrap gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/vouchers', { preserveScroll: true, onSuccess: () => form.reset() });
                    }}
                >
                    <input
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        placeholder="Customer ID"
                        value={form.data.customer_id}
                        onChange={(e) => form.setData('customer_id', Number(e.target.value))}
                    />
                    <input
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        placeholder="Kode"
                        value={form.data.code}
                        onChange={(e) => form.setData('code', e.target.value)}
                    />
                    <input
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        placeholder="Nama"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                    />
                    <select
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        value={form.data.discount_type}
                        onChange={(e) => form.setData('discount_type', e.target.value)}
                    >
                        <option value="fixed">Nominal</option>
                        <option value="percent">Persen</option>
                    </select>
                    <input
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        placeholder="Nilai"
                        value={form.data.discount_value}
                        onChange={(e) => form.setData('discount_value', Number(e.target.value))}
                    />
                    <button type="submit" className="rounded-lg bg-zinc-900 px-3 py-1 text-sm text-white">
                        Terbitkan
                    </button>
                </form>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Kode</th>
                            <th className="py-2">Nama</th>
                            <th className="py-2">Diskon</th>
                            <th className="py-2">Status</th>
                        </tr>
                    </thead>
                    <tbody>
                        {vouchers.map((voucher) => (
                            <tr key={voucher.id} className="border-b">
                                <td className="py-2">{voucher.code}</td>
                                <td className="py-2">{voucher.name}</td>
                                <td className="py-2">
                                    {voucher.discount_type === 'percent'
                                        ? `${voucher.discount_value}%`
                                        : voucher.discount_value}
                                </td>
                                <td className="py-2">{voucher.is_used ? 'Terpakai' : 'Aktif'}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}
