# Metron

Metrics Collection and Alerting Service

## Build and installation

Build the agent and server binaries:

```sh
make build
```

The binaries will be available in the `bin/` directory.

Local installation (installs binaries into `$(go env GOPATH)/bin`):

```sh
make install
```

## Usage

### Server

```sh
./bin/server -a localhost:8080
```

| Flag | Description           | Default          |
| ---- | --------------------- | ---------------- |
| `-a` | Server listen address | `localhost:8080` |

### Agent

```sh
./bin/agent -a localhost:8080 -p 2 -r 10
```

| Flag | Description                | Default          |
| ---- | -------------------------- | ---------------- |
| `-a` | Server address             | `localhost:8080` |
| `-p` | Poll interval in seconds   | `2`              |
| `-r` | Report interval in seconds | `10`             |

## Development

| Command      | Description                      |
| ------------ | -------------------------------- |
| `make fmt`   | Format source code               |
| `make vet`   | Run static analysis              |
| `make tidy`  | Tidy module dependencies         |
| `make test`  | Run tests with the race detector |
| `make check` | Run all development checks       |
| `make clean` | Remove build artifacts           |
