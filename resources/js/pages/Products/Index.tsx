import { Head } from '@inertiajs/react';
import { IconBox } from '@tabler/icons-react';
import Card from '@/components/ui/Card';
import Field from '@/components/ui/Field';
import Input from '@/components/ui/Input';
import Select from '@/components/ui/Select';
import Button from '@/components/ui/Button';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';
import { useForm } from '@inertiajs/react';

interface Product {
    id: number;
    name: string;
    sku: string | null;
    price: number;
    cost: number;
}

interface Warehouse {
    id: number;
    name: string;
    code: string;
}

interface Category {
    id: number;
    name: string;
}

interface Props {
    products: Product[];
    warehouses: Warehouse[];
    categories: Category[];
}

export default function Index({ products, warehouses, categories }: Props) {
    const form = useForm({ name: '', sku: '', price: 0, cost: 0, category_id: 0 });

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        form.post('/products', { preserveScroll: true, onSuccess: () => form.reset() });
    };

    return (
        <>
            <Head title="Produk" />
            <PageHeader title="Produk" description="Katalog produk dan gudang tenant ini." />

            <div className="mt-6 space-y-6">
                <Card title="Tambah produk">
                    <form onSubmit={submit} className="flex flex-wrap items-end gap-3">
                        <Field label="Nama produk">
                            <Input value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} placeholder="Nama produk" />
                        </Field>
                        <Field label="SKU">
                            <Input value={form.data.sku} onChange={(e) => form.setData('sku', e.target.value)} placeholder="SKU" className="w-28" />
                        </Field>
                        <Field label="Harga">
                            <Input type="number" value={form.data.price} onChange={(e) => form.setData('price', Number(e.target.value))} className="w-32" />
                        </Field>
                        <Field label="Biaya">
                            <Input type="number" value={form.data.cost} onChange={(e) => form.setData('cost', Number(e.target.value))} className="w-32" />
                        </Field>
                        <Field label="Kategori">
                            <Select value={form.data.category_id} onChange={(e) => form.setData('category_id', Number(e.target.value))} className="w-44">
                                <option value={0}>Tanpa kategori</option>
                                {categories.map((category) => (
                                    <option key={category.id} value={category.id}>
                                        {category.name}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                        <Button type="submit" loading={form.processing}>
                            Tambah
                        </Button>
                    </form>
                </Card>

                <Table.Card icon={<IconBox size={18} />} title="Katalog" description={`${products.length} produk`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Nama</Table.Th>
                                <Table.Th>SKU</Table.Th>
                                <Table.Th align="right">Harga</Table.Th>
                                <Table.Th align="right">Biaya</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {products.length === 0 ? (
                                <Table.Empty colSpan={4} message="Belum ada produk." />
                            ) : (
                                products.map((product) => (
                                    <Table.Tr key={product.id}>
                                        <Table.Td>{product.name}</Table.Td>
                                        <Table.Td>{product.sku ?? '-'}</Table.Td>
                                        <Table.Td align="right">{product.price}</Table.Td>
                                        <Table.Td align="right">{product.cost}</Table.Td>
                                    </Table.Tr>
                                ))
                            )}
                        </Table.Tbody>
                    </Table>
                </Table.Card>

                <Card title="Gudang" description={`${warehouses.length} gudang`}>
                    <ul className="text-sm">
                        {warehouses.map((warehouse) => (
                            <li key={warehouse.id} className="border-b border-slate-100 py-1.5 last:border-0 dark:border-slate-800">
                                {warehouse.code} — {warehouse.name}
                            </li>
                        ))}
                    </ul>
                </Card>
            </div>
        </>
    );
}