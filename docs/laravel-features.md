# Laravel Go features used

This application uses `go.laravel.com` **v0.3.0**. Its version-matched Markdown guides are bundled under `go.laravel.com@v0.3.0/docs/` in the Go module cache. The links below point to the public Go documentation; consult the bundled guide when an API differs between releases.

| Application feature | Package and implementation | Source | Documentation |
| --- | --- | --- | --- |
| PostgreSQL connection and schema | `go.laravel.com/db/postgres`, `go.laravel.com/schema`; `bootstrap/app.go`, `database/migrations/` | Native | [Database](https://laravel.com/go/docs/database), [migrations](https://laravel.com/go/docs/migrations) |
| Users, pages, comments, relationships, and pagination | `go.laravel.com/model`, `go.laravel.com/pagination`; `models/`, `handlers/comments/`, `handlers/adminpages/` | Native | [Models](https://laravel.com/go/docs/models), [relationships](https://laravel.com/go/docs/model-relationships), [pagination](https://laravel.com/go/docs/pagination) |
| Factories and the mo30.ir page seeder | `go.laravel.com/factory`, `go.laravel.com/model`; `database/factories/`, `database/seeders/` | Native | [Factories](https://laravel.com/go/docs/factories), [seeding](https://laravel.com/go/docs/seeding) |
| Request validation and password hashing | `go.laravel.com/validation`, `go.laravel.com/hash`; registration, login, and comment handlers | Native | [Validation](https://laravel.com/go/docs/validation), [hashing](https://laravel.com/go/docs/hashing) |
| JWT bearer authentication | `github.com/golang-jwt/jwt/v5` signs and verifies tokens in `support/tokens/`; `auth.Via` connects the token reader to Laravel authentication | Third-party JWT library plus custom adapter | [Authentication](https://laravel.com/go/docs/authentication) |
| Administrator authorization | `go.laravel.com/auth`; `models.ModerateComment` and `auth.Authorize` in admin handlers | Native | [Authorization](https://laravel.com/go/docs/authorization) |
| Email verification and mail delivery | `go.laravel.com/auth`, `go.laravel.com/mail`; signed link, verification handlers, and queued mail | Native | [Email verification](https://laravel.com/go/docs/verification), [mail](https://laravel.com/go/docs/mail) |
| Per-IP and per-user request limits | `go.laravel.com/middleware`, `go.laravel.com/rate`; API routes and comment handlers | Native | [Rate limiting](https://laravel.com/go/docs/rate-limiting) |
| Cross-origin API requests | `middleware.HandleCORS` in `bootstrap/app.go` | Native | [Middleware](https://laravel.com/go/docs/middleware) |
| Automatic publication and IP cleanup | `go.laravel.com/schedule`; `commands/schedule.go` calls `actions/` functions | Native scheduler with application actions | [Scheduling](https://laravel.com/go/docs/scheduling) |
| Administrator creation command | `go.laravel.com/console`; `commands/create_admin.go` | Native console API with application command | [Console](https://laravel.com/go/docs/console) |
| Dashboard page and built assets | `go.laravel.com/inertia`, Vite; React, TypeScript, and Tailwind in `resources/` | Native integration plus frontend libraries | [Inertia](https://laravel.com/go/docs/inertia), [Vite](https://laravel.com/go/docs/vite) |
| Feature tests and mail fakes | `go.laravel.com/laraveltest`, `go.laravel.com/mailtest`; `tests/feature/` | Native | [Testing](https://laravel.com/go/docs/testing) |
| Static website widget | `public/widget.js` uses the REST API and renders comment text with `textContent` | Custom browser JavaScript | [Quartz components](https://quartz.jzhao.xyz/advanced/creating-components) |

The framework provides a request guard, but this application needs a JWT format that static sites can send as a bearer token. `github.com/golang-jwt/jwt/v5` handles the cryptography; the small adapter in `support/tokens/` validates issuer, audience, algorithm, and expiry, then resolves the user through the database. The widget is custom because the host website has no Go runtime or React dependency. The publication and retention actions are application rules scheduled through Laravel Go.
