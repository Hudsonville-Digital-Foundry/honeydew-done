import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import type { ComponentType } from 'react';

const pages = import.meta.glob<{ default: ComponentType }>('./pages/**/*.tsx');

void createInertiaApp({
    resolve: async (name) => {
        const page = pages[`./pages/${name}.tsx`];
        if (!page) throw new Error(`Page not found: ${name}`);

        return (await page()).default;
    },
    title: (title) => (title ? `${title} | Honeydew 2` : 'Honeydew 2'),
    progress: { color: 'var(--leaf)' },
});
