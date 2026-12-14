import { Head } from '@inertiajs/react';

interface Item {
    id: number;
    product_id: number;
    qty_received: number;
    notes: string | null;
}

interface Receiving {
    id: number;
    document_number: string;
    purchase_order_id: number;
    supplier_id: number | null;
    received_at: string | null;
}

interface Props {
    receiving: Receiving;
    items: Item[];
}

export default function Show({ receiving, items }: Props) {
    return (
        <>
            <Head title={receiving.document_number} />
            <div className="p-6">
                <h1 className="text-xl font-medium">{receiving.document_number}</h1>
                <p className="mt-1 text-sm text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                    PO {receiving.purchase_order_id} · diterima {receiving.received_at ?? '-'}
                </p>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Produk</th>
                            <th className="py-2 text-right">Qty diterima</th>
                            <th className="py-2">Catatan</th>
                        </tr>
                    </thead>
                    <tbody>
                        {items.map((item) => (
                            <tr key={item.id} className="border-b">
                                <td className="py-2">#{item.product_id}</td>
                                <td className="py-2 text-right">{item.qty_received}</td>
                                <td className="py-2">{item.notes ?? '-'}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}
