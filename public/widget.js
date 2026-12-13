(() => {
    if (window.__quartzCommentsWidget) return;
    window.__quartzCommentsWidget = true;

    const script = document.currentScript;
    const apiBase = (script?.dataset.apiUrl || new URL('/api/v1', script?.src || location.href).href).replace(
        /\/$/,
        '',
    );
    let token = '';
    let account = null;
    let controller = null;
    let revision = 0;
    let page = 1;

    function element(tag, className, content) {
        const node = document.createElement(tag);
        if (className) node.className = className;
        if (content !== undefined) node.textContent = content;
        return node;
    }

    function pageURL() {
        const canonical = document.querySelector('link[rel="canonical"]')?.href || location.href;
        const url = new URL(canonical, location.href);
        url.hash = '';
        for (const key of [...url.searchParams.keys()]) {
            if (key.toLowerCase().startsWith('utm_') || ['fbclid', 'gclid'].includes(key.toLowerCase()))
                url.searchParams.delete(key);
        }
        url.searchParams.sort();
        return url.href;
    }

    async function request(path, options = {}) {
        const response = await fetch(`${apiBase}${path}`, {
            ...options,
            headers: {
                Accept: 'application/json',
                ...(options.body ? { 'Content-Type': 'application/json' } : {}),
                ...(token ? { Authorization: `Bearer ${token}` } : {}),
            },
        });
        const body = await response.json().catch(() => ({}));
        if (!response.ok) {
            const firstError = Object.values(body.errors || {}).flat()[0];
            const error = new Error(firstError || body.message || `Request failed (${response.status}).`);
            error.status = response.status;
            throw error;
        }
        return body;
    }

    function message(root, text, kind = 'notice') {
        const output = root.querySelector('.qc-message');
        if (!output) return;
        output.textContent = text;
        output.dataset.kind = kind;
        output.hidden = !text;
    }

    function renderAuth(root) {
        const area = root.querySelector('.qc-auth');
        area.replaceChildren();
        if (account) {
            const row = element('div', 'qc-auth-row');
            row.append(element('span', '', `Signed in as ${account.name}`));
            const logout = element('button', 'qc-link', 'Log out');
            logout.type = 'button';
            logout.addEventListener('click', () => {
                token = '';
                account = null;
                message(root, 'You have signed out.');
                renderAuth(root);
            });
            row.append(logout);
            area.append(row);
            const form = element('form', 'qc-form');
            const body = element('textarea', 'qc-input');
            body.name = 'body';
            body.placeholder = 'Add to the conversation…';
            body.maxLength = 2000;
            body.required = true;
            body.rows = 4;
            const submit = element('button', 'qc-button', 'Post comment');
            submit.type = 'submit';
            form.append(body, submit);
            form.addEventListener('submit', async (event) => {
                event.preventDefault();
                submit.disabled = true;
                try {
                    await request('/comments', {
                        method: 'POST',
                        body: JSON.stringify({ page_url: pageURL(), body: body.value }),
                    });
                    body.value = '';
                    message(root, 'Your comment is awaiting moderation.');
                } catch (error) {
                    if (error.status === 401) {
                        token = '';
                        account = null;
                        renderAuth(root);
                        message(root, 'Your session expired. Please sign in again.', 'error');
                    } else message(root, error.message, 'error');
                } finally {
                    submit.disabled = false;
                }
            });
            area.append(form);
            return;
        }

        const tabs = element('div', 'qc-tabs');
        const form = element('form', 'qc-form');
        const name = element('input', 'qc-input');
        name.name = 'name';
        name.placeholder = 'Name';
        name.autocomplete = 'name';
        name.maxLength = 255;
        const email = element('input', 'qc-input');
        email.name = 'email';
        email.type = 'email';
        email.placeholder = 'Email';
        email.autocomplete = 'email';
        email.required = true;
        const password = element('input', 'qc-input');
        password.name = 'password';
        password.type = 'password';
        password.placeholder = 'Password';
        password.required = true;
        const submit = element('button', 'qc-button');
        submit.type = 'submit';
        let mode = 'login';
        function setMode(next) {
            mode = next;
            tabs.querySelectorAll('button').forEach((button) => {
                button.setAttribute('aria-selected', String(button.dataset.mode === mode));
            });
            name.hidden = mode === 'login';
            name.required = mode === 'register';
            password.minLength = mode === 'register' ? 8 : 0;
            password.autocomplete = mode === 'register' ? 'new-password' : 'current-password';
            submit.textContent = mode === 'login' ? 'Sign in' : 'Create account';
        }
        for (const [value, label] of [
            ['login', 'Sign in'],
            ['register', 'Create account'],
        ]) {
            const button = element('button', 'qc-tab', label);
            button.type = 'button';
            button.dataset.mode = value;
            button.setAttribute('role', 'tab');
            button.addEventListener('click', () => setMode(value));
            tabs.append(button);
        }
        tabs.setAttribute('role', 'tablist');
        form.append(name, email, password, submit);
        form.addEventListener('submit', async (event) => {
            event.preventDefault();
            submit.disabled = true;
            message(root, '');
            try {
                const payload = { email: email.value, password: password.value };
                if (mode === 'register') payload.name = name.value;
                const result = await request(`/auth/${mode === 'login' ? 'login' : 'register'}`, {
                    method: 'POST',
                    body: JSON.stringify(payload),
                });
                token = result.token;
                account = result.user;
                if (root.isConnected) {
                    renderAuth(root);
                    message(root, `Welcome, ${account.name}.`);
                } else mount();
            } catch (error) {
                message(root, error.message, 'error');
            } finally {
                submit.disabled = false;
            }
        });
        setMode('login');
        area.append(tabs, form);
    }

    async function load(root, currentRevision) {
        controller?.abort();
        controller = new AbortController();
        const list = root.querySelector('.qc-list');
        list.replaceChildren(element('p', 'qc-muted', 'Loading comments…'));
        try {
            const params = new URLSearchParams({ page_url: pageURL(), page: String(page) });
            const result = await request(`/comments?${params}`, { signal: controller.signal });
            if (currentRevision !== revision || !root.isConnected) return;
            list.replaceChildren();
            if (result.data.length === 0)
                list.append(element('p', 'qc-muted', 'No published comments yet. Start the conversation.'));
            for (const comment of result.data) {
                const article = element('article', 'qc-comment');
                const heading = element('div', 'qc-comment-heading');
                heading.append(element('strong', '', comment.author_name));
                heading.append(element('time', 'qc-muted', new Date(comment.created_at).toLocaleDateString()));
                article.append(heading, element('p', 'qc-body', comment.body));
                list.append(article);
            }
            if (result.current_page < result.last_page) {
                const more = element('button', 'qc-link', 'Next page');
                more.type = 'button';
                more.addEventListener('click', () => {
                    page += 1;
                    void load(root, revision);
                });
                list.append(more);
            }
        } catch (error) {
            if (error.name !== 'AbortError' && currentRevision === revision)
                list.replaceChildren(element('p', 'qc-error', error.message));
        }
    }

    function mount() {
        revision += 1;
        controller?.abort();
        page = 1;
        const host = document.querySelector('#quartz-comments, [data-quartz-comments]');
        if (!host) return;
        host.replaceChildren();
        const root = element('section', 'qc-root');
        root.setAttribute('aria-label', 'Comments');
        root.append(element('h2', 'qc-heading', 'Comments'));
        const list = element('div', 'qc-list');
        const note = element('p', 'qc-message');
        note.hidden = true;
        const auth = element('div', 'qc-auth');
        root.append(list, note, auth);
        host.append(root);
        renderAuth(root);
        void load(root, revision);
    }

    const style = document.createElement('style');
    style.textContent = `
        .qc-root{font:inherit;max-width:48rem;margin:2rem auto;padding:1.5rem;border:1px solid #dbe1e9;border-radius:1rem;background:#fff;color:#172033}
        .qc-heading{font-size:1.3rem;font-weight:700;margin:0 0 1.25rem}.qc-list{display:grid;gap:1rem}.qc-comment{border-bottom:1px solid #e6eaf0;padding-bottom:1rem}
        .qc-comment-heading,.qc-auth-row{display:flex;align-items:center;justify-content:space-between;gap:1rem}.qc-muted{color:#64748b;font-size:.85rem}
        .qc-body{white-space:pre-wrap;overflow-wrap:anywhere;margin:.55rem 0 0}.qc-auth{margin-top:1.5rem}.qc-tabs{display:flex;gap:.5rem;margin-bottom:.75rem}
        .qc-tab,.qc-link{border:0;background:transparent;color:#4f46e5;cursor:pointer;font:inherit}.qc-tab{padding:.5rem .75rem;border-radius:.5rem}.qc-tab[aria-selected="true"]{background:#eef2ff;font-weight:700}
        .qc-form{display:grid;gap:.75rem;margin-top:.75rem}.qc-input{box-sizing:border-box;width:100%;padding:.7rem;border:1px solid #cbd5e1;border-radius:.5rem;background:transparent;color:inherit;font:inherit}
        .qc-button{justify-self:start;padding:.65rem 1rem;border:0;border-radius:.5rem;background:#4f46e5;color:white;cursor:pointer;font:inherit;font-weight:600}.qc-button:disabled{opacity:.5;cursor:wait}
        .qc-message{padding:.75rem;border-radius:.5rem;background:#ecfdf5;color:#065f46}.qc-message[data-kind="error"],.qc-error{background:#fff1f2;color:#be123c}
        @media(max-width:600px){.qc-root{margin:1rem 0;padding:1rem}.qc-auth-row{align-items:flex-start;flex-direction:column}}
        @media(prefers-color-scheme:dark){.qc-root{background:#101827;border-color:#334155;color:#e2e8f0}.qc-comment{border-color:#334155}.qc-muted{color:#94a3b8}.qc-input{border-color:#475569}.qc-tab[aria-selected="true"]{background:#312e81;color:#e0e7ff}.qc-message{background:#064e3b;color:#d1fae5}.qc-message[data-kind="error"],.qc-error{background:#4c0519;color:#fecdd3}}
    `;
    document.head.append(style);
    document.addEventListener('nav', mount);
    document.addEventListener('prenav', () => {
        revision += 1;
        controller?.abort();
    });
    window.addEventListener('popstate', mount);
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', mount, { once: true });
    else mount();
})();
