import { Head, useForm } from '@inertiajs/react';
import { IconAdjustmentsHorizontal } from '@tabler/icons-react';
import Badge from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Field from '@/components/ui/Field';
import Input from '@/components/ui/Input';
import PageHeader from '@/components/ui/PageHeader';
import Select from '@/components/ui/Select';
import Table from '@/components/ui/Table';

interface Modifier {
    id: number;
    name: string;
    price_delta: number;
    is_default: boolean;
}

interface Group {
    id: number;
    name: string;
    selection_type: string;
    min_select: number;
    max_select: number;
    modifiers: Modifier[];
}

interface Props {
    groups: Group[];
}

export default function Index({ groups }: Props) {
    const group = useForm({ name: '', selection_type: 'single', min_select: 0, max_select: 1 });
    const option = useForm({ group_id: 0, name: '', price_delta: 0, is_default: false });

    return (
        <>
            <Head title="Modifier Menu" />
            <PageHeader title="Modifier Menu" description="Kelompokkan modifier per grup menu." />

            <div className="mt-6 space-y-6">
                <Card title="Tambah grup">
                    <form
                        className="flex flex-wrap items-end gap-3"
                        onSubmit={(e) => {
                            e.preventDefault();
                            group.post('/modifiers', { preserveScroll: true, onSuccess: () => group.reset() });
                        }}
                    >
                        <Field label="Nama grup">
                            <Input
                                value={group.data.name}
                                onChange={(e) => group.setData('name', e.target.value)}
                                placeholder="Nama grup (cth: Ukuran)"
                            />
                        </Field>
                        <Field label="Tipe pilihan">
                            <Select
                                value={group.data.selection_type}
                                onChange={(e) => group.setData('selection_type', e.target.value)}
                                className="w-36"
                            >
                                <option value="single">Single</option>
                                <option value="multiple">Multiple</option>
                            </Select>
                        </Field>
                        <Button type="submit" loading={group.processing}>
                            Tambah grup
                        </Button>
                    </form>
                </Card>

                {groups.map((g) => (
                    <Card
                        key={g.id}
                        title={g.name}
                        description={`Pengaturan: ${g.selection_type}`}
                        icon={<IconAdjustmentsHorizontal size={18} />}
                    >
                        <Table>
                            <Table.Thead>
                                <Table.Tr>
                                    <Table.Th>Modifier</Table.Th>
                                    <Table.Th align="right">Delta harga</Table.Th>
                                </Table.Tr>
                            </Table.Thead>
                            <Table.Tbody>
                                {g.modifiers.length === 0 ? (
                                    <Table.Empty colSpan={2} message="Belum ada modifier." />
                                ) : (
                                    g.modifiers.map((modifier) => (
                                        <Table.Tr key={modifier.id}>
                                            <Table.Td>
                                                <div className="flex items-center gap-2">
                                                    {modifier.name}
                                                    {modifier.is_default && <Badge tone="primary">default</Badge>}
                                                </div>
                                            </Table.Td>
                                            <Table.Td align="right">
                                                {modifier.price_delta >= 0 ? '+' : ''}
                                                {modifier.price_delta}
                                            </Table.Td>
                                        </Table.Tr>
                                    ))
                                )}
                            </Table.Tbody>
                        </Table>

                        <form
                            className="mt-4 flex flex-wrap items-end gap-3"
                            onSubmit={(e) => {
                                e.preventDefault();
                                option.setData('group_id', g.id);
                                option.post('/modifiers/options', { preserveScroll: true });
                            }}
                        >
                            <Field label="Nama opsi">
                                <Input
                                    value={option.data.name}
                                    onChange={(e) => option.setData('name', e.target.value)}
                                    placeholder="Nama opsi"
                                />
                            </Field>
                            <Field label="Delta">
                                <Input
                                    type="number"
                                    value={option.data.price_delta}
                                    onChange={(e) => option.setData('price_delta', Number(e.target.value))}
                                    placeholder="Delta"
                                    className="w-28"
                                />
                            </Field>
                            <Button type="submit" variant="secondary" loading={option.processing}>
                                Tambah opsi
                            </Button>
                        </form>
                    </Card>
                ))}
            </div>
        </>
    );
}