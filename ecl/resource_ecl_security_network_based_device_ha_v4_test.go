package ecl

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform/helper/resource"
	"github.com/hashicorp/terraform/terraform"

	security "github.com/nttcom/eclcloud/v3/ecl/security_order/v4/network_based_device_ha"
)

func TestAccSecurityV4NetworkBasedDeviceHA_basic(t *testing.T) {
	if testing.Short() {
		t.Skip("skip this test in short mode")
	}

	var hd1, hd2 security.HADevice

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheckSecurity(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckSecurityV4NetworkBasedDeviceSingleDestroy,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccSecurityV4NetworkBasedDeviceHABasic,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSecurityV4NetworkBasedDeviceHAExists(
						"ecl_security_network_based_device_ha_v4.ha_1", &hd1, &hd2),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_ha_v4.ha_1",
						"locale", "ja"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_ha_v4.ha_1",
						"operating_mode", "FW_HA"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_ha_v4.ha_1",
						"license_kind", "02"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_ha_v4.ha_1",
						"host_1_az_group", OS_DEFAULT_ZONE),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_ha_v4.ha_1",
						"host_2_az_group", OS_COMPUTE_ZONE_HA),
				),
			},
			resource.TestStep{
				Config: testAccSecurityV4NetworkBasedDeviceHAUpdate,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSecurityV4NetworkBasedDeviceHAExists(
						"ecl_security_network_based_device_ha_v4.ha_1", &hd1, &hd2),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_ha_v4.ha_1",
						"locale", "en"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_ha_v4.ha_1",
						"operating_mode", "UTM_HA"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_ha_v4.ha_1",
						"license_kind", "08"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_ha_v4.ha_1",
						"host_1_az_group", OS_DEFAULT_ZONE),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_ha_v4.ha_1",
						"host_2_az_group", OS_COMPUTE_ZONE_HA),
				),
			},
		},
	})
}

// Updates the ports of an existing HA FW without creating or deleting anything.
// Run "ネットワーク情報取得" in the security portal before running this test.
// The device IDs (host_1/host_2) can be changed with OS_SECURITY_V4_HA_DEVICE_ID.
func TestAccSecurityV4NetworkBasedDeviceHA_updateInterface(t *testing.T) {
	restore := testAccSecurityV4PreparePortUpdate(t)
	defer restore()

	deviceID := testAccSecurityV4DeviceID("OS_SECURITY_V4_HA_DEVICE_ID", "NSD-v4-10105/NSD-v4-10106")
	network1, subnet1 := testAccSecurityV4NetworkAndSubnetIDs(t, "network_1_for_HA_v4", "subnet_1_for_HA_v4")
	network2, subnet2 := testAccSecurityV4NetworkAndSubnetIDs(t, "network_2_for_HA_v4", "subnet_2_for_HA_v4")

	fields := map[string]interface{}{
		"tenant_id":      OS_TENANT_ID,
		"locale":         "ja",
		"operating_mode": "FW_HA",
	}
	disabled := map[string]interface{}{"enable": "false"}

	// enable port 0 and port 3
	testAccSecurityV4UpdatePorts(t, resourceSecurityNetworkBasedDeviceHAV4(), deviceID, fields,
		[]interface{}{
			map[string]interface{}{
				"enable":                   "true",
				"network_id":               network1,
				"subnet_id":                subnet1,
				"mtu":                      "1500",
				"comment":                  "port 0 comment",
				"host_1_ip_address":        "10.0.0.4",
				"host_1_ip_address_prefix": 29,
				"host_2_ip_address":        "10.0.0.5",
				"host_2_ip_address_prefix": 29,
				"vrrp_ip_address":          "10.0.0.3",
				"vrrp_grp_id":              "20",
				"vrrp_id":                  "50",
				"preempt":                  "true",
			},
			disabled,
			disabled,
			map[string]interface{}{
				"enable":                   "true",
				"network_id":               network2,
				"subnet_id":                subnet2,
				"mtu":                      "1500",
				"comment":                  "port 3 comment",
				"host_1_ip_address":        "10.0.1.4",
				"host_1_ip_address_prefix": 29,
				"host_2_ip_address":        "10.0.1.5",
				"host_2_ip_address_prefix": 29,
				"vrrp_ip_address":          "10.0.1.3",
				"vrrp_grp_id":              "21",
				"vrrp_id":                  "60",
				"preempt":                  "true",
			},
			disabled,
			disabled,
			disabled,
		},
		resourceSecurityNetworkBasedDeviceHAV4UpdatePortalAPIPart)

	// disable all ports
	testAccSecurityV4UpdatePorts(t, resourceSecurityNetworkBasedDeviceHAV4(), deviceID, fields,
		testAccSecurityV4DisabledPorts(7),
		resourceSecurityNetworkBasedDeviceHAV4UpdatePortalAPIPart)
}

func testAccCheckSecurityV4NetworkBasedDeviceHAExists(n string, hd1, hd2 *security.HADevice) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No ID is set")
		}

		config := testAccProvider.Meta().(*Config)
		client, err := config.securityOrderV4Client(OS_REGION_NAME)
		if err != nil {
			return fmt.Errorf("Error creating ECL security client: %s", err)
		}

		ids := strings.Split(rs.Primary.ID, "/")
		id1 := ids[0]
		id2 := ids[1]

		found1, err := getHADeviceByHostNameV4(client, id1, OS_TENANT_ID)
		if err != nil {
			return err
		}

		if found1.Cell[3] != id1 {
			return fmt.Errorf("Security single device-1 not found")
		}
		*hd1 = found1

		found2, err := getHADeviceByHostNameV4(client, id2, OS_TENANT_ID)
		if err != nil {
			return err
		}

		if found2.Cell[3] != id2 {
			return fmt.Errorf("Security single device-2 not found")
		}
		*hd2 = found2

		return nil
	}
}
func testAccCheckSecurityV4NetworkBasedDeviceHADestroy(s *terraform.State) error {
	config := testAccProvider.Meta().(*Config)
	client, err := config.securityOrderV4Client(OS_REGION_NAME)
	if err != nil {
		return fmt.Errorf("Error creating ECL network client: %s", err)
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "ecl_security_network_based_device_ha_v4" {
			continue
		}

		ids := strings.Split(rs.Primary.ID, "/")
		id1 := ids[0]
		id2 := ids[1]

		_, err := getHADeviceByHostNameV4(client, id1, OS_TENANT_ID)
		if err == nil {
			return fmt.Errorf("Security single device-1 still exists")
		}

		_, err = getHADeviceByHostNameV4(client, id2, OS_TENANT_ID)
		if err == nil {
			return fmt.Errorf("Security single device-2 still exists")
		}

	}

	return nil
}

const testAccSecurityV4NetworkBasedDeviceHANetworkSubnet1 = `
resource "ecl_network_network_v2" "network_1" {
	name = "network_1_for_HA_link_v4"
}

resource "ecl_network_subnet_v2" "subnet_1" {
	name = "subnet_1_for_HA_link_v4"
	cidr = "172.20.10.0/29"
	network_id = "${ecl_network_network_v2.network_1.id}"
	no_gateway = "true"
}
`
const testAccSecurityV4NetworkBasedDeviceHANetworkSubnet2 = `
resource "ecl_network_network_v2" "network_2" {
	name = "network_2_for_HA_link_v4"
}

resource "ecl_network_subnet_v2" "subnet_2" {
	name = "subnet_2_for_HA_link_v4"
	cidr = "172.20.11.0/29"
	network_id = "${ecl_network_network_v2.network_2.id}"
	no_gateway = "true"
}
`

var testAccSecurityV4NetworkBasedDeviceHABasic = fmt.Sprintf(`
%s
%s

resource "ecl_security_network_based_device_ha_v4" "ha_1" {
	tenant_id = "%s"
	locale = "ja"
	operating_mode = "FW_HA"
	license_kind = "02"

	host_1_az_group = "%s"
	host_2_az_group = "%s"
  
	ha_link_1 {
		network_id = "${ecl_network_network_v2.network_1.id}"
		subnet_id = "${ecl_network_subnet_v2.subnet_1.id}"
		host_1_ip_address = "172.20.10.3"
		host_2_ip_address = "172.20.10.4"
	}

	ha_link_2 {
		network_id = "${ecl_network_network_v2.network_2.id}"
		subnet_id = "${ecl_network_subnet_v2.subnet_2.id}"
		host_1_ip_address = "172.20.11.3"
		host_2_ip_address = "172.20.11.4"
	}

}
`,
	testAccSecurityV4NetworkBasedDeviceHANetworkSubnet1,
	testAccSecurityV4NetworkBasedDeviceHANetworkSubnet2,
	OS_TENANT_ID,
	OS_DEFAULT_ZONE,
	OS_COMPUTE_ZONE_HA,
)

var testAccSecurityV4NetworkBasedDeviceHAUpdate = fmt.Sprintf(`
%s
%s

resource "ecl_security_network_based_device_ha_v4" "ha_1" {
	tenant_id = "%s"
	locale = "en"
	operating_mode = "UTM_HA"
	license_kind = "08"

	host_1_az_group = "%s"
	host_2_az_group = "%s"
  
	ha_link_1 {
		network_id = "${ecl_network_network_v2.network_1.id}"
		subnet_id = "${ecl_network_subnet_v2.subnet_1.id}"
		host_1_ip_address = "172.20.10.3"
		host_2_ip_address = "172.20.10.4"
	}

	ha_link_2 {
		network_id = "${ecl_network_network_v2.network_2.id}"
		subnet_id = "${ecl_network_subnet_v2.subnet_2.id}"
		host_1_ip_address = "172.20.11.3"
		host_2_ip_address = "172.20.11.4"
	}

}
`,
	testAccSecurityV4NetworkBasedDeviceHANetworkSubnet1,
	testAccSecurityV4NetworkBasedDeviceHANetworkSubnet2,
	OS_TENANT_ID,
	OS_DEFAULT_ZONE,
	OS_COMPUTE_ZONE_HA,
)
