import { Head, useForm } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import Badge from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Checkbox from '@/components/ui/Checkbox';
import Input from '@/components/ui/Input';
import Modal from '@/components/ui/Modal';
import Select from '@/components/ui/Select';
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
    const checkout = useForm({ payment_method: 'cash', tendered: 0, note: null as string | null, order_type: 'in_store', client_uuid: '', customer_id: null as number | null, use_credit: false, manual_discount: 0 });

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
            <div className="grid grid-cols-3 gap-4">
                <div className="col-span-2">
                    {!shift && <p className="mb-2 text-sm text-danger-600 dark:text-danger-400">{t('pos.shift_not_open')}</p>}
                    <div className="mt-4 grid grid-cols-3 gap-3">
                        {products.map((product) => {
                            const hasGroups = groupsFor(productGroups, product.id, modifierGroups).length > 0;

                            return (
                                <Button
                                    key={product.id}
                                    variant="secondary"
                                    size="sm"
                                    fullWidth
                                    className="h-auto flex-col items-start gap-0.5 py-2.5"
                                    disabled={!shift}
                                    onClick={() => openPicker(product)}
                                >
                                    <span className="text-sm font-medium">{product.name}</span>
                                    <span className="text-xs font-normal text-slate-500 dark:text-slate-400">{rupiah(product.price)}</span>
                                    {hasGroups && <span className="text-xs font-normal text-slate-400 dark:text-slate-500">{t('pos.options_available')}</span>}
                                </Button>
                            );
                        })}
                    </div>
                </div>

                <Card title={t('pos.cart')} bodyClassName="p-4">
                    <div className="flex items-center justify-between">
                        <span className="sr-only">{t('pos.cart')}</span>
                        {pendingCount > 0 && <Badge tone="warning">{t('pos.pending_sync', { count: pendingCount })}</Badge>}
                    </div>
                    <ul className="mt-3 space-y-2">
                        {carts.map((line) => (
                            <li key={line.id} className="flex items-center justify-between gap-2 text-sm">
                                <span className="flex-1">
                                    #{line.product_id} × {line.qty}
                                    {line.modifiers?.length > 0 && (
                                        <span className="ml-1 text-xs text-slate-500 dark:text-slate-400">
                                            ({line.modifiers.map((modifier) => modifier.name).join(', ')})
                                        </span>
                                    )}
                                </span>
                                <Input
                                    type="number"
                                    className="w-16 px-1 text-right"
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
                        {carts.length === 0 && <li className="text-sm text-slate-500 dark:text-slate-400">{t('pos.empty_cart')}</li>}
                    </ul>

                    <div className="mt-4 space-y-3 border-t border-slate-200 pt-3 text-sm dark:border-slate-800">
                        <div className="flex justify-between font-medium">
                            <span>{t('pos.total')}</span>
                            <span>{rupiah(total - (checkout.data.manual_discount ?? 0))}</span>
                        </div>

                        <label className="block">
                            <span className="text-xs text-slate-500 dark:text-slate-400">{t('pos.manual_discount')}</span>
                            <Input
                                type="number"
                                className="mt-1"
                                value={checkout.data.manual_discount}
                                onChange={(event) => checkout.setData('manual_discount', Number(event.target.value))}
                            />
                        </label>

                        <label className="block">
                            <span className="text-xs text-slate-500 dark:text-slate-400">{t('pos.payment_method')}</span>
                            <Select
                                className="mt-1"
                                fullWidth
                                value={checkout.data.payment_method}
                                onChange={(event) => checkout.setData('payment_method', event.target.value)}
                            >
                                <option value="cash">{t('pos.cash')}</option>
                                <option value="bank_transfer">{t('pos.bank_transfer')}</option>
                                {gatewayReady && <option value="qris">{t('pos.qris')}</option>}
                                {gatewayReady && <option value="midtrans">{t('pos.midtrans')}</option>}
                                {gatewayReady && <option value="xendit">{t('pos.xendit')}</option>}
                            </Select>
                        </label>

                        {checkout.data.payment_method === 'cash' && (
                            <label className="block">
                                <span className="text-xs text-slate-500 dark:text-slate-400">{t('pos.cash_received')}</span>
                                <Input
                                    type="number"
                                    className="mt-1"
                                    value={checkout.data.tendered}
                                    onChange={(event) => checkout.setData('tendered', Number(event.target.value))}
                                />
                            </label>
                        )}

                        {customers.length > 0 && (
                            <label className="block">
                                <span className="text-xs text-slate-500 dark:text-slate-400">{t('pos.customer_optional')}</span>
                                <Select
                                    className="mt-1"
                                    fullWidth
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
                                </Select>
                            </label>
                        )}

                        {checkout.data.customer_id !== null && (creditByCustomer[String(checkout.data.customer_id)] ?? 0) > 0 && (
                            <label className="flex items-center gap-2 text-xs">
                                <Checkbox
                                    checked={checkout.data.use_credit}
                                    onChange={(event) => checkout.setData('use_credit', event.target.checked)}
                                />
                                {t('pos.use_credit')}
                            </label>
                        )}

                        <Button
                            fullWidth
                            loading={checkout.processing}
                            disabled={!shift || carts.length === 0}
                            onClick={() => {
                                checkout.setData('client_uuid', newClientUUID());
                                checkout.post('/pos/checkout');
                            }}
                        >
                            {t('pos.checkout')}
                        </Button>
                    </div>
                </Card>
            </div>

            {pickerProduct !== null && (
                <Modal
                    open={pickerProduct !== null}
                    onClose={() => setPickerProduct(null)}
                    size="lg"
                    title={pickerProductData?.name}
                    description={rupiah(pickerProductData?.price ?? 0)}
                >
                    {pickerGroups.map((group) => (
                        <div key={group.id} className="mt-3">
                            <div className="text-xs font-medium text-slate-600 dark:text-slate-300">
                                {group.name}
                                {group.max_select > 1 ? t('pos.choose_max', { max: group.max_select }) : ''}
                            </div>
                            <div className="mt-1 flex flex-wrap gap-1">
                                {group.modifiers
                                    .filter((option) => option.is_active)
                                    .map((option) => {
                                        const active = picked.some((item) => item.modifier_id === option.id);

                                        return (
                                            <Button
                                                key={option.id}
                                                variant={active ? 'primary' : 'secondary'}
                                                size="sm"
                                                className="text-xs"
                                                onClick={() => toggleOption(group, option)}
                                            >
                                                {option.name}
                                                {option.price_delta !== 0 ? ` (${t('pos.modifier_suffix', { amount: rupiah(option.price_delta) })})` : ''}
                                            </Button>
                                        );
                                    })}
                            </div>
                        </div>
                    ))}

                    <div className="mt-4 flex items-center justify-between border-t border-slate-200 pt-3 dark:border-slate-800">
                        <span className="text-xs text-slate-500 dark:text-slate-400">
                            {picked.length > 0 ? t('pos.selected', { count: picked.length }) : t('pos.no_options')}
                            {pickerDelta !== 0 && ` (+${rupiah(pickerDelta)})`}
                        </span>
                        <Button size="sm" onClick={confirmPicker}>
                            {t('pos.add')}
                        </Button>
                    </div>
                </Modal>
            )}
        </>
    );
}
