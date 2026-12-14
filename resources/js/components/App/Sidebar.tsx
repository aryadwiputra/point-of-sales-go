import { usePage } from '@inertiajs/react';
import { IconHeartFilled } from '@tabler/icons-react';
import { useTranslation } from 'react-i18next';
import LinkItem from '@/components/App/LinkItem';
import { menuSections } from '@/components/Menu';
import { cn } from '@/components/ui/cn';

// Sidebar renders the tenant navigation (Dikasir Sidebar port): collapsible
// rail on mobile, expanded on desktop, driven by the shared menu config.
export default function Sidebar({ sidebarOpen }: { sidebarOpen: boolean }) {
    const { t } = useTranslation();
    const { url } = usePage();
    const sections = menuSections();

    return (
        <div
            className={cn(
                'fixed inset-y-0 left-0 z-40 flex h-screen w-[260px] flex-col overflow-hidden border-r border-slate-200 bg-white transition-all duration-300 ease-in-out dark:border-slate-800 dark:bg-slate-900 md:relative md:sticky md:top-0 md:shrink-0 md:self-stretch',
                sidebarOpen ? 'translate-x-0 md:w-[260px]' : '-translate-x-full md:w-[80px] md:translate-x-0',
            )}
        >
            <div className="flex h-16 items-center justify-center border-b border-slate-100 dark:border-slate-800">
                <span className={cn('text-lg font-bold text-slate-900 dark:text-white', !sidebarOpen && 'md:hidden')}>
                    Dikasir Go
                </span>
            </div>

            <nav className="min-h-0 flex-1 overflow-y-auto py-3">
                {sections.map((section, index) => (
                    <div key={index} className="mb-2">
                        {sidebarOpen && (
                            <div className="px-4 py-2">
                                <span className="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-600">
                                    {section.title}
                                </span>
                            </div>
                        )}
                        <div className={cn(!sidebarOpen && 'flex flex-col items-center')}>
                            {section.items.map((item, idx) => (
                                <LinkItem
                                    key={idx}
                                    title={item.title}
                                    icon={item.icon}
                                    href={item.href}
                                    sidebarOpen={sidebarOpen}
                                    active={url === item.href}
                                />
                            ))}
                        </div>
                    </div>
                ))}
            </nav>

            {sidebarOpen && (
                <div className="border-t border-slate-100 p-4 dark:border-slate-800">
                    <p className="flex items-center justify-center gap-1 text-center text-[10px] text-slate-400 dark:text-slate-600">
                        <span>{t('common.built_with', 'Built with')}</span>
                        <IconHeartFilled size={10} aria-hidden="true" className="text-danger-500" />
                    </p>
                </div>
            )}
        </div>
    );
}