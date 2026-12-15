package ecl

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform/helper/resource"
	"github.com/hashicorp/terraform/terraform"

	security "github.com/nttcom/eclcloud/v3/ecl/security_order/v4/network_based_device_single"
)

func TestAccSecurityV4NetworkBasedDeviceSingle_basic(t *testing.T) {
	if testing.Short() {
		t.Skip("skip this test in short mode")
	}

	var sd security.SingleDevice

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheckSecurity(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckSecurityV4NetworkBasedDeviceSingleDestroy,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccSecurityV4NetworkBasedDeviceSingleBasic,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSecurityV4NetworkBasedDeviceSingleExists(
						"ecl_security_network_based_device_single_v4.device_1", &sd),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_single_v4.device_1",
						"locale", "ja"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_single_v4.device_1",
						"operating_mode", "FW"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_single_v4.device_1",
						"license_kind", "02"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_single_v4.device_1",
						"az_group", OS_DEFAULT_ZONE),
				),
			},
			resource.TestStep{
				Config: testAccSecurityV4NetworkBasedDeviceSingleUpdate,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSecurityV4NetworkBasedDeviceSingleExists(
						"ecl_security_network_based_device_single_v4.device_1", &sd),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_single_v4.device_1",
						"locale", "en"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_single_v4.device_1",
						"operating_mode", "UTM"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_single_v4.device_1",
						"license_kind", "08"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_device_single_v4.device_1",
						"az_group", OS_DEFAULT_ZONE),
				),
			},
		},
	})
}

// Updates the ports of an existing Single FW without creating or deleting anything.
// Run "ネットワーク情報取得" in the security portal before running this test.
// The device ID can be changed with OS_SECURITY_V4_SINGLE_DEVICE_ID.
func TestAccSecurityV4NetworkBasedDeviceSingle_updateInterface(t *testing.T) {
	restore := testAccSecurityV4PreparePortUpdate(t)
	defer restore()

	deviceID := testAccSecurityV4DeviceID("OS_SECURITY_V4_SINGLE_DEVICE_ID", "NSD-v4-10061")
	network1, subnet1 := testAccSecurityV4NetworkAndSubnetIDs(t, "network_1_for_single_v4", "subnet_1_for_single_v4")
	network2, subnet2 := testAccSecurityV4NetworkAndSubnetIDs(t, "network_2_for_single_v4", "subnet_2_for_single_v4")

	fields := map[string]interface{}{
		"tenant_id":      OS_TENANT_ID,
		"locale":         "ja",
		"operating_mode": "FW",
	}
	disabled := map[string]interface{}{"enable": "false"}

	// enable port 0 and port 3
	testAccSecurityV4UpdatePorts(t, resourceSecurityNetworkBasedDeviceSingleV4(), deviceID, fields,
		[]interface{}{
			map[string]interface{}{
				"enable":            "true",
				"ip_address":        "192.168.9.3",
				"ip_address_prefix": 29,
				"network_id":        network1,
				"subnet_id":         subnet1,
				"mtu":               "1500",
				"comment":           "port 0 comment",
			},
			disabled,
			disabled,
			map[string]interface{}{
				"enable":            "true",
				"ip_address":        "192.168.10.3",
				"ip_address_prefix": 29,
				"network_id":        network2,
				"subnet_id":         subnet2,
				"mtu":               "1500",
				"comment":           "port 3 comment",
			},
			disabled,
			disabled,
			disabled,
		},
		resourceSecurityNetworkBasedDeviceSingleV4UpdatePortalAPIPart)

	// disable all ports
	testAccSecurityV4UpdatePorts(t, resourceSecurityNetworkBasedDeviceSingleV4(), deviceID, fields,
		testAccSecurityV4DisabledPorts(7),
		resourceSecurityNetworkBasedDeviceSingleV4UpdatePortalAPIPart)
}

func testAccCheckSecurityV4NetworkBasedDeviceSingleExists(n string, sd *security.SingleDevice) resource.TestCheckFunc {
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

		found, err := getSingleDeviceByHostNameV4(client, "UTM", rs.Primary.ID, OS_TENANT_ID)
		if err != nil {
			return err
		}

		if found.Cell[2] != rs.Primary.ID {
			return fmt.Errorf("Security single device not found")
		}

		*sd = found

		return nil
	}
}

func testAccCheckSecurityV4NetworkBasedDeviceSingleDestroy(s *terraform.State) error {
	config := testAccProvider.Meta().(*Config)
	client, err := config.securityOrderV4Client(OS_REGION_NAME)
	if err != nil {
		return fmt.Errorf("Error creating ECL network client: %s", err)
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "ecl_security_network_based_device_single_v4" {
			continue
		}

		_, err := getSingleDeviceByHostNameV4(client, "UTM", rs.Primary.ID, OS_TENANT_ID)

		if err == nil {
			return fmt.Errorf("Security single device still exists")
		}

	}

	return nil
}

var testAccSecurityV4NetworkBasedDeviceSingleBasic = fmt.Sprintf(`
resource "ecl_security_network_based_device_single_v4" "device_1" {
	tenant_id = "%s"
	locale = "ja"
	operating_mode = "FW"
	license_kind = "02"
	az_group = "%s"
}
`,
	OS_TENANT_ID,
	OS_DEFAULT_ZONE,
)

var testAccSecurityV4NetworkBasedDeviceSingleUpdate = fmt.Sprintf(`
resource "ecl_security_network_based_device_single_v4" "device_1" {
	tenant_id = "%s"
	locale = "en"
	operating_mode = "UTM"
	license_kind = "08"
	az_group = "%s"
}
`,
	OS_TENANT_ID,
	OS_DEFAULT_ZONE,
)
