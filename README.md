# Azure Managed Container Service Reproduction

This is a reproduction project for testing Azure Managed Container (AKS) cluster deployment using Pulumi with the `azure-native` provider.

## Prerequisites

- [Pulumi CLI](https://www.pulumi.com/docs/get-started/install/)
- [Go 1.23+](https://golang.org/dl/)
- [Azure CLI](https://docs.microsoft.com/en-us/cli/azure/install-azure-cli)
- Azure subscription with appropriate permissions

## Project Structure

- `main.go` - Pulumi program that creates an Azure Resource Group and AKS cluster
- `Pulumi.yaml` - Pulumi project configuration
- `Pulumi.dev.yaml` - Stack configuration for the `dev` stack
- `.github/workflows/pulumi.yml` - GitHub Actions workflow for CI/CD

## Configuration

This project uses Pulumi ESC (Environments, Secrets, and Configuration) for managing Azure credentials and configuration. Make sure to:

1. Configure your Pulumi ESC environment with Azure credentials
2. Set the `PULUMI_ACCESS_TOKEN` secret in your GitHub repository settings

Alternatively, you can configure Azure credentials locally:

```bash
az login
pulumi config set azure-native:location eastus
```

## Deployment

### Local Deployment

1. Initialize the stack:
   ```bash
   pulumi stack init dev
   ```

2. Preview the changes:
   ```bash
   pulumi preview
   ```

3. Deploy the infrastructure:
   ```bash
   pulumi up
   ```

### CI/CD Deployment

The project includes a GitHub Actions workflow that automatically:
- Runs `pulumi preview` on pull requests
- Runs `pulumi up` on pushes to the `main` branch

## Resources Created

- **Azure Resource Group**: Container for all resources
- **Azure Managed Cluster (AKS)**: Kubernetes cluster with:
  - 1 node in the system agent pool
  - Standard_DS2_v2 VM size
  - System-assigned managed identity

## Cleanup

To destroy all resources:

```bash
pulumi destroy
```

## Notes

- This project uses the `containerservice/v2` module from the azure-native SDK
- The cluster is configured with minimal settings for reproduction purposes
- Auto-naming is used for resources to avoid naming conflicts
