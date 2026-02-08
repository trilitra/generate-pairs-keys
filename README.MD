# Keys Generation Tool

A Go-based CLI utility built with Cobra for generating secure, encrypted RSA key pairs.

## Prerequisites

Before building the project, install the necessary dependencies:

```bash
go get "golang.org/x/crypto/argon2"
go get "golang.org/x/term"
go get "github.com/spf13/cobra"
```
## Features
- **RSA Key Pair Generation**: Creates standard RSA public and private keys.
- **Passphrase Encryption**: Private keys are encrypted using a passphrase provided at runtime.
- **Modern Security**: Utilizes **Argon2** for key derivation and custom salt/nonce handling.
- **PEM Encoding**: Outputs keys in standard PEM format with metadata headers.

## Usage
Run the following command to generate keys:
```bash
go run main.go generate --priv-size 4096 --priv-out custom_priv.pem --pub-out custom_pub.pem