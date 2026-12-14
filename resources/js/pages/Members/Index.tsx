import { Head } from '@inertiajs/react';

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
            <div className="p-6">
                <h1 className="text-xl font-medium">Member Loyalty</h1>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Nama</th>
                            <th className="py-2">Kode</th>
                            <th className="py-2">Tier</th>
                            <th className="py-2 text-right">Poin</th>
                            <th className="py-2 text-right">Total belanja</th>
                        </tr>
                    </thead>
                    <tbody>
                        {members.map((member) => (
                            <tr key={member.id} className="border-b">
                                <td className="py-2">{member.name}</td>
                                <td className="py-2">{member.member_code ?? '-'}</td>
                                <td className="py-2">{member.loyalty_tier ?? '-'}</td>
                                <td className="py-2 text-right">{member.loyalty_points}</td>
                                <td className="py-2 text-right">{rupiah(member.loyalty_total_spent)}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}
