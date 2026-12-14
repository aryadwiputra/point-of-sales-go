import { Head } from '@inertiajs/react';

interface Props {
    tenant: {
        id: number;
        name: string;
    };
}

export default function Dashboard({ tenant }: Props) {
    return (
        <>
            <Head title="Dashboard" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Dashboard</h1>
                <p className="mt-2 text-sm text-zinc-500">{tenant.name}</p>
            </div>
        </>
    );
}
