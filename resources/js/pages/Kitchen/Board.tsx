import { Head } from '@inertiajs/react';
import { useForm } from '@inertiajs/react';
import Badge, { type BadgeTone } from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import PageHeader from '@/components/ui/PageHeader';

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

const tone: Record<string, BadgeTone> = {
    queued: 'warning',
    cooking: 'primary',
    ready: 'success',
    cancelled: 'danger',
    open: 'warning',
    closed: 'success',
};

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
            <PageHeader
                title="Kitchen Display"
                description={`Perbarui status item per ticket.`}
                actions={<Badge tone="slate">{tickets.length} ticket</Badge>}
            />

            <div className="mt-6 grid grid-cols-2 gap-4">
                {tickets.map((ticket) => (
                    <Card
                        key={ticket.id}
                        title={`#${ticket.id}`}
                        description={ticket.placed_at ?? undefined}
                        icon={<Badge tone={tone[ticket.status] ?? 'slate'}>{ticket.status}</Badge>}
                    >
                        <ul className="space-y-2">
                            {ticket.items.map((item) => (
                                <li key={item.id} className="flex items-center justify-between gap-2 text-sm">
                                    <div>
                                        <div>{item.product_name} × {item.qty}</div>
                                        {item.modifiers_text && (
                                            <div className="text-xs text-slate-500 dark:text-slate-400">{item.modifiers_text}</div>
                                        )}
                                        {item.note && (
                                            <div className="text-xs text-slate-500 dark:text-slate-400">{item.note}</div>
                                        )}
                                    </div>
                                    <div className="flex items-center gap-1">
                                        <span className="text-xs text-slate-500 dark:text-slate-400">{item.status}</span>
                                        {nextStatus[item.status] && (
                                            <Button
                                                size="sm"
                                                variant="secondary"
                                                onClick={() => {
                                                    setStatus.setData('item_id', item.id);
                                                    setStatus.setData('status', nextStatus[item.status]);
                                                    setStatus.patch('/kitchen/items');
                                                }}
                                            >
                                                {nextStatus[item.status]}
                                            </Button>
                                        )}
                                    </div>
                                </li>
                            ))}
                        </ul>

                        {ticket.status === 'ready' && (
                            <form
                                className="mt-3"
                                method="post"
                                action={`/kitchen/${ticket.id}/clear`}
                                onSubmit={(e) => e.preventDefault()}
                            >
                                <Button
                                    size="sm"
                                    variant="secondary"
                                    onClick={() => {
                                        const form = document.createElement('form');
                                        form.method = 'post';
                                        form.action = `/kitchen/${ticket.id}/clear`;
                                        form.submit();
                                    }}
                                >
                                    Tutup
                                </Button>
                            </form>
                        )}
                    </Card>
                ))}
            </div>
        </>
    );
}