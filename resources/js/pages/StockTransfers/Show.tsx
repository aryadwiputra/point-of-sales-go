import { Head, useForm } from '@inertiajs/react';

interface Transfer {
    id: number;
    document_number: string;
    status: string;
    source_warehouse_id: number;
    destination_warehouse_id: number;
}

interface Item {
    id: number;
    product_id: number;
    qty: number;
}

interface Props {
    transfer: Transfer;
    items: Item[];
}

export default function Show({ transfer, items }: Props) {
    const act = (path: string) =>
        useForm({}).post(path, { preserveScroll: true });

    return (
        <>
            <Head title={transfer.document_number} />
            <div className="p-6">
                <h1 className="text-xl font-medium">
                    {transfer.document_number}{' '}
                    <span className="text-sm text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">({transfer.status})</span>
                </h1>
                <p className="mt-1 text-sm text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                    Gudang {transfer.source_warehouse_id} → {transfer.destination_warehouse_id}
                </p>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Produk</th>
                            <th className="py-2 text-right">Qty</th>
                        </tr>
                    </thead>
                    <tbody>
                        {items.map((item) => (
                            <tr key={item.id} className="border-b">
                                <td className="py-2">#{item.product_id}</td>
                                <td className="py-2 text-right">{item.qty}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>

                <div className="mt-4 flex gap-2">
                    {transfer.status === 'draft' && (
                        <button
                            type="button"
                            className="rounded-lg bg-zinc-900 px-3 py-2 text-sm text-white"
                            onClick={() => act(`/stock-transfers/${transfer.id}/send`)}
                        >
                            Kirim
                        </button>
                    )}
                    {transfer.status === 'in_transit' && (
                        <button
                            type="button"
                            className="rounded-lg bg-zinc-900 px-3 py-2 text-sm text-white"
                            onClick={() => act(`/stock-transfers/${transfer.id}/receive`)}
                        >
                            Terima
                        </button>
                    )}
                    {(transfer.status === 'draft' || transfer.status === 'in_transit') && (
                        <button
                            type="button"
                            className="rounded-lg border dark:border-zinc-700 px-3 py-2 text-sm"
                            onClick={() => act(`/stock-transfers/${transfer.id}/cancel`)}
                        >
                            Batalkan
                        </button>
                    )}
                </div>
            </div>
        </>
    );
}
