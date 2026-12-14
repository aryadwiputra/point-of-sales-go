import { Head, useForm, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { enqueue, flushQueue, isOnline, newClientUUID, readQueue } from '../offline';

interface ModifierOption {
    id: number;
    modifier_group_id: number;
    name: string;
    price_delta: number;
    is_default: boolean;
    is_active: boolean;
}

interface ModifierGroup {
    id: number;
    name: string;
    selection_type: string;
    min_select: number;
    max_select: number;
    is_active: boolean;
    sort_order: number;
    modifiers: ModifierOption[];
}

interface ProductModifierGroup {
    id: number;
    product_id: number;
    modifier_group_id: number;
}

interface Customer {
    id: number;
    name: string;
    is_loyalty_member: boolean;
}

interface Product {
    id: number;
    name: string;
    price: number;
    sku: string | null;
}

interface CartModifier {
    id: number;
    modifier_id: number;
    modifier_group_id: number;
    name: string;
    price_delta: number;
}

interface CartLine {
    id: number;
    product_id: number;
    qty: number;
    price: number;
    note?: string | null;
    modifiers: CartModifier[];
}

interface Shift {
    id: number;
    opening_cash: number;
}

interface Props {
    products: Product[];
    carts: CartLine[];
    modifierGroups: ModifierGroup[];
    productGroups: ProductModifierGroup[];
    customers: Customer[];
    creditByCustomer?: Record<string, number>;
    shift: Shift | null;
    gatewayReady?: boolean;
}

const rupiah = (value: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

// groupsFor maps product id → the modifier groups attached to it.
function groupsFor(productGroups: ProductModifierGroup[], productId: number, groups: ModifierGroup[]) {
    const ids = productGroups
        .filter((link) => link.product_id === productId)
        .map((link) => link.modifier_group_id);

    return groups.filter((group) => ids.includes(group.id));
}

export default function POS({ products, carts, modifierGroups, productGroups, customers, creditByCustomer = {}, shift, gatewayReady }: Props) {
    const { t } = useTranslation();

    const add = useForm({ product_id: 0, qty: 1, modifiers: [] as { modifier_id: number; modifier_group_id: number }[] });
    const update = useForm({ cart_id: 0, qty: 1 });
    const checkout = useForm({ payment_method: 'cash', tendered: 0, note: null as string | null, order_type: 'in_store', client_uuid: '', customer_id: null as number | null, use_credit: false });

    const total = carts.reduce((sum, line) => sum + line.qty * line.price, 0);

    // Modifier picker state: which product is open and what is selected.
    const [pickerProduct, setPickerProduct] = useState<number | null>(null);
    const [picked, setPicked] = useState<{ modifier_id: number; modifier_group_id: number; price_delta: number }[]>([]);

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

    const openPicker = (product: Product) => {
        const groups = groupsFor(productGroups, product.id, modifierGroups);
        if (groups.length === 0) {
            add.setData('product_id', product.id);
            add.setData('qty', 1);
            add.setData('modifiers', []);
            add.post('/pos/cart', { preserveScroll: true });

            return;
        }

        setPicked([]);
        setPickerProduct(product.id);
    };

    const toggleOption = (group: ModifierGroup, option: ModifierOption) => {
        setPicked((current) => {
            const others = current.filter((item) => item.modifier_group_id !== group.id);
            const existing = current.find((item) => item.modifier_id === option.id);

            if (existing) return others;

            const slots = group.max_select || 1;
            if (group.selection_type === 'single' || others.length >= slots) {
                return [...others, { modifier_id: option.id, modifier_group_id: group.id, price_delta: option.price_delta }];
            }

            return [...others, { modifier_id: option.id, modifier_group_id: group.id, price_delta: option.price_delta }];
        });
    };

    const confirmPicker = () => {
        if (pickerProduct === null) return;

        add.setData('product_id', pickerProduct);
        add.setData('qty', 1);
        add.setData('modifiers', picked.map((item) => ({ modifier_id: item.modifier_id, modifier_group_id: item.modifier_group_id })));
        add.post('/pos/cart', { preserveScroll: true });
        setPickerProduct(null);
        setPicked([]);
    };

    const pickerGroups = pickerProduct !== null ? groupsFor(productGroups, pickerProduct, modifierGroups) : [];
    const pickerProductData = products.find((product) => product.id === pickerProduct);
    const pickerDelta = picked.reduce((sum, item) => sum + item.price_delta, 0);

    return (
        <>
            <Head title={t('pos.title')} />
            <div className="grid min-h-screen grid-cols-3 gap-4 p-6">
                <div className="col-span-2">
                    <h1 className="text-xl font-medium">{t('pos.title')}</h1>
                    {!shift && <p className="mt-2 text-sm text-red-500">{t('pos.shift_not_open')}</p>}
                    <div className="mt-4 grid grid-cols-3 gap-3">
                        {products.map((product) => {
                            const hasGroups = groupsFor(productGroups, product.id, modifierGroups).length > 0;

                            return (
                                <button
                                    key={product.id}
                                    type="button"
                                    disabled={!shift}
                                    className="rounded-lg border dark:border-zinc-700 p-3 text-left disabled:opacity-50"
                                    onClick={() => openPicker(product)}
                                >
                                    <div className="text-sm font-medium">{product.name}</div>
                                    <div className="text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">{rupiah(product.price)}</div>
                                    {hasGroups && <div className="mt-1 text-xs text-zinc-400 dark:text-zinc-500">{t('pos.options_available')}</div>}
                                </button>
                            );
                        })}
                    </div>
                </div>

                <div className="rounded-lg border dark:border-zinc-700 p-4">
                    <div className="flex items-center justify-between">
                        <h2 className="text-sm font-medium">{t('pos.cart')}</h2>
                        {pendingCount > 0 && (
                            <span className="rounded-full bg-amber-100 dark:bg-amber-900 px-2 py-0.5 text-xs text-amber-800 dark:text-amber-200">
                                {t('pos.pending_sync', { count: pendingCount })}
                            </span>
                        )}
                    </div>
                    <ul className="mt-3 space-y-2">
                        {carts.map((line) => (
                            <li key={line.id} className="flex items-center justify-between gap-2 text-sm">
                                <span className="flex-1">
                                    #{line.product_id} × {line.qty}
                                    {line.modifiers?.length > 0 && (
                                        <span className="ml-1 text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                                            ({line.modifiers.map((modifier) => modifier.name).join(', ')})
                                        </span>
                                    )}
                                </span>
                                <input
                                    type="number"
                                    className="w-16 rounded border dark:border-zinc-700 px-1 text-right"
                                    defaultValue={line.qty}
                                    onBlur={(event) => {
                                        const qty = Number(event.target.value);
                                        if (qty !== line.qty) {
                                            update.setData('cart_id', line.id);
                                            update.setData('qty', qty);
                                            update.post('/pos/cart', { preserveScroll: true });
                                        }
                                    }}
                                />
                                <span className="w-24 text-right">{rupiah(line.qty * line.price)}</span>
                            </li>
                        ))}
                        {carts.length === 0 && <li className="text-sm text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">{t('pos.empty_cart')}</li>}
                    </ul>

                    <div className="mt-4 space-y-2 border-t pt-3 text-sm">
                        <div className="flex justify-between font-medium">
                            <span>{t('pos.total')}</span>
                            <span>{rupiah(total)}</span>
                        </div>

                        <label className="block">
                            <span className="text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">{t('pos.payment_method')}</span>
                            <select
                                className="mt-1 w-full rounded border dark:border-zinc-700 p-2"
                                value={checkout.data.payment_method}
                                onChange={(event) => checkout.setData('payment_method', event.target.value)}
                            >
                                <option value="cash">{t('pos.cash')}</option>
                                <option value="bank_transfer">{t('pos.bank_transfer')}</option>
                                {gatewayReady && <option value="qris">{t('pos.qris')}</option>}
                                {gatewayReady && <option value="midtrans">{t('pos.midtrans')}</option>}
                                {gatewayReady && <option value="xendit">{t('pos.xendit')}</option>}
                            </select>
                        </label>

                        {checkout.data.payment_method === 'cash' && (
                            <label className="block">
                                <span className="text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">{t('pos.cash_received')}</span>
                                <input
                                    type="number"
                                    className="mt-1 w-full rounded border dark:border-zinc-700 p-2"
                                    value={checkout.data.tendered}
                                    onChange={(event) => checkout.setData('tendered', Number(event.target.value))}
                                />
                            </label>
                        )}

                        {customers.length > 0 && (
                            <label className="block">
                                <span className="text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">{t('pos.customer_optional')}</span>
                                <select
                                    className="mt-1 w-full rounded border dark:border-zinc-700 p-2"
                                    value={checkout.data.customer_id ?? ''}
                                    onChange={(event) =>
                                        checkout.setData('customer_id', event.target.value ? Number(event.target.value) : null)
                                    }
                                >
                                    <option value="">{t('pos.walk_in')}</option>
                                    {customers.map((customer) => {
                                        const credit = creditByCustomer[String(customer.id)] ?? 0;

                                        return (
                                            <option key={customer.id} value={customer.id}>
                                                {customer.name}
                                                {customer.is_loyalty_member ? t('pos.member') : ''}
                                                {credit > 0 ? t('pos.credit_suffix', { amount: rupiah(credit) }) : ''}
                                            </option>
                                        );
                                    })}
                                </select>
                            </label>
                        )}

                        {checkout.data.customer_id !== null && (creditByCustomer[String(checkout.data.customer_id)] ?? 0) > 0 && (
                            <label className="flex items-center gap-2 text-xs">
                                <input
                                    type="checkbox"
                                    checked={checkout.data.use_credit}
                                    onChange={(event) => checkout.setData('use_credit', event.target.checked)}
                                />
                                {t('pos.use_credit')}
                            </label>
                        )}

                        <button
                            type="button"
                            disabled={!shift || carts.length === 0}
                            className="w-full rounded-lg bg-zinc-900 px-3 py-2 text-white disabled:opacity-50"
                            onClick={() => {
                                checkout.setData('client_uuid', newClientUUID());
                                checkout.post('/pos/checkout');
                            }}
                        >
                            {t('pos.checkout')}
                        </button>
                    </div>
                </div>
            </div>

            {pickerProduct !== null && (
                <div className="fixed inset-0 flex items-center justify-center bg-black/30 p-4">
                    <div className="w-full max-w-md rounded-lg border dark:border-zinc-700 bg-white dark:bg-zinc-900 p-4">
                        <div className="flex items-center justify-between">
                            <h3 className="text-sm font-medium">
                                {pickerProductData?.name}
                                <span className="ml-1 text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">{rupiah(pickerProductData?.price ?? 0)}</span>
                            </h3>
                            <button type="button" className="text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500" onClick={() => setPickerProduct(null)}>
                                {t('pos.close')}
                            </button>
                        </div>

                        {pickerGroups.map((group) => (
                            <div key={group.id} className="mt-3">
                                <div className="text-xs font-medium text-zinc-600 dark:text-zinc-300">
                                    {group.name}
                                    {group.max_select > 1 ? t('pos.choose_max', { max: group.max_select }) : ''}
                                </div>
                                <div className="mt-1 flex flex-wrap gap-1">
                                    {group.modifiers
                                        .filter((option) => option.is_active)
                                        .map((option) => {
                                            const active = picked.some((item) => item.modifier_id === option.id);

                                            return (
                                                <button
                                                    key={option.id}
                                                    type="button"
                                                    className={`rounded border dark:border-zinc-700 px-2 py-1 text-xs ${active ? 'border-zinc-900 bg-zinc-900 text-white' : ''}`}
                                                    onClick={() => toggleOption(group, option)}
                                                >
                                                    {option.name}
                                                    {option.price_delta !== 0 ? ` (${t('pos.modifier_suffix', { amount: rupiah(option.price_delta) })})` : ''}
                                                </button>
                                            );
                                        })}
                                </div>
                            </div>
                        ))}

                        <div className="mt-4 flex items-center justify-between border-t pt-3">
                            <span className="text-xs text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                                {picked.length > 0 ? t('pos.selected', { count: picked.length }) : t('pos.no_options')}
                                {pickerDelta !== 0 && ` (+${rupiah(pickerDelta)})`}
                            </span>
                            <button
                                type="button"
                                className="rounded-lg bg-zinc-900 px-3 py-1.5 text-sm text-white"
                                onClick={confirmPicker}
                            >
                                {t('pos.add')}
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </>
    );
}
