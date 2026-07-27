# Vane

Vane is a terminal weather and network speed tool. It is a single binary with no runtime dependencies, accounts, or API keys.

## Commands

```text
vane                     Show the command overview
vane weather [options]   Show current weather and forecast
vane speed [options]     Run a network speed test
vane ip [options]        Show public IP and network info
vane status [options]    Show a network and weather summary
vane ping [options] HOST  Measure TCP connection latency
vane dns [options] NAME   Resolve DNS records
vane http [options] URL   Check HTTP timing and status
```

Running `vane` prints the logo and a short command reference. It does not make a network request.

### Weather

```sh
vane weather
vane weather --city "Mumbai"
vane weather --city "Tokyo" --color never
vane weather --json
```

Weather output includes current conditions, a 12 hour rain view, a 7 day forecast, temperature ranges, sunrise, and sunset. Without `--city`, Vane detects the current city from the public IP address.

Options:

- `--city NAME`: use a city instead of IP location
- `--color auto|always|never`: control ANSI color
- `--motion auto|always|never`: control loading animation
- `--ascii`: use ASCII-only symbols
- `--json`: print the `vane/v1` JSON response

### Speed

```sh
vane speed
vane speed --duration 8s
vane speed --motion never --color never
vane speed --json
```

The speed test measures HTTPS latency, jitter, download throughput, and upload throughput against Cloudflare. A speed test transfers real data. The default duration is 5 seconds for each transfer phase.

Options:

- `--duration 5s`: set each transfer phase from 1 to 60 seconds
- `--color auto|always|never`: control ANSI color
- `--motion auto|always|never`: control progress animation
- `--ascii`: use ASCII-only symbols
- `--json`: print the `vane/v1` JSON response

### IP

```sh
vane ip
vane ip --json
vane ip --color never
```

The IP command shows the public IP address, IP version, ISP, ASN, approximate location, and timezone.

Options:

- `--color auto|always|never`: control ANSI color
- `--motion auto|always|never`: accepted for consistency with other commands
- `--ascii`: use ASCII-only symbols
- `--json`: print the `vane/v1` JSON response

### Status

```sh
vane status
vane status --city "Mumbai"
vane status --speed --duration 3s
vane status --json
```

The status command combines public IP/network metadata with current weather. By default it avoids the bandwidth-heavy speed test; add `--speed` to include latency, download, and upload measurements.

Options:

- `--city NAME`: use a city instead of IP location for weather
- `--speed`: include a speed test
- `--duration 5s`: set each speed phase from 1 to 60 seconds when `--speed` is used
- `--color auto|always|never`: control ANSI color
- `--motion auto|always|never`: control progress animation
- `--ascii`: use ASCII-only symbols
- `--json`: print the `vane/v1` JSON response

### Ping

```sh
vane ping example.com
vane ping --count 10 --interval 500ms 1.1.1.1:443
vane ping --json example.com
```

The ping command measures TCP connection latency. It defaults to port `443` when no port is provided, so it works without elevated ICMP privileges.

Options:

- `--count 4`: number of connection attempts from 1 to 100
- `--timeout 2s`: timeout for each attempt
- `--interval 1s`: delay between attempts
- `--color auto|always|never`: control ANSI color
- `--motion auto|always|never`: accepted for consistency with other commands
- `--ascii`: use ASCII-only symbols
- `--json`: print the `vane/v1` JSON response

### DNS

```sh
vane dns example.com
vane dns --type MX example.com
vane dns --server 1.1.1.1 --type TXT example.com
vane dns --json example.com
```

The DNS command resolves common record types with the system resolver or a custom DNS server.

Options:

- `--type A|AAAA|CNAME|MX|NS|TXT`: record type to resolve
- `--server ADDR`: DNS server to query, for example `1.1.1.1`
- `--color auto|always|never`: control ANSI color
- `--motion auto|always|never`: accepted for consistency with other commands
- `--ascii`: use ASCII-only symbols
- `--json`: print the `vane/v1` JSON response

### HTTP

```sh
vane http https://example.com
vane http --method HEAD https://example.com
vane http --no-follow https://example.com
vane http --json https://example.com
```

The HTTP command checks endpoint status, response size, and timing phases such as DNS, TCP connect, TLS, first byte, and total time.

Options:

- `--method GET|HEAD`: HTTP method to use
- `--timeout 15s`: request timeout
- `--no-follow`: do not follow redirects
- `--color auto|always|never`: control ANSI color
- `--motion auto|always|never`: accepted for consistency with other commands
- `--ascii`: use ASCII-only symbols
- `--json`: print the `vane/v1` JSON response

Note: command flags must be placed before the positional host, name, or URL.

## Install

### Linux and macOS

```sh
curl -fsSL https://raw.githubusercontent.com/mdarshit/vane/main/scripts/install.sh | sh
```

### Windows PowerShell

```powershell
irm https://raw.githubusercontent.com/mdarshit/vane/main/scripts/install.ps1 | iex
```

The installers select the correct published GitHub Release for the operating system and CPU, verify its SHA-256 checksum, and place the binary in the user command directory.

You can also download an archive directly from [GitHub Releases](https://github.com/mdarshit/vane/releases). Builds are provided for Linux, macOS, and Windows on amd64 and arm64. If no release is published yet, install from source instead.

### Update

Run the install command again. It replaces the existing binary with the latest release.

### Install from source

Go 1.22 or newer is required.

```sh
go install github.com/mdarshit/vane/cmd/vane@latest
```

For the current checkout:

```sh
go build -trimpath -o "$HOME/.local/bin/vane" ./cmd/vane
```

## Build and test

```sh
gofmt -w .
go vet ./...
go test -race ./...
go build -trimpath ./cmd/vane
```

## Services and privacy

Vane has no telemetry and does not check for updates.

- Open-Meteo provides weather and city search data.
- ipwho.is provides automatic IP location. Use `--city` to skip this request.
- Cloudflare provides the speed test endpoint. It is contacted only by `vane speed`.

These services receive the public IP address as part of a normal network request.

## License

MIT. See [LICENSE](LICENSE).
