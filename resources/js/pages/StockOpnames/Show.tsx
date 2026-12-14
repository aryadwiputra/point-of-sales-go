import { Head, useForm } from '@inertiajs/react';

interface Opname {
    id: number;
    code: string;
    status: string;
    warehouse_id: number | null;
}

interface Item {
    id: number;
    product_id: number;
    system_stock: number;
    physical_stock: number | null;
    difference: number | null;
}

interface Product {
    id: number;
    name: string;
}

interface Props {
    opname: Opname;
    items: Item[];
    products: Product[];
}

export default function Show({ opname, items, products }: Props) {
    const addItem = useForm({ opname_id: opname.id, product_id: 0 });
    const setStock = useForm({ item_id: 0, physical_stock: 0, reason: '' });

    const counted = items.filter((item) => item.physical_stock !== null).length;

    return (
        <>
            <Head title={opname.code} />
            <div className="p-6">
                <h1 className="text-xl font-medium">
                    {opname.code} <span className="text-sm text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">({opname.status})</span>
                </h1>

                {opname.status === 'draft' && (
                    <form
                        className="mt-4 flex gap-2"
                        onSubmit={(e) => {
                            e.preventDefault();
                            addItem.post('/stock-opnames/items', {
                                preserveScroll: true,
                                onSuccess: () => addItem.reset(),
                            });
                        }}
                    >
                        <select
                            className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                            value={addItem.data.product_id}
                            onChange={(e) => addItem.setData('product_id', Number(e.target.value))}
                        >
                            <option value={0}>Pilih produk</option>
                            {products.map((product) => (
                                <option key={product.id} value={product.id}>
                                    {product.name}
                                </option>
                            ))}
                        </select>
                        <button
                            type="submit"
                            className="rounded-lg bg-zinc-900 px-3 py-1 text-sm text-white"
                        >
                            Tambahkan ({counted}/{items.length})
                        </button>
                    </form>
                )}

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Produk</th>
                            <th className="py-2 text-right">Stok sistem</th>
                            <th className="py-2 text-right">Stok fisik</th>
                            <th className="py-2 text-right">Selisih</th>
                        </tr>
                    </thead>
                    <tbody>
                        {items.map((item) => (
                            <tr key={item.id} className="border-b">
                                <td className="py-2">#{item.product_id}</td>
                                <td className="py-2 text-right">{item.system_stock}</td>
                                <td className="py-2 text-right">
                                    {opname.status === 'draft' ? (
                                        <input
                                            type="number"
                                            className="w-20 rounded border dark:border-zinc-700 px-2 py-1 text-right"
                                            defaultValue={item.physical_stock ?? ''}
                                            onBlur={(e) => {
                                                setStock.setData('item_id', item.id);
                                                setStock.setData('physical_stock', Number(e.target.value));
                                                setStock.patch(`/stock-opnames/items/${item.id}`);
                                            }}
                                        />
                                    ) : (
                                        item.physical_stock
                                    )}
                                </td>
                                <td className="py-2 text-right">
                                    {item.difference !== null ? item.difference : '-'}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>

                {opname.status === 'draft' && (
                    <form
                        className="mt-4"
                        method="post"
                        action={`/stock-opnames/${opname.id}/finalize`}
                        onSubmit={(e) => e.preventDefault()}
                    >
                        <button
                            type="submit"
                            className="rounded-lg bg-zinc-900 px-3 py-2 text-sm text-white"
                            onClick={() => {
                                const form = document.createElement('form');
                                form.method = 'post';
                                form.action = `/stock-opnames/${opname.id}/finalize`;
                                form.submit();
                            }}
                        >
                            Finalisasi
                        </button>
                    </form>
                )}
            </div>
        </>
    );
}
