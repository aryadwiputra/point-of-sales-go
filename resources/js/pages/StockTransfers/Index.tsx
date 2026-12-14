import { Head, Link, useForm } from '@inertiajs/react';

interface Transfer {
    id: number;
    document_number: string;
    status: string;
    source_warehouse_id: number;
    destination_warehouse_id: number;
}

interface Warehouse {
    id: number;
    code: string;
    name: string;
}

interface Props {
    transfers: Transfer[];
    warehouses: Warehouse[];
}

export default function Index({ transfers, warehouses }: Props) {
    const form = useForm({
        source_warehouse_id: 0,
        destination_warehouse_id: 0,
        items: [] as { product_id: number; qty: number }[],
    });

    return (
        <>
            <Head title="Transfer Stok" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Transfer Stok</h1>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Dokumen</th>
                            <th className="py-2">Status</th>
                            <th className="py-2">Asal → Tujuan</th>
                        </tr>
                    </thead>
                    <tbody>
                        {transfers.map((transfer) => (
                            <tr key={transfer.id} className="border-b">
                                <td className="py-2">
                                    <Link href={`/stock-transfers/${transfer.id}`} className="underline">
                                        {transfer.document_number}
                                    </Link>
                                </td>
                                <td className="py-2">{transfer.status}</td>
                                <td className="py-2">
                                    {transfer.source_warehouse_id} → {transfer.destination_warehouse_id}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}
