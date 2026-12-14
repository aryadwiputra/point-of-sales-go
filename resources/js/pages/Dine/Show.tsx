import { Head } from '@inertiajs/react';
import { useState } from 'react';

function xsrfToken(): string | null {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);

    return match ? decodeURIComponent(match[1]) : null;
}

// postForm sends a CSRF-protected form post from a button.
async function postForm(url: string, data: Record<string, string>) {
    const body = new URLSearchParams(data);
    const headers: Record<string, string> = { 'Content-Type': 'application/x-www-form-urlencoded' };
    const token = xsrfToken();
    if (token) headers['X-XSRF-TOKEN'] = token;

    return fetch(url, { method: 'POST', headers, body });
}

interface Item {
    id: number;
    product_id: number;
    qty: number;
    price: number;
    note: string | null;
}

interface Order {
    id: number;
    dine_table_id: number;
    status: string;
    subtotal: number;
    item_count: number;
    payment_method: string | null;
    payment_status: string | null;
    transaction_id: number | null;
}

interface Props {
    order: Order;
    items: Item[];
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Show({ order, items }: Props) {
    const [busy, setBusy] = useState(false);

    const send = async (action: string, data: Record<string, string>) => {
        setBusy(true);

        await postForm(action, data);

        window.location.reload();
    };

    return (
        <>
            <Head title={`Meja ${order.dine_table_id}`} />
            <div className="p-6">
                <h1 className="text-xl font-medium">
                    Meja {order.dine_table_id}{' '}
                    <span className="text-sm text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">({order.status})</span>
                </h1>

                <table className="mt-4 w-full text-sm">
                    <thead>
                        <tr className="border-b text-left text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                            <th className="py-2">Produk</th>
                            <th className="py-2 text-right">Qty</th>
                            <th className="py-2 text-right">Harga</th>
                            <th className="py-2">Catatan</th>
                        </tr>
                    </thead>
                    <tbody>
                        {items.map((item) => (
                            <tr key={item.id} className="border-b">
                                <td className="py-2">#{item.product_id}</td>
                                <td className="py-2 text-right">{item.qty}</td>
                                <td className="py-2 text-right">{rupiah(item.price)}</td>
                                <td className="py-2">{item.note ?? '-'}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>

                <div className="mt-4 flex justify-between text-sm font-medium">
                    <span>Subtotal</span>
                    <span>{rupiah(order.subtotal)}</span>
                </div>

                {order.status === 'submitted' && (
                    <div className="mt-4 flex gap-2">
                        <button
                            type="button"
                            disabled={busy}
                            className="rounded-lg bg-zinc-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                            onClick={() => send(`/dine/${order.id}/accept`, {})}
                        >
                            Terima
                        </button>
                        <button
                            type="button"
                            disabled={busy}
                            className="rounded-lg border dark:border-zinc-700 px-3 py-2 text-sm disabled:opacity-50"
                            onClick={() => send(`/dine/${order.id}/reject`, {})}
                        >
                            Tolak
                        </button>
                    </div>
                )}

                {order.status === 'accepted' && (
                    <div className="mt-4">
                        <button
                            type="button"
                            disabled={busy}
                            className="rounded-lg bg-zinc-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                            onClick={() =>
                                send(`/dine/${order.id}/settle`, {
                                    payment_method: 'cash',
                                    tendered: String(order.subtotal),
                                })
                            }
                        >
                            Bayar di meja (tunai)
                        </button>
                    </div>
                )}

                {order.status === 'settled' && order.transaction_id && (
                    <a
                        href={`/transactions/${order.transaction_id}`}
                        className="mt-4 inline-block rounded-lg border dark:border-zinc-700 px-3 py-2 text-sm"
                    >
                        Lihat struk →
                    </a>
                )}
            </div>
        </>
    );
}
