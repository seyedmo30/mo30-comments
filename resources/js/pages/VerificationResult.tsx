import { Head, Link } from '@inertiajs/react';

export default function VerificationResult() {
    return (
        <main className="grid min-h-screen place-items-center bg-slate-50 px-5 text-slate-900">
            <Head title="Email verified" />
            <div className="max-w-md rounded-2xl border border-slate-200 bg-white p-8 text-center shadow-sm">
                <h1 className="text-2xl font-semibold">Email verified</h1>
                <p className="mt-3 text-slate-600">Your email address is confirmed. Sign in to continue.</p>
                <Link href="/dashboard" className="dashboard-primary mt-6 inline-block">
                    Open dashboard
                </Link>
            </div>
        </main>
    );
}
