import { Head } from '@inertiajs/react';
import { useState } from 'react';
import Badge, { type BadgeTone } from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import { buttonStyles } from '@/components/ui/Button';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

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

const tone: Record<string, BadgeTone> = {
    submitted: 'warning',
    accepted: 'primary',
    rejected: 'danger',
    settled: 'success',
};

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
            <PageHeader
                title={
                    <span className="flex items-center gap-3">
                        Meja {order.dine_table_id}
                        <Badge tone={tone[order.status] ?? 'slate'}>{order.status}</Badge>
                    </span>
                }
                description="Pesanan makan di tempat."
            />

            <div className="mt-6 space-y-6">
                <Table.Card title="Item" description={`${items.length} item`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Produk</Table.Th>
                                <Table.Th align="right">Qty</Table.Th>
                                <Table.Th align="right">Harga</Table.Th>
                                <Table.Th>Catatan</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {items.length === 0 ? (
                                <Table.Empty colSpan={4} message="Belum ada item." />
                            ) : (
                                items.map((item) => (
                                    <Table.Tr key={item.id}>
                                        <Table.Td>#{item.product_id}</Table.Td>
                                        <Table.Td align="right">{item.qty}</Table.Td>
                                        <Table.Td align="right">{rupiah(item.price)}</Table.Td>
                                        <Table.Td>{item.note ?? '-'}</Table.Td>
                                    </Table.Tr>
                                ))
                            )}
                        </Table.Tbody>
                    </Table>
                </Table.Card>

                <div className="flex items-center justify-between text-sm font-medium">
                    <span>Subtotal</span>
                    <span>{rupiah(order.subtotal)}</span>
                </div>

                {order.status === 'submitted' && (
                    <div className="flex gap-2">
                        <Button
                            disabled={busy}
                            onClick={() => send(`/dine/${order.id}/accept`, {})}
                        >
                            Terima
                        </Button>
                        <Button
                            variant="secondary"
                            disabled={busy}
                            onClick={() => send(`/dine/${order.id}/reject`, {})}
                        >
                            Tolak
                        </Button>
                    </div>
                )}

                {order.status === 'accepted' && (
                    <div>
                        <Button
                            disabled={busy}
                            onClick={() =>
                                send(`/dine/${order.id}/settle`, {
                                    payment_method: 'cash',
                                    tendered: String(order.subtotal),
                                })
                            }
                        >
                            Bayar di meja (tunai)
                        </Button>
                    </div>
                )}

                {order.status === 'settled' && order.transaction_id && (
                    <a
                        href={`/transactions/${order.transaction_id}`}
                        className={buttonStyles({ variant: 'secondary' })}
                    >
                        Lihat struk →
                    </a>
                )}
            </div>
        </>
    );
}