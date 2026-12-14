import { Head, useForm } from '@inertiajs/react';

interface Customer {
    id: number;
    name: string;
    no_telp: string | null;
}

interface Props {
    customers: Customer[];
}

export default function Index({ customers }: Props) {
    const form = useForm({ name: '', no_telp: '' });

    return (
        <>
            <Head title="Pelanggan" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Pelanggan</h1>

                <form
                    className="mt-4 flex gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/customers', { preserveScroll: true, onSuccess: () => form.reset() });
                    }}
                >
                    <input
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        placeholder="Nama pelanggan"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                    />
                    <input
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        placeholder="No. telp"
                        value={form.data.no_telp}
                        onChange={(e) => form.setData('no_telp', e.target.value)}
                    />
                    <button type="submit" className="rounded-lg bg-zinc-900 px-3 py-1 text-sm text-white">
                        Tambah
                    </button>
                </form>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Nama</th>
                            <th className="py-2">No. telp</th>
                        </tr>
                    </thead>
                    <tbody>
                        {customers.map((customer) => (
                            <tr key={customer.id} className="border-b">
                                <td className="py-2">{customer.name}</td>
                                <td className="py-2">{customer.no_telp ?? '-'}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}
