package shim

import (
	"github.com/hashicorp/terraform-plugin-framework/provider"
	tfprovider "github.com/netbirdio/terraform-provider-netbird/internal/provider"
)

func Provider() provider.Provider {
	return tfprovider.New("")()
}
