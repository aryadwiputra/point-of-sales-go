import { usePage } from '@inertiajs/react';
import {
    IconLayoutDashboard,
    IconShoppingCart,
    IconReceipt,
    IconTable,
    IconToolsKitchen2,
    IconBox,
    IconUsers,
    IconTruckDelivery,
    IconAdjustmentsHorizontal,
    IconClipboardCheck,
    IconArrowsLeftRight,
    IconFileInvoice,
    IconTruckReturn,
    IconWallet,
    IconCreditCard,
    IconUsersGroup,
    IconTicket,
    IconHeart,
    IconReportAnalytics,
    IconClockHour6,
    IconFileSearch,
    IconRotate,
    IconSettings,
    IconPrinter,
    IconBrandWhatsapp,
    IconBuildingStore,
} from '@tabler/icons-react';

export interface MenuItem {
    title: string;
    href: string;
    icon?: React.ReactNode;
    platformOnly?: boolean;
}

export interface MenuSection {
    title: string;
    items: MenuItem[];
}

const icon = {
    size: 20,
    strokeWidth: 1.5,
};

// menuSections mirrors the tenant dashboard navigation, mapped 1:1 to the Go
// web routes. Platform-only entries appear for the platform role.
export function menuSections(): MenuSection[] {
    const { auth } = usePage().props as unknown as { auth?: { user?: { role?: string } } };
    const isPlatform = auth?.user?.role === 'platform';

    const allSections: MenuSection[] = [
        {
            title: 'Ringkasan',
            items: [
                { title: 'Dashboard', href: '/dashboard', icon: <IconLayoutDashboard {...icon} /> },
                { title: 'POS', href: '/pos', icon: <IconShoppingCart {...icon} /> },
            ],
        },
        {
            title: 'Penjualan',
            items: [
                { title: 'Transaksi', href: '/transactions', icon: <IconReceipt {...icon} /> },
                { title: 'Approval Diskon', href: '/discount-approvals', icon: <IconReceipt {...icon} /> },
                { title: 'Sales Return', href: '/sales-returns', icon: <IconRotate {...icon} /> },
                { title: 'Dine In', href: '/dine', icon: <IconTable {...icon} /> },
                { title: 'Kitchen', href: '/kitchen', icon: <IconToolsKitchen2 {...icon} /> },
            ],
        },
        {
            title: 'Master Data',
            items: [
                { title: 'Produk', href: '/products', icon: <IconBox {...icon} /> },
                { title: 'Pelanggan', href: '/customers', icon: <IconUsers {...icon} /> },
                { title: 'Supplier', href: '/suppliers', icon: <IconTruckDelivery {...icon} /> },
                { title: 'Modifier', href: '/modifiers', icon: <IconAdjustmentsHorizontal {...icon} /> },
            ],
        },
        {
            title: 'Inventori',
            items: [
                { title: 'Stock Opname', href: '/stock-opnames', icon: <IconClipboardCheck {...icon} /> },
                { title: 'Stock Transfer', href: '/stock-transfers', icon: <IconArrowsLeftRight {...icon} /> },
            ],
        },
        {
            title: 'Pembelian',
            items: [
                { title: 'Purchase Order', href: '/purchase-orders', icon: <IconFileInvoice {...icon} /> },
                { title: 'Goods Receiving', href: '/goods-receivings', icon: <IconTruckReturn {...icon} /> },
                { title: 'Supplier Return', href: '/supplier-returns', icon: <IconTruckReturn {...icon} /> },
            ],
        },
        {
            title: 'Keuangan',
            items: [
                { title: 'Receivable', href: '/receivables', icon: <IconWallet {...icon} /> },
                { title: 'Payable', href: '/payables', icon: <IconCreditCard {...icon} /> },
            ],
        },
        {
            title: 'CRM',
            items: [
                { title: 'Members', href: '/members', icon: <IconUsersGroup {...icon} /> },
                { title: 'Voucher', href: '/vouchers', icon: <IconTicket {...icon} /> },
                { title: 'Loyalty', href: '/loyalty', icon: <IconHeart {...icon} /> },
                { title: 'Store Credit', href: '/credits', icon: <IconCreditCard {...icon} /> },
            ],
        },
        {
            title: 'Operasional',
            items: [
                { title: 'Shifts', href: '/shifts', icon: <IconClockHour6 {...icon} /> },
                { title: 'Audit Log', href: '/audits', icon: <IconFileSearch {...icon} /> },
            ],
        },
        {
            title: 'Laporan',
            items: [
                { title: 'Laporan Penjualan', href: '/reports/sales', icon: <IconReportAnalytics {...icon} /> },
                { title: 'Laporan Laba', href: '/reports/profits', icon: <IconReportAnalytics {...icon} /> },
            ],
        },
        {
            title: 'Pengaturan',
            items: [
                { title: 'Payment Gateway', href: '/settings/payments', icon: <IconSettings {...icon} /> },
                { title: 'Printer', href: '/settings/printer', icon: <IconPrinter {...icon} /> },
                { title: 'WhatsApp', href: '/settings/whatsapp', icon: <IconBrandWhatsapp {...icon} /> },
            ],
        },
        {
            title: 'Platform',
            items: [
                { title: 'Tenant', href: '/platform', icon: <IconBuildingStore {...icon} />, platformOnly: true },
            ],
        },
    ];

    return allSections
        .map((section) => ({
            title: section.title,
            items: section.items.filter((item) => !item.platformOnly || isPlatform),
        }))
        .filter((section) => section.items.length > 0);
}