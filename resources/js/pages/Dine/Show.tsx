import { Head } from '@inertiajs/react';

interface Item {
    id: number;
    product_id: number;
    qty: number;
    price: number;
    note: string | null;
}

interface Order {
    id: number;
    dine_table_id: number;
    status: string;
    subtotal: number;
    item_count: number;
}

interface Props {
    order: Order;
    items: Item[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Show({ order, items }: Props) {
    return (
        <>
            <Head title={`Meja ${order.dine_table_id}`} />
            <div className="p-6">
                <h1 className="text-xl font-medium">
                    Meja {order.dine_table_id}{' '}
                    <span className="text-sm text-zinc-500">({order.status})</span>
                </h1>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500">
                            <th className="py-2">Produk</th>
                            <th className="py-2 text-right">Qty</th>
                            <th className="py-2 text-right">Harga</th>
                            <th className="py-2">Catatan</th>
                        </tr>
                    </thead>
                    <tbody>
                        {items.map((item) => (
                            <tr key={item.id} className="border-b">
                                <td className="py-2">#{item.product_id}</td>
                                <td className="py-2 text-right">{item.qty}</td>
                                <td className="py-2 text-right">{rupiah(item.price)}</td>
                                <td className="py-2">{item.note ?? '-'}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>

                <div className="mt-4 flex justify-between text-sm font-medium">
                    <span>Subtotal</span>
                    <span>{rupiah(order.subtotal)}</span>
                </div>

                {order.status === 'submitted' && (
                    <div className="mt-4 flex gap-2">
                        <form method="post" action={`/dine/${order.id}/accept`}>
                            <button type="submit" className="rounded-lg bg-zinc-900 px-3 py-2 text-sm text-white">
                                Terima
                            </button>
                        </form>
                        <form method="post" action={`/dine/${order.id}/reject`}>
                            <button type="submit" className="rounded-lg border px-3 py-2 text-sm">
                                Tolak
                            </button>
                        </form>
                    </div>
                )}
            </div>
        </>
    );
}
