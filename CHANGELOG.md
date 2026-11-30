# Changelog

All notable changes to Micro Panel are recorded here. Version numbers follow [Semantic Versioning](https://semver.org/).

## [1.0.3] - 2026-11-30

### Fixed

- Database settings (MariaDB and MySQL) fit small screens: labels wrap, value fields shrink without overflowing, and actions wrap.
- Every select now has a consistent styled box, chevron and theme-aware option colours instead of the old native dialog look.
- The default welcome page uses the Micro Panel brand.

## [1.0.2] - 2026-11-30

### Added

- Redis and Memcached are managed services: install, remove, start, stop and restart from the Services page, settings pages for port, listen address and memory limit, and both caches on the Monitoring page.

### Fixed

- Monitoring charts fit small screens without a horizontal scrollbar.

## [1.0.1] - 2026-11-29

### Added

- First Micro Panel release: a single Go binary for small VPS machines, with websites, databases, email, SSL, backups, firewall, security and monitoring.
- Signed releases: `SHA256SUMS` is signed with the project key and checked before an update is installed.
- Installer script and English-only panel and documentation.

[1.0.3]: https://github.com/devcoderoot/micro-panel/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/devcoderoot/micro-panel/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/devcoderoot/micro-panel/releases/tag/v1.0.1
