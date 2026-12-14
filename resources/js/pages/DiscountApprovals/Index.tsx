import { Head, useForm } from '@inertiajs/react';
import { IconReceipt } from '@tabler/icons-react';
import { useTranslation } from 'react-i18next';
import PageHeader from '@/components/ui/PageHeader';
import Table from '@/components/ui/Table';
import Button from '@/components/ui/Button';
import Badge from '@/components/ui/Badge';

interface ApprovalTransaction {
    id: number;
    invoice: string;
    manual_discount: number;
    grand_total: number;
    cashier: { name: string } | null;
    customer: { name: string } | null;
    created_at: string;
}

interface Props {
    transactions: ApprovalTransaction[];
}

const rupiah = (value: number) => new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(value);

export default function Index({ transactions }: Props) {
    const { t } = useTranslation();

    const approve = useForm({});
    const deny = useForm({});

    return (
        <>
            <Head title={t('discount_approvals.title')} />
            <PageHeader title={t('discount_approvals.title')} description={t('discount_approvals.description')} />

            <div className="mt-6">
                <Table.Card icon={<IconReceipt size={18} />} title={t('discount_approvals.pending')} description={`${transactions.length} menunggu`}>
                    <Table>
                        <Table.Thead>
                            <Table.Tr>
                                <Table.Th>Invoice</Table.Th>
                                <Table.Th>Kasir</Table.Th>
                                <Table.Th>Pelanggan</Table.Th>
                                <Table.Th>Diskon</Table.Th>
                                <Table.Th>Total</Table.Th>
                                <Table.Th>Aksi</Table.Th>
                            </Table.Tr>
                        </Table.Thead>
                        <Table.Tbody>
                            {transactions.length === 0 ? (
                                <Table.Empty colSpan={6} message={t('discount_approvals.empty')} />
                            ) : (
                                transactions.map((transaction) => (
                                    <Table.Tr key={transaction.id}>
                                        <Table.Td className="font-medium">{transaction.invoice}</Table.Td>
                                        <Table.Td>{transaction.cashier?.name ?? '-'}</Table.Td>
                                        <Table.Td>{transaction.customer?.name ?? '-'}</Table.Td>
                                        <Table.Td>
                                            <Badge tone="warning">{rupiah(transaction.manual_discount)}</Badge>
                                        </Table.Td>
                                        <Table.Td>{rupiah(transaction.grand_total)}</Table.Td>
                                        <Table.Td>
                                            <div className="flex gap-2">
                                                <Button
                                                    size="sm"
                                                    onClick={() => approve.post(`/discount-approvals/${transaction.id}/approve`)}
                                                    loading={approve.processing}
                                                >
                                                    {t('discount_approvals.approve')}
                                                </Button>
                                                <Button
                                                    size="sm"
                                                    variant="danger"
                                                    onClick={() => deny.post(`/discount-approvals/${transaction.id}/deny`)}
                                                    loading={deny.processing}
                                                >
                                                    {t('discount_approvals.deny')}
                                                </Button>
                                            </div>
                                        </Table.Td>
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