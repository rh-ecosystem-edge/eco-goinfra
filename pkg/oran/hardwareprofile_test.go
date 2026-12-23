package oran

import (
	"encoding/json"
	"testing"

	hardwaremanagementv1alpha1 "github.com/openshift-kni/oran-o2ims/api/hardwaremanagement/v1alpha1"
	"github.com/rh-ecosystem-edge/eco-goinfra/pkg/clients"
	"github.com/rh-ecosystem-edge/eco-goinfra/pkg/internal/common/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/util/intstr"
)

var hardwareProfileGVK = hardwaremanagementv1alpha1.GroupVersion.WithKind("HardwareProfile")

func TestNewHardwareProfileBuilder(t *testing.T) {
	t.Parallel()

	testhelper.NewNamespacedBuilderTestConfig(
		NewHardwareProfileBuilder,
		hardwaremanagementv1alpha1.AddToScheme,
		hardwareProfileGVK,
	).ExecuteTests(t)
}

func TestPullHardwareProfile(t *testing.T) {
	t.Parallel()

	testhelper.NewNamespacedPullTestConfig(
		PullHardwareProfile,
		hardwaremanagementv1alpha1.AddToScheme,
		hardwareProfileGVK,
	).ExecuteTests(t)
}

func TestListHardwareProfiles(t *testing.T) {
	t.Parallel()

	testhelper.NewListTestConfig(
		ListHardwareProfiles,
		hardwaremanagementv1alpha1.AddToScheme,
		hardwareProfileGVK,
	).ExecuteTests(t)
}

func TestHardwareProfileMethods(t *testing.T) {
	t.Parallel()

	commonTestConfig := testhelper.NewCommonTestConfig[hardwaremanagementv1alpha1.HardwareProfile, HardwareProfileBuilder](
		hardwaremanagementv1alpha1.AddToScheme,
		hardwareProfileGVK,
		testhelper.ResourceScopeNamespaced,
	)

	testhelper.NewTestSuite().
		With(testhelper.NewGetTestConfig(commonTestConfig)).
		With(testhelper.NewExistsTestConfig(commonTestConfig)).
		With(testhelper.NewCreateTestConfig(commonTestConfig)).
		With(testhelper.NewDeleterTestConfig(commonTestConfig)).
		With(testhelper.NewWithOptionsTestConfig(commonTestConfig)).
		Run(t)
}

//nolint:staticcheck // Verify that deprecated firmware fields reach the API.
func TestHardwareProfileSpecModifiers(t *testing.T) {
	t.Parallel()

	testClient := clients.GetTestClients(clients.TestClientParams{})
	builder := NewHardwareProfileBuilder(testClient, "test-profile", "oran-o2ims")

	serialized, err := json.Marshal(builder.Definition.Spec)
	require.NoError(t, err)
	assert.Contains(t, string(serialized), `"bios":{}`)

	attributes := map[string]intstr.IntOrString{"ProcVirtualization": intstr.FromString("Enabled"), "QuietBoot": intstr.FromInt(1)}
	images := []string{"test-bios", "test-bios"}
	bios := hardwaremanagementv1alpha1.Firmware{Version: "1.0", URL: "https://example.com/bios.bin"}
	bmc := hardwaremanagementv1alpha1.Firmware{Version: "2.0", URL: "https://example.com/bmc.bin"}
	nic := []hardwaremanagementv1alpha1.Nic{{Version: "3.0", URL: "https://example.com/nic.bin"}}

	_, err = builder.WithBiosAttributes(attributes).WithFirmwareImages(images).
		WithBiosFirmware(bios).WithBmcFirmware(bmc).WithNicFirmware(nic).Create()
	require.NoError(t, err)

	profile, err := builder.Get()
	require.NoError(t, err)
	assert.Equal(t, hardwaremanagementv1alpha1.HardwareProfileSpec{
		Bios:           hardwaremanagementv1alpha1.Bios{Attributes: attributes},
		FirmwareImages: images,
		BiosFirmware:   bios,
		BmcFirmware:    bmc,
		NicFirmware:    nic,
	}, profile.Spec)
}
