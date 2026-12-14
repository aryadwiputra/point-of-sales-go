import { useEffect, useState } from 'react';
import Navbar from '@/components/App/Navbar';
import Sidebar from '@/components/App/Sidebar';

const SIDEBAR_KEY = 'pos.sidebar';

// AppLayout is the dashboard shell (Dikasir DashboardLayout port): fixed
// sidebar + sticky navbar + scrollable main, persisted sidebar state.
export default function AppLayout({ children }: { children: React.ReactNode }) {
    const [sidebarOpen, setSidebarOpen] = useState(() => {
        if (typeof window === 'undefined') return false;
        const stored = localStorage.getItem(SIDEBAR_KEY);
        return stored !== null ? stored === 'true' : true;
    });

    useEffect(() => {
        localStorage.setItem(SIDEBAR_KEY, String(sidebarOpen));
    }, [sidebarOpen]);

    const toggleSidebar = () => setSidebarOpen(!sidebarOpen);

    return (
        <div className="fixed inset-0 flex overflow-hidden bg-slate-100 transition-colors duration-200 dark:bg-slate-950">
            <Sidebar sidebarOpen={sidebarOpen} />
            <div
                className={`fixed inset-0 bg-slate-900/40 transition-opacity duration-300 md:hidden ${
                    sidebarOpen ? 'pointer-events-auto z-30 opacity-100' : 'pointer-events-none z-30 opacity-0'
                }`}
                onClick={() => setSidebarOpen(false)}
            />
            <div className="flex min-w-0 flex-1 flex-col overflow-hidden">
                <Navbar toggleSidebar={toggleSidebar} />
                <main className="flex-1 overflow-y-auto">
                    <div className="w-full px-4 pb-20 pt-6 md:px-6 md:pb-6 lg:px-8">{children}</div>
                </main>
            </div>
        </div>
    );
}