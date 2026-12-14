import { Head } from '@inertiajs/react';

interface Item {
    id: number;
    product_id: number;
    qty_ordered: number;
    qty_received: number;
    unit_price: number;
}

interface Order {
    id: number;
    document_number: string;
    status: string;
    supplier_id: number | null;
    warehouse_id: number | null;
}

interface Props {
    order: Order;
    items: Item[];
}

export default function Show({ order, items }: Props) {
    return (
        <>
            <Head title={order.document_number} />
            <div className="p-6">
                <h1 className="text-xl font-medium">
                    {order.document_number}{' '}
                    <span className="text-sm text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">({order.status})</span>
                </h1>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Produk</th>
                            <th className="py-2 text-right">Dipesan</th>
                            <th className="py-2 text-right">Diterima</th>
                            <th className="py-2 text-right">Harga</th>
                        </tr>
                    </thead>
                    <tbody>
                        {items.map((item) => (
                            <tr key={item.id} className="border-b">
                                <td className="py-2">#{item.product_id}</td>
                                <td className="py-2 text-right">{item.qty_ordered}</td>
                                <td className="py-2 text-right">{item.qty_received}</td>
                                <td className="py-2 text-right">{item.unit_price}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>

                <div className="mt-4 flex gap-2">
                    {order.status === 'draft' && (
                        <form method="post" action={`/purchase-orders/${order.id}/place`}>
                            <button type="submit" className="rounded-lg bg-zinc-900 px-3 py-2 text-sm text-white">
                                Pesan ke supplier
                            </button>
                        </form>
                    )}
                    {(order.status === 'draft' || order.status === 'ordered') && (
                        <form method="post" action={`/purchase-orders/${order.id}/cancel`}>
                            <button type="submit" className="rounded-lg border dark:border-zinc-700 px-3 py-2 text-sm">
                                Batalkan
                            </button>
                        </form>
                    )}
                </div>
            </div>
        </>
    );
}
