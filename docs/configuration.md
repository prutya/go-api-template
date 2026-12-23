# Application configuration

The server, worker, and scheduler read `app.json` from their working directory
at startup. For local development, create it in the repository root. Git ignores
this file. Restart the affected processes after changing settings.

## Local setup

For `mise run dev` with the bundled [Compose services](../docker-compose.yml),
start with this `app.json`. It connects to PostgreSQL and Valkey on the host's
loopback interface and disables external email and CAPTCHA calls.

```json
{
  "listen_addr": "127.0.0.1:3333",
  "database_url": "postgres://postgres:postgres@127.0.0.1:5432/postgres?sslmode=disable",
  "tasks_redis_addr": "127.0.0.1:6379",
  "cors_allowed_origins": ["http://localhost:3210"],
  "captcha_enabled": false,
  "transactional_emails_enabled": false,
  "log_level": "debug"
}
```

Set the origin to your frontend's exact scheme, hostname, and port. With email
delivery disabled, check the worker's debug logs for verification and reset
codes. Disabled CAPTCHA accepts every verification attempt. Use these settings
only for local development.

The server and worker check PostgreSQL and Redis connectivity at startup.
The scheduler only needs Redis. All three read the domain blocklist from
[`config/email-blocklist.conf`](../config/email-blocklist.conf), relative to
the working directory.

## Environment overrides

Environment variables take precedence over `app.json`, followed by the
[loader defaults](../internal/config/config.go). Uppercase the key and add
`APP_`. For example, to change the log level for one run, use

```sh
APP_LOG_LEVEL=info mise run dev
```

Use JSON arrays for lists in the file and comma-separated values in the
environment. Write durations as strings with units, such as `"500ms"`, `"5m"`,
or `"36h"`. Use unquoted JSON numbers and booleans.

**Keys marked “unset” need an entry in `app.json` for environment overrides
to work.** The current Viper loader only unmarshals keys it knows from the
file or its defaults. Use an empty string placeholder for each of these
settings you supply through the environment, or `[]` for `cors_allowed_origins`.
For example, include `"database_url": ""` when supplying `APP_DATABASE_URL`.

Keep database credentials, Redis passwords, and provider secrets out of
version control. [`app.example.json`](../app.example.json) lists all supported
keys with sample values. The tables below show the actual defaults when a
key is omitted.

## Logging

| Key | Type | Default | Meaning |
| --- | --- | --- | --- |
| `log_level` | string | `info` | Minimum level. Accepts `debug`, `info`, `warn`, `warning`, or `error`. Debug messages require the `debug` build tag, which Air uses. |
| `log_format` | string | `json` | Output format, either `json` or `text`. |
| `log_time_format` | string | `iso8601` | Loaded but currently unused by the logger. |
| `log_show_caller_in_debug` | boolean | `true` | Include the caller's file and line in debug builds. |

## HTTP server

| Key | Type | Default | Meaning |
| --- | --- | --- | --- |
| `listen_addr` | string | `:3333` | Address and port. An empty host listens on all interfaces. |
| `trusted_proxies` | string array | `[]` | IP addresses or CIDRs allowed to supply `X-Real-IP`. An empty list uses the direct peer. See [trusted proxies](trusted-proxies.md). |
| `request_timeout` | duration | `60s` | Deadline applied to each request's context. |
| `read_timeout` | duration | `0s` | Time to read the entire request, including the body. Zero disables the overall read deadline. |
| `read_header_timeout` | duration | `10s` | Time to read request headers. Zero uses `read_timeout`. |
| `write_timeout` | duration | `0s` | Response write timeout. Zero disables the deadline. |
| `idle_timeout` | duration | `0s` | Wait for the next request on a keep-alive connection. Zero uses `read_timeout`. |
| `shutdown_timeout` | duration | `15s` | Time budget for graceful HTTP shutdown. |

### Cross-origin requests

| Key | Type | Default | Meaning |
| --- | --- | --- | --- |
| `cors_allowed_origins` | string array | unset | Origins allowed to call the API. The CORS middleware allows all origins when this list is empty. Set explicit frontend origins. |
| `cors_allowed_methods` | string array | `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `OPTIONS` | Allowed request methods. |
| `cors_allowed_headers` | string array | `Accept`, `Authorization`, `Content-Type`, `X-Captcha-Response` | Allowed request headers. |
| `cors_exposed_headers` | string array | `Link` | Additional response headers browser scripts can read. |
| `cors_allow_credentials` | boolean | `true` | Allow credentialed cross-origin requests, including cookies. |
| `cors_max_age` | duration | `5m` | How long browsers may cache a preflight result. |

## PostgreSQL

The server and worker each use their own connection pool. Set the limits
with the total number of running processes in mind.

| Key | Type | Default | Meaning |
| --- | --- | --- | --- |
| `database_url` | string | unset | PostgreSQL connection URL for pgx. Supply it for the server and worker. |
| `database_max_open_connections` | integer | `20` | Maximum open connections per pool. Zero means unlimited. |
| `database_max_idle_connections` | integer | `5` | Maximum connections kept idle. Zero keeps none. |
| `database_max_connection_lifetime` | duration | `30m` | Maximum age of a connection. Zero disables age-based expiry. |
| `database_max_connection_idle_time` | duration | `5m` | Maximum time a connection can sit idle. Zero disables idle expiry. |

## Authentication

### Sessions and tokens

Refresh-token cookies always use `Secure`, `HttpOnly`, and `SameSite=Strict`.

| Key | Type | Default | Meaning |
| --- | --- | --- | --- |
| `authentication_timing_attack_delay` | duration | `500ms` | Minimum duration for protected authentication operations. |
| `authentication_refresh_token_ttl` | duration | `36h` | Lifetime of a session and its refresh token, renewed on refresh. |
| `authentication_refresh_token_secret_length` | uint32 | `32` | Loaded but unused. Refresh tokens use ES256 signing keys. |
| `authentication_refresh_token_leeway` | duration | `0s` | Grace period for concurrent reuse of a rotated refresh token before reuse terminates the session. |
| `authentication_refresh_token_cookie_name` | string | `refresh_token` | Cookie used to store and read the refresh token. |
| `authentication_refresh_token_cookie_domain` | string | `""` | Cookie domain. Empty keeps the cookie host-only. |
| `authentication_refresh_token_cookie_path` | string | `/account/refresh-session` | Request path to which the browser sends the cookie. |
| `authentication_access_token_ttl` | duration | `5m` | Lifetime of an access token. |
| `authentication_access_token_secret_length` | uint32 | `32` | Loaded but unused. Access tokens use ES256 signing keys. |

### Email verification and password reset

| Key | Type | Default | Meaning |
| --- | --- | --- | --- |
| `authentication_email_verification_cooldown` | duration | `1m` | Minimum wait before requesting another verification code. |
| `authentication_email_verification_code_ttl` | duration | `15m` | Verification code lifetime. |
| `authentication_email_verification_max_attempts` | integer | `5` | Maximum attempts to verify a code. |
| `authentication_password_reset_cooldown` | duration | `1m` | Minimum wait before requesting another password reset code. |
| `authentication_password_reset_code_ttl` | duration | `15m` | Password reset code lifetime. |
| `authentication_password_reset_max_attempts` | integer | `5` | Maximum attempts to verify a reset code. |
| `authentication_password_reset_token_ttl` | duration | `15m` | Lifetime of the token issued after a reset code is verified. |

### Argon2id

Passwords and one-time codes (OTPs) use separate hashing parameters.
[Argon2id memory values](https://pkg.go.dev/golang.org/x/crypto/argon2#IDKey)
are in KiB. The example sets OTP memory to `32` KiB. Omitting that key uses
the default of `32768` KiB (32 MiB).

| Key | Type | Default | Meaning |
| --- | --- | --- | --- |
| `authentication_password_argon2_memory` | uint32 | `65536` | Memory per password hash in KiB. |
| `authentication_password_argon2_iterations` | uint32 | `3` | Passes over memory per password hash. |
| `authentication_password_argon2_parallelism` | uint8 | `2` | Parallel lanes per password hash. |
| `authentication_password_argon2_salt_length` | uint32 | `16` | Random salt length in bytes. |
| `authentication_password_argon2_key_length` | uint32 | `32` | Derived key length in bytes. |
| `authentication_otp_argon2_memory` | uint32 | `32768` | Memory per OTP hash in KiB. |
| `authentication_otp_argon2_iterations` | uint32 | `1` | Passes over memory per OTP hash. |
| `authentication_otp_argon2_parallelism` | uint8 | `2` | Parallel lanes per OTP hash. |
| `authentication_otp_argon2_salt_length` | uint32 | `16` | Random salt length in bytes. |
| `authentication_otp_argon2_key_length` | uint32 | `16` | Derived key length in bytes. |

## Cloudflare Turnstile

When verification is enabled, supply the secret for your widget. The example
uses a [Cloudflare test key](https://developers.cloudflare.com/turnstile/troubleshooting/testing/)
that always passes validation. Replace it before deployment.

| Key | Type | Default | Meaning |
| --- | --- | --- | --- |
| `captcha_enabled` | boolean | `true` | Verify CAPTCHA responses through Turnstile. |
| `captcha_turnstile_base_url` | string | `https://challenges.cloudflare.com/turnstile/v0` | HTTPS base URL. The client appends `/siteverify` and rejects redirects. |
| `captcha_turnstile_secret_key` | string | unset | Secret sent to Turnstile for server-side verification. |

## Transactional email

For live delivery, configure a sender and Scaleway credentials for the target
project. The loader parses the region even when delivery is disabled.

| Key | Type | Default | Meaning |
| --- | --- | --- | --- |
| `transactional_emails_enabled` | boolean | `true` | Send through Scaleway. When disabled, the worker logs the email body at debug level. |
| `transactional_emails_daily_global_limit` | integer | `500` | Global send limit per UTC day, including simulated sends. Zero or less blocks sending. |
| `transactional_emails_sender_email` | string | `noreply@example.com.com` | Sender address. Set this to your verified address. |
| `transactional_emails_sender_name` | string | `Go API Template` | Sender display name. |
| `transactional_emails_scaleway_access_key_id` | string | unset | Scaleway access key ID. |
| `transactional_emails_scaleway_secret_key` | string | unset | Scaleway secret key. |
| `transactional_emails_scaleway_region` | string | `fr-par` | Scaleway region for email delivery. |
| `transactional_emails_scaleway_project_id` | string | unset | UUID of the Scaleway project used for email delivery. |

## Background jobs

Use the same Redis or Valkey instance for the server, worker, and scheduler.

| Key | Type | Default | Meaning |
| --- | --- | --- | --- |
| `tasks_redis_addr` | string | `localhost:6379` | Queue server address in `host:port` format. |
| `tasks_redis_password` | string | `""` | Password for the queue server. Leave empty when authentication is disabled. |
