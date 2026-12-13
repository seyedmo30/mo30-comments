export interface User {
    id: number;
    name: string;
    email: string;
    role: 'user' | 'admin';
    email_verified_at: string | null;
    created_at: string;
    comments_count?: number;
}

export interface Page {
    id: number;
    url: string;
    comments_count: number;
    pending_comments_count: number;
    approved_comments_count: number;
    rejected_comments_count: number;
    created_at: string;
}

export interface Comment {
    id: number;
    body: string;
    status: 'pending' | 'approved' | 'rejected';
    created_at: string;
    published_at: string | null;
    user: User;
    page: Page;
}

export interface OwnComment {
    id: number;
    body: string;
    status: Comment['status'];
    page_url: string;
    created_at: string;
    published_at: string | null;
}

export interface Summary {
    total_comments: number;
    pending_comments: number;
    approved_comments: number;
    rejected_comments: number;
    total_users: number;
    total_pages: number;
}

export interface PageResult<T> {
    data: T[];
    current_page: number;
    last_page: number;
    total: number;
}

export interface AuthResult {
    user: User;
    token: string;
    token_type: 'Bearer';
}

export class ApiError extends Error {
    constructor(
        message: string,
        public status: number,
    ) {
        super(message);
    }
}

export async function api<T>(path: string, token?: string, init: RequestInit = {}): Promise<T> {
    const headers = new Headers(init.headers);
    headers.set('Accept', 'application/json');
    if (init.body) headers.set('Content-Type', 'application/json');
    if (token) headers.set('Authorization', `Bearer ${token}`);
    const response = await fetch(`/api/v1${path}`, {
        ...init,
        headers,
    });
    if (response.status === 204) return undefined as T;
    const payload: unknown = await response.json().catch(() => null);
    if (!response.ok) {
        const body = payload as { message?: string; errors?: Record<string, string[]> } | null;
        const firstError = body?.errors && Object.values(body.errors).flat()[0];
        throw new ApiError(firstError || body?.message || `Request failed (${response.status}).`, response.status);
    }
    return payload as T;
}
