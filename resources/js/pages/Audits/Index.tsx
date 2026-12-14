import { Head } from '@inertiajs/react';

interface Log {
    id: number;
    event: string;
    module: string;
    description: string;
    created_at: string;
    user: { name: string } | null;
}

interface Props {
    logs: Log[];
}

export default function Index({ logs }: Props) {
    return (
        <>
            <Head title="Audit Trail" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Audit Trail</h1>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Waktu</th>
                            <th className="py-2">Oleh</th>
                            <th className="py-2">Event</th>
                            <th className="py-2">Modul</th>
                            <th className="py-2">Deskripsi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {logs.map((log) => (
                            <tr key={log.id} className="border-b">
                                <td className="py-2">{log.created_at}</td>
                                <td className="py-2">{log.user?.name ?? '-'}</td>
                                <td className="py-2">{log.event}</td>
                                <td className="py-2">{log.module}</td>
                                <td className="py-2">{log.description}</td>
                            </tr>
                        ))}
                        {logs.length === 0 && (
                            <tr>
                                <td colSpan={5} className="py-4 text-center text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                                    Belum ada aktivitas.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </>
    );
}
