<h1 align="center">
    <img alt="logo" src="./docs/govpp-logo.png"><br>RapidVPP
</h1>

<p align="center">
    <a href="https://github.com/NikolayStepanov/RapidVPP/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/NikolayStepanov/RapidVPP/actions/workflows/ci.yml/badge.svg"></a>
    <img alt="Go Version" src="https://img.shields.io/github/go-mod/go-version/NikolayStepanov/RapidVPP?filename=vpp-controller/go.mod">
    <img alt="License" src="https://img.shields.io/badge/license-MIT-blue.svg">
</p>

RapidVPP controller for managing FD.io VPP using Go and [govpp](https://github.com/FDio/govpp). Provides a modular REST API for interfaces, IP configuration, and ACLs via VPP binapi.

## Useful Links

- **GoVPP Documentation**: [GitHub Wiki](https://github.com/FDio/govpp/wiki)
- **VPP Documentation**: [Official Docs](https://s3-docs.fd.io/vpp/26.02/)
- **GoVPP Repository**: [FDio/govpp](https://github.com/FDio/govpp)

## Features & Modules

RapidVPP provides four core modules for managing FD.io VPP through a REST API:

### 1. VPP Information Module

**Purpose**: Retrieve basic VPP system information
**Key Function**: Get VPP version and system details
**Use Case**: Health checks, compatibility verification, system monitoring

### 2. Interface Management Module

**Purpose**: Create, configure, and manage network interfaces
**Key Functions**:

- Create/delete loopback interfaces
- Set interface administrative states (up/down)
- Configure IP addresses on interfaces
- Attach/detach ACLs to interfaces

**Use Case**: Network interface provisioning, interface state management

### 3. IP Configuration Module

**Purpose**: Manage routing tables and VRF instances
**Key Functions**:

- Add/delete routes
- Create/delete VRF tables
- List routes by VRF
- VRF cache initialization

**Use Case**: Dynamic routing, multi-tenant network isolation, route management

### 4. ACL Management Module

**Purpose**: Create and manage Access Control Lists
**Key Functions**:

- Create/update/delete ACL rules
- List configured ACLs
- ACL rule management (permit/deny)

**Use Case**: Network security, traffic filtering, policy enforcement

## API Reference

### VPP Information

| Method | Endpoint        | Description                 |
|--------|-----------------|-----------------------------|
| `GET`  | `/vpp/version`  | Get VPP version information |

### Interface Management

| Method   | Endpoint               | Description                     |
|----------|------------------------|---------------------------------|
| `GET`    | `/interfaces/`         | List all interfaces             |
| `POST`   | `/interfaces/loopback` | Create a new loopback interface |
| `POST`   | `/interfaces/{id}/state` | Set interface state (up/down) |
| `POST`   | `/interfaces/{id}/ip`  | Add IP address to interface     |
| `DELETE` | `/interfaces/{id}`     | Delete loopback interface       |
| `GET`    | `/interfaces/{id}/acl` | List ACLs attached to interface |
| `POST`   | `/interfaces/{id}/acl` | Attach ACL to interface         |
| `DELETE` | `/interfaces/{id}/acl` | Detach ACL from interface       |

### IP Configuration & Routing

| Method   | Endpoint        | Description                 |
|----------|-----------------|-----------------------------|
| `GET`    | `/routes`       | List all routes             |
| `GET`    | `/routes/{vrf}` | Get routes for specific VRF |
| `POST`   | `/routes`       | Add a new route             |
| `DELETE` | `/routes`       | Delete a route              |
| `GET`    | `/vrf`          | List all VRF tables         |
| `POST`   | `/vrf`          | Create VRF table            |
| `DELETE` | `/vrf/{id}`     | Delete VRF table            |

### ACL Management

| Method   | Endpoint    | Description         |
|----------|-------------|---------------------|
| `GET`    | `/acl`      | List all ACLs       |
| `POST`   | `/acl`      | Create new ACL      |
| `PUT`    | `/acl/{id}` | Update existing ACL |
| `DELETE` | `/acl/{id}` | Delete ACL          |

Example requests are available in [requests.http](requests.http).

## API Usage Examples

### Get VPP version

```bash
curl http://localhost:8080/vpp/version
```

```json
{
  "version": "26.02-release",
  "build_date": "2026-02-12T10:15:30",
  "build_dir": "/vpp"
}
```

### Create a loopback interface

```bash
curl -X POST http://localhost:8080/interfaces/loopback \
  -H "Content-Type: application/json" \
  -d '{}'
```

### Set interface state and assign an IP address

```bash
# Bring the interface up
curl -X POST http://localhost:8080/interfaces/1/state \
  -H "Content-Type: application/json" \
  -d '{"admin_up": true}'

# Assign an IP address
curl -X POST http://localhost:8080/interfaces/1/ip \
  -H "Content-Type: application/json" \
  -d '{"address": "10.0.0.2", "prefix": 24}'
```

### Create a VRF and add a route

```bash
# Create VRF table
curl -X POST http://localhost:8080/vrf \
  -H "Content-Type: application/json" \
  -d '{"id": 1, "name": "vrf-1"}'

# Add a default route to the VRF
curl -X POST http://localhost:8080/routes \
  -H "Content-Type: application/json" \
  -d '{
    "destination": "0.0.0.0/0",
    "vrf": 1,
    "next_hops": [
      {"ip": "10.0.0.2", "if_index": 1, "weight": 1, "drop": false}
    ]
  }'
```

### Create an ACL and attach it to an interface

```bash
# Create an ACL permitting TCP 443 and denying TCP 22
curl -X POST http://localhost:8080/acl \
  -H "Content-Type: application/json" \
  -d '{
    "name": "example-acl",
    "rules": [
      {
        "action": 1, "proto": 6,
        "src": {"address": "10.0.0.0", "prefix": 24},
        "dst": {"address": "10.0.0.10", "prefix": 32},
        "dst_port_low": 443, "dst_port_high": 443
      },
      {
        "action": 0, "proto": 6,
        "src": {"address": "10.0.1.0", "prefix": 24},
        "dst": {"address": "10.0.0.10", "prefix": 32},
        "dst_port_low": 22, "dst_port_high": 22
      }
    ]
  }'

# Attach the ACL to interface 1 (direction: 1 = input)
curl -X POST http://localhost:8080/interfaces/1/acl \
  -H "Content-Type: application/json" \
  -d '{"acl_id": 0, "direction": 1}'
```

## 🚀 Build & Run

This section describes how to build and run the **RapidVPP** controller.
It requires a working **FD.io VPP** environment and **Go** tooling.

### Prerequisites

- **Go 1.25+**
- **FD.io VPP** installed from the official FD.io repository (Ubuntu/Debian)

### Build the Project

All commands must be run from the `vpp-controller/` directory:

```bash
cd vpp-controller
```

**Using the Makefile (recommended):**

```bash
# Build the server binary into the ./bin/ directory
make build
```

**Manually with Go:**

```bash
go build -o bin/rapidvpp-server ./cmd/app
```

### Run the Server

Ensure the **VPP** service is running before starting the controller:

```bash
sudo systemctl start vpp
```

**Using the Makefile:**

```bash
# Build and immediately run the project
make run
```

**Manually with Go:**

```bash
go run ./cmd/app/main.go
```

Upon successful startup, the REST API server will be available at `http://localhost:8080`.

### Configuration

Server, VPP connection, and logging settings are located in `vpp-controller/configs/`:

- `vpp.yml` — VPP connection and API settings
- `logger.yml` — logging configuration

## Makefile Command Reference

| Command         | Description                                  |
|-----------------|----------------------------------------------|
| `make build`    | Build the binary                             |
| `make run`      | Build and run the server (development mode)  |
| `make test`     | Run tests with the race detector             |
| `make coverage` | Generate an HTML test coverage report        |

## Project Structure

```
vpp-controller/
├── cmd/app/          # Application entry point
├── configs/          # Configuration files (vpp.yml, logger.yml)
├── internal/         # Application code (app, config, delivery, domain,
│                     #   infrastructure, mapper, mw, server, service)
├── pkg/              # Public packages
└── Makefile          # Build, run, test commands
```

## License

This project is licensed under the [MIT License](LICENSE).
