import { Head, Link } from '@inertiajs/react';
import { type FormEvent, useEffect, useState } from 'react';

import {
    api,
    ApiError,
    type AuthResult,
    type Comment,
    type OwnComment,
    type Page,
    type PageResult,
    type Summary,
    type User,
} from '../dashboard/api';

type Tab = 'overview' | 'comments' | 'pages' | 'users' | 'mine';
type Filters = { status: string; page_url: string; search: string; user_id: string; from: string; to: string };
const emptyFilters: Filters = { status: '', page_url: '', search: '', user_id: '', from: '', to: '' };
const tokenStorageKey = 'quartz-comments-dashboard-token';

function savedToken() {
    try {
        return window.sessionStorage.getItem(tokenStorageKey);
    } catch {
        return null;
    }
}

function saveToken(value: string | null) {
    try {
        if (value) window.sessionStorage.setItem(tokenStorageKey, value);
        else window.sessionStorage.removeItem(tokenStorageKey);
    } catch {
        // Browsers can disable storage; the in-memory session still works.
    }
}

function date(value: string) {
    return new Date(value).toLocaleString();
}

function remaining(value: string, hours: number) {
    const minutes = Math.ceil((new Date(value).getTime() + hours * 3_600_000 - Date.now()) / 60_000);
    if (minutes <= 0) return 'Due now';
    if (minutes < 60) return `${minutes}m left`;
    return `${Math.floor(minutes / 60)}h ${minutes % 60}m left`;
}

function queryString(values: Record<string, string | number>) {
    const query = new URLSearchParams();
    for (const [key, value] of Object.entries(values)) if (value !== '') query.set(key, String(value));
    return query.toString();
}

function Pager({ current, last, change }: { current: number; last: number; change: (page: number) => void }) {
    if (last < 2) return null;
    return (
        <div className="mt-5 flex items-center justify-between text-sm text-slate-500 dark:text-slate-400">
            <button
                type="button"
                className="dashboard-button"
                disabled={current <= 1}
                onClick={() => change(current - 1)}
            >
                Previous
            </button>
            <span>
                Page {current} of {last}
            </span>
            <button
                type="button"
                className="dashboard-button"
                disabled={current >= last}
                onClick={() => change(current + 1)}
            >
                Next
            </button>
        </div>
    );
}

function Badge({ status }: { status: Comment['status'] }) {
    return <span className={`status-badge status-${status}`}>{status}</span>;
}

export default function Dashboard({ autoPublishHours }: { autoPublishHours: number }) {
    const [restoring, setRestoring] = useState(true);
    const [token, setToken] = useState<string | null>(null);
    const [user, setUser] = useState<User | null>(null);
    const [authMode, setAuthMode] = useState<'login' | 'register'>('login');
    const [authForm, setAuthForm] = useState({ name: '', email: '', password: '' });
    const [authBusy, setAuthBusy] = useState(false);
    const [tab, setTab] = useState<Tab>('mine');
    const [dark, setDark] = useState(false);
    const [error, setError] = useState('');
    const [notice, setNotice] = useState('');
    const [busy, setBusy] = useState(false);
    const [page, setPage] = useState(1);
    const [reload, setReload] = useState(0);
    const [filters, setFilters] = useState<Filters>(emptyFilters);
    const [draftFilters, setDraftFilters] = useState<Filters>(emptyFilters);
    const [summary, setSummary] = useState<Summary | null>(null);
    const [comments, setComments] = useState<PageResult<Comment> | null>(null);
    const [pages, setPages] = useState<PageResult<Page> | null>(null);
    const [users, setUsers] = useState<PageResult<User> | null>(null);
    const [mine, setMine] = useState<PageResult<OwnComment> | null>(null);

    function logout(reason = '') {
        saveToken(null);
        setToken(null);
        setUser(null);
        setSummary(null);
        setComments(null);
        setPages(null);
        setUsers(null);
        setMine(null);
        setError(reason);
        setNotice('');
    }

    useEffect(() => {
        const saved = savedToken();
        if (!saved) {
            setRestoring(false);
            return;
        }

        const controller = new AbortController();
        void api<User>('/auth/me', saved, { signal: controller.signal })
            .then((account) => {
                if (controller.signal.aborted) return;
                setToken(saved);
                setUser(account);
                setTab(account.role === 'admin' ? 'overview' : 'mine');
            })
            .catch((cause: unknown) => {
                if (controller.signal.aborted) return;
                if (cause instanceof ApiError && cause.status === 401) {
                    saveToken(null);
                    setError('Your session expired. Please sign in again.');
                } else setError(cause instanceof Error ? cause.message : 'Could not restore your session.');
            })
            .finally(() => {
                if (!controller.signal.aborted) setRestoring(false);
            });
        return () => controller.abort();
    }, []);

    async function authenticate(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setAuthBusy(true);
        setError('');
        try {
            const result = await api<AuthResult>(`/auth/${authMode === 'login' ? 'login' : 'register'}`, undefined, {
                method: 'POST',
                body: JSON.stringify(
                    authMode === 'login' ? { email: authForm.email, password: authForm.password } : authForm,
                ),
            });
            saveToken(result.token);
            setToken(result.token);
            setUser(result.user);
            setTab(result.user.role === 'admin' ? 'overview' : 'mine');
            setAuthForm({ name: '', email: '', password: '' });
        } catch (cause) {
            setError(cause instanceof Error ? cause.message : 'Could not sign in.');
        } finally {
            setAuthBusy(false);
        }
    }

    useEffect(() => {
        if (!token || !user) return;
        const controller = new AbortController();
        setBusy(true);
        setError('');
        const signal = controller.signal;
        const load = async () => {
            try {
                if (tab === 'overview' && user.role === 'admin')
                    setSummary(await api<Summary>('/admin/dashboard', token, { signal }));
                if (tab === 'comments' && user.role === 'admin') {
                    setComments(
                        await api<PageResult<Comment>>(`/admin/comments?${queryString({ ...filters, page })}`, token, {
                            signal,
                        }),
                    );
                }
                if (tab === 'pages' && user.role === 'admin')
                    setPages(await api<PageResult<Page>>(`/admin/pages?page=${page}`, token, { signal }));
                if (tab === 'users' && user.role === 'admin')
                    setUsers(await api<PageResult<User>>(`/admin/users?page=${page}`, token, { signal }));
                if (tab === 'mine')
                    setMine(await api<PageResult<OwnComment>>(`/me/comments?page=${page}`, token, { signal }));
                if (tab === 'mine') {
                    const fresh = await api<User>('/auth/me', token, { signal });
                    setUser((current) =>
                        current?.name === fresh.name &&
                        current.email === fresh.email &&
                        current.role === fresh.role &&
                        current.email_verified_at === fresh.email_verified_at
                            ? current
                            : fresh,
                    );
                }
            } catch (cause) {
                if (signal.aborted) return;
                if (cause instanceof ApiError && cause.status === 401)
                    logout('Your session expired. Please sign in again.');
                else setError(cause instanceof Error ? cause.message : 'Could not load data.');
            } finally {
                if (!signal.aborted) setBusy(false);
            }
        };
        void load();
        return () => controller.abort();
    }, [token, user, tab, page, filters, reload]);

    function navigate(next: Tab) {
        setTab(next);
        setPage(1);
        setError('');
        setNotice('');
    }

    async function moderate(comment: Comment, status: 'approved' | 'rejected' | 'delete') {
        if (!token) return;
        if (status === 'delete' && !window.confirm('Delete this comment permanently?')) return;
        setError('');
        try {
            await api(`/admin/comments/${comment.id}${status === 'delete' ? '' : '/status'}`, token, {
                method: status === 'delete' ? 'DELETE' : 'PATCH',
                ...(status === 'delete' ? {} : { body: JSON.stringify({ status }) }),
            });
            setNotice(status === 'delete' ? 'Comment deleted.' : `Comment ${status}.`);
            setReload((value) => value + 1);
        } catch (cause) {
            setError(cause instanceof Error ? cause.message : 'Could not update comment.');
        }
    }

    async function sendVerification(id?: number) {
        if (!token) return;
        setError('');
        try {
            await api(id ? `/admin/users/${id}/verification` : '/auth/verification', token, {
                method: 'POST',
            });
            setNotice('Verification email queued. Check the inbox for a link.');
        } catch (cause) {
            setError(cause instanceof Error ? cause.message : 'Could not send verification email.');
        }
    }

    return (
        <div className={dark ? 'dark' : ''}>
            <Head title="Comments dashboard" />
            <div className="min-h-screen bg-slate-50 text-slate-900 dark:bg-slate-950 dark:text-slate-100">
                <header className="border-b border-slate-200 bg-white/90 dark:border-slate-800 dark:bg-slate-900/90">
                    <div className="mx-auto flex max-w-7xl items-center justify-between gap-4 px-5 py-4">
                        <div className="flex items-center gap-3">
                            <span className="grid size-9 place-items-center rounded-xl bg-indigo-600 text-lg font-bold text-white">
                                Q
                            </span>
                            <div>
                                <p className="text-sm font-bold tracking-wide">Quartz Comments</p>
                                <p className="text-xs text-slate-500 dark:text-slate-400">Community dashboard</p>
                            </div>
                        </div>
                        <div className="flex items-center gap-2">
                            <button
                                type="button"
                                className="dashboard-button"
                                onClick={() => setDark(!dark)}
                                aria-label="Toggle color theme"
                            >
                                {dark ? 'Light' : 'Dark'} mode
                            </button>
                            {user && (
                                <button type="button" className="dashboard-button" onClick={() => logout()}>
                                    Log out
                                </button>
                            )}
                        </div>
                    </div>
                </header>

                {restoring ? (
                    <main className="mx-auto max-w-5xl px-5 py-20 text-center text-sm text-slate-500">
                        Restoring your session…
                    </main>
                ) : !user || !token ? (
                    <main className="mx-auto grid max-w-5xl gap-10 px-5 py-14 md:grid-cols-2 md:items-center md:py-24">
                        <section className="space-y-5">
                            <p className="text-sm font-semibold uppercase tracking-[0.2em] text-indigo-600 dark:text-indigo-400">
                                Your conversation space
                            </p>
                            <h1 className="text-4xl font-semibold leading-tight tracking-tight md:text-5xl">
                                Keep the discussion close to the writing.
                            </h1>
                            <p className="max-w-md text-slate-600 dark:text-slate-300">
                                Sign in to follow your comments. Administrators can review, publish, and organize
                                conversations across pages.
                            </p>
                            <Link
                                href="/"
                                className="inline-block text-sm font-medium text-indigo-600 hover:underline dark:text-indigo-400"
                            >
                                Back to home
                            </Link>
                        </section>
                        <section className="dashboard-panel p-7 md:p-9">
                            <div className="mb-6 flex gap-2" role="tablist" aria-label="Account access">
                                <button
                                    type="button"
                                    role="tab"
                                    aria-selected={authMode === 'login'}
                                    className={`dashboard-tab ${authMode === 'login' ? 'dashboard-tab-active' : ''}`}
                                    onClick={() => {
                                        setAuthMode('login');
                                        setError('');
                                    }}
                                >
                                    Sign in
                                </button>
                                <button
                                    type="button"
                                    role="tab"
                                    aria-selected={authMode === 'register'}
                                    className={`dashboard-tab ${authMode === 'register' ? 'dashboard-tab-active' : ''}`}
                                    onClick={() => {
                                        setAuthMode('register');
                                        setError('');
                                    }}
                                >
                                    Create account
                                </button>
                            </div>
                            <h2 className="mb-1 text-2xl font-semibold">
                                {authMode === 'login' ? 'Welcome back' : 'Join the conversation'}
                            </h2>
                            <p className="mb-6 text-sm text-slate-500 dark:text-slate-400">
                                {authMode === 'login'
                                    ? 'Use your email and password to continue.'
                                    : 'Your comments can be submitted right away.'}
                            </p>
                            <form onSubmit={(event) => void authenticate(event)} className="space-y-4">
                                {authMode === 'register' && (
                                    <label className="dashboard-label">
                                        Name
                                        <input
                                            className="dashboard-input"
                                            required
                                            maxLength={255}
                                            autoComplete="name"
                                            value={authForm.name}
                                            onChange={(event) => setAuthForm({ ...authForm, name: event.target.value })}
                                        />
                                    </label>
                                )}
                                <label className="dashboard-label">
                                    Email
                                    <input
                                        className="dashboard-input"
                                        type="email"
                                        required
                                        autoComplete="email"
                                        value={authForm.email}
                                        onChange={(event) => setAuthForm({ ...authForm, email: event.target.value })}
                                    />
                                </label>
                                <label className="dashboard-label">
                                    Password
                                    <input
                                        className="dashboard-input"
                                        type="password"
                                        required
                                        minLength={authMode === 'register' ? 8 : undefined}
                                        autoComplete={authMode === 'login' ? 'current-password' : 'new-password'}
                                        value={authForm.password}
                                        onChange={(event) => setAuthForm({ ...authForm, password: event.target.value })}
                                    />
                                </label>
                                {error && (
                                    <p role="alert" className="text-sm text-rose-600 dark:text-rose-400">
                                        {error}
                                    </p>
                                )}
                                <button type="submit" disabled={authBusy} className="dashboard-primary w-full">
                                    {authBusy ? 'Please wait…' : authMode === 'login' ? 'Sign in' : 'Create account'}
                                </button>
                            </form>
                        </section>
                    </main>
                ) : (
                    <div className="mx-auto grid max-w-7xl gap-6 px-5 py-8 lg:grid-cols-[210px_1fr]">
                        <aside className="dashboard-panel h-fit p-3">
                            <div className="mb-3 border-b border-slate-200 px-3 py-3 dark:border-slate-800">
                                <p className="font-semibold">{user.name}</p>
                                <p className="truncate text-xs text-slate-500 dark:text-slate-400">{user.email}</p>
                            </div>
                            <nav className="flex gap-2 overflow-auto lg:flex-col" aria-label="Dashboard sections">
                                {(user.role === 'admin'
                                    ? ([
                                          ['overview', 'Overview'],
                                          ['comments', 'Comments'],
                                          ['pages', 'Pages'],
                                          ['users', 'Users'],
                                          ['mine', 'My comments'],
                                      ] as const)
                                    : ([['mine', 'My comments']] as const)
                                ).map(([key, label]) => (
                                    <button
                                        key={key}
                                        type="button"
                                        className={`dashboard-nav ${tab === key ? 'dashboard-nav-active' : ''}`}
                                        onClick={() => navigate(key)}
                                    >
                                        {label}
                                    </button>
                                ))}
                            </nav>
                        </aside>
                        <main className="min-w-0 space-y-5">
                            <div className="flex flex-wrap items-end justify-between gap-3">
                                <div>
                                    <p className="text-sm font-medium text-indigo-600 dark:text-indigo-400">
                                        {user.role === 'admin' ? 'Administration' : 'Your account'}
                                    </p>
                                    <h1 className="text-3xl font-semibold tracking-tight">
                                        {tab === 'mine' ? 'My comments' : tab[0].toUpperCase() + tab.slice(1)}
                                    </h1>
                                </div>
                                <button
                                    type="button"
                                    className="dashboard-button"
                                    onClick={() => setReload((value) => value + 1)}
                                >
                                    Refresh
                                </button>
                            </div>
                            {notice && (
                                <p
                                    role="status"
                                    className="rounded-xl bg-emerald-50 px-4 py-3 text-sm text-emerald-800 dark:bg-emerald-950 dark:text-emerald-200"
                                >
                                    {notice}
                                </p>
                            )}
                            {error && (
                                <p
                                    role="alert"
                                    className="rounded-xl bg-rose-50 px-4 py-3 text-sm text-rose-800 dark:bg-rose-950 dark:text-rose-200"
                                >
                                    {error}
                                </p>
                            )}
                            {busy && (
                                <p role="status" className="text-sm text-slate-500">
                                    Loading…
                                </p>
                            )}

                            {tab === 'overview' && user.role === 'admin' && (
                                <section
                                    className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3"
                                    aria-label="Comment statistics"
                                >
                                    {summary &&
                                        (
                                            [
                                                ['Total comments', summary.total_comments],
                                                ['Pending', summary.pending_comments],
                                                ['Approved', summary.approved_comments],
                                                ['Rejected', summary.rejected_comments],
                                                ['Users', summary.total_users],
                                                ['Pages', summary.total_pages],
                                            ] as const
                                        ).map(([label, count]) => (
                                            <div key={label} className="dashboard-panel p-5">
                                                <p className="text-sm text-slate-500 dark:text-slate-400">{label}</p>
                                                <p className="mt-2 text-3xl font-semibold tabular-nums">{count}</p>
                                            </div>
                                        ))}
                                </section>
                            )}

                            {tab === 'comments' && user.role === 'admin' && (
                                <section className="dashboard-panel p-5">
                                    <form
                                        className="mb-5 grid gap-3 sm:grid-cols-2 xl:grid-cols-3"
                                        onSubmit={(event) => {
                                            event.preventDefault();
                                            setFilters({ ...draftFilters });
                                            setPage(1);
                                        }}
                                    >
                                        <input
                                            aria-label="Search comment text"
                                            className="dashboard-input"
                                            placeholder="Search comment text"
                                            value={draftFilters.search}
                                            onChange={(event) =>
                                                setDraftFilters({ ...draftFilters, search: event.target.value })
                                            }
                                        />
                                        <input
                                            aria-label="Page URL"
                                            className="dashboard-input"
                                            placeholder="Page URL"
                                            value={draftFilters.page_url}
                                            onChange={(event) =>
                                                setDraftFilters({ ...draftFilters, page_url: event.target.value })
                                            }
                                        />
                                        <select
                                            aria-label="Status"
                                            className="dashboard-input"
                                            value={draftFilters.status}
                                            onChange={(event) =>
                                                setDraftFilters({ ...draftFilters, status: event.target.value })
                                            }
                                        >
                                            <option value="">All statuses</option>
                                            <option value="pending">Pending</option>
                                            <option value="approved">Approved</option>
                                            <option value="rejected">Rejected</option>
                                        </select>
                                        <input
                                            aria-label="User ID"
                                            className="dashboard-input"
                                            type="number"
                                            min="1"
                                            placeholder="User ID"
                                            value={draftFilters.user_id}
                                            onChange={(event) =>
                                                setDraftFilters({ ...draftFilters, user_id: event.target.value })
                                            }
                                        />
                                        <input
                                            aria-label="From date"
                                            className="dashboard-input"
                                            type="date"
                                            value={draftFilters.from}
                                            onChange={(event) =>
                                                setDraftFilters({ ...draftFilters, from: event.target.value })
                                            }
                                        />
                                        <input
                                            aria-label="To date"
                                            className="dashboard-input"
                                            type="date"
                                            value={draftFilters.to}
                                            onChange={(event) =>
                                                setDraftFilters({ ...draftFilters, to: event.target.value })
                                            }
                                        />
                                        <div className="flex gap-2">
                                            <button className="dashboard-primary" type="submit">
                                                Apply filters
                                            </button>
                                            <button
                                                className="dashboard-button"
                                                type="button"
                                                onClick={() => {
                                                    setDraftFilters(emptyFilters);
                                                    setFilters(emptyFilters);
                                                    setPage(1);
                                                }}
                                            >
                                                Clear
                                            </button>
                                        </div>
                                    </form>
                                    <div className="overflow-x-auto">
                                        <table className="dashboard-table">
                                            <thead>
                                                <tr>
                                                    <th>ID</th>
                                                    <th>Page / author</th>
                                                    <th>Comment</th>
                                                    <th>Status</th>
                                                    <th>Created</th>
                                                    <th>Publication</th>
                                                    <th>Actions</th>
                                                </tr>
                                            </thead>
                                            <tbody>
                                                {comments?.data.map((comment) => (
                                                    <tr key={comment.id}>
                                                        <td>#{comment.id}</td>
                                                        <td>
                                                            <span
                                                                className="block max-w-52 truncate font-medium"
                                                                title={comment.page?.url}
                                                            >
                                                                {comment.page?.url}
                                                            </span>
                                                            <span className="text-xs text-slate-500">
                                                                {comment.user?.name}
                                                            </span>
                                                        </td>
                                                        <td>
                                                            <p className="max-w-xs whitespace-pre-wrap break-words">
                                                                {comment.body}
                                                            </p>
                                                        </td>
                                                        <td>
                                                            <Badge status={comment.status} />
                                                        </td>
                                                        <td>{date(comment.created_at)}</td>
                                                        <td>
                                                            {comment.status === 'pending'
                                                                ? remaining(comment.created_at, autoPublishHours)
                                                                : '—'}
                                                        </td>
                                                        <td>
                                                            <div className="flex flex-wrap gap-2">
                                                                <button
                                                                    type="button"
                                                                    className="dashboard-action"
                                                                    onClick={() => void moderate(comment, 'approved')}
                                                                >
                                                                    Approve
                                                                </button>
                                                                <button
                                                                    type="button"
                                                                    className="dashboard-action"
                                                                    onClick={() => void moderate(comment, 'rejected')}
                                                                >
                                                                    Reject
                                                                </button>
                                                                <button
                                                                    type="button"
                                                                    className="dashboard-action text-rose-600 dark:text-rose-400"
                                                                    onClick={() => void moderate(comment, 'delete')}
                                                                >
                                                                    Delete
                                                                </button>
                                                            </div>
                                                        </td>
                                                    </tr>
                                                ))}
                                            </tbody>
                                        </table>
                                    </div>
                                    {!busy && comments?.data.length === 0 && (
                                        <p className="py-8 text-center text-sm text-slate-500">
                                            No comments match these filters.
                                        </p>
                                    )}
                                    {comments && (
                                        <Pager
                                            current={comments.current_page}
                                            last={comments.last_page}
                                            change={setPage}
                                        />
                                    )}
                                </section>
                            )}

                            {tab === 'pages' && user.role === 'admin' && (
                                <section className="dashboard-panel p-5">
                                    <div className="overflow-x-auto">
                                        <table className="dashboard-table">
                                            <thead>
                                                <tr>
                                                    <th>Page URL</th>
                                                    <th>Total</th>
                                                    <th>Pending</th>
                                                    <th>Approved</th>
                                                    <th>Rejected</th>
                                                    <th>Created</th>
                                                    <th></th>
                                                </tr>
                                            </thead>
                                            <tbody>
                                                {pages?.data.map((item) => (
                                                    <tr key={item.id}>
                                                        <td className="break-all font-medium">{item.url}</td>
                                                        <td>{item.comments_count}</td>
                                                        <td>{item.pending_comments_count}</td>
                                                        <td>{item.approved_comments_count}</td>
                                                        <td>{item.rejected_comments_count}</td>
                                                        <td>{date(item.created_at)}</td>
                                                        <td>
                                                            <button
                                                                type="button"
                                                                className="dashboard-action"
                                                                onClick={() => {
                                                                    const next = {
                                                                        ...emptyFilters,
                                                                        page_url: item.url,
                                                                    };
                                                                    setDraftFilters(next);
                                                                    setFilters(next);
                                                                    navigate('comments');
                                                                }}
                                                            >
                                                                View comments
                                                            </button>
                                                        </td>
                                                    </tr>
                                                ))}
                                            </tbody>
                                        </table>
                                    </div>
                                    {!busy && pages?.data.length === 0 && (
                                        <p className="py-8 text-center text-sm text-slate-500">No pages yet.</p>
                                    )}
                                    {pages && (
                                        <Pager current={pages.current_page} last={pages.last_page} change={setPage} />
                                    )}
                                </section>
                            )}

                            {tab === 'users' && user.role === 'admin' && (
                                <section className="dashboard-panel p-5">
                                    <div className="overflow-x-auto">
                                        <table className="dashboard-table">
                                            <thead>
                                                <tr>
                                                    <th>Name</th>
                                                    <th>Email</th>
                                                    <th>Role</th>
                                                    <th>Email verified</th>
                                                    <th>Registered</th>
                                                    <th>Comments</th>
                                                    <th>Action</th>
                                                </tr>
                                            </thead>
                                            <tbody>
                                                {users?.data.map((item) => (
                                                    <tr key={item.id}>
                                                        <td className="font-medium">{item.name}</td>
                                                        <td>{item.email}</td>
                                                        <td>{item.role}</td>
                                                        <td>
                                                            {item.email_verified_at
                                                                ? date(item.email_verified_at)
                                                                : 'Not verified'}
                                                        </td>
                                                        <td>{date(item.created_at)}</td>
                                                        <td>{item.comments_count ?? 0}</td>
                                                        <td>
                                                            {!item.email_verified_at && (
                                                                <button
                                                                    type="button"
                                                                    className="dashboard-action"
                                                                    onClick={() => void sendVerification(item.id)}
                                                                >
                                                                    Send verification
                                                                </button>
                                                            )}
                                                        </td>
                                                    </tr>
                                                ))}
                                            </tbody>
                                        </table>
                                    </div>
                                    {!busy && users?.data.length === 0 && (
                                        <p className="py-8 text-center text-sm text-slate-500">No users yet.</p>
                                    )}
                                    {users && (
                                        <Pager current={users.current_page} last={users.last_page} change={setPage} />
                                    )}
                                </section>
                            )}

                            {tab === 'mine' && (
                                <section className="space-y-4">
                                    <div className="dashboard-panel p-5">
                                        <h2 className="text-lg font-semibold">Profile</h2>
                                        <p className="mt-1 text-sm text-slate-600 dark:text-slate-300">
                                            {user.name} · {user.email}
                                        </p>
                                        <p className="mt-2 text-sm text-slate-500 dark:text-slate-400">
                                            Email{' '}
                                            {user.email_verified_at
                                                ? `verified ${date(user.email_verified_at)}`
                                                : 'not verified'}
                                        </p>
                                        {!user.email_verified_at && (
                                            <button
                                                type="button"
                                                className="dashboard-button mt-4"
                                                onClick={() => void sendVerification()}
                                            >
                                                Email me a verification link
                                            </button>
                                        )}
                                    </div>
                                    <div className="dashboard-panel p-5">
                                        <h2 className="mb-4 text-lg font-semibold">Your activity</h2>
                                        <div className="space-y-3">
                                            {mine?.data.map((item) => (
                                                <article
                                                    key={item.id}
                                                    className="rounded-xl border border-slate-200 p-4 dark:border-slate-800"
                                                >
                                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                                        <p className="max-w-full truncate text-sm font-medium">
                                                            {item.page_url}
                                                        </p>
                                                        <Badge status={item.status} />
                                                    </div>
                                                    <p className="mt-3 whitespace-pre-wrap break-words text-sm">
                                                        {item.body}
                                                    </p>
                                                    <p className="mt-3 text-xs text-slate-500 dark:text-slate-400">
                                                        Submitted {date(item.created_at)}
                                                    </p>
                                                </article>
                                            ))}
                                            {!busy && mine?.data.length === 0 && (
                                                <p className="py-5 text-sm text-slate-500">
                                                    You haven&apos;t posted any comments yet.
                                                </p>
                                            )}
                                        </div>
                                        {mine && (
                                            <Pager current={mine.current_page} last={mine.last_page} change={setPage} />
                                        )}
                                    </div>
                                </section>
                            )}
                        </main>
                    </div>
                )}
            </div>
        </div>
    );
}
