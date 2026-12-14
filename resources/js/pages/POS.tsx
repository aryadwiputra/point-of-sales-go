import { Head, useForm, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { enqueue, flushQueue, isOnline, newClientUUID, readQueue } from '../offline';

interface Product {
    id: number;
    name: string;
    price: number;
    sku: string | null;
}

interface CartLine {
    id: number;
    product_id: number;
    qty: number;
    price: number;
    note?: string | null;
}

interface Shift {
    id: number;
    opening_cash: number;
}

interface Props {
    products: Product[];
    carts: CartLine[];
    shift: Shift | null;
    gatewayReady?: boolean;
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function POS({ products, carts, shift, gatewayReady }: Props) {
    const add = useForm({ product_id: 0, qty: 1 });
    const update = useForm({ cart_id: 0, qty: 1 });
    const checkout = useForm({ payment_method: 'cash', tendered: 0, note: null as string | null, order_type: 'in_store', client_uuid: '' });

    const total = carts.reduce((sum, line) => sum + line.qty * line.price, 0);

    const [pendingCount, setPendingCount] = useState(() => readQueue().length);

    // Flush queued offline checkouts when the device is (back) online and
    // whenever this page mounts.
    useEffect(() => {
        if (!isOnline()) return;

        flushQueue().then(() => setPendingCount(readQueue().length));

        const onOnline = () => {
            flushQueue().then(() => setPendingCount(readQueue().length));
        };
        window.addEventListener('online', onOnline);

        return () => window.removeEventListener('online', onOnline);
    }, []);

    return (
        <>
            <Head title="POS" />
            <div className="grid min-h-screen grid-cols-3 gap-4 p-6">
                <div className="col-span-2">
                    <h1 className="text-xl font-medium">Kasir</h1>
                    {!shift && <p className="mt-2 text-sm text-red-500">Shift kasir belum dibuka.</p>}
                    <div className="mt-4 grid grid-cols-3 gap-3">
                        {products.map((product) => (
                            <button
                                key={product.id}
                                type="button"
                                disabled={!shift}
                                className="rounded-lg border p-3 text-left disabled:opacity-50"
                                onClick={() => {
                                    add.setData('product_id', product.id);
                                    add.setData('qty', 1);
                                    add.post('/pos/cart', { preserveScroll: true });
                                }}
                            >
                                <div className="text-sm font-medium">{product.name}</div>
                                <div className="text-xs text-zinc-500">{rupiah(product.price)}</div>
                            </button>
                        ))}
                    </div>
                </div>

                <div className="rounded-lg border p-4">
                    <div className="flex items-center justify-between">
                        <h2 className="text-sm font-medium">Keranjang</h2>
                        {pendingCount > 0 && (
                            <span className="rounded-full bg-amber-100 px-2 py-0.5 text-xs text-amber-800">
                                {pendingCount} menunggu sinkron
                            </span>
                        )}
                    </div>
                    <ul className="mt-3 space-y-2">
                        {carts.map((line) => (
                            <li key={line.id} className="flex items-center justify-between gap-2 text-sm">
                                <span className="flex-1">#{line.product_id} × {line.qty}</span>
                                <input
                                    type="number"
                                    min={0}
                                    className="w-16 rounded border px-2 py-1 text-right"
                                    value={line.qty}
                                    onChange={(e) => {
                                        update.setData('cart_id', line.id);
                                        update.setData('qty', Number(e.target.value));
                                    }}
                                    onBlur={() => update.patch('/pos/cart', { preserveScroll: true })}
                                />
                                <span className="w-24 text-right">{rupiah(line.qty * line.price)}</span>
                            </li>
                        ))}
                    </ul>
                    <div className="mt-4 border-t pt-3">
                        <div className="flex justify-between text-sm font-medium">
                            <span>Total</span>
                            <span>{rupiah(total)}</span>
                        </div>
                        <form
                            className="mt-3 space-y-2"
                            onSubmit={(e) => {
                                e.preventDefault();
                                checkout.setData('tendered', total);

                                if (isOnline()) {
                                    checkout.setData('client_uuid', newClientUUID());
                                    checkout.post('/pos/checkout');

                                    return;
                                }

                                // Offline: queue the checkout for the next flush.
                                enqueue({
                                    client_uuid: newClientUUID(),
                                    lines: carts.map((line) => ({
                                        product_id: line.product_id,
                                        qty: line.qty,
                                        price: line.price,
                                        note: line.note ?? null,
                                    })),
                                    payment_method: checkout.data.payment_method,
                                    tendered: checkout.data.tendered,
                                    note: checkout.data.note ?? null,
                                    order_type: checkout.data.order_type,
                                });
                                setPendingCount(readQueue().length);
                            }}
                        >
                            <select
                                className="w-full rounded border px-2 py-1 text-sm"
                                value={checkout.data.payment_method}
                                onChange={(e) => checkout.setData('payment_method', e.target.value)}
                            >
                                <option value="cash">Tunai</option>
                                {gatewayReady && <option value="qris">QRIS</option>}
                                <option value="bank_transfer">Transfer bank</option>
                            </select>
                            <input
                                type="number"
                                min={0}
                                className="w-full rounded border px-2 py-1 text-sm"
                                placeholder="Uang diterima"
                                value={checkout.data.tendered}
                                onChange={(e) => checkout.setData('tendered', Number(e.target.value))}
                            />
                            <button
                                type="submit"
                                disabled={!shift || carts.length === 0}
                                className="w-full rounded-lg bg-zinc-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                            >
                                Checkout
                            </button>
                        </form>
                    </div>
                </div>
            </div>
        </>
    );
}
