package ecl

import (
	"io/ioutil"
	"log"
	"os"
	"testing"

	"github.com/hashicorp/terraform/config"
	"github.com/hashicorp/terraform/helper/resource"
	"github.com/hashicorp/terraform/helper/schema"
	"github.com/hashicorp/terraform/terraform"

	"github.com/nttcom/eclcloud/v3/ecl/network/v2/networks"
	"github.com/nttcom/eclcloud/v3/ecl/network/v2/subnets"
)

// Helpers for the Security v4 updateInterface tests.
// These tests only update ports of an existing device and logical networks.
// Nothing is created or deleted, and provider debug logs are not printed.

// Skips the test unless acceptance tests are enabled, configures the provider and
// silences the log output. The returned function restores the log output.
func testAccSecurityV4PreparePortUpdate(t *testing.T) func() {
	t.Helper()

	if testing.Short() {
		t.Skip("skip this test in short mode")
	}
	if os.Getenv(resource.TestEnvVar) == "" {
		t.Skip("skip this test unless TF_ACC is set")
	}
	testAccPreCheckSecurity(t)

	log.SetOutput(ioutil.Discard)
	restore := func() { log.SetOutput(os.Stderr) }

	rawConfig, err := config.NewRawConfig(map[string]interface{}{})
	if err != nil {
		restore()
		t.Fatal(err)
	}
	if err := testAccProvider.Configure(terraform.NewResourceConfig(rawConfig)); err != nil {
		restore()
		t.Fatalf("Unable to configure provider: %s", err)
	}

	return restore
}

// Returns the device ID in the environment variable, or defaultID if it is not set.
func testAccSecurityV4DeviceID(envName, defaultID string) string {
	if v := os.Getenv(envName); v != "" {
		return v
	}
	return defaultID
}

// Looks up the IDs of an existing logical network and its subnet by name.
func testAccSecurityV4NetworkAndSubnetIDs(t *testing.T, networkName, subnetName string) (string, string) {
	t.Helper()

	client, err := testAccProvider.Meta().(*Config).networkV2Client(OS_REGION_NAME)
	if err != nil {
		t.Fatalf("Error creating ECL network client: %s", err)
	}

	networkPages, err := networks.List(client, networks.ListOpts{Name: networkName}).AllPages()
	if err != nil {
		t.Fatalf("Unable to list network %s: %s", networkName, err)
	}
	foundNetworks, err := networks.ExtractNetworks(networkPages)
	if err != nil {
		t.Fatalf("Unable to extract network %s: %s", networkName, err)
	}
	if len(foundNetworks) != 1 {
		t.Fatalf("Expected exactly one network named %s, found %d", networkName, len(foundNetworks))
	}
	networkID := foundNetworks[0].ID

	subnetPages, err := subnets.List(client, subnets.ListOpts{Name: subnetName, NetworkID: networkID}).AllPages()
	if err != nil {
		t.Fatalf("Unable to list subnet %s: %s", subnetName, err)
	}
	foundSubnets, err := subnets.ExtractSubnets(subnetPages)
	if err != nil {
		t.Fatalf("Unable to extract subnet %s: %s", subnetName, err)
	}
	if len(foundSubnets) != 1 {
		t.Fatalf("Expected exactly one subnet named %s in network %s, found %d", subnetName, networkName, len(foundSubnets))
	}

	return networkID, foundSubnets[0].ID
}

// Returns n ports that are all disabled.
func testAccSecurityV4DisabledPorts(n int) []interface{} {
	ports := make([]interface{}, n)
	for i := range ports {
		ports[i] = map[string]interface{}{"enable": "false"}
	}
	return ports
}

// Updates the ports of the existing device through the same function that the resource uses.
func testAccSecurityV4UpdatePorts(
	t *testing.T,
	r *schema.Resource,
	deviceID string,
	fields map[string]interface{},
	ports []interface{},
	update func(*schema.ResourceData, interface{}) error,
) {
	t.Helper()

	d := r.Data(nil)
	d.SetId(deviceID)
	for k, v := range fields {
		if err := d.Set(k, v); err != nil {
			t.Fatalf("Unable to set %s: %s", k, err)
		}
	}
	if err := d.Set("port", ports); err != nil {
		t.Fatalf("Unable to set port: %s", err)
	}

	if err := update(d, testAccProvider.Meta()); err != nil {
		t.Fatal(err)
	}
}
