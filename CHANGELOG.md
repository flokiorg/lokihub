# Changelog

## [0.5.2]

**Using the Linux desktop app?** Take this version: no earlier Linux desktop package opens its
window. Nothing changes in the wallet, the node or the database since 0.5.0.

**Upgrading from 0.5.0 or 0.5.1?** Install it over them: your hub keeps its data.

**Upgrading from 0.4.0?** What 0.5.0 asked for still holds. Your coins and channels stay in your FLND node, but the hub needs a new, empty database, so it loses its own records: app connections, what each member holds, payment history, settings, and any unfinished swap or channel order. Before you upgrade, pay your members, let swaps and channel orders finish, and back up the hub’s data folder: https://docs.flokicoin.org/lokihub/releases/0.5.0

### Fixed

- Linux desktop: the app opens its window. The packages were built without their window
  code, so the app ended right after the start. The AppImages for arm64 and for Ubuntu
  24.04 also lacked their program loader. Each `.deb` and AppImage build must open its
  window and draw its page before the release is published. RPM packages have no
  installation or startup check. The Linux server, Windows and macOS were not affected.
- Linux desktop: the AppImages no longer open an empty window.

### Known limits

- Linux AppImages need WebKitGTK installed on your system: without it, the app ends right
  after the start. Files with `ubuntu24.04` in their name need `libwebkit2gtk-4.1-0`, the
  others `libwebkit2gtk-4.0-37` (package names on Ubuntu). The `.deb` asks for it by itself.

## [0.5.1]

Points to Flokicoin's community on Nostr instead of Discord. Nothing changes in the
wallet, the node or the database since 0.5.0.

**Upgrading from 0.5.0?** Install it over 0.5.0: your hub keeps its data.

**Upgrading from 0.4.0?** What 0.5.0 asked for still holds. Your coins and channels stay in your FLND node, but the hub needs a new, empty database, so it loses its own records: app connections, what each member holds, payment history, settings, and any unfinished swap or channel order. Before you upgrade, pay your members, let swaps and channel orders finish, and back up the hub’s data folder: https://docs.flokicoin.org/lokihub/releases/0.5.0

### Changed

- Help: the FAQ's Discord button is now "How to join" and leads to
  https://docs.flokicoin.org/join. Our community is on Nostr, the way in opens soon.
- A failed payment's message no longer sends you to Discord.
- The lists of relays and service providers say "Suggested" instead of "Community".

## [0.5.0]

**Upgrading from 0.4.0?** Your coins and channels stay in your FLND node. 0.5.0 needs a new, empty database, though, so the hub loses its own records: app connections, what each member holds, payment history, settings, and any unfinished swap or channel order. Before you upgrade, pay your members, let swaps and channel orders finish, and back up the hub’s data folder: https://docs.flokicoin.org/lokihub/releases/0.5.0

Adds the Cash Hub — multi-recipient cash bills served over NIP-CASH's private
transport — and moves Circles onto member-generated connection keys and NIP-51
follow sets. Hardens money-safety and privacy across both, and restricts the
hub to services the user has explicitly selected.

### Added

- Adds AI assistants: an AI assistant (via the Model Context Protocol) can use
  the hub with the permissions the owner grants per area (wallet, cash &
  circles, network, listings, node, connections — off, read, or read and
  change). Secrets, backups and creating wallet connections are never
  available. (#235)
- Previews and confirms every money or destructive action an assistant takes.
  On-chain sends, channel changes and actions that hand money or trust to a
  third party wait for the owner's approval, as do payments once the
  assistants' combined 24-hour outflow (amount plus maximum routing fee)
  exceeds the owner's limit. (#235)
- Lets the owner pause all assistants, edit, rename, rotate the key of or
  revoke each one, and see an activity log. (#235)
- Connects assistants by link and key, by OAuth 2.1 sign-in, through the new
  `lokihub-mcp` stdio program shipped in every release, or over the desktop
  app's local access. OAuth sign-in needs a hub served over HTTP, so the desktop
  app does not offer it. (#235)
- Adds the LSP back-office and cash withdraw settings as assistant tools,
  behind the same approvals. (#235)
- Redesigns the interface: a Home dashboard, Circles in the sidebar, cash and
  circle dashboards with coverage and allocation meters, a two-pane Settings
  with an accent picker, and a mobile layout. (#235)
- Adds listing Reopen and Republish, and a Discoverability panel in a circle's
  Settings tab that shows where the circle is published. (#235)
- Accepts NIP-CASH Pre-Authorisation grants on the private transport: a bill
  holder can delegate a read method (`cash_status`, `cash_withdraw_quote`) to
  another key, which then reads the bill without the bearer connection secret.
  The hub accepts the grant in place of a bill proof only when the item's slice
  proof is signed by the grant's named delegate. (#235)
- Adds a Settings button to rotate the private-transport inbox key, so a leaked
  inbox key can be replaced from the UI; the retired key stays valid for the
  request-freshness window. (#223)
- Adds the Cash Hub: it issues multi-recipient cash bills, each held by a secret
  or bound to a Nostr identity and shared as a `lokicash1…` token. Recipients
  can split (`cash_transfer`), merge (`cash_consolidate`), read (`cash_status`)
  and redeem to Lightning (`cash_redeem`), with per-slice redeem fees, a
  configurable expiry ceiling and optional mint provenance. (#90)
- Serves the bill methods over NIP-CASH's private transport, so a holder's bills
  are no longer a public, linkable set on the standard NWC connection. (#111)
- Adds Circle Wallets (NIP-CW): each member generates their own connection key
  and joins from a NIP-51 follow set, so the hub never holds a member's secret.
  Wallets carry per-member budgets and receive ceilings, a lifecycle (Active,
  Suspended, Expired, Closing) with a grace period, operator-driven recovery
  (key rotation and freeze) and self-service `delete_circle_wallet`. (#158)
- Sells a Cash Hub's cash over NIP-CO Order connections with configurable
  Lightning and on-chain terms; a paid order is minted into bills automatically
  and tracked through its lifecycle. (#158)
- Adds the operator Sell-cash console for a Cash Hub: manage NIP-CO Order
  connections with their re-showable `cashorder1…` strings, set the per-kind
  selling terms and open-order ceilings, and read the orders placed and the
  payments the Hub kept. (#220)
- Pays a Cash Hub out on-chain: a slice can be redeemed to an on-chain address,
  with per-Hub withdraw fees and an operator screen for the payout engine. (#160)
- Lists a circle as a public NIP-CASH offer (kind-31190) with its own
  `circlehub1` connection, republished on change and retired cleanly. (#158)
- Builds the LSP list from NIP-LSP announcements (kind 10735): the operator ticks
  the LSPs they trust, and every purchase live-checks an LSP's terms against its
  announcement before buying. Replaces the old `services.json`/`LSP`-setting
  list. (#158)
- Adds a built-in fiat-rate oracle: the fiat rate comes from a signed NIP-78
  event published by the oracle in the seed, replacing the `rates.json` fetch and
  degrading to sats/FLC until a fresh rate is available. (#193)
- Folds the former flspd LSP daemon into lokihub as an optional standalone
  `lspd`, with a Hub attach bridge and a backoffice UI. (#172)
- Adds zap transfers (NIP-CZ): a `cash_transfer` can spin a slice off as a
  zap. (#158)
- Adds operator screens for cash and circle hubs: a per-Cash-Hub monitoring page
  (outstanding liability, flow, fees earned, median time to redeem), settings
  editors, and a delete-check that lists what blocks a hub from being
  deleted. (#103)
- Adds a profile page for the hub's own Nostr identity (kind-0 profile, QR
  codes, recent notes, an edit form and plain-text posting); signing stays on
  the backend so the node key never reaches the browser. (#129)
- Accepts `nconnection1…`, npub or NIP-05 for recipients, and shows saved
  Identity Authorities by profile instead of a hex pubkey. (a3ae647d)
- Warns at start when flnd runs without `keysend-hold-time`, which Circle
  Wallets need to refuse a keysend over a member's cap. (#170)
- Runs the Windows desktop app frameless with its own window controls, and hides
  the macOS title bar. (8a3e6e7b)
- Adds an "Open data folder" button to the desktop app's startup-error and
  critical-error screens, so the app-data folder (database, config, logs) can
  be opened when something goes wrong. (#215)

### Changed

- Moves listings to their hub: the separate Listings page is gone and the
  listing form opens from the hub. (#235)
- Moves the listing relays to Settings > Services and the payout engine's status
  to Settings > Developer. (#235)
- Rate-limits unlock, start and backup per route and per real client. Behind a
  reverse proxy, set `LOKIHUB_TRUSTED_PROXIES` to the proxy's IP address or CIDR
  (comma-separated for several) so clients are told apart; the default is
  loopback. (#235)
- Defaults a new Cash Hub to bills that never expire, instead of after one
  day. (#235)
- Reads the native chain identity — unit, ticker and block-explorer label/URL —
  from the configured `native_asset` instead of hardcoded Flokicoin values, so a
  fork can retarget the chain with no code change; the embedded default is
  unchanged (Flokicoin). (#228)
- Completes that de-hardcoding across the remaining non-i18n screens, the
  LSP/withdraw unit labels and the non-English locale strings, so no user-facing
  chain identity stays hardcoded (#206 L1 done). (#230)
- Reorganizes the Cash Hub creation form into clearer sections — the per-bill
  cap and expiry stay prominent while the economics knobs (min transfer, redeem
  fee, retention) move under one Advanced section — and keeps the Create button
  disabled until a name and budget are set. (692960d2)
- Reorganizes the Circle Wallet creation form so the wallet budget stays
  visible, while renewal, expiry, fees and the hub-wide caps sit under Advanced. (#239)
- Adds a live membership preview beside the Circle Wallet creation form that
  summarizes who publishes the follow set and lists its members as you edit. (0a9dc509)
- Formats on-chain amounts, fee rates, block-explorer link labels and localized
  unit labels and the chain name from the hub's configurable native asset (name,
  ticker, base/sub units, decimals, explorer label from `GET /api/hub/info`)
  instead of hardcoded Flokicoin values, so an operator can rebrand the chain
  with no code change. (a1e634cd)
- Breaking: renames the chain-branded hub-info/rate API to chain-neutral names
  (`/api/loki/rates` → `/api/rates`, `/api/loki/info` → `/api/hub/info`,
  `/api/loki/faq` → `/api/hub/faq`) so lokihub reads generically across
  chains. (#204, #205)
- Breaking: moves Circles to NIP-CW — members join from a NIP-51 follow set with
  their own connection keys, so one account can run several circles. The old
  `following`/kind:3 policy is gone. (#139, #124)
- Breaking: refuses to start on a database created before 0.5.0's final schema
  and no longer migrates older databases; reset the database before
  upgrading. (#158)
- Breaking: renames NIP-CASH's bearer mode to cash mode across every cash method
  and the admin API. (#102)
- Breaking: moves the NIP-CASH and NIP-CW per-call proofs onto their own event
  kinds (23198 and 23199), off the shared kind 35521. (#90)
- Renames the built-in "Ohstr Relay" relay suggestion to "Ohstr" and lists it
  last in the setup relay picker. (#215)
- Shows the live LSP catalogue during first-run setup — the same list as
  Settings > Services — instead of a pointer note, and keeps trusting an LSP
  optional so the step stays skippable. (#221)
- Redesigns the desktop tray/menu-bar icon as a larger black-and-white Loki
  face, dropping the sunburst so it reads bigger and stays legible on both light
  and dark menu bars. (#216)
- Updates `flnd` to v0.2.6, `flndecodepay` to v1.0.6 and `go-flokicoin`
  to v0.26.4, and pins `google.golang.org/grpc` to v1.83.2. (#217)
- Reorganises the Go packages for reuse as a library: `config` no longer
  imports the cash domain, the cash and circle packages move under `cash/` and
  `circle/`, and `hubclock`, `appversion`, `ratesoracle`, `utils`, `lspservice`
  and `nostr/models` are renamed, merged or split. An architecture test now
  guards the layering. **Packagers:** the release-version linker flag is now
  `-X 'github.com/flokiorg/lokihub/internal/buildinfo.Tag=<version>'`. (a1e634cd)
- Localises the LSP operator console: every screen and the service-status card
  now resolve their labels, titles and messages through a new `lsp` i18n
  namespace across all eight locales, with no change to layout or behaviour. (#222)
- Relabels the Cash Hub's budget and expiry controls and copy from "wallet" to
  "Cash Bill" (Lokicash) across all eight locales, so the UI names the token a
  recipient actually holds; the Circle Hub's "wallet" wording is unchanged. (a1e634cd)

### Removed

- Removes the Matrix theme; a hub that used it falls back to the default
  theme. (#235)
- Removes the on-chain ⇄ Lightning swap feature entirely, including its screens,
  the `/api/swaps` and `/api/autoswap` routes, the swap seed and the
  `SWAP_SERVICE_URL`/`ENABLE_SWAP` settings. (#189)
- Removes the Lightning message-board feature entirely, including its widget,
  setup and `MESSAGEBOARD_NWC_URL`/`ENABLE_MESSAGEBOARD_NWC` settings. (#191)
- Removes the remote `lokihub-services` fetch: the explorer/relay suggestions,
  currencies, FAQ and info now ship embedded in the binary, so a fresh hub works
  offline and the catalogue cannot drift from its release
  (`LOKIHUB_SEED_FILE` overrides them). (#193)

### Fixed

- Fixes the Docker image failing to build at `db_migrate`. (#236)
- Fixes the desktop app never starting the AI assistants' local listener, so the saved
  port and the environment setting had no effect. (#236)
- Makes the AI assistants, listing Reopen and Republish, the Cash Hubs totals
  and the LSP console work in the desktop app, whose router refused their calls.
  Shows an error when the assistants page cannot load, instead of default
  settings. (#239)
- Counts the node's balance once on Home, where cash hub and circle balances
  were added on top of the balance they are part of. (#239)
- Judges a Cash Hub's coverage in the list by what its bills hold, so a fully
  minted hub no longer reads as underfunded. (#239)
- Counts members' balances in the circle list's Held and backing figures, which
  only covered each circle's free funds. (#239)
- Shows which circles accept new members or are closing in the circle list, whose
  Accepting filter always counted none. (#239)
- Refuses an assistant key lifetime that is negative or over 365 days; a negative
  one made a key that never expires. (#239)
- Stops LSPS1 order and LSPS5 webhook calls from crashing when the liquidity
  service is not running. (#235)
- Fixes an unpaid LSPS1 `get_order` reporting FAILED on a still-CREATED order: the
  order's `expires_at` was never loaded, so every unpaid order looked expired. (#228)
- Fixes LSPS5 webhooks: `set_webhook` no longer defaults to the LSP-rejected `https`
  transport (it uses `push`), `remove_webhook` matches the registering app name so a
  webhook can be removed, and set/list/remove responses are published to the SSE
  event bus. (#228)
- Lets a `connection_key` (web-identity) recipient read its own `cash_status`
  row: the hub now scopes "mine" to that slice via the item's verified
  attestation, as `cash_withdraw_quote` already does, instead of returning
  `NOT_FOUND` under every scope. (#235)
- Spends a `cash_transfer`/`cash_consolidate` `request_id` once authorization
  passes, before the per-signer rate-limit check, matching `cash_withdraw`; a
  rate-limited call no longer leaves its id reusable. (#235)
- Omits a `create_circle_wallet` whose target is not a Circle Wallet Hub,
  instead of answering `NOT_IMPLEMENTED`, per §Serving an Envelope I2. (#235)
- Answers a retryable `INTERNAL` for a paid/minted on-chain order looked up
  during a chain-scan outage past `pay_by`, instead of reporting a stale state. (#235)
- Renders the full desktop tray icon: the SVG's offset `viewBox` had collapsed
  the art to a corner at tray sizes; it is re-centered with padding and drawn as
  a macOS template image so it tints to light and dark menu bars. (#235)
- Fixes the LSP order-detail timeline and the LSPS1 `get_order` `funded_at`,
  which stamped every lifecycle event with the order's creation time; the
  per-state transition times (paid, funded, completed) are now persisted and
  reported as the real times. (e8a55448)
- Falls back to the LSPS1 payment state when an LSP returns an empty
  `order_state`, so the channel-order screen never shows a blank status. (b1339818)
- Shows the LSP dashboard's liquidity as unavailable (—) when the node or its
  wallet balance cannot be reached, instead of a placeholder 5 FLC figure. (10c8be94)
- Shows a loading indicator instead of a raw "TODO" debug string on the channel
  order screen when an order is in an unhandled transitional state. (b6ce8d43)
- Returns a proper internal error from the LSP's LSPS1 `get_order` when the order
  lookup fails for a reason other than the order not existing, instead of always
  reporting "order not found". (a2668e83)
- Connects to a node that reports its network as `main` or `test` (the short
  names lokid and Bitcoin Core use); such a node was refused at startup with a
  spurious "the node is on another chain" error. (#213)
- Surfaces a hint and an escape (open the data folder, reload) on the desktop
  "Starting…" screen after a couple of minutes, so a backend that stays
  reachable but never reports started or failed — e.g. a node connection that
  hangs — no longer leaves the screen spinning with no feedback. (#215)
- Shows a desktop error screen when the backend fails to start instead of
  exiting silently, and times out UI data requests instead of hanging
  forever. (#98)
- Encrypts the flnd admin macaroon at rest, strengthens backup-key derivation to
  argon2id, and refuses an unverified-TLS connection to a non-loopback
  flnd. (#174)
- Makes logout actually end a session by revoking the token server-side, and
  caps a token's lifetime, so a leaked token can be killed without rotating the
  unlock password. (#176)
- Stops a read-only token from escalating to full access through the app log and
  from reading the swap seed. (#176)
- Gates the desktop (Wails) IPC router behind the unlock session, so a read-only
  or locked app can no longer move funds or export a seed. (#180)
- Scopes `cancel_hold_invoice` and `settle_hold_invoice` to the app that owns the
  hold invoice, so one connection can no longer settle another app's hold invoice
  by its public payment hash. (#178)
- Rate-limits `/api/unlock`, `/api/start` and `/api/backup` by the connection's
  own address, instead of a spoofable `X-Forwarded-For`. (#160)
- Publishes the dev stack's ports on the loopback only unless `DEV_BIND` says
  otherwise; they had been open on every interface. (#160)
- Refuses to start on a chain other than the one `NETWORK` names, or on an
  unknown `NETWORK` value. (#160)
- Lets the operator rotate the private-transport inbox key, so a leaked inbox
  key can be replaced. (#160)
- Fixes a Circle Wallet spend-cap bypass where a member could disable their own
  cap with a sub-loki `max_amount`, plus smaller audit findings. (#90)
- Moves every member wallet's balance and the hub's own balance to your main
  balance as recorded transfers when you delete a Circle Hub with "Delete All";
  before, those funds vanished with no record. (#148)
- Updates dependencies for published advisories, including react-router v7 (an
  open redirect, GHSA-wrjc-x8rr-h8h6). (#134, #152)

### Security

- Drops `github.com/docker/docker` and its four open advisories, which have no fix: the
  lspd integration tests use the `moby/moby` client instead. (#237)
- Builds with Go 1.26.12 and a gorilla/websocket with random mask keys
  (GO-2026-6278), and bumps nmilat to v0.5.0, which size-limits a relay's messages. (#236)
- Accepts only JSON on `/api/unlock`, `/api/start` and `/api/backup`: an XML body
  skipped the rate limit, so passwords could be guessed without a limit. (#239)
- Accepts plain IP addresses in `LOKIHUB_TRUSTED_PROXIES` and logs entries it
  cannot read, which it used to drop silently. (#239)
- Refuses an LSP's order invoice unless it charges exactly the quoted total
  and pays the LSP's own node. A refused order is not saved, so its invoice cannot
  be paid from the order history. (#235)
- Validates explorer proxy paths, including percent-encoded ones, and caps
  explorer responses at 4 MiB. (#235)
- Forbids framing of every page (`frame-ancestors 'none'`), and answers unknown
  API, MCP and OAuth paths with 404 instead of the web app. (#235)
- Breaking: lokihub makes no outbound connection to an external URL unless the
  user selected it under Settings → Services — nothing is hardcoded, not even
  relays, and a fresh hub connects to nothing until the user picks services.
  Profile images are off by default, NIP-05 verifies only on an explicit action,
  and the app store and explorer links use only user-selected URLs. (#208, #209, #210)
- Posts the app-connection success message to an explicit origin, never a
  wildcard, so connection metadata cannot leak to an unintended opener. (#201)
- Routes externally-supplied navigation (an LNURL `successAction.url`) through
  the scheme guard, so a `javascript:` or `data:` URL is shown as text rather
  than navigated. (#201)
- Authenticates the migration backup archive with AES-256-GCM keyed by argon2id,
  so a tampered archive or wrong password fails cleanly instead of restoring
  corrupt state; existing backups still restore. (#195)
- Hardens the at-rest key-encryption KDF to Argon2id (RFC 9106); secrets wrapped
  with the old parameters re-wrap transparently on the next unlock. (#195)
- Rejects stale or replayed LSPS5 webhook notifications, so a captured
  notification can no longer re-trigger a wallet sync. (#197)
- Treats order and circle-hub connections as scope- and budget-immutable in the
  admin edit path, so an admin edit cannot grant a fund-moving scope to a
  connection whose secret is held by an external party. (#197)
- Bounds every lspd attach response the Hub buffers, so a compromised or MITM'd
  lspd can no longer return a huge response and OOM the Hub. (#197)

## [0.4.0]

Adds Circles and JIT Wallets, two ways to share your node's Lightning liquidity
with other people.

### Added

- Adds Circles: each member gets a personal wallet with its own balance,
  backed by your node's channels. Transfers inside a circle are fee-free, and
  membership is self-service through an allowlist or nostr follows.
- Adds JIT Wallets: fund once, and each recipient claims their capped share
  with their own invoice when they are ready.
- Continues RTL and translation polish across the app.

### Changed

- Moves backups to a stronger, versioned encryption format. Backups from
  earlier versions still restore.
- Redesigns the connection details view with clearer copy buttons.

### Fixed

- Fixes the AutoSwap "Deactivate" button not turning off auto swap-out.

## [0.3.0-alpha]

Lets Lokihub keep running in the background, with a system tray icon.

### Added

- Keeps Lokihub running after you close the main window. Quit it from the
  tray icon menu.
- Adds a system tray icon on macOS, Linux and Windows.
- Shows the macOS dock icon only while the window is open.
- Adds a Help and FAQ section, translated into additional languages.

### Changed

- Refines navigation, headers and transaction lists for consistency across
  screen sizes.

### Fixed

- Keeps an unexpected error in one area from taking down the whole interface.
- Links payments more accurately to the app or service that made them.

## [0.2.0-alpha]

Adds seven languages, with full right-to-left layouts for Arabic and Farsi.

### Added

- Adds English, Spanish, Japanese, Korean, Chinese, Arabic and Farsi, with a
  language switcher.
- Adds full RTL layouts for Arabic and Farsi, with bundled Noto Sans Arabic and
  Vazirmatn fonts.
- Adds a JIT payment explanation dialog and per-app FLC/Loki amount presets.

## [0.1.2-alpha]

Pre-release for testing and feedback.
