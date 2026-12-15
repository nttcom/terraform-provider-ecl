package ecl

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform/helper/resource"
	"github.com/hashicorp/terraform/terraform"

	security "github.com/nttcom/eclcloud/v3/ecl/security_order/v4/network_based_device_single"
)

func TestAccSecurityV4NetworkBasedWAFSingle_basic(t *testing.T) {
	if testing.Short() {
		t.Skip("skip this test in short mode")
	}

	var sd security.SingleDevice

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheckSecurity(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckSecurityV4NetworkBasedWAFSingleDestroy,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testAccSecurityV4NetworkBasedWAFSingleBasic,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSecurityV4NetworkBasedWAFSingleExists(
						"ecl_security_network_based_waf_single_v4.waf_1", &sd),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_waf_single_v4.waf_1", "locale", "ja"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_waf_single_v4.waf_1", "operating_mode", "WAF"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_waf_single_v4.waf_1", "license_kind", "02"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_waf_single_v4.waf_1", "az_group", OS_DEFAULT_ZONE),
				),
			},
			resource.TestStep{
				Config: testAccSecurityV4NetworkBasedWAFSingleUpdate,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSecurityV4NetworkBasedWAFSingleExists(
						"ecl_security_network_based_waf_single_v4.waf_1", &sd),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_waf_single_v4.waf_1", "locale", "en"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_waf_single_v4.waf_1", "operating_mode", "WAF"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_waf_single_v4.waf_1", "license_kind", "08"),
					resource.TestCheckResourceAttr(
						"ecl_security_network_based_waf_single_v4.waf_1", "az_group", OS_DEFAULT_ZONE),
				),
			},
		},
	})
}

// Updates the port of an existing WAF without creating or deleting anything.
// Run "ネットワーク情報取得" in the security portal before running this test.
// The device ID can be changed with OS_SECURITY_V4_WAF_DEVICE_ID.
func TestAccSecurityV4NetworkBasedWAFSingle_updateInterface(t *testing.T) {
	restore := testAccSecurityV4PreparePortUpdate(t)
	defer restore()

	deviceID := testAccSecurityV4DeviceID("OS_SECURITY_V4_WAF_DEVICE_ID", "NSD-v4-05158")
	network1, subnet1 := testAccSecurityV4NetworkAndSubnetIDs(t, "network_1_for_WAF_v4", "subnet_1_for_WAF_v4")

	fields := map[string]interface{}{
		"tenant_id":      OS_TENANT_ID,
		"locale":         "ja",
		"operating_mode": "WAF",
	}

	// enable port 0
	testAccSecurityV4UpdatePorts(t, resourceSecurityNetworkBasedWAFSingleV4(), deviceID, fields,
		[]interface{}{
			map[string]interface{}{
				"enable":            "true",
				"ip_address":        "172.20.12.3",
				"ip_address_prefix": 29,
				"network_id":        network1,
				"subnet_id":         subnet1,
				"mtu":               "1500",
				"comment":           "port 0 comment",
			},
		},
		resourceSecurityNetworkBasedDeviceSingleV4UpdatePortalAPIPart)

	// disable port 0
	testAccSecurityV4UpdatePorts(t, resourceSecurityNetworkBasedWAFSingleV4(), deviceID, fields,
		testAccSecurityV4DisabledPorts(1),
		resourceSecurityNetworkBasedDeviceSingleV4UpdatePortalAPIPart)
}

func testAccCheckSecurityV4NetworkBasedWAFSingleExists(n string, sd *security.SingleDevice) resource.TestCheckFunc {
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

		found, err := getSingleDeviceByHostNameV4(client, "WAF", rs.Primary.ID, OS_TENANT_ID)
		if err != nil {
			return err
		}

		if found.Cell[2] != rs.Primary.ID {
			return fmt.Errorf("Security single WAF not found")
		}

		*sd = found

		return nil
	}
}

func testAccCheckSecurityV4NetworkBasedWAFSingleDestroy(s *terraform.State) error {
	config := testAccProvider.Meta().(*Config)
	client, err := config.securityOrderV4Client(OS_REGION_NAME)
	if err != nil {
		return fmt.Errorf("Error creating ECL network client: %s", err)
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "ecl_security_network_based_waf_single_v4" {
			continue
		}

		_, err := getSingleDeviceByHostNameV4(client, "WAF", rs.Primary.ID, OS_TENANT_ID)

		if err == nil {
			return fmt.Errorf("Security single WAF still exists")
		}

	}

	return nil
}

var testAccSecurityV4NetworkBasedWAFSingleBasic = fmt.Sprintf(`
resource "ecl_security_network_based_waf_single_v4" "waf_1" {
	tenant_id = "%s"
	locale = "ja"
	license_kind = "02"
	az_group = "%s"
}
`,
	OS_TENANT_ID,
	OS_DEFAULT_ZONE,
)

var testAccSecurityV4NetworkBasedWAFSingleUpdate = fmt.Sprintf(`
resource "ecl_security_network_based_waf_single_v4" "waf_1" {
	tenant_id = "%s"
	locale = "en"
	license_kind = "08"
	az_group = "%s"
}
`,
	OS_TENANT_ID,
	OS_DEFAULT_ZONE,
)
