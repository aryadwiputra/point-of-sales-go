import { Head, useForm } from '@inertiajs/react';

interface Modifier {
    id: number;
    name: string;
    price_delta: number;
    is_default: boolean;
}

interface Group {
    id: number;
    name: string;
    selection_type: string;
    min_select: number;
    max_select: number;
    modifiers: Modifier[];
}

interface Props {
    groups: Group[];
}

export default function Index({ groups }: Props) {
    const group = useForm({ name: '', selection_type: 'single', min_select: 0, max_select: 1 });
    const option = useForm({ group_id: 0, name: '', price_delta: 0, is_default: false });

    return (
        <>
            <Head title="Modifier Menu" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Modifier Menu</h1>

                <form
                    className="mt-4 flex gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        group.post('/modifiers', { preserveScroll: true, onSuccess: () => group.reset() });
                    }}
                >
                    <input
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        placeholder="Nama grup (cth: Ukuran)"
                        value={group.data.name}
                        onChange={(e) => group.setData('name', e.target.value)}
                    />
                    <select
                        className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                        value={group.data.selection_type}
                        onChange={(e) => group.setData('selection_type', e.target.value)}
                    >
                        <option value="single">Single</option>
                        <option value="multiple">Multiple</option>
                    </select>
                    <button type="submit" className="rounded-lg bg-zinc-900 px-3 py-1 text-sm text-white">
                        Tambah grup
                    </button>
                </form>

                <div className="mt-4 space-y-4">
                    {groups.map((g) => (
                        <div key={g.id} className="rounded-lg border dark:border-zinc-700 p-4">
                            <h2 className="text-sm font-medium">
                                {g.name} <span className="text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">({g.selection_type})</span>
                            </h2>
                            <ul className="mt-2 space-y-1 text-sm">
                                {g.modifiers.map((modifier) => (
                                    <li key={modifier.id} className="flex justify-between">
                                        <span>
                                            {modifier.name}
                                            {modifier.is_default && <span className="text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500"> (default)</span>}
                                        </span>
                                        <span>{modifier.price_delta >= 0 ? '+' : ''}{modifier.price_delta}</span>
                                    </li>
                                ))}
                            </ul>

                            <form
                                className="mt-2 flex gap-2"
                                onSubmit={(e) => {
                                    e.preventDefault();
                                    option.setData('group_id', g.id);
                                    option.post('/modifiers/options', { preserveScroll: true });
                                }}
                            >
                                <input
                                    className="rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                                    placeholder="Nama opsi"
                                    value={option.data.name}
                                    onChange={(e) => option.setData('name', e.target.value)}
                                />
                                <input
                                    type="number"
                                    className="w-24 rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                                    placeholder="Delta"
                                    value={option.data.price_delta}
                                    onChange={(e) => option.setData('price_delta', Number(e.target.value))}
                                />
                                <button type="submit" className="rounded border dark:border-zinc-700 px-2 py-1 text-sm">
                                    Tambah opsi
                                </button>
                            </form>
                        </div>
                    ))}
                </div>
            </div>
        </>
    );
}
