package ecl

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform/helper/resource"

	"github.com/nttcom/terraform-provider-ecl/ecl/testhelper/mock"
)

// Fields of port that the API does not return. Read copies them from the
// current state, so they are empty right after import.
var testMockSecurityV4HAPortFieldsNotFromAPI = func() []string {
	fields := []string{
		"mtu", "comment", "host_1_ip_address_prefix", "host_2_ip_address_prefix",
		"vrrp_grp_id", "vrrp_id", "vrrp_ip_address", "preempt",
	}
	result := []string{}
	for i := 0; i < 7; i++ {
		for _, f := range fields {
			result = append(result, fmt.Sprintf("port.%d.%s", i, f))
		}
	}
	return result
}()

func TestMockedAccSecurityV4NetworkBasedDeviceHAImport_basic(t *testing.T) {
	resourceName := "ecl_security_network_based_device_ha_v4.ha_1"

	mc := mock.NewMockController()
	defer mc.TerminateMockControllerSafety()

	postKeystoneResponse := fmt.Sprintf(fakeKeystonePostTmpl, mc.Endpoint(), OS_REGION_NAME)
	mc.Register(t, "keystone", "/v3/auth/tokens", postKeystoneResponse)

	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGHADeviceGet", testMockSecurityV4NetworkBasedDeviceHAListBeforeCreate)
	mc.Register(t, "ha_device", "/API/v4/SoEntryFGHA", testMockSecurityV4NetworkBasedDeviceHACreate)
	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGSOrderProgressRate", testMockSecurityV4NetworkBasedDeviceHAGetProcessingAfterCreate)
	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGSOrderProgressRate", testMockSecurityV4NetworkBasedDeviceHAGetCompleteActiveAfterCreate)
	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGHADeviceGet", testMockSecurityV4NetworkBasedDeviceHAListAfterCreate)
	mc.Register(t, "ha_device", "/ecl-api/v4/devices", testMockSecurityV4NetworkBasedDeviceHAListDevicesAfterCreate)
	mc.Register(t, "ha_device", fmt.Sprintf("/ecl-api/v4/devices/%s/interfaces", expectedNewHADeviceUUID1V4), testMockSecurityV4NetworkBasedDeviceHAListDeviceInterfacesAfterCreate)
	mc.Register(t, "ha_device", fmt.Sprintf("/ecl-api/v4/devices/%s/interfaces", expectedNewHADeviceUUID2V4), testMockSecurityV4NetworkBasedDeviceHAListDeviceInterfacesAfterCreate)

	mc.Register(t, "ha_device", "/API/v4/SoEntryFGHA", testMockSecurityV4NetworkBasedDeviceHADelete)
	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGSOrderProgressRate", testMockSecurityV4NetworkBasedDeviceHAProcessingAfterDelete)
	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGSOrderProgressRate", testMockSecurityV4NetworkBasedDeviceHAGetDeleteComplete)
	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGHADeviceGet", testMockSecurityV4NetworkBasedDeviceHAListAfterDelete)

	mc.StartServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheckSecurity(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckSecurityV4NetworkBasedDeviceHADestroy,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testMockedAccSecurityV4NetworkBasedDeviceHAImportBasic,
			},
			resource.TestStep{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"locale", "tenant_id"},
			},
		},
	})
}

func TestMockedAccSecurityV4NetworkBasedDeviceHAImport_updateInterface(t *testing.T) {
	resourceName := "ecl_security_network_based_device_ha_v4.ha_1"

	mc := mock.NewMockController()
	defer mc.TerminateMockControllerSafety()

	postKeystoneResponse := fmt.Sprintf(fakeKeystonePostTmpl, mc.Endpoint(), OS_REGION_NAME)
	mc.Register(t, "keystone", "/v3/auth/tokens", postKeystoneResponse)

	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGHADeviceGet", testMockSecurityV4NetworkBasedDeviceHAListBeforeCreate)
	mc.Register(t, "ha_device", "/API/v4/SoEntryFGHA", testMockSecurityV4NetworkBasedDeviceHACreate)
	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGSOrderProgressRate", testMockSecurityV4NetworkBasedDeviceHAGetProcessingAfterCreate)
	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGSOrderProgressRate", testMockSecurityV4NetworkBasedDeviceHAGetCompleteActiveAfterCreate)
	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGHADeviceGet", testMockSecurityV4NetworkBasedDeviceHAListAfterCreate)
	mc.Register(t, "ha_device", "/ecl-api/v4/devices", testMockSecurityV4NetworkBasedDeviceHAListDevicesAfterCreate)
	mc.Register(t, "ha_device", fmt.Sprintf("/ecl-api/v4/devices/%s/interfaces", expectedNewHADeviceUUID1V4), testMockSecurityV4NetworkBasedDeviceHAListDeviceInterfacesAfterCreate)
	mc.Register(t, "ha_device", fmt.Sprintf("/ecl-api/v4/devices/%s/interfaces", expectedNewHADeviceUUID2V4), testMockSecurityV4NetworkBasedDeviceHAListDeviceInterfacesAfterCreate)

	mc.Register(t, "ha_device", fmt.Sprintf("/ecl-api/v4/ports/utm/ha/%s-%s", expectedNewHADeviceHostName1V4, expectedNewHADeviceHostName2V4), testMockSecurityV4NetworkBasedDeviceHAUpdateInterface)
	mc.Register(t, "ha_device", fmt.Sprintf("/ecl-api/v4/process/%s/status", ProcessIDOfUpdateInterfaceHAV4), testMockSecurityV4NetworkBasedDeviceHAGetProcessingAfterUpdateInterface)
	mc.Register(t, "ha_device", fmt.Sprintf("/ecl-api/v4/process/%s/status", ProcessIDOfUpdateInterfaceHAV4), testMockSecurityV4NetworkBasedDeviceHAGetCompleteActiveAfterUpdateInterface)
	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGHADeviceGet", testMockSecurityV4NetworkBasedDeviceHAListAfterInterfaceUpdate)
	mc.Register(t, "ha_device", "/ecl-api/v4/devices", testMockSecurityV4NetworkBasedDeviceHAListDevicesAfterUpdate)
	mc.Register(t, "ha_device", fmt.Sprintf("/ecl-api/v4/devices/%s/interfaces", expectedNewHADeviceUUID1V4), testMockSecurityV4NetworkBasedDeviceHAImportInterfacesOfHost1)
	mc.Register(t, "ha_device", fmt.Sprintf("/ecl-api/v4/devices/%s/interfaces", expectedNewHADeviceUUID2V4), testMockSecurityV4NetworkBasedDeviceHAImportInterfacesOfHost2)

	mc.Register(t, "ha_device", "/API/v4/SoEntryFGHA", testMockSecurityV4NetworkBasedDeviceHADelete)
	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGSOrderProgressRate", testMockSecurityV4NetworkBasedDeviceHAProcessingAfterDelete)
	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGSOrderProgressRate", testMockSecurityV4NetworkBasedDeviceHAGetDeleteComplete)
	mc.Register(t, "ha_device", "/API/v4/ScreenEventFGHADeviceGet", testMockSecurityV4NetworkBasedDeviceHAListAfterDelete)

	mc.StartServer(t)

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheckSecurity(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckSecurityV4NetworkBasedDeviceHADestroy,
		Steps: []resource.TestStep{
			resource.TestStep{
				Config: testMockedAccSecurityV4NetworkBasedDeviceHAImportBasic,
			},
			resource.TestStep{
				Config: testMockedAccSecurityV4NetworkBasedDeviceHAImportUpdateInterface,
			},
			resource.TestStep{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: append([]string{"locale", "tenant_id"}, testMockSecurityV4HAPortFieldsNotFromAPI...),
			},
		},
	})
}

// ha_link values are the same as testMockSecurityV4NetworkBasedDeviceHAListAfterCreate.
const testMockedAccSecurityV4NetworkBasedDeviceHAImportHALinks = `
	ha_link_1 {
		network_id = "dummyNetworkID1"
		subnet_id = "dummySubnetID1"
		host_1_ip_address = "172.20.10.3"
		host_2_ip_address = "172.20.10.4"
	}

	ha_link_2 {
		network_id = "dummyNetworkID2"
		subnet_id = "dummySubnetID2"
		host_1_ip_address = "172.20.11.3"
		host_2_ip_address = "172.20.11.4"
	}
`

var testMockedAccSecurityV4NetworkBasedDeviceHAImportBasic = fmt.Sprintf(`
resource "ecl_security_network_based_device_ha_v4" "ha_1" {
	tenant_id = "%s"
	locale = "ja"
	operating_mode = "FW_HA"
	license_kind = "02"

	host_1_az_group = "%s"
	host_2_az_group = "%s"
%s
}
`,
	OS_TENANT_ID,
	OS_DEFAULT_ZONE,
	OS_COMPUTE_ZONE_HA,
	testMockedAccSecurityV4NetworkBasedDeviceHAImportHALinks,
)

// The port blocks are the same as testMockedAccSecurityV4NetworkBasedDeviceHAUpdateInterface,
// so that the request body matches testMockSecurityV4NetworkBasedDeviceHAUpdateInterface.
var testMockedAccSecurityV4NetworkBasedDeviceHAImportUpdateInterface = fmt.Sprintf(`
resource "ecl_security_network_based_device_ha_v4" "ha_1" {
	tenant_id = "%s"
	locale = "ja"
	operating_mode = "FW_HA"
	license_kind = "02"

	host_1_az_group = "%s"
	host_2_az_group = "%s"
%s
	port {
		enable = "true"
		network_id = "dummyNetwork-port1"
		subnet_id = "dummySubnet-port1"
		mtu = "1500"
		comment = "port 0 comment"
		host_1_ip_address = "10.0.0.4"
		host_1_ip_address_prefix = 29
		host_2_ip_address = "10.0.0.5"
		host_2_ip_address_prefix = 29
		vrrp_ip_address = "10.0.0.3"
		vrrp_grp_id = "1"
		vrrp_id = "1"
		preempt = "true"
	}

	port {
		enable = "false"
	}

	port {
		enable = "false"
	}

	port {
		enable = "true"
		network_id = "dummyNetwork-port2"
		subnet_id = "dummySubnet-port2"
		mtu = "1500"
		comment = "port 3 comment"
		host_1_ip_address = "10.0.1.4"
		host_1_ip_address_prefix = 29
		host_2_ip_address = "10.0.1.5"
		host_2_ip_address_prefix = 29
		vrrp_ip_address = "10.0.1.3"
		vrrp_grp_id = "1"
		vrrp_id = "2"
		preempt = "true"
	}

	port {
		enable = "false"
	}

	port {
		enable = "false"
	}

	port {
		enable = "false"
	}
}
`,
	OS_TENANT_ID,
	OS_DEFAULT_ZONE,
	OS_COMPUTE_ZONE_HA,
	testMockedAccSecurityV4NetworkBasedDeviceHAImportHALinks,
)

// Same as testMockSecurityV4NetworkBasedDeviceHAListDeviceInterfacesOfHost1AfterUpdate,
// except that the network and subnet of port7 match the configuration.
var testMockSecurityV4NetworkBasedDeviceHAImportInterfacesOfHost1 = `
request:
    method: GET
response:
    code: 200
    body: >
        {
          "device_interfaces": [
              {"os_ip_address": "172.20.10.3", "port_id": "port2", "os_network_id": "dummyNetworkID1", "os_subnet_id": "dummySubnetID1"},
              {"os_ip_address": "172.20.11.3", "port_id": "port3", "os_network_id": "dummyNetworkID2", "os_subnet_id": "dummySubnetID2"},
              {"os_ip_address": "10.0.0.4", "port_id": "port4", "os_network_id": "dummyNetwork-port1", "os_subnet_id": "dummySubnet-port1"},
              {"os_ip_address": "10.0.1.4", "port_id": "port7", "os_network_id": "dummyNetwork-port2", "os_subnet_id": "dummySubnet-port2"}
          ]
        }
expectedStatus:
    - InterfaceIsUpdated
`

var testMockSecurityV4NetworkBasedDeviceHAImportInterfacesOfHost2 = `
request:
    method: GET
response:
    code: 200
    body: >
        {
          "device_interfaces": [
              {"os_ip_address": "172.20.10.4", "port_id": "port2", "os_network_id": "dummyNetworkID1", "os_subnet_id": "dummySubnetID1"},
              {"os_ip_address": "172.20.11.4", "port_id": "port3", "os_network_id": "dummyNetworkID2", "os_subnet_id": "dummySubnetID2"},
              {"os_ip_address": "10.0.0.5", "port_id": "port4", "os_network_id": "dummyNetwork-port1", "os_subnet_id": "dummySubnet-port1"},
              {"os_ip_address": "10.0.1.5", "port_id": "port7", "os_network_id": "dummyNetwork-port2", "os_subnet_id": "dummySubnet-port2"}
          ]
        }
expectedStatus:
    - InterfaceIsUpdated
`
