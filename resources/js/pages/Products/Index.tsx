import { Head, useForm } from '@inertiajs/react';

interface Product {
    id: number;
    name: string;
    sku: string | null;
    price: number;
    cost: number;
}

interface Warehouse {
    id: number;
    name: string;
    code: string;
}

interface Category {
    id: number;
    name: string;
}

interface Props {
    products: Product[];
    warehouses: Warehouse[];
    categories: Category[];
}

export default function Index({ products, warehouses, categories }: Props) {
    const form = useForm({ name: '', sku: '', price: 0, cost: 0, category_id: 0 });

    return (
        <>
            <Head title="Produk" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Produk</h1>

                <form
                    className="mt-4 flex gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/products', { preserveScroll: true, onSuccess: () => form.reset() });
                    }}
                >
                    <input
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        placeholder="Nama produk"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                    />
                    <input
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        placeholder="SKU"
                        value={form.data.sku}
                        onChange={(e) => form.setData('sku', e.target.value)}
                    />
                    <input
                        type="number"
                        className="w-24 rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        placeholder="Harga"
                        value={form.data.price}
                        onChange={(e) => form.setData('price', Number(e.target.value))}
                    />
                    <select
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        value={form.data.category_id}
                        onChange={(e) => form.setData('category_id', Number(e.target.value))}
                    >
                        <option value={0}>Tanpa kategori</option>
                        {categories.map((category) => (
                            <option key={category.id} value={category.id}>
                                {category.name}
                            </option>
                        ))}
                    </select>
                    <button
                        type="submit"
                        className="rounded-lg bg-zinc-900 px-3 py-1 text-sm text-white"
                    >
                        Tambah
                    </button>
                </form>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Nama</th>
                            <th className="py-2">SKU</th>
                            <th className="py-2 text-right">Harga</th>
                            <th className="py-2 text-right">Biaya</th>
                        </tr>
                    </thead>
                    <tbody>
                        {products.map((product) => (
                            <tr key={product.id} className="border-b">
                                <td className="py-2">{product.name}</td>
                                <td className="py-2">{product.sku ?? '-'}</td>
                                <td className="py-2 text-right">{product.price}</td>
                                <td className="py-2 text-right">{product.cost}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>

                <h2 className="mt-6 text-sm font-medium">Gudang ({warehouses.length})</h2>
                <ul className="mt-2 text-sm">
                    {warehouses.map((warehouse) => (
                        <li key={warehouse.id} className="border-b py-1">
                            {warehouse.code} — {warehouse.name}
                        </li>
                    ))}
                </ul>
            </div>
        </>
    );
}
