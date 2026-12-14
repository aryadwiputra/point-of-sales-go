import { Head, Link, useForm } from '@inertiajs/react';

interface Opname {
    id: number;
    code: string;
    status: string;
    warehouse_id: number | null;
}

interface Warehouse {
    id: number;
    code: string;
    name: string;
}

interface Props {
    opnames: Opname[];
    warehouses: Warehouse[];
}

export default function Index({ opnames, warehouses }: Props) {
    const form = useForm({ warehouse_id: 0 });

    return (
        <>
            <Head title="Stock Opname" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Stock Opname</h1>

                <form
                    className="mt-4 flex gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/stock-opnames');
                    }}
                >
                    <select
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        value={form.data.warehouse_id}
                        onChange={(e) => form.setData('warehouse_id', Number(e.target.value))}
                    >
                        <option value={0}>Pilih gudang</option>
                        {warehouses.map((warehouse) => (
                            <option key={warehouse.id} value={warehouse.id}>
                                {warehouse.code} — {warehouse.name}
                            </option>
                        ))}
                    </select>
                    <button
                        type="submit"
                        className="rounded-lg bg-zinc-900 px-3 py-1 text-sm text-white"
                    >
                        Buat sesi
                    </button>
                </form>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Kode</th>
                            <th className="py-2">Status</th>
                            <th className="py-2">Gudang</th>
                        </tr>
                    </thead>
                    <tbody>
                        {opnames.map((opname) => (
                            <tr key={opname.id} className="border-b">
                                <td className="py-2">
                                    <Link href={`/stock-opnames/${opname.id}`} className="underline">
                                        {opname.code}
                                    </Link>
                                </td>
                                <td className="py-2">{opname.status}</td>
                                <td className="py-2">{opname.warehouse_id ?? '-'}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}
