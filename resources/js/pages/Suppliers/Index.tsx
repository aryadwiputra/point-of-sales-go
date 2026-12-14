import { Head, useForm } from '@inertiajs/react';

interface Supplier {
    id: number;
    name: string;
    phone: string | null;
    email: string | null;
}

interface Props {
    suppliers: Supplier[];
}

export default function Index({ suppliers }: Props) {
    const form = useForm({ name: '', phone: '', email: '' });

    return (
        <>
            <Head title="Supplier" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Supplier</h1>

                <form
                    className="mt-4 flex gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/suppliers', { preserveScroll: true, onSuccess: () => form.reset() });
                    }}
                >
                    <input
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        placeholder="Nama supplier"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                    />
                    <input
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        placeholder="Telepon"
                        value={form.data.phone}
                        onChange={(e) => form.setData('phone', e.target.value)}
                    />
                    <input
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        placeholder="Email"
                        value={form.data.email}
                        onChange={(e) => form.setData('email', e.target.value)}
                    />
                    <button type="submit" className="rounded-lg bg-zinc-900 px-3 py-1 text-sm text-white">
                        Tambah
                    </button>
                </form>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Nama</th>
                            <th className="py-2">Telepon</th>
                            <th className="py-2">Email</th>
                        </tr>
                    </thead>
                    <tbody>
                        {suppliers.map((supplier) => (
                            <tr key={supplier.id} className="border-b">
                                <td className="py-2">{supplier.name}</td>
                                <td className="py-2">{supplier.phone ?? '-'}</td>
                                <td className="py-2">{supplier.email ?? '-'}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}
