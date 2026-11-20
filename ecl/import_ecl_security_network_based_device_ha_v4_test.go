package ecl

import (
	"testing"

	"github.com/hashicorp/terraform/helper/resource"
)

func TestAccSecurityV4NetworkBasedDeviceHAImport_basic(t *testing.T) {
	resourceName := "ecl_security_network_based_device_ha_v4.ha_1"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheckSecurity(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckSecurityV4NetworkBasedDeviceHADestroy,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccSecurityV4NetworkBasedDeviceHABasic,
			},

			resource.TestStep{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"ha_link_1.#", "ha_link_1.0.host_1_ip_address",
					"ha_link_1.0.host_2_ip_address", "ha_link_1.0.network_id", "ha_link_1.0.subnet_id",
					"ha_link_2.#", "ha_link_2.0.host_1_ip_address", "ha_link_2.0.host_2_ip_address",
					"ha_link_2.0.network_id", "ha_link_2.0.subnet_id", "locale", "tenant_id"},
			},
		},
	})
}
