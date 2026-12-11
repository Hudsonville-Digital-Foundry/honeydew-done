import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';

/** The pages before you're inside: a night sky, and the form below it. */
export function Front({ title, children }: { title: string; children: ReactNode }) {
    return (
        <>
            <Head title={title} />
            <div className="night h-40">
                <div className="moon" aria-hidden />
                <p className="absolute bottom-4 left-1/2 w-full max-w-md -translate-x-1/2 px-5 text-2xl font-bold">
                    Honeydew 2
                </p>
            </div>
            <main className="mx-auto max-w-md px-5 py-8">
                <h1 className="mb-6 text-3xl leading-tight font-bold text-balance">{title}</h1>
                {children}
            </main>
        </>
    );
}
