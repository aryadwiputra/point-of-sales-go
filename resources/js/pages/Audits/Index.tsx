import { Head } from '@inertiajs/react';
import { IconHistory } from '@tabler/icons-react';
import PageHeader from '@/components/ui/PageHeader';
import Table from '@/components/ui/Table';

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
            <PageHeader title="Audit Trail" description="Riwayat aktivitas pengguna di sistem." />

            <div className="mt-6">
                <Table.Card icon={<IconHistory size={18} />} title="Log aktivitas" description={`${logs.length} aktivitas`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Waktu</Table.Th>
                                <Table.Th>Oleh</Table.Th>
                                <Table.Th>Event</Table.Th>
                                <Table.Th>Modul</Table.Th>
                                <Table.Th>Deskripsi</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {logs.length === 0 ? (
                                <Table.Empty colSpan={5} message="Belum ada aktivitas." />
                            ) : (
                                logs.map((log) => (
                                    <Table.Tr key={log.id}>
                                        <Table.Td>{log.created_at}</Table.Td>
                                        <Table.Td>{log.user?.name ?? '-'}</Table.Td>
                                        <Table.Td>{log.event}</Table.Td>
                                        <Table.Td>{log.module}</Table.Td>
                                        <Table.Td>{log.description}</Table.Td>
                                    </Table.Tr>
                                ))
                            )}
                        </Table.Tbody>
                    </Table>
                </Table.Card>
            </div>
        </>
    );
}