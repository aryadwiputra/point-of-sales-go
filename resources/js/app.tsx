import '../css/app.css';
import './i18n';
import './theme';
import { createInertiaApp } from '@inertiajs/react';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
});
