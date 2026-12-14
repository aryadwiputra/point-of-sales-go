import { Head } from '@inertiajs/react';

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
            <div className="mx-auto max-w-lg p-6">
                <h1 className="text-xl font-medium">Loyalty</h1>

                <div className="mt-4 space-y-2 text-sm">
                    <div className="flex justify-between border-b py-2">
                        <span>Earn poin</span>
                        <span>{settings.enable_earn ? 'Aktif' : 'Nonaktif'}</span>
                    </div>
                    <div className="flex justify-between border-b py-2">
                        <span>Redeem poin</span>
                        <span>{settings.enable_redeem ? 'Aktif' : 'Nonaktif'}</span>
                    </div>
                    <div className="flex justify-between border-b py-2">
                        <span>Rate earn</span>
                        <span>Rp {settings.earn_rate_amount} / 1 poin</span>
                    </div>
                    <div className="flex justify-between border-b py-2">
                        <span>Nilai redeem</span>
                        <span>1 poin = Rp {settings.redeem_point_value}</span>
                    </div>
                </div>

                <h2 className="mt-6 text-sm font-medium">Tier</h2>
                <ul className="mt-2 text-sm">
                    {tiers.map((tier) => (
                        <li key={tier.label} className="flex justify-between border-b py-2">
                            <span>{tier.label}</span>
                            <span className="text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">min. Rp {tier.minimum_spent}</span>
                        </li>
                    ))}
                </ul>
            </div>
        </>
    );
}
