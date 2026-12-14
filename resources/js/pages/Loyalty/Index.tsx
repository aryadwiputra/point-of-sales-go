import { Head } from '@inertiajs/react';
import Card from '@/components/ui/Card';
import PageHeader from '@/components/ui/PageHeader';
import Table from '@/components/ui/Table';

interface Props {
    settings: {
        enable_earn: boolean;
        enable_redeem: boolean;
        earn_rate_amount: number;
        redeem_point_value: number;
    };
    tiers: { label: string; minimum_spent: number }[];
}

export default function Loyalty({ settings, tiers }: Props) {
    return (
        <>
            <Head title="Loyalty" />
            <PageHeader title="Loyalty" description="Pengaturan poin loyalty dan tier pelanggan." />

            <div className="mt-6 max-w-lg space-y-6">
                <Card title="Pengaturan loyalty">
                    <dl className="text-sm">
                        <div className="flex justify-between border-b border-slate-100 py-2 last:border-0 dark:border-slate-800">
                            <dt className="text-slate-500 dark:text-slate-400">Earn poin</dt>
                            <dd>{settings.enable_earn ? 'Aktif' : 'Nonaktif'}</dd>
                        </div>
                        <div className="flex justify-between border-b border-slate-100 py-2 last:border-0 dark:border-slate-800">
                            <dt className="text-slate-500 dark:text-slate-400">Redeem poin</dt>
                            <dd>{settings.enable_redeem ? 'Aktif' : 'Nonaktif'}</dd>
                        </div>
                        <div className="flex justify-between border-b border-slate-100 py-2 last:border-0 dark:border-slate-800">
                            <dt className="text-slate-500 dark:text-slate-400">Rate earn</dt>
                            <dd>Rp {settings.earn_rate_amount} / 1 poin</dd>
                        </div>
                        <div className="flex justify-between border-b border-slate-100 py-2 last:border-0 dark:border-slate-800">
                            <dt className="text-slate-500 dark:text-slate-400">Nilai redeem</dt>
                            <dd>1 poin = Rp {settings.redeem_point_value}</dd>
                        </div>
                    </dl>
                </Card>

                <Table.Card title="Tier" description={`${tiers.length} tier`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Tier</Table.Th>
                                <Table.Th align="right">Minimum belanja</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {tiers.length === 0 ? (
                                <Table.Empty colSpan={2} message="Belum ada tier." />
                            ) : (
                                tiers.map((tier) => (
                                    <Table.Tr key={tier.label}>
                                        <Table.Td>{tier.label}</Table.Td>
                                        <Table.Td align="right">min. Rp {tier.minimum_spent}</Table.Td>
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