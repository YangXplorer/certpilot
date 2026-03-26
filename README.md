# certctl

A powerful CLI tool for managing SSL certificates -- generate CSRs and deploy certificates to remote servers via SSH.

## Features

- Interactive and non-interactive CSR generation
- SSH-based certificate deployment with backup
- Multi-platform support (macOS, Linux, Windows)
- Domain common name management
- Web server config validation and auto-reload (httpd, nginx, apache2)

## Installation

```bash
npm install -g certctl
```

## Quick Start

```bash
# Generate a new CSR
certctl new

# Deploy certificate to remote server
certctl deploy

# Manage domains
certctl domain list
certctl domain add example.com
certctl domain remove example.com

# Configuration
certctl config show
certctl config edit
certctl config reset
```

## Commands

### `certctl new`
Generate a new Certificate Signing Request (CSR) and private key.

```bash
# Interactive mode
certctl new

# Non-interactive mode
certctl new --cn example.com --email admin@example.com --no-interactive

# With custom organization details
certctl new --cn example.com --email admin@example.com \
  --country US --state CA --org "My Corp" --no-interactive
```

### `certctl deploy`
Deploy SSL certificates to a remote server via SSH.

```bash
# Interactive mode (select host and domain)
certctl deploy

# With parameters
certctl deploy --host myserver --domain example.com
certctl deploy --host myserver --domain example.com --server nginx

# Custom remote paths
certctl deploy --host myserver --domain example.com \
  --ca-path /etc/nginx/ssl/ca.crt \
  --crt-path /etc/nginx/ssl/cert.crt \
  --key-path /etc/nginx/ssl/key.key
```

### `certctl domain`
Manage domain common names.

```bash
certctl domain list              # List all domains
certctl domain add example.com   # Add a domain
certctl domain remove example.com # Remove a domain
certctl domain search example    # Search domains
```

### `certctl config`
Manage configuration settings.

```bash
certctl config show   # Show current config
certctl config edit   # Edit config interactively
certctl config reset  # Reset to defaults
```

## Certificate File Format

Generated files are stored in `~/.config/openssl/<domain>/`:

```
~/.config/openssl/example.com/
  key.pem          # Private key
  example.com.csr  # Certificate Signing Request
  cert.pem         # Certificate (placeholder, replace with signed cert)
  ca.pem           # CA certificate (placeholder)
```

## SSH Configuration

The deploy command reads from `~/.ssh/config`:

```
Host myserver
    HostName 192.168.1.100
    User root
    Port 22
    IdentityFile ~/.ssh/id_rsa
```

## Migration from make-csr-cli

If you were using `make-csr-cli` v2.x:

- Command `make-csr generate` -> `certctl new`
- Command `make-csr list` -> `certctl domain list`
- Command `make-csr list --add` -> `certctl domain add <domain>`
- Command `make-csr config --show` -> `certctl config show`
- File format changed: `domain.key/domain.crt/domain.ca` -> `key.pem/cert.pem/ca.pem`
- Legacy file format is still supported for deployment (with migration warning)

## License

MIT
