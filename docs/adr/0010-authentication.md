# ADR 0010: Authentication with bcrypt and a single JWT

Status: accepted

## Context

Milestone 2 adds registration, login and request authentication. The `users` table already holds `name`, `email` (unique) and `password_hash` (`BYTEA`).

## Decision

**Passwords**
- Hash with bcrypt, cost 12.
- The only password rule is length: 8 to 72 bytes. bcrypt ignores bytes after the 72nd, so longer passwords are rejected, not truncated.

**Email**
- Trim and lowercase before storing or comparing. Check the format with `net/mail`; do not check deliverability.
- A migration adds a unique index on the normalised value, since the existing `UNIQUE` is on the raw string.

**Tokens**
- One access token, a JWT signed with HS256, valid for 24 hours. No refresh token, logout endpoint or revocation in the MVP; logging out means the client discards the token.
- The secret is `JWT_SECRET` from the environment, at least 32 bytes. The server does not start without it.
- Claims: `sub` (user id as a string), `iat`, `exp`, `iss` and `aud`. `iss` and `aud` are separate constants in code, both `"splitly"`. There is no `nbf`.
- Validation requires `exp`, pins HS256 and checks `iss` and `aud`.
- Roles and group data are never in the token. A role belongs to a membership in a group, so it is read from the database on each request.

**Login**
- A wrong email and a wrong password return the same `401 invalid credentials`. When the email is not found, the service still compares against a dummy hash so the response time does not reveal it.
- Registration returns `409` for a duplicate email, because that cannot be hidden.

**Profile**
- `GET /v1/me` returns `id`, `name` and `email`. Changing the name, changing the password and deleting the account are not in the MVP.

## Consequences

The scheme is small and easy to test. A stolen token works until it expires, and the only remedy is changing `JWT_SECRET`, which logs everyone out. If that becomes a problem, refresh tokens and revocation can be added without changing the claims. Storing the algorithm in the hash prefix (as bcrypt does) lets a later move to Argon2id happen without a forced password reset.
