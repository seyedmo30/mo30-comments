## 1. Repository description


> A lightweight, self-hosted comment management system for Quartz, GitHub Pages, and static websites, built with Laravel Go.

The project is small enough to learn Laravel Go, but sufficiently complete to test its ORM, authentication, authorization, migrations, middleware, validation, scheduler, cache and testing capabilities.

## 2. Technology stack

| Component | Technology |
|---|---|
| Backend | Official Laravel Go |
| Architecture | Full-stack monolith |
| Database | PostgreSQL |
| ORM | Native Laravel Go Models |
| Authentication | JWT Bearer Token |
| Authorization | Laravel Policies |
| Rate limiting | Laravel Rate Limiter |
| Scheduler | Laravel Task Scheduling |
| Dashboard | React + TypeScript + Tailwind CSS |
| Frontend build | Vite |
| Rendering | Client-side only (CSR) |
| Public API | REST JSON |
| Quartz integration | JavaScript / TypeScript component |
| Testing | Native Laravel Go Testing |

The application uses **PostgreSQL** for its database, including sessions, cache, and queued jobs.

### Native Laravel Go capabilities

I checked the official framework documentation:

| Requirement | Native support |
|---|---|
| ORM and relationships | ✅ |
| Database migrations | ✅ |
| Input validation | ✅ |
| Password hashing | ✅ |
| Authentication | ✅ |
| Authorization policies | ✅ |
| Optional email verification | ✅ |
| IP-based rate limiting | ✅ |
| Task scheduling | ✅ |
| Caching | ✅ |
| Pagination | ✅ |
| CORS | ✅ |
| JWT issuance and validation | ⚠️ External package or request guard |
| Static frontend assets | ✅ |

Laravel Go supports stateless authentication through request guards, but I did not find a native JWT implementation in its authentication documentation. JWT should therefore be integrated with Laravel's native authentication and authorization mechanisms instead of replacing them. [Laravel](https://laravel.com/go/docs/installation?utm_source=chatgpt.com)

## 3. Application architecture

```text
Quartz / GitHub Pages
        │
        │ HTTPS / REST API
        ▼
┌─────────────────────────────────────┐
│          Laravel Go Monolith        │
│                                     │
│  Authentication / JWT               │
│  Rate Limiter                       │
│  Authorization                      │
│  Comment Manager                    │
│  Moderation                         │
│  Scheduler                          │
│                                     │
│  Static React Dashboard             │
│  Native Laravel ORM                 │
│           │                         │
│       PostgreSQL                    │
└─────────────────────────────────────┘
```

The dashboard and backend belong to the same repository and application. The dashboard will be built into static HTML, JavaScript and CSS assets and served by Go. No Node.js server or SSR will be required in production.

See [Laravel Go features used](docs/laravel-features.md) for the implementation and package map.

GitHub Pages will remain completely static, while Laravel Go runs on a separate server.

## 4. Comment lifecycle

| Action | Status | Publicly visible |
|---|---|---|
| User submits comment | `pending` | No |
| Admin approves before 24 hours | `approved` | Yes |
| Admin rejects comment | `rejected` | No |
| 24 hours pass without moderation | `approved` | Yes |
| Admin hides an approved comment | `rejected` | No |

The native Laravel scheduler runs every minute and automatically approves pending comments that are at least 24 hours old. Rejected comments must never be automatically published.

```text
                      ┌── Admin approves ──► Approved
                      │
New Comment ──► Pending ── 24 hours elapsed ─► Approved
                      │
                      └── Admin rejects ───► Rejected
```

## 5. Initialize the project locally

If you haven't installed the Laravel CLI yet:

```bash
curl -fsSL https://laravel.com/install.sh | sh

export PATH="$HOME/.laravel/bin:$PATH"
```

Create the project:

```bash
mkdir -p ~/projects
cd ~/projects

laravel new quartz-comments --go

cd quartz-comments
code .
```

### PostgreSQL setup for this repository

Start PostgreSQL, then create a role and database. Run these commands with an account that can create roles and databases:

```bash
createuser --createdb --pwprompt -U postgres -h 127.0.0.1 laravel
createdb --owner=laravel -U postgres -h 127.0.0.1 laravel
```

Copy `.env.example` to `.env` and set `DATABASE_URL` to your role's connection string:

```ini
DATABASE_URL=postgres://laravel:YOUR_PASSWORD@127.0.0.1:5432/laravel
```

Percent-encode special characters in the password (for example, `@` becomes `%40`). The role needs `CREATEDB` for `go test ./...`, because Laravel's `RefreshDatabase` creates separate PostgreSQL test databases. Once configured, run `go run . migrate` and `go run . serve` to start the application.

Set `JWT_SECRET` in `.env` to a random secret of at least 32 bytes (for example, generate one with `openssl rand -hex 32`). `JWT_ISSUER` defaults to `APP_URL`, `JWT_AUDIENCE` defaults to `quartz-comments`, and `JWT_EXPIRATION_MINUTES` defaults to `60`. The API accepts `POST /api/v1/auth/register` and `POST /api/v1/auth/login`; send the returned token as `Authorization: Bearer <token>` to `GET /api/v1/auth/me`.

| Environment variable | Purpose |
| --- | --- |
| `APP_URL`, `APP_KEY`, `APP_DEBUG` | Public app URL, encryption key, and debug mode |
| `DATABASE_URL` | PostgreSQL connection for data, sessions, cache, and queued jobs |
| `JWT_SECRET`, `JWT_ISSUER`, `JWT_AUDIENCE`, `JWT_EXPIRATION_MINUTES` | Bearer token signing and validation |
| `COMMENT_ALLOWED_HOSTS` | Exact website hostnames whose pages may receive comments |
| `CORS_ALLOWED_ORIGINS` | Exact website origins allowed to call the browser API |
| `COMMENT_AUTO_PUBLISH_ENABLED`, `COMMENT_AUTO_PUBLISH_AFTER_HOURS` | Automatic publication switch and delay (enabled, 24 hours by default) |
| `IP_RETENTION_DAYS` | Registration and comment IP retention period (30 days by default) |
| `MAIL_MAILER`, `QUEUE_CONNECTION` | Verification email delivery and background queue |

See [.env.example](.env.example) for the complete configuration template.

Set `COMMENT_ALLOWED_HOSTS` to a comma-separated list of exact website hostnames that may receive comments, and `CORS_ALLOWED_ORIGINS` to their exact browser origins (including scheme). The example configuration allows `example.github.io`. The public `GET /api/v1/comments?page_url=...` endpoint returns approved comments only. Authenticated users can submit to `POST /api/v1/comments` and view their own statuses at `GET /api/v1/me/comments`. Administrators can use `/api/v1/admin/dashboard`, `/comments`, `/pages`, and `/users`, and can approve or reject with `PATCH /api/v1/admin/comments/{id}/status` or delete with `DELETE /api/v1/admin/comments/{id}`.

After migrating, run `go run . admins:create` to create the first administrator. The command asks for a name, email, and password, confirms the password, and stores its hash. It does not accept a password as a command argument. Run `go run . schedule:work` in a separate process to publish overdue comments and clear stored registration and comment IP addresses daily. `IP_RETENTION_DAYS` controls how long IP addresses are kept (default: 30 days).

To add the supplied `www.mo30.ir` sitemap pages, set `COMMENT_ALLOWED_HOSTS=www.mo30.ir` (or include it in the comma-separated list) and run `go run . db:seed mo30-pages` after migrating. The seeder keeps existing pages and can be run again. For a widget hosted on that site, also include `https://www.mo30.ir` in `CORS_ALLOWED_ORIGINS`.

Build the React dashboard with `npm run build`, then open `/dashboard`. The widget is a standalone script at `/widget.js`; `/widget-demo.html` is a static test page. The dashboard keeps its JWT in tab-scoped `sessionStorage`, validates it on reload, and clears it on logout or expiry. The widget keeps its token only in memory.

Users can request an optional verification email from their dashboard; administrators can send one from the Users screen. The signed link confirms ownership without requiring the dashboard's JWT. Set `APP_URL` to the public Go app URL and configure a real mail transport to deliver these emails (`MAIL_MAILER=log` only writes them to the application log). With the default database queue, run `go run . queue:work` in a separate process to send queued mail.

### Static site integration

Add this HTML to a GitHub Pages page or another static site. Replace the server address with the URL of your Laravel Go application, and allow the site's hostname and origin in `COMMENT_ALLOWED_HOSTS` and `CORS_ALLOWED_ORIGINS`:

```html
<div id="quartz-comments"></div>
<script src="https://comments.example.com/widget.js"
        data-api-url="https://comments.example.com/api/v1" defer></script>
```

For Quartz 5, place this component in a [Quartz component plugin](https://quartz.jzhao.xyz/advanced/creating-components) and add it to your content layout. The widget listens for Quartz's `nav` event and reloads comments after page navigation:

```tsx
import type { QuartzComponent, QuartzComponentConstructor } from "@quartz-community/types"

export default (() => {
  const Comments: QuartzComponent = () => <div id="quartz-comments" />
  Comments.afterDOMLoaded = `
    if (!document.querySelector('script[data-quartz-comments-loader]')) {
      const script = document.createElement('script')
      script.src = 'https://comments.example.com/widget.js'
      script.dataset.apiUrl = 'https://comments.example.com/api/v1'
      script.dataset.quartzCommentsLoader = ''
      document.head.append(script)
    }
  `
  return Comments
}) satisfies QuartzComponentConstructor
```

In a Quartz 5 plugin template, save that component as `src/components/Comments.tsx`, export it as `Comments` from both `src/components/index.ts` and `src/index.ts`, and add a `Comments` entry under `quartz.components` in the plugin manifest. Add the component to the content layout using Quartz's plugin configuration. The script loads once; the widget listens for Quartz's `nav` and `prenav` events after that. [Quartz component guide](https://quartz.jzhao.xyz/advanced/creating-components)

### Daily commands and API examples

This repository requires Go 1.27, Node.js 22.18+ or 24.11+, and PostgreSQL. From a fresh clone, run:

```bash
cp .env.example .env
go run . key:generate
# Set DATABASE_URL, JWT_SECRET, COMMENT_ALLOWED_HOSTS, and CORS_ALLOWED_ORIGINS in .env.
npm install
go run . migrate
npm run build
go run . admins:create
go run . serve
```

The app serves the dashboard at `http://localhost:8000/dashboard`, the public JSON API at `http://localhost:8000/api/v1/comments`, the widget at `http://localhost:8000/widget.js`, and the local widget demo at `http://localhost:8000/widget-demo.html`. In separate processes, run `go run . schedule:work` for publication and IP cleanup and `go run . queue:work` for queued verification mail. The default `MAIL_MAILER=log` records email content in logs; configure a delivery transport before expecting inbox delivery.

To test and build a production binary:

```bash
go test ./...
go vet ./...
npm run types:check
npm run check
npm run build
go build -o quartz-comments .
./quartz-comments serve
```

The PostgreSQL role in `DATABASE_URL` needs database creation rights for the isolated test databases. Build frontend assets before starting the binary; the Go app serves them from `public/build`.

Example REST requests (replace the hostname, account details, and token):

```bash
curl 'http://localhost:8000/api/v1/comments?page_url=https%3A%2F%2Fexample.github.io%2Fpost'

curl -X POST 'http://localhost:8000/api/v1/auth/register' \
  -H 'Content-Type: application/json' \
  -d '{"name":"Reader","email":"reader@example.com","password":"replace-with-a-long-password"}'

curl -X POST 'http://localhost:8000/api/v1/auth/login' \
  -H 'Content-Type: application/json' \
  -d '{"email":"reader@example.com","password":"replace-with-a-long-password"}'

# Copy the token from the login response into this shell variable.
TOKEN='paste-token-here'
curl -X POST 'http://localhost:8000/api/v1/comments' \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"page_url":"https://example.github.io/post","body":"Hello from the static site"}'
curl -H "Authorization: Bearer $TOKEN" 'http://localhost:8000/api/v1/me/comments'
```

An administrator signs in through the same login endpoint, then uses that token for `/api/v1/admin/dashboard`, `/comments`, `/pages`, and `/users`. To approve a comment, send `PATCH /api/v1/admin/comments/{id}/status` with `{"status":"approved"}`; `rejected` hides it. Public responses include an author's name and comment text, but no email or IP address.

```bash
ADMIN_TOKEN='paste-administrator-token-here'
curl -H "Authorization: Bearer $ADMIN_TOKEN" 'http://localhost:8000/api/v1/admin/dashboard'
curl -X PATCH 'http://localhost:8000/api/v1/admin/comments/123/status' \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"status":"approved"}'
```

For deployment, set `APP_DEBUG=false`, keep `APP_KEY` and `JWT_SECRET` private, use HTTPS, and allow only the static site's exact hostname and origin. Dashboard JWTs live in tab-scoped `sessionStorage` until logout or expiry; the widget keeps its token in memory. An unverified email does not block comments. Pending comments are published automatically after the configured delay unless `COMMENT_AUTO_PUBLISH_ENABLED=false`. Stored registration and submission IPs are cleared by the daily schedule after `IP_RETENTION_DAYS` (30 by default). The application has rate limits, but no CAPTCHA or upstream traffic filtering.

The remainder of this README preserves the original implementation brief.

## 6. Complete development command for Codex

Copy and execute the following command inside your project directory.

It instructs Codex to implement the entire application, research the native Laravel Go capabilities, and avoid unnecessary custom implementations.

```bash
codex "$(cat <<'PROMPT'
# Project: Quartz Comments

Develop a lightweight, self-hosted comment management system
for Quartz, GitHub Pages, and other static websites.

The primary purpose of this project is to learn, evaluate,
and test the official Laravel Go framework.

Official references:
- https://github.com/laravel/go
- https://github.com/laravel/go-framework
- https://laravel.com/go
- https://laravel.com/go/docs/installation
- https://quartz.jzhao.xyz/

# 1. Critical Development Rules

- Use the official Laravel Go framework.
- Do not use Laravel PHP or Goravel.
- Read the existing AGENTS.md and bundled Laravel skills.
- Inspect go.mod and identify the installed framework version.
- Read the documentation for that exact version.
- Never assume Laravel PHP APIs exist in Laravel Go.

For every required functionality, follow this priority:

1. Native Laravel Go functionality.
2. Official Laravel Go packages.
3. Search for compatible, maintained third-party Go packages.
4. Go standard library.
5. Minimal custom implementation as a last resort.

Do not reimplement functionality already provided by Laravel.

Prefer native Laravel features for:

- ORM and relationships
- Query builder
- Database migrations
- Seeders and factories
- Authentication guards
- Authorization policies
- Password hashing
- Input validation
- Email verification
- Notifications and mail
- Cache
- Rate limiting
- Scheduler
- Middleware
- Pagination
- Configuration
- Logging
- Feature testing

Keep the architecture simple and idiomatic.

Do not introduce unnecessary repositories, interfaces,
wrappers, abstractions, microservices, or design patterns.

# 2. Technology Stack

- Backend: Laravel Go
- Architecture: monolith
- Database: PostgreSQL
- ORM: native Laravel Go ORM
- Authentication: JWT
- Authorization: native Laravel policies
- Frontend: React, TypeScript, Tailwind CSS
- Asset bundling: existing Laravel Vite tooling
- API: REST JSON
- Scheduler: native Laravel scheduler

Run a local PostgreSQL server and create a database and role for the application.

Configure:

DATABASE_URL=postgres://postgres@127.0.0.1:5432/laravel

Register the official Laravel PostgreSQL driver.

Use the native database cache store for persistent rate limits
and scheduler locks.

Do not require Redis or Docker for local development.

# 3. User Authentication

Implement simple registration with:

- Name
- Email
- Password

Requirements:

- Email must be unique at the database level.
- Normalize email addresses before storage and lookup.
- Use Laravel's native validation and password hashing.
- Email verification is optional.
- Do not require phone numbers.
- Do not require OTP.
- Users can immediately log in after registration.
- Users can immediately submit comments after registration.
- Users can optionally verify their email from their dashboard.
- Use native Laravel email verification whenever possible.
- Provide a local development mail configuration.
- Never treat an unverified email as proof of identity.
- Never authenticate a user using only their email or IP.

User roles:

- user
- admin

New registrations must always have the user role.

Create the initial admin through a secure console command
or seeder using environment configuration.

Never hardcode administrator credentials.
Never expose public admin registration.

# 4. JWT Authentication

Use JWT Bearer authentication for protected API endpoints.

First investigate whether the installed Laravel Go version
provides native JWT functionality.

If not, search for Laravel Go compatible JWT packages.

Investigate:

github.com/jakubhomoly/jwtauth

Check its compatibility, maintenance, and security before use.

If it is unsuitable, use:

github.com/golang-jwt/jwt/v5

Integrate JWT validation with Laravel's native request guard
and authorization system, such as auth.Via where available.

Do not downgrade Laravel just to support a JWT package.
Do not implement JWT cryptography manually.

Requirements:

- Configurable JWT secret
- Configurable expiration, default 60 minutes
- Explicit allowed signing algorithm
- Validate signature, issuer, audience, and expiration
- User ID in the subject claim
- Resolve the current user through Laravel authentication
- Enforce administrator permissions server-side
- Do not trust roles supplied by the frontend
- Never include passwords, IP addresses, or unnecessary
  personal information inside JWT payloads

Use native password hashing and credential validation.

Be aware that Laravel session-based authentication methods
may not work directly on stateless API routes.

Keep token storage safe. Use tab-scoped session storage for dashboard reloads and in-memory storage for the widget.
Do not persist JWTs in localStorage.

For the initial MVP, users can log in again when tokens expire.
Do not introduce a complex refresh-token system.

# 5. Database Design

Use native Laravel migrations, models, and relationships.

## users

Reuse the existing Laravel user model where possible.

Fields:

- id
- name
- email (unique)
- password
- role
- email_verified_at (nullable)
- registration_ip (nullable)
- created_at
- updated_at

## pages

Fields:

- id
- url (unique)
- created_at
- updated_at

Each page represents a canonical URL of a static website.

Create the page automatically when its first comment
is submitted.

Validate URLs and only accept configured website domains.

Remove URL fragments and tracking query parameters.
Use a consistent canonical URL normalization policy.

Do not fetch submitted URLs from the backend.

## comments

Fields:

- id
- user_id
- page_id
- body
- status
- ip_address (nullable)
- published_at (nullable)
- moderated_at (nullable)
- moderated_by (nullable)
- created_at
- updated_at

Comment statuses:

- pending
- approved
- rejected

Relationships:

- User has many comments.
- Page has many comments.
- Comment belongs to a user.
- Comment belongs to a page.

Create appropriate database constraints and indexes.

At minimum, index:

- users.email
- pages.url
- comments.page_id and comments.status
- comments.status and comments.created_at
- comments.user_id

Use native Laravel relationships and eager loading
to prevent N+1 query problems.

# 6. Comment Moderation

Every newly submitted comment must have:

status = pending

A pending comment must never appear in the public API.

The administrator can:

- Approve a pending comment immediately.
- Reject a pending comment.
- Hide or reject an already approved comment.
- Restore a rejected comment through explicit approval.
- Permanently delete a comment.

An approved comment is publicly visible.

A rejected comment must never be published automatically.

Store moderation timestamps and the responsible admin ID.

For automatically approved comments, moderated_by can be null.

Use atomic database updates to avoid race conditions between
administrator actions and scheduled publication.

# 7. Automatic Publication

Use the native Laravel task scheduler.

Create a console command:

comments:publish-pending

Run it every minute.

Automatically approve comments where:

status = pending
AND
created_at <= current UTC time - 24 hours

Set:

status = approved
published_at = current UTC time

Use the native query builder or ORM for the update.

The command must be:

- Idempotent
- Safe to execute repeatedly
- Safe against concurrent moderation
- Able to process overdue comments after server downtime

Do not implement a custom goroutine-based scheduler,
time.Ticker, or external cron library.

Register the task using Laravel's native scheduler.

Use overlap protection where supported.

The moderation delay must be configurable:

COMMENT_AUTO_PUBLISH_AFTER_HOURS=24

Allow automatic publication to be disabled through
configuration if spam becomes a problem.

# 8. Rate Limiting and Abuse Protection

Use the native Laravel Rate Limiter.

Apply independent limits by IP and authenticated user.

Suggested configurable defaults:

Public comment reading:
- 60 requests per minute per IP.

Registration:
- 3 accounts per day per IP.

Login:
- 10 requests per minute per IP.
- 5 failed attempts per minute per email.

Comment submission:
- 3 comments per minute per user.
- 10 comments per hour per user.
- 15 comments per hour per IP.

Email verification resend:
- 3 requests per hour per user.

Return HTTP 429 when a rate limit is exceeded.

Include Retry-After when supported by the framework.

Use Laravel's native trusted-proxy configuration and
client IP extraction.

Do not blindly trust X-Forwarded-For headers.

IP limits must still apply to authenticated users so creating
multiple accounts does not bypass the IP policy.

Store the registration IP and comment submission IP privately.
Never expose these IPs in public responses.

Make IP retention configurable, defaulting to 30 days.
Use the scheduler to remove expired stored IP information.

Additional protection:

- Maximum comment length: 2000 characters.
- Reject empty or whitespace-only comments.
- Limit HTTP request body size.
- Reject invalid page URLs.
- Implement appropriate HTTP server timeouts.
- Render comment bodies as plain text.
- Prevent XSS and SQL injection.
- Apply pagination to all comment-listing endpoints.
- Configure exact allowed CORS origins.
- Never expose private user fields in public responses.
- Avoid logging passwords, JWTs, or sensitive user information.

Document that application-level rate limiting does not provide
complete protection from distributed or network-level DDoS.

# 9. REST API

Use versioned endpoints under /api/v1.

## Authentication

POST /api/v1/auth/register
POST /api/v1/auth/login
GET  /api/v1/auth/me

Implement optional email verification endpoints using
native Laravel functionality.

## Public comments

GET /api/v1/comments?page_url={url}&page=1

Return approved comments for the requested page.

Public comment fields:

- id
- author_name
- body
- created_at
- published_at

Never return email, IP address, password, or other
private account information.

## Authenticated user endpoints

POST /api/v1/comments
GET  /api/v1/me/comments

Example submission:

{
  "page_url": "https://example.github.io/notes/golang",
  "body": "This article was very helpful."
}

Return HTTP 201 with pending status.

Users can see the moderation status of their own comments.

## Administrator endpoints

GET    /api/v1/admin/dashboard
GET    /api/v1/admin/comments
GET    /api/v1/admin/pages
GET    /api/v1/admin/users
PATCH  /api/v1/admin/comments/{id}/status
DELETE /api/v1/admin/comments/{id}

Support server-side filtering and pagination by:

- Page
- Status
- User
- Date range
- Comment content

Use native Laravel routing, middleware, validation,
authorization policies, and JSON responses.

# 10. Frontend Dashboard

Create a simple, responsive, client-side dashboard.

Use the existing React, TypeScript, Tailwind CSS, and
Vite dependencies provided by the Laravel starter project.

Requirements:

- No server-side rendering.
- No Next.js or Nuxt.
- No separate frontend server in production.
- No server-side HTML templates containing dynamic user data.
- Use static HTML, JavaScript, and CSS build output.
- Serve the compiled frontend from the Go application.
- Communicate with the backend using REST JSON and JWT.

Reuse existing frontend components wherever possible.

Provide:

## Login and registration

Simple authentication forms.

## User dashboard

- User profile
- Email verification status
- Optional email verification button
- My comments
- Moderation status of each comment
- Logout

## Admin dashboard

Summary cards:

- Total comments
- Pending comments
- Approved comments
- Rejected comments
- Total users
- Total pages

Navigation:

- Dashboard
- Comments
- Pages
- Users
- Logout

Comment management table:

- ID
- Page URL
- Author
- Comment
- Status
- Created time
- Time remaining before automatic publication
- Actions

Actions:

- Approve
- Reject
- Delete

Provide filters and search.

Allow comments to be grouped by page.

For each page display:

- Page URL
- Total comments
- Pending comments
- Approved comments
- Rejected comments

Clicking a page opens its comment list.

The users page must display:

- Name
- Email
- Email verification status
- Registration date
- Number of comments

Allow the administrator to inspect verification status
and initiate an optional verification email.

Do not falsely mark an email as verified without
confirmation of ownership.

Use a minimal modern design with a sidebar, tables,
status badges, and light/dark mode.

Do not spend excessive effort on frontend complexity.

# 11. Quartz and GitHub Pages Integration

Create a reusable comment widget using JavaScript or TypeScript.

It must work on a static website without requiring React
or a backend on the static website itself.

Provide a reusable integration example such as:

<div id="quartz-comments"></div>

<script
  src="https://comments.example.com/widget.js"
  data-api-url="https://comments.example.com/api/v1"
  defer>
</script>

The widget must:

- Identify the canonical URL of the current page.
- Fetch approved comments from the REST API.
- Display existing comments.
- Allow users to register.
- Allow users to log in.
- Allow authenticated users to submit comments.
- Display a pending moderation confirmation.
- Handle loading, empty, success, and error states.
- Safely render comments as plain text.
- Handle expired JWTs.
- Support mobile devices and dark mode.

Do not embed secrets inside the public JavaScript.

Provide Quartz component/plugin integration examples
appropriate to the documented Quartz version.

Handle Quartz client-side navigation events.

Reload comments when the visitor changes pages.
Avoid duplicate event listeners and stale API responses.

Create a simple static demonstration page so the widget
can be tested locally without installing Quartz.

# 12. Testing

Use Laravel Go's native testing capabilities.

Create feature tests for:

- Successful registration.
- Duplicate email rejection.
- Login success and failure.
- Invalid and expired JWT rejection.
- Access without authentication.
- Access to admin routes by a normal user.
- Comment submission without email verification.
- Pending comment creation.
- Pending comments hidden from the public API.
- Manual approval and publication.
- Manual rejection.
- Automatic publication after exactly 24 hours.
- No publication before 24 hours.
- Rejected comments never being automatically published.
- Idempotent scheduler execution.
- Page-specific comment isolation.
- Filtering and pagination.
- IP-based rate limiting.
- User-based rate limiting.
- Spoofed forwarded IP headers.
- XSS prevention.
- Allowed and disallowed website origins.
- Private information excluded from public responses.

Use Laravel's native test clock, factories, seeders,
and subsystem fakes wherever available.

Do not wait 24 real hours in tests.

# 13. Documentation

Create a complete README.md covering:

- Project overview
- Requirements
- Local installation
- Database configuration
- Environment variables
- Creating the first administrator
- Running migrations
- Running the application
- Running the scheduler
- Running the queue worker if needed
- Running tests
- Building frontend assets
- Building the production binary
- REST API examples using curl
- Quartz integration
- GitHub Pages integration
- Security limitations
- IP and email privacy considerations

Create an additional document:

docs/laravel-features.md

For every major implementation, document:

- Laravel Go feature used
- Framework package
- Relevant documentation reference
- Whether it is native, third-party, or custom
- Why a custom implementation was necessary, if applicable

This document is particularly important because
the primary purpose of the project is learning Laravel Go.

# 14. Development Workflow

Do not merely produce a plan or code snippets.

Implement the application inside the current repository.

Start by inspecting the existing Laravel project.

Use version-matched documentation and installed source code.
Search official documentation and package repositories
when functionality is unavailable or unclear.

Preserve Laravel's original project conventions.

Keep the implementation small, readable, and maintainable.

Run:

go mod tidy
go test ./...
go vet ./...
npm run check
npm run build

Run the migrations against the local development database.

Verify that the application starts successfully.

Verify the REST endpoints and scheduler.

Fix compilation and test failures before finishing.

At the end, provide:

1. Implemented functionality.
2. Project directory structure.
3. Exact commands to run the application.
4. Dashboard and API URLs.
5. How to create the initial administrator.
6. How to integrate the widget into Quartz.
7. Native Laravel Go features used.
8. Third-party dependencies and reasons.
9. Custom implementations and reasons.
10. Test results and any remaining limitations.

Avoid overengineering.

The goal is a small working application that demonstrates
as many useful native Laravel Go features as possible.
PROMPT
)"
```

## 7. Run the application after development

In your first terminal:

```bash
cd ~/projects/quartz-comments

laravel migrate
laravel dev
```

In your second terminal:

```bash
cd ~/projects/quartz-comments

laravel schedule:work
```

The official Laravel scheduler supports `schedule:work`, `schedule:run`, `schedule:list`, periodic execution and overlap protection. [Laravel](https://laravel.com/go/docs/scheduling?utm_source=chatgpt.com)

Your expected application endpoints:

| URL | Purpose |
|---|---|
| `localhost:8000` | Application |
| `localhost:8000/dashboard` | Dashboard |
| `localhost:8000/api/v1/comments` | Public comment API |
| `localhost:8000/widget.js` | Embeddable widget |

## 8. Why this is a good Laravel Go test project

| Laravel Go package | What you will learn |
|---|---|
| `go.laravel.com/model` | ORM, relationships, eager loading |
| `go.laravel.com/db` | Database queries |
| `go.laravel.com/schema` | Database migrations |
| `go.laravel.com/auth` | Authentication and authorization |
| `go.laravel.com/hash` | Password hashing |
| `go.laravel.com/validation` | Request validation |
| `go.laravel.com/rate` | IP and user rate limiting |
| `go.laravel.com/cache` | Persistent cache |
| `go.laravel.com/schedule` | Scheduled tasks |
| `go.laravel.com/routing` | Routing |
| `go.laravel.com/middleware` | HTTP middleware |
| `go.laravel.com/mail` | Optional email verification |
| `go.laravel.com/web` | HTTP requests and responses |

Official references: [Authentication](https://laravel.com/go/docs/authentication?utm_source=chatgpt.com) · [Rate limiting](https://laravel.com/go/docs/rate-limiting?utm_source=chatgpt.com) · [Scheduling](https://laravel.com/go/docs/scheduling?utm_source=chatgpt.com) · [Email verification](https://laravel.com/go/docs/verification?utm_source=chatgpt.com) · [Quartz component development](https://quartz.jzhao.xyz/advanced/creating-components?utm_source=chatgpt.com)

**Two important considerations:**

- **DDoS protection:** Native IP-based rate limiting is sufficient for experimenting with the framework and mitigating ordinary spam and abuse. For public production deployment, consider Cloudflare or another upstream protection service.
- **Automatic approval:** Attackers could intentionally submit spam and wait 24 hours for publication. That is why I included a configuration option to disable automatic publication without changing the source code.

I selected PostgreSQL, React, password-based registration, configurable rate limits and optional user-initiated email verification as defaults for your experiment.

The command is a complete implementation specification for Codex; I have not executed or tested the resulting application on your local machine.
