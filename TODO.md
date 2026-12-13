# Quartz Comments implementation

- [x] Read the README specification and inspect the Laravel Go v0.3.0 starter.
- [x] Configure SQLite and add user, page, and comment schema and models (compile checked; migration execution pending SQLite dependency).
- [ ] Implement registration, login, JWT request guard, and authorization.
- [ ] Implement public, user, and administrator comment APIs with validation and limits.
- [x] Add atomic scheduled publication of overdue pending comments.
- [ ] Add IP cleanup and administrator command.
- [ ] Build the client dashboard and embeddable widget.
- [ ] Add feature tests, integration examples, and implementation documentation.
- [ ] Run migrations, tests, vet, frontend checks, and build.

## Current blocker

The installed Laravel Go SQLite driver needs `modernc.org/sqlite v1.62.0`. The configured Go mirror timed out and `proxy.golang.org` returned HTTP 403, so full tests and migration execution cannot run yet.
