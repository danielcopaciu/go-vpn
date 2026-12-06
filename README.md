# go-vpn

A simple VPN application built with Go for educational purposes. It demonstrates the use of Go's networking capabilities and provides a basic implementation of a VPN client and server.

## Repository Structure

- `cmd/`: Command-line interface for the VPN application
- `internal/`: Core implementation details
  - `client/`: VPN client logic
  - `server/`: VPN server logic
  - `transport/`: Network transport layer (UDP, TCP)
  - `tun/`: TUN interface implementation
- `go.mod`, `go.sum`: Go module files
