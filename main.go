package main

import (
	"github.com/pulumi/pulumi-azure-native-sdk/containerservice/v2"
	"github.com/pulumi/pulumi-azure-native-sdk/resources/v2"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		// Create an Azure Resource Group
		resourceGroup, err := resources.NewResourceGroup(ctx, "rg", &resources.ResourceGroupArgs{
			Location: pulumi.String("eastus"),
		})
		if err != nil {
			return err
		}

		// Create a Managed Cluster (AKS)
		// Note: Using the containerservice/v2 module for the v20240102preview API version
		_, err = containerservice.NewManagedCluster(ctx, "cluster", &containerservice.ManagedClusterArgs{
			ResourceGroupName: resourceGroup.Name,
			Location:          resourceGroup.Location,
			DnsPrefix:         pulumi.String("repro"),
			AgentPoolProfiles: containerservice.ManagedClusterAgentPoolProfileArray{
				&containerservice.ManagedClusterAgentPoolProfileArgs{
					Name:   pulumi.String("agentpool"),
					Count:  pulumi.Int(1),
					VmSize: pulumi.String("Standard_DS2_v2"),
					Mode:   pulumi.String("System"),
				},
			},
			Identity: &containerservice.ManagedClusterIdentityArgs{
				Type: containerservice.ResourceIdentityTypeSystemAssigned,
			},
		})
		if err != nil {
			return err
		}

		// Export the resource group name
		ctx.Export("resourceGroupName", resourceGroup.Name)

		return nil
	})
}
