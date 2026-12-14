import { Head } from '@inertiajs/react';
import { IconUsers } from '@tabler/icons-react';
import PageHeader from '@/components/ui/PageHeader';
import Table from '@/components/ui/Table';

interface Member {
    id: number;
    name: string;
    member_code: string | null;
    loyalty_points: number;
    loyalty_tier: string | null;
    loyalty_total_spent: number;
}

interface Props {
    members: Member[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Index({ members }: Props) {
    return (
        <>
            <Head title="Member" />
            <PageHeader title="Member Loyalty" description="Daftar member dan akumulasi poin loyalty." />

            <div className="mt-6">
                <Table.Card icon={<IconUsers size={18} />} title="Member" description={`${members.length} member`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Nama</Table.Th>
                                <Table.Th>Kode</Table.Th>
                                <Table.Th>Tier</Table.Th>
                                <Table.Th align="right">Poin</Table.Th>
                                <Table.Th align="right">Total belanja</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {members.length === 0 ? (
                                <Table.Empty colSpan={5} message="Belum ada member." />
                            ) : (
                                members.map((member) => (
                                    <Table.Tr key={member.id}>
                                        <Table.Td>{member.name}</Table.Td>
                                        <Table.Td>{member.member_code ?? '-'}</Table.Td>
                                        <Table.Td>{member.loyalty_tier ?? '-'}</Table.Td>
                                        <Table.Td align="right">{member.loyalty_points}</Table.Td>
                                        <Table.Td align="right">{rupiah(member.loyalty_total_spent)}</Table.Td>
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