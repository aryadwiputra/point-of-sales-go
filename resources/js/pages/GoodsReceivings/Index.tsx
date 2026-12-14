import { Head, Link } from '@inertiajs/react';

interface Receiving {
    id: number;
    document_number: string;
    purchase_order_id: number;
    supplier_id: number | null;
    received_at: string | null;
}

interface Props {
    receivings: Receiving[];
}

export default function Index({ receivings }: Props) {
    return (
        <>
            <Head title="Penerimaan Barang" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Penerimaan Barang</h1>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Dokumen</th>
                            <th className="py-2">PO</th>
                            <th className="py-2">Supplier</th>
                            <th className="py-2">Diterima</th>
                        </tr>
                    </thead>
                    <tbody>
                        {receivings.map((receiving) => (
                            <tr key={receiving.id} className="border-b">
                                <td className="py-2">
                                    <Link href={`/goods-receivings/${receiving.id}`} className="underline">
                                        {receiving.document_number}
                                    </Link>
                                </td>
                                <td className="py-2">{receiving.purchase_order_id}</td>
                                <td className="py-2">{receiving.supplier_id ?? '-'}</td>
                                <td className="py-2">{receiving.received_at ?? '-'}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}
