# CSHub Project Memory

Last updated: 2026-03-23

## Current Snapshot

- Stack: Go + Gin backend, Vue 3 + Element Plus frontend, MySQL.
- Database status: `cshub` database has been created on local MySQL `localhost:3306` with user `root` / password `root`.
- Runtime status:
  - Frontend build passes.
  - Backend build passes with `GOCACHE=/tmp/go-build`.
  - Backend startup against local MySQL has not been re-verified in the current environment.
- Current DB bootstrap result:
  - Tables created: `users`, `articles`, `categories`, `tags`, `article_tags`, `comments`, `highlight_comments`, `guest_comment_captchas`, `guest_comment_email_verifications`, `guest_comment_rate_limits`, `settings`, `password_resets`, `email_verifications`
  - Default settings inserted: 33 rows
  - Default admin user exists: `admin / admin@cshub.com / role=admin`

## Major Work Completed

- Fixed frontend/backend route and API mismatches across article, comments, admin settings, and admin comments.
- Fixed `MainLayout` rendering to use slot instead of an internal `router-view`.
- Home/category/tag filtering now works from route slugs.
- Article detail page now loads comments and highlight comments by article slug correctly.
- Admin article edit now loads by article `id` correctly.
- Added header search suggestions.
- Added normal comment replies and highlight-comment replies.
- Added SMTP mail utility and password reset mail flow.
- Upgraded admin article editor to Markdown editor with live preview, featured toggle, and summary generation.
- Added clickable category/tag links on article detail page.

## Content Access / Authorization Hardening

- Article create, update, and delete are now admin-only on the backend.
- Public article lookup by `slug` now only returns published, enabled content.
- Draft or disabled articles can no longer receive new comments or highlight comments through public APIs.
- Comment and highlight-comment update/delete are now limited to the owner or an admin.

## User / Search Settings Enforcement

- Registration now respects:
  - `registration_enabled`
  - `password_min_length`
  - `default_user_role` (sanitized to `user` to avoid privilege escalation)
- Password change and password reset now also respect `password_min_length`.
- Public user settings API now exposes:
  - `registration_enabled`
  - `email_verification_required`
  - `default_user_role`
  - `password_min_length`
- Public search settings API was added at `/api/settings/search`.
- Backend search and suggestion APIs now enforce:
  - `search_enabled`
  - `search_suggestion_enabled`
- Frontend login/register/search UI now consumes those settings instead of assuming features are always enabled.

## Email Verification Flow

- Added `users.email_verified`.
- Added `email_verifications` token table and migration.
- Registration now supports `email_verification_required`:
  - verified accounts are created directly when disabled
  - unverified accounts are created and sent a verification token when enabled
- Login now blocks unverified users when `email_verification_required` is enabled.
- Added public APIs:
  - `POST /api/auth/email/verification/resend`
  - `POST /api/auth/email/verification/confirm`
- Frontend now supports:
  - verification confirmation page
  - register success branching for debug/real mail flows
  - login failure prompt to resend verification mail
- Profile email change now supports a deferred verification flow:
  - when `email_verification_required` is enabled, changing email no longer switches the stored email immediately
  - a verification token is generated for the new email
  - the profile keeps the current active email until verification succeeds
  - pending email can be resent from the profile page
  - pending email change can be canceled from the profile page
  - email confirmation page now refreshes profile state for logged-in users and returns to `/profile`
- Admin user management now has an email-verification audit view:
  - added admin API:
    - `GET /api/admin/email-verifications`
    - `POST /api/admin/email-verifications/cleanup`
    - `POST /api/admin/email/verification/resend`
    - `POST /api/admin/email/verification/invalidate`
  - admin user list API now also supports optional scope filter:
    - `user_id`
  - the admin users page is now split into two tabs:
    - user list
    - email verification records
  - audit rows show:
    - user id
    - username
    - masked target email
    - record audit state (`pending` / `used` / `expired`)
    - current user state (`pending` / `verified` / `unverified` / `superseded` / `inactive` / `deleted`)
  - audit rows can deep-link back into a focused user-management context
  - user list rows can jump directly into the same user's verification history
  - admin verification rows now provide operations:
    - resend the current user verification mail for:
      - unverified registrations
      - pending email changes
    - invalidate the current pending email change
  - current user state resolution for audit rows now follows the latest pending target, not only unexpired tokens:
    - expired records that still correspond to the user's current pending email-change target are still marked as current pending
    - this keeps admin resend/invalidate actions available even after the last token has expired
  - user email verification history now has a cleanup/retention strategy:
    - new user setting: `email_verification_retention_days`
    - records are retained for the configured number of days after reaching a terminal state
    - terminal-state cleanup applies to:
      - used verification records, based on `updated_at`
      - expired unused verification records, based on `expires_at`
    - setting value `0` disables automatic cleanup
  - cleanup can be triggered in three ways:
    - once during backend startup
    - automatically before admin verification-audit listing
    - manually from the admin users verification tab

## Highlight Comment / DB Interface Normalization

- Highlight comments now store anchor range in real DB fields:
  - `start_offset`
  - `end_offset`
- `highlight_id` remains as logical anchor/group id, but no longer carries all range semantics by itself.
- Frontend article detail now:
  - sends `start_offset` / `end_offset` when creating highlight comments
  - sends inherited range info when replying to highlight comments
  - replays persisted highlights by preferring DB offsets, with fallback to legacy `range:start:end`
- Backend now:
  - accepts `start_offset` / `end_offset`
  - infers offsets from legacy `highlight_id=range:start:end` when needed
  - normalizes old data in API responses so clients can still consume offsets
- `highlight_comments.article_id` has been normalized from string to numeric foreign key (`uint` in model).
- Migration logic was added so old text `article_id` columns can be converted to integer automatically if values are numeric.

## Comment / Content Settings Enforcement

- Content settings are no longer frontend-only.
- Backend now enforces:
  - `comment_enabled`
  - `highlight_comment_enabled`
  - `comment_moderation`
- If moderation is enabled, new comments and highlight comments are created with pending status instead of showing immediately.
- Frontend submit success message now distinguishes normal success from pending review.
- `comment_need_login` is now fully implemented:
  - when enabled, comment and highlight-comment creation still requires login
  - when disabled, public routes accept guest comments and guest replies
  - guest comments store `guest_name` and display as `游客` fallback when no user profile exists
  - update/delete remain restricted to the owner or an admin; guest comments are effectively admin-managed
- Guest anti-spam now has a configurable cooldown:
  - new content setting: `guest_comment_cooldown_seconds`
  - admin settings page can edit it, and public content settings expose it to the frontend
  - guest normal comments, highlight comments, and their replies are rate-limited when the value is greater than `0`
  - the cooldown is only consumed after basic request validation and article lookup pass
  - the limiter is now persisted in `guest_comment_rate_limits`, so cooldown state survives process restarts and is shared across app instances that use the same database
  - the request source key now uses a fingerprint based on client IP and user agent instead of raw IP alone
- Guest comment math captcha is now supported:
  - new content setting: `guest_comment_captcha_enabled`
  - admin settings page can enable or disable it
  - public route `GET /api/guest-comment-captcha` returns a one-time arithmetic challenge for guest comments
  - guest normal comments, highlight comments, and their replies now require a valid captcha when the setting is enabled
  - captcha state is stored in `guest_comment_captchas`, expires automatically by time, and is consumed on verification to prevent repeated guessing
- Guest duplicate-content suppression is now supported:
  - new content setting: `guest_comment_duplicate_window_minutes`
  - admin settings page can configure the suppression window, and public content settings expose it to the frontend
  - guest normal comments, highlight comments, and their replies now reject repeated identical content in the same comment context within the configured window
  - duplicate detection reuses `guest_comment_rate_limits` with fingerprinted request keys and normalized content hashes, so it remains shared across app instances without an extra table
- Comment sensitive-word policy is now supported:
  - new content settings:
    - `comment_sensitive_words`
    - `comment_sensitive_action`
  - admin settings page can configure the sensitive-word list and choose whether matches are rejected immediately or forced into pending review
  - the policy applies to both normal comments and highlight comments
  - sensitive-word lists are only loaded in the admin settings flow and are not exposed through the public content settings API
- Comment review state is now explicit:
  - comment and highlight-comment records now carry:
    - `review_state`
    - `review_reason`
  - pending review, manual hidden state, rejection, and approved state are no longer all conflated into a single admin label
  - admin comment list now shows the review reason and provides explicit approve/reject/hide actions for both normal comments and highlight comments
  - comment owners can still edit their own content, but only admins can update moderation state or review metadata
- Guest comment email verification is now supported:
  - new content setting: `guest_comment_email_verification_enabled`
  - new content setting: `guest_comment_email_resend_cooldown_seconds`
  - new content setting: `guest_comment_email_verification_retention_days`
  - comment and highlight-comment records now carry:
    - `guest_email`
    - `guest_email_verified`
  - new token table: `guest_comment_email_verifications`
  - when enabled, guest normal comments, highlight comments, and their replies require an email address
  - guest comments are created first, then activated for public display only after the user confirms the email link
  - public comment and highlight-comment queries now hide guest comments whose email has not been verified yet
  - added public API:
    - `POST /api/guest-comment/email/verification/resend`
    - `POST /api/guest-comment/email/verification/confirm`
  - expired or lost guest-comment verification mail can now be resent:
    - resend can resolve the target either from an old token or from stored local pending-comment metadata
    - resending rotates prior unused tokens before issuing a new verification link
    - resend requests now respect a configurable cooldown via `guest_comment_email_resend_cooldown_seconds`
  - frontend article detail page now collects guest email, preserves pending verification context locally, and redirects to a guest email-confirmation page after guest submission
  - guest email-confirmation page now supports both confirmation and resend flows, including the case where no direct token is available in the current page URL
  - admin settings now expose both the guest email verification toggle and resend cooldown, and admin comment lists show whether a guest email has been verified
  - admin comment and highlight-comment lists now support author/email-verification filters:
    - all comments
    - registered users
    - all guest comments
    - guest comments pending email verification
    - guest comments with verified email
  - this makes it possible to directly locate guest comments that are still waiting for email confirmation without exposing guest email addresses in admin list responses
  - admin comment and highlight-comment lists now provide guest-verification operations for pending guest comments:
    - manually resend the guest verification mail
    - invalidate the pending verification state
  - invalidating a pending guest verification:
    - consumes any outstanding guest verification tokens for that comment
    - clears the stored guest email so the comment no longer participates in guest-verification workflows
    - if the comment was otherwise public (`status = 1`), it is moved to hidden status to avoid becoming visible immediately without verification
  - admin resend/invalidate uses dedicated admin APIs:
    - `POST /api/admin/guest-comment/email/verification/resend`
    - `POST /api/admin/guest-comment/email/verification/invalidate`
  - admin now has a guest-comment email verification audit view inside comment management:
    - records can be filtered by comment type (`comment` / `highlight_comment`)
    - records can be filtered by audit state (`pending` / `used` / `expired`)
    - audit rows show masked email, article title, guest name, comment preview, optional highlight context, record state, and current target state
    - current target state distinguishes:
      - still pending
      - already verified
      - invalidated
      - target comment deleted
  - audit data is served by:
    - `GET /api/admin/guest-comment/email-verifications`
  - the audit view is embedded into the existing admin comments page as a third tab, rather than adding a separate admin route
  - audit rows can now deep-link back into admin moderation context:
    - clicking a verification record can jump to the corresponding admin comment tab (`comments` or `highlight`)
    - the admin comments page now reads route query context (`tab`, `article_slug`, `comment_id`)
    - target rows are highlighted, and the page shows a scope banner with actions to:
      - clear the current location scope
      - expand from an exact comment to the full comment list of the same article
  - admin comment/highlight list APIs now also support optional context filters:
    - `article_slug`
    - `comment_id`
    - these are used for exact moderation deep-linking from the verification audit view
  - guest verification records now have a cleanup/retention strategy:
    - records are retained for `guest_comment_email_verification_retention_days` days after reaching a terminal state
    - terminal-state cleanup applies to:
      - used verification records, based on `updated_at`
      - expired unused verification records, based on `expires_at`
    - setting value `0` disables automatic cleanup
  - cleanup can be triggered in three ways:
    - once during backend startup
    - automatically before admin verification-audit listing
    - manually from the admin verification-audit tab
  - manual cleanup API:
    - `POST /api/admin/guest-comment/email-verifications/cleanup`

## MySQL / Startup Compatibility Fixes

- Backend DB connection now normalizes `localhost` to `127.0.0.1` to avoid IPv6 `::1` connection failures on local MySQL installs.
- Frontend Vite dev proxy now defaults to `http://127.0.0.1:8080` instead of `http://localhost:8081`:
  - this fixes the mismatch with the backend default port (`8080`)
  - it also reduces local IPv6/IPv4 dual-stack `AggregateError [ECONNREFUSED]` noise during startup
  - proxy target can still be overridden with `VITE_API_PROXY_TARGET`
- MySQL 9.6 compatibility fix:
  - `settings.key` queries now use escaped column name `` `key` ``.
- Admin routing conflict fix:
  - admin article-comment routes changed from:
    - `/api/admin/articles/:slug/comments`
    - `/api/admin/articles/:slug/highlight-comments`
  - to:
    - `/api/admin/articles/by-slug/:slug/comments`
    - `/api/admin/articles/by-slug/:slug/highlight-comments`
  - Frontend admin API constants were updated accordingly.

## Important File Anchors

- Backend DB connection and migration:
  - `backend/internal/repository/database.go`
- Settings service:
  - `backend/internal/service/setting.go`
- Guest comment cooldown service:
  - `backend/internal/service/guest_comment_rate_limit.go`
- Guest comment captcha service:
  - `backend/internal/service/guest_comment_captcha.go`
- Guest comment email verification service:
  - `backend/internal/service/guest_comment_email_verification.go`
- Comment and highlight-comment handlers:
  - `backend/internal/handler/comment.go`
- Guest comment captcha handler:
  - `backend/internal/handler/guest_comment_captcha.go`
- Guest comment email verification handler:
  - `backend/internal/handler/guest_comment_email_verification.go`
- Highlight comment model:
  - `backend/internal/model/models.go`
- Article detail page:
  - `frontend/src/views/article/Detail.vue`
- Guest comment email confirmation page:
  - `frontend/src/views/user/GuestCommentEmailVerificationConfirm.vue`
- Guest comment verification local-storage helpers:
  - `frontend/src/utils/guestCommentVerification.js`
- Admin API paths:
  - `frontend/src/api/index.js`
- Admin comment list:
  - `frontend/src/views/admin/Comments.vue`

## Verified Commands

- Frontend build:
  - `cd frontend && npm run build`
- Frontend dev:
  - `cd frontend && npm run dev`
- Backend build:
  - `cd backend && GOCACHE=/tmp/go-build go build ./...`
- Backend run with local DB:
  - `cd backend && DB_HOST=localhost DB_PORT=3306 DB_USER=root DB_PASSWORD=root DB_NAME=cshub go run ./cmd/main.go`
- Startup verification note:
  - on 2026-03-23, a direct backend startup check could not be completed because local MySQL at `127.0.0.1:3306` returned `connection refused` in the current environment

## Recent Local Troubleshooting

- On 2026-03-23, admin login troubleshooting found a frontend/backend port mismatch:
  - Vite proxy had been pointing to `8081`
  - backend default server port is `8080`
  - this caused `/api/auth/login` and initial `/api/settings/*` requests to fail with Vite proxy `AggregateError [ECONNREFUSED]`
- The proxy config was updated in `frontend/vite.config.js` to use `127.0.0.1:8080` by default.
- After changing `vite.config.js`, the frontend dev server must be restarted; hot reload is not enough for proxy changes.
- Current expected local access pattern:
  - frontend: `http://localhost:5173`
  - backend API: `http://127.0.0.1:8080`
  - default admin login: `admin / admin123`
- If login works but console still briefly shows `/api/settings/site`, `/api/settings/user`, `/api/settings/content`, or `/api/settings/search` proxy `ECONNREFUSED`, treat that as a startup-order issue first:
  - confirm backend is still running on `8080`
  - restart the frontend dev server after any proxy change

## Likely Next Step

- The deferred email-change flow now works, but there is still no history/audit view for user account email verification attempts.
- Guest comment verification now supports exact admin moderation deep-linking, but there is still no richer cross-link from the audit view into article edit/detail management or preserved scroll position for very large moderation lists.
