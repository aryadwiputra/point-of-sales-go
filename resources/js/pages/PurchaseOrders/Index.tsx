import { Head, Link } from '@inertiajs/react';

interface Order {
    id: number;
    document_number: string;
    status: string;
    supplier_id: number | null;
}

interface Props {
    orders: Order[];
}

export default function Index({ orders }: Props) {
    return (
        <>
            <Head title="Purchase Order" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Purchase Order</h1>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Dokumen</th>
                            <th className="py-2">Status</th>
                            <th className="py-2">Supplier</th>
                        </tr>
                    </thead>
                    <tbody>
                        {orders.map((order) => (
                            <tr key={order.id} className="border-b">
                                <td className="py-2">
                                    <Link href={`/purchase-orders/${order.id}`} className="underline">
                                        {order.document_number}
                                    </Link>
                                </td>
                                <td className="py-2">{order.status}</td>
                                <td className="py-2">{order.supplier_id ?? '-'}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}
