import { Link, usePage } from '@inertiajs/react';
import { cn } from '@/components/ui/cn';

export interface LinkItemProps {
    href: string;
    icon?: React.ReactNode;
    title: string;
    sidebarOpen: boolean;
    active?: boolean;
}

export default function LinkItem({ href, icon, title, sidebarOpen, active = false }: LinkItemProps) {
    const activeClasses = active
        ? 'bg-primary-50 text-primary-700 dark:bg-primary-950/50 dark:text-primary-400 border-l-[3px] border-primary-500'
        : 'border-l-[3px] border-transparent hover:bg-slate-100 dark:hover:bg-slate-800 hover:text-slate-900 dark:hover:text-slate-200';

    return (
        <Link
            href={href}
            className={cn(
                'flex items-center gap-3 px-4 py-2.5 text-sm font-medium transition-colors duration-150',
                sidebarOpen ? activeClasses : 'justify-center px-2',
                activeClasses,
                'text-slate-600 dark:text-slate-400',
            )}
        >
            {icon ? <span className="shrink-0">{icon}</span> : null}
            {sidebarOpen && <span className="truncate">{title}</span>}
        </Link>
    );
}