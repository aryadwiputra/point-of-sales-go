import { Head } from '@inertiajs/react';
import { useForm } from '@inertiajs/react';
import Badge, { type BadgeTone } from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Field from '@/components/ui/Field';
import Input from '@/components/ui/Input';
import Select from '@/components/ui/Select';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Opname {
    id: number;
    code: string;
    status: string;
    warehouse_id: number | null;
}

interface Item {
    id: number;
    product_id: number;
    system_stock: number;
    physical_stock: number | null;
    difference: number | null;
}

interface Product {
    id: number;
    name: string;
}

interface Props {
    opname: Opname;
    items: Item[];
    products: Product[];
}

const tone: Record<string, BadgeTone> = {
    draft: 'warning',
    finalized: 'success',
};

export default function Show({ opname, items, products }: Props) {
    const addItem = useForm({ opname_id: opname.id, product_id: 0 });
    const setStock = useForm({ item_id: 0, physical_stock: 0, reason: '' });

    const counted = items.filter((item) => item.physical_stock !== null).length;

    return (
        <>
            <Head title={opname.code} />
            <PageHeader
                title={
                    <span className="flex items-center gap-3">
                        {opname.code}
                        <Badge tone={tone[opname.status] ?? 'slate'}>{opname.status}</Badge>
                    </span>
                }
                description="Hitung stok fisik lalu finalisasi untuk menyesuaikan stok sistem."
            />

            <div className="mt-6 space-y-6">
                {opname.status === 'draft' && (
                    <Card title="Tambah item">
                        <form
                            className="flex flex-wrap items-end gap-3"
                            onSubmit={(e) => {
                                e.preventDefault();
                                addItem.post('/stock-opnames/items', {
                                    preserveScroll: true,
                                    onSuccess: () => addItem.reset(),
                                });
                            }}
                        >
                            <Field label="Produk" className="w-64">
                                <Select
                                    value={addItem.data.product_id}
                                    onChange={(e) => addItem.setData('product_id', Number(e.target.value))}
                                    fullWidth={false}
                                    className="w-64"
                                >
                                    <option value={0}>Pilih produk</option>
                                    {products.map((product) => (
                                        <option key={product.id} value={product.id}>
                                            {product.name}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                            <Button type="submit" loading={addItem.processing}>
                                Tambahkan ({counted}/{items.length})
                            </Button>
                        </form>
                    </Card>
                )}

                <Table.Card title="Item" description={`${items.length} item`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Produk</Table.Th>
                                <Table.Th align="right">Stok sistem</Table.Th>
                                <Table.Th align="right">Stok fisik</Table.Th>
                                <Table.Th align="right">Selisih</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {items.length === 0 ? (
                                <Table.Empty colSpan={4} message="Belum ada item." />
                            ) : (
                                items.map((item) => (
                                    <Table.Tr key={item.id}>
                                        <Table.Td>#{item.product_id}</Table.Td>
                                        <Table.Td align="right">{item.system_stock}</Table.Td>
                                        <Table.Td align="right">
                                            {opname.status === 'draft' ? (
                                                <Input
                                                    type="number"
                                                    className="w-20 text-right"
                                                    defaultValue={item.physical_stock ?? ''}
                                                    onBlur={(e) => {
                                                        setStock.setData('item_id', item.id);
                                                        setStock.setData('physical_stock', Number(e.target.value));
                                                        setStock.patch(`/stock-opnames/items/${item.id}`);
                                                    }}
                                                />
                                            ) : (
                                                item.physical_stock
                                            )}
                                        </Table.Td>
                                        <Table.Td align="right">
                                            {item.difference !== null ? item.difference : '-'}
                                        </Table.Td>
                                    </Table.Tr>
                                ))
                            )}
                        </Table.Tbody>
                    </Table>
                </Table.Card>

                {opname.status === 'draft' && (
                    <Card title="Finalisasi">
                        <form
                            method="post"
                            action={`/stock-opnames/${opname.id}/finalize`}
                            onSubmit={(e) => e.preventDefault()}
                        >
                            <Button
                                type="submit"
                                onClick={() => {
                                    const form = document.createElement('form');
                                    form.method = 'post';
                                    form.action = `/stock-opnames/${opname.id}/finalize`;
                                    form.submit();
                                }}
                            >
                                Finalisasi
                            </Button>
                        </form>
                    </Card>
                )}
            </div>
        </>
    );
}