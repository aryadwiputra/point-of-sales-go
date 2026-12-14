import '../css/app.css';
import './i18n';
import './theme';
import { createInertiaApp } from '@inertiajs/react';
import AppLayout from '@/components/App/AppLayout';

type PageModule = { default: React.ComponentType<any> };

const pages = import.meta.glob<PageModule>('./pages/**/*.tsx');

void createInertiaApp({
    serverHead: true,
    progress: { color: '#F53003' },
    resolve: async (name) => {
        const loader = pages[`./pages/${name}.tsx`];
        if (!loader) throw new Error(`Page not found: ${name}`);
        const mod = await loader();
        const Page = mod.default;

        // Public pages (Welcome, Error, Auth) render bare; every other page
        // gets the dashboard chrome (sidebar + navbar).
        if (name === 'Welcome' || name === 'Error' || name.startsWith('Auth/')) {
            return Page;
        }

        const Wrapped = (props: React.ComponentProps<any>) => (
            <AppLayout>
                <Page {...props} />
            </AppLayout>
        );
        return Wrapped;
    },
});