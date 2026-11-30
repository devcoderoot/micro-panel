<p align="center"><img src="logo.svg" alt="Micro Panel" width="220"></p>

<h1 align="center">Micro Panel</h1>

<p align="center">
A lightweight hosting control panel for small VPS, written in Go. One binary, runs well on 1 vCPU / 1 GB RAM.<br>
<a href="https://micropanel.biz.id">micropanel.biz.id</a> · <a href="https://micropanel.biz.id/install/">Install</a> · <a href="https://github.com/devcoderoot/micro-panel/releases">Releases</a> · <a href="https://demo.micropanel.biz.id">Demo</a> · <a href="https://t.me/mcpbiz">Telegram</a>
</p>

---

## Install

Log in to the VPS as root and run:

```sh
curl -fsSL https://raw.githubusercontent.com/devcoderoot/micro-panel/main/install.sh | sh
```

The script lives in this repository as [`install.sh`](install.sh). If you serve it yourself, `https://micropanel.biz.id/install.sh` works too.

The installer checks the operating system, downloads `mcp` from the latest GitHub release and compares its SHA-256 with `SHA256SUMS`. It then installs nginx 1.30.7 with the PageSpeed module, and the panel on port 2610 with a self-signed certificate. The ModSecurity module is installed only when you turn on the web application firewall in the Security tab. The installer does **not** install PHP, Node.js or a database: you choose those later on the panel's Services page.

When it finishes, open the setup link it prints (`https://<IP>:2610/setup?t=…`) to create the administrator account. The link carries a one-time key and works until the account exists; `mcp web setup-link` prints it again.

The link and its one-time notice are printed to the SSH terminal — copy the URL into a browser on your computer. If the browser cannot reach the page, check that TCP ports 80, 443 and 2610 are open in the server's firewall, that `mcp-web` is running (`systemctl status mcp-web`), and that the panel answers locally (`curl -k https://127.0.0.1:2610/`). If `mcp web setup-link` says an account already exists, the setup link is no longer issued; sign in with that account or reset its password with `mcp web passwd`. If the link was already used and no account was created, run `mcp web setup-link` again to get a fresh key.

Options: `MCP_VERSION=1.0.3` installs a fixed version, `MCP_PANEL_PORT=2610` changes the panel port.

**Operating systems:** Ubuntu 22.04, 24.04, 26.04, Debian 12, 13, and AlmaLinux, Rocky Linux, CentOS Stream 9, 10, on x86_64 or arm64 (aarch64). On the RHEL family SELinux stays on and firewalld is turned off (the panel manages the firewall with nftables).

## Features

- **Websites:** PHP 5.6 and 7.0 to 8.5 (one PHP-FPM pool per site), Node.js 18 to 24, Python, static sites and reverse proxies. Each site has its own system account, domain, SSH/SFTP, file manager, web terminal, cron, logs and an editable vHost (checked with `nginx -t` before it is loaded).
- **App installer:** WordPress, Laravel, CodeIgniter 4, CakePHP, Yii 2, plus a WordPress manager (updates, plugins, themes).
- **SSL:** Let's Encrypt with a DNS check first and automatic renewal, custom certificates, CSR generation. The panel has its own certificate as well.
- **Databases:** MariaDB or MySQL, one user per database, phpMyAdmin that signs in with a temporary account.
- **Email** (off by default): Postfix, Dovecot, OpenDKIM. Domains, mailboxes and aliases are managed inside each website, with ready MX/SPF/DKIM/DMARC records that can be added straight to Cloudflare. The [mcp-mail](https://github.com/devcoderoot/mcp-mail) web mail exits when nobody uses it.
- **Backups:** nightly, 7 kept, restore from the interface, copied off-site through rclone to Google Drive, S3 (Cloudflare R2, AWS, Wasabi), Backblaze B2, SFTP, WebDAV or FTP. Each MANIFEST is signed with the machine's own key.
- **Security:** an nftables firewall that cannot lock out SSH or the panel port, ModSecurity with OWASP CRS, fail2ban, two-factor sign-in (TOTP), visitors' real addresses behind Cloudflare.
- **Monitoring:** CPU, memory, load, network, disk and service status over 24 hours.
- **Updates:** from **Update** in the main menu or `mcp update -apply`; a release is installed only when its signature matches the key built into the program.
- **Interface** in English, light and dark.

## How it works

- `mcp web` serves the interface as a user without root rights. It listens on the Unix socket `/run/mcp-web/web.sock`, which systemd keeps and only nginx and phpMyAdmin may open, and sits behind nginx with TLS.
- Node.js and Python apps listen on a Unix socket of their own (`/run/mcp-app/<site>/app.sock`, path in `SOCKET` and `PORT`) that only nginx can reach. On the RHEL family they listen on a port of `127.0.0.1`.
- `mcp root` is a helper running as root. It listens on a Unix socket and accepts only a fixed list of operations. Every value is checked again before it becomes a command-line argument, and no shell is involved.
- Passwords, private keys and certificates travel over standard input, never in arguments, logs or the database.
- Every change to the machine is a plan of steps. By default it is only shown, and it runs with `-apply`. If `nginx -t` or a step fails, the old files are restored.
- nginx is pinned at 1.30.7 on every operating system (from nginx.org, held with `apt-mark hold` or `dnf versionlock`), so `apt upgrade` or `dnf upgrade` does not break the modules built for that version ([mcp-packages](https://github.com/devcoderoot/mcp-packages)). Every download is compared with a SHA-256 written in the source, and Node.js releases must also carry a valid signature of a Node.js releaser.
- The panel's data is in SQLite, `/var/lib/mcp/mcp.db`, mode 0600.

## Companion repositories

The panel downloads these components from their releases and checks the SHA-256 pinned in the source:

| Repository | Used by the panel for | Pinned in |
|---|---|---|
| [devcoderoot/mcp-mail](https://github.com/devcoderoot/mcp-mail) | Web mail at `/webmail/` (a customised lilmail) | `internal/mail/webmail.go` |
| [devcoderoot/mcp-packages](https://github.com/devcoderoot/mcp-packages) | PageSpeed and ModSecurity modules built for nginx 1.30.7; PHP 5.6 and 7.0 to 7.3 and the OWASP CRS for AlmaLinux, Rocky Linux, CentOS Stream | `internal/installer/nginx.go`, `internal/installer/el.go` |

## Command line

```
mcp version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

Add `-h` after a subcommand to see its flags. Commands that change the machine only show what they would do unless given `-apply`. Forgot the password: `mcp web passwd`. Lost the authenticator app: `mcp web 2fa-off`.

| What | Where |
|---|---|
| Binary | `/usr/local/bin/mcp`, and `/usr/local/bin/mcp-cloud` (the same program with rclone, for off-site copies) |
| Panel database | `/var/lib/mcp/mcp.db` |
| Certificates of each site | `/etc/mcp/certs/<site>/` |
| nginx logs of each site | `/var/log/mcp/sites/<site>/` |
| Backups | `/var/backups/mcp/<site>/<time>/` |
| Backup signing key | `/etc/mcp/backup.key` |
| Services | `mcp-root`, `mcp-web.socket`, `mcp-web`, `mcp-renew.timer`, `mcp-backup.timer` |

## Building from source

Requires Go 1.27 or newer:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mcp ./cmd/mcp
```

Run the tests with `go test ./...`; CI runs gofmt, vet, the tests and govulncheck on every push ([ci.yml](.github/workflows/ci.yml)). Releases are built and signed by GitHub Actions when a `v*` tag is pushed ([release.yml](.github/workflows/release.yml)); the release notes come from that version's section of [CHANGELOG.md](CHANGELOG.md). After editing templates in `internal/web`, rebuild the CSS with Tailwind v4: `tailwindcss -i assets/input.css -o assets/app.css --minify`. The CodeMirror editor is built in `tools/editor`.

## Licence

Micro Panel is released under the [GNU General Public License v3.0](LICENSE). Third-party libraries and their licences are listed in [NOTICE](NOTICE).
