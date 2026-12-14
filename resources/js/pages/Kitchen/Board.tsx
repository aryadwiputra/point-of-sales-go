import { Head, useForm } from '@inertiajs/react';

interface TicketItem {
    id: number;
    product_name: string;
    qty: number;
    modifiers_text: string | null;
    note: string | null;
    status: string;
}

interface Ticket {
    id: number;
    kitchen_station_id: number;
    status: string;
    order_type: string;
    placed_at: string | null;
    items: TicketItem[];
}

interface Props {
    tickets: Ticket[];
}

const nextStatus: Record<string, string> = {
    queued: 'cooking',
    cooking: 'ready',
    ready: 'cooking',
};

export default function Board({ tickets }: Props) {
    const setStatus = useForm({ item_id: 0, status: '' });

    return (
        <>
            <Head title="Dapur" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Kitchen Display</h1>

                <div className="mt-4 grid grid-cols-2 gap-4">
                    {tickets.map((ticket) => (
                        <div key={ticket.id} className="rounded-lg border dark:border-zinc-700 p-4">
                            <div className="flex justify-between text-sm">
                                <span className="font-medium">#{ticket.id}</span>
                                <span className="text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">{ticket.status}</span>
                            </div>

                            <ul className="mt-2 space-y-2">
                                {ticket.items.map((item) => (
                                    <li key={item.id} className="flex items-center justify-between gap-2 text-sm">
                                        <div>
                                            <div>{item.product_name} × {item.qty}</div>
                                            {item.modifiers_text && (
                                                <div className="text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">{item.modifiers_text}</div>
                                            )}
                                            {item.note && (
                                                <div className="text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">{item.note}</div>
                                            )}
                                        </div>
                                        <div className="flex items-center gap-1">
                                            <span className="text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">{item.status}</span>
                                            {nextStatus[item.status] && (
                                                <button
                                                    type="button"
                                                    className="rounded border dark:border-zinc-700 px-2 py-1 text-xs"
                                                    onClick={() => {
                                                        setStatus.setData('item_id', item.id);
                                                        setStatus.setData('status', nextStatus[item.status]);
                                                        setStatus.patch('/kitchen/items');
                                                    }}
                                                >
                                                    {nextStatus[item.status]}
                                                </button>
                                            )}
                                        </div>
                                    </li>
                                ))}
                            </ul>

                            {ticket.status === 'ready' && (
                                <form
                                    className="mt-2"
                                    method="post"
                                    action={`/kitchen/${ticket.id}/clear`}
                                    onSubmit={(e) => e.preventDefault()}
                                >
                                    <button
                                        type="submit"
                                        className="rounded border dark:border-zinc-700 px-2 py-1 text-xs"
                                        onClick={() => {
                                            const form = document.createElement('form');
                                            form.method = 'post';
                                            form.action = `/kitchen/${ticket.id}/clear`;
                                            form.submit();
                                        }}
                                    >
                                        Tutup
                                    </button>
                                </form>
                            )}
                        </div>
                    ))}
                </div>
            </div>
        </>
    );
}
