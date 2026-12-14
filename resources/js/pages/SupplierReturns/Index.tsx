import { Head } from '@inertiajs/react';

interface Doc {
    id: number;
    document_number: string;
    supplier_id: number | null;
    status: string;
    returned_at: string | null;
}

interface Props {
    returns: Doc[];
}

export default function Index({ returns }: Props) {
    return (
        <>
            <Head title="Retur Supplier" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Retur Supplier</h1>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Dokumen</th>
                            <th className="py-2">Supplier</th>
                            <th className="py-2">Status</th>
                            <th className="py-2">Dikembalikan</th>
                        </tr>
                    </thead>
                    <tbody>
                        {returns.map((doc) => (
                            <tr key={doc.id} className="border-b">
                                <td className="py-2">{doc.document_number}</td>
                                <td className="py-2">{doc.supplier_id ?? '-'}</td>
                                <td className="py-2">{doc.status}</td>
                                <td className="py-2">{doc.returned_at ?? '-'}</td>
                            </tr>
                        ))}
                        {returns.length === 0 && (
                            <tr>
                                <td colSpan={4} className="py-4 text-center text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                                    Belum ada retur.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </>
    );
}
