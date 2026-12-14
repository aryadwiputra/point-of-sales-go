import { Head, Link } from '@inertiajs/react';
import { useForm } from '@inertiajs/react';
import Badge, { type BadgeTone } from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import Field from '@/components/ui/Field';
import Select from '@/components/ui/Select';
import Table from '@/components/ui/Table';
import PageHeader from '@/components/ui/PageHeader';

interface Opname {
    id: number;
    code: string;
    status: string;
    warehouse_id: number | null;
}

interface Warehouse {
    id: number;
    code: string;
    name: string;
}

interface Props {
    opnames: Opname[];
    warehouses: Warehouse[];
}

const tone: Record<string, BadgeTone> = {
    draft: 'warning',
    finalized: 'success',
};

export default function Index({ opnames, warehouses }: Props) {
    const form = useForm({ warehouse_id: 0 });

    return (
        <>
            <Head title="Stock Opname" />
            <PageHeader title="Stock Opname" description="Sesi opname stok per gudang." />

            <div className="mt-6 space-y-6">
                <Table.Card
                    title="Buat sesi"
                    description="Pilih gudang, lalu buat sesi opname baru."
                >
                    <form
                        className="flex flex-wrap items-end gap-3"
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.post('/stock-opnames');
                        }}
                    >
                        <Field label="Gudang" className="w-56">
                            <Select
                                value={form.data.warehouse_id}
                                onChange={(e) => form.setData('warehouse_id', Number(e.target.value))}
                                fullWidth={false}
                                className="w-56"
                            >
                                <option value={0}>Pilih gudang</option>
                                {warehouses.map((warehouse) => (
                                    <option key={warehouse.id} value={warehouse.id}>
                                        {warehouse.code} — {warehouse.name}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                        <Button type="submit" loading={form.processing}>
                            Buat sesi
                        </Button>
                    </form>
                </Table.Card>

                <Table.Card title="Sesi opname" description={`${opnames.length} sesi`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Kode</Table.Th>
                                <Table.Th>Status</Table.Th>
                                <Table.Th>Gudang</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {opnames.length === 0 ? (
                                <Table.Empty colSpan={3} message="Belum ada sesi opname." />
                            ) : (
                                opnames.map((opname) => (
                                    <Table.Tr key={opname.id}>
                                        <Table.Td>
                                            <Link href={`/stock-opnames/${opname.id}`} className="underline">
                                                {opname.code}
                                            </Link>
                                        </Table.Td>
                                        <Table.Td>
                                            <Badge tone={tone[opname.status] ?? 'slate'}>{opname.status}</Badge>
                                        </Table.Td>
                                        <Table.Td>{opname.warehouse_id ?? '-'}</Table.Td>
                                    </Table.Tr>
                                ))
                            )}
                        </Table.Tbody>
                    </Table>
                </Table.Card>
            </div>
        </>
    );
}