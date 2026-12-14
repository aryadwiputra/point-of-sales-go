import { Head, Link } from '@inertiajs/react';

interface Order {
    id: number;
    dine_table_id: number;
    status: string;
    subtotal: number;
    item_count: number;
    submitted_at: string | null;
}

interface Props {
    orders: Order[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Orders({ orders }: Props) {
    return (
        <>
            <Head title="Dine-In" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Pesanan Dine-In</h1>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Meja</th>
                            <th className="py-2">Status</th>
                            <th className="py-2 text-right">Item</th>
                            <th className="py-2 text-right">Subtotal</th>
                            <th className="py-2">Dikirim</th>
                        </tr>
                    </thead>
                    <tbody>
                        {orders.map((order) => (
                            <tr key={order.id} className="border-b">
                                <td className="py-2">
                                    <Link href={`/dine/${order.dine_table_id}`} className="underline">
                                        #{order.dine_table_id}
                                    </Link>
                                </td>
                                <td className="py-2">{order.status}</td>
                                <td className="py-2 text-right">{order.item_count}</td>
                                <td className="py-2 text-right">{rupiah(order.subtotal)}</td>
                                <td className="py-2">{order.submitted_at ?? '-'}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}
