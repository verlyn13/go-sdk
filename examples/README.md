# Infisical Go SDK Examples

This directory contains example code for using the Infisical Go SDK.

## Prerequisites

1. An Infisical account (cloud or self-hosted)
2. A service token or universal auth credentials
3. Go 1.21 or later

## Setup

### Using Universal Auth (Recommended)

1. Create a machine identity in your Infisical project
2. Set the following environment variables:
   ```bash
   export INFISICAL_CLIENT_ID="your-client-id"
   export INFISICAL_CLIENT_SECRET="your-client-secret"
   export INFISICAL_PROJECT_ID="your-project-id"
   export INFISICAL_ENVIRONMENT="dev"  # or staging, prod, etc.
   ```

### Running the Example

```bash
go run main.go
```

## Available Examples

- `main.go` - Basic authentication and secret listing

## Contributing

Feel free to add more examples demonstrating different features of the SDK!