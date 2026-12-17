package oran

import (
	"testing"
	"time"

	hardwaremanagementv1alpha1 "github.com/openshift-kni/oran-o2ims/api/hardwaremanagement/v1alpha1"
	"github.com/rh-ecosystem-edge/eco-goinfra/pkg/clients"
	"github.com/rh-ecosystem-edge/eco-goinfra/pkg/internal/common/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

const testFirmwareCatalogNamespace = "oran-o2ims"

var firmwareCatalogGVK = hardwaremanagementv1alpha1.GroupVersion.WithKind("FirmwareCatalog")

func TestNewFirmwareCatalogBuilder(t *testing.T) {
	t.Parallel()

	testhelper.NewNamespacedBuilderTestConfig(
		NewFirmwareCatalogBuilder, hardwaremanagementv1alpha1.AddToScheme, firmwareCatalogGVK,
	).ExecuteTests(t)
}

func TestPullFirmwareCatalog(t *testing.T) {
	t.Parallel()

	testhelper.NewNamespacedPullTestConfig(
		PullFirmwareCatalog, hardwaremanagementv1alpha1.AddToScheme, firmwareCatalogGVK,
	).ExecuteTests(t)
}

func TestListFirmwareCatalogs(t *testing.T) {
	t.Parallel()

	testhelper.NewListTestConfig(
		ListFirmwareCatalogs, hardwaremanagementv1alpha1.AddToScheme, firmwareCatalogGVK,
	).ExecuteTests(t)
}

func TestFirmwareCatalogMethods(t *testing.T) {
	t.Parallel()

	commonTestConfig := testhelper.NewCommonTestConfig[hardwaremanagementv1alpha1.FirmwareCatalog, FirmwareCatalogBuilder](
		hardwaremanagementv1alpha1.AddToScheme, firmwareCatalogGVK, testhelper.ResourceScopeNamespaced,
	)

	testhelper.NewTestSuite().
		With(testhelper.NewGetTestConfig(commonTestConfig)).
		With(testhelper.NewExistsTestConfig(commonTestConfig)).
		With(testhelper.NewCreateTestConfig(commonTestConfig)).
		With(testhelper.NewDeleterTestConfig(commonTestConfig)).
		With(testhelper.NewUpdateTestConfig(commonTestConfig)).
		With(testhelper.NewWithOptionsTestConfig(commonTestConfig)).
		Run(t)
}

func TestFirmwareCatalogImageModifiers(t *testing.T) {
	t.Parallel()

	testClient := clients.GetTestClients(clients.TestClientParams{})
	builder := NewFirmwareCatalogBuilder(testClient, hardwaremanagementv1alpha1.FirmwareCatalogName, testFirmwareCatalogNamespace)
	bios := hardwaremanagementv1alpha1.FirmwareImage{
		Name:        "test-bios",
		Component:   hardwaremanagementv1alpha1.ComponentBIOS,
		URL:         "https://example.com/bios.bin",
		Version:     "1.0",
		Vendor:      "test-vendor",
		Description: "initial description",
	}
	bmc := hardwaremanagementv1alpha1.FirmwareImage{Name: "test-bmc", Component: hardwaremanagementv1alpha1.ComponentBMC}

	builder.WithImages(bios).WithImage(bmc).WithImageDescription(bios.Name, "updated description")
	require.NoError(t, builder.GetError())

	image, found := builder.GetImage(bios.Name)
	require.True(t, found)

	bios.Description = "updated description"
	assert.Equal(t, bios, image)
	assert.Equal(t, []hardwaremanagementv1alpha1.FirmwareImage{bios, bmc}, builder.Definition.Spec.Images)

	builder.WithoutImage(bios.Name)
	require.NoError(t, builder.GetError())
	assert.Equal(t, []hardwaremanagementv1alpha1.FirmwareImage{bmc}, builder.Definition.Spec.Images)

	_, found = builder.GetImage(bios.Name)
	assert.False(t, found)

	builder.WithImages()
	assert.Empty(t, builder.Definition.Spec.Images)
}

func TestFirmwareCatalogMissingImage(t *testing.T) {
	t.Parallel()

	testClient := clients.GetTestClients(clients.TestClientParams{})
	builder := NewFirmwareCatalogBuilder(testClient, hardwaremanagementv1alpha1.FirmwareCatalogName, testFirmwareCatalogNamespace)
	image := hardwaremanagementv1alpha1.FirmwareImage{Name: "test-image"}

	builder.WithImage(image).WithoutImage("missing")
	require.ErrorContains(t, builder.GetError(), `image "missing" not found`)
	assert.Equal(t, []hardwaremanagementv1alpha1.FirmwareImage{image}, builder.Definition.Spec.Images)

	_, err := builder.Update()
	require.ErrorIs(t, err, builder.GetError())
}

func TestFirmwareCatalogImmutableImageModifiers(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name   string
		set    func(*FirmwareCatalogBuilder, string, string) *FirmwareCatalogBuilder
		value  string
		result hardwaremanagementv1alpha1.FirmwareImage
	}{
		{
			name:   "URL",
			set:    (*FirmwareCatalogBuilder).WithImageURL,
			value:  "https://example.com/new.bin",
			result: hardwaremanagementv1alpha1.FirmwareImage{Name: "test-image", URL: "https://example.com/new.bin"},
		},
		{
			name:   "version",
			set:    (*FirmwareCatalogBuilder).WithImageVersion,
			value:  "2.0",
			result: hardwaremanagementv1alpha1.FirmwareImage{Name: "test-image", Version: "2.0"},
		},
		{
			name:   "component",
			set:    (*FirmwareCatalogBuilder).WithImageComponent,
			value:  hardwaremanagementv1alpha1.ComponentBMC,
			result: hardwaremanagementv1alpha1.FirmwareImage{Name: "test-image", Component: hardwaremanagementv1alpha1.ComponentBMC},
		},
		{
			name:   "vendor",
			set:    (*FirmwareCatalogBuilder).WithImageVendor,
			value:  "new-vendor",
			result: hardwaremanagementv1alpha1.FirmwareImage{Name: "test-image", Vendor: "new-vendor"},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			testClient := clients.GetTestClients(clients.TestClientParams{})
			builder := NewFirmwareCatalogBuilder(testClient, hardwaremanagementv1alpha1.FirmwareCatalogName, testFirmwareCatalogNamespace)
			builder.WithImage(hardwaremanagementv1alpha1.FirmwareImage{Name: testCase.result.Name})

			testCase.set(builder, testCase.result.Name, testCase.value)
			require.NoError(t, builder.GetError())
			assert.Equal(t, []hardwaremanagementv1alpha1.FirmwareImage{testCase.result}, builder.Definition.Spec.Images)

			testCase.set(builder, "missing", testCase.value)
			require.ErrorContains(t, builder.GetError(), `image "missing" not found`)
		})
	}
}

func TestFirmwareCatalogWaitForCondition(t *testing.T) {
	t.Parallel()

	status := hardwaremanagementv1alpha1.ImageValidationStatus{Name: "test-image", Valid: true, Reason: "Valid"}
	condition := metav1.Condition{
		Type:               string(hardwaremanagementv1alpha1.Validation),
		Status:             metav1.ConditionTrue,
		Reason:             "Valid",
		Message:            "All firmware images are valid",
		ObservedGeneration: 2,
	}
	catalog := &hardwaremanagementv1alpha1.FirmwareCatalog{
		ObjectMeta: metav1.ObjectMeta{
			Name:       hardwaremanagementv1alpha1.FirmwareCatalogName,
			Namespace:  testFirmwareCatalogNamespace,
			Generation: condition.ObservedGeneration,
		},
		Status: hardwaremanagementv1alpha1.FirmwareCatalogStatus{
			ImageStatuses: []hardwaremanagementv1alpha1.ImageValidationStatus{status},
			Conditions:    []metav1.Condition{condition},
		},
	}
	testClient := clients.GetTestClients(clients.TestClientParams{
		K8sMockObjects:  []runtime.Object{catalog},
		SchemeAttachers: []clients.SchemeAttacher{hardwaremanagementv1alpha1.AddToScheme},
	})

	builder := NewFirmwareCatalogBuilder(testClient, catalog.Name, catalog.Namespace)
	expected := metav1.Condition{
		Type:               condition.Type,
		Status:             condition.Status,
		Message:            "firmware images",
		ObservedGeneration: 1,
	}

	_, err := builder.WaitForCondition(expected, 25*time.Millisecond)
	require.Error(t, err)

	expected.ObservedGeneration = catalog.Generation

	_, err = builder.WaitForCondition(expected, time.Second)
	require.NoError(t, err)

	observed, found := builder.GetImageStatus(status.Name)
	require.True(t, found)
	assert.Equal(t, status, observed)

	_, found = builder.GetImageStatus("missing")
	assert.False(t, found)
}
