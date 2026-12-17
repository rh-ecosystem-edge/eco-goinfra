package oran

import (
	"context"
	"errors"
	"testing"

	hardwaremanagementv1alpha1 "github.com/openshift-kni/oran-o2ims/api/hardwaremanagement/v1alpha1"
	"github.com/rh-ecosystem-edge/eco-goinfra/pkg/clients"
	"github.com/rh-ecosystem-edge/eco-goinfra/pkg/internal/common/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	runtimeclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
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

func TestFirmwareCatalogGetImageStatus(t *testing.T) {
	t.Parallel()

	status := hardwaremanagementv1alpha1.ImageValidationStatus{Name: "test-image", Valid: true, Reason: "Valid"}
	catalog := &hardwaremanagementv1alpha1.FirmwareCatalog{
		ObjectMeta: metav1.ObjectMeta{
			Name:      hardwaremanagementv1alpha1.FirmwareCatalogName,
			Namespace: testFirmwareCatalogNamespace,
		},
		Status: hardwaremanagementv1alpha1.FirmwareCatalogStatus{
			ImageStatuses: []hardwaremanagementv1alpha1.ImageValidationStatus{status},
		},
	}
	testClient := clients.GetTestClients(clients.TestClientParams{
		K8sMockObjects:  []runtime.Object{catalog},
		SchemeAttachers: []clients.SchemeAttacher{hardwaremanagementv1alpha1.AddToScheme},
	})

	builder, err := PullFirmwareCatalog(testClient, catalog.Name, catalog.Namespace)
	require.NoError(t, err)

	observed, found := builder.GetImageStatus(status.Name)
	require.True(t, found)
	assert.Equal(t, status, observed)

	_, found = builder.GetImageStatus("missing")
	assert.False(t, found)
}

func TestFirmwareCatalogUpdateReturnsAPIError(t *testing.T) {
	t.Parallel()

	apiError := errors.New(`firmware catalog entries are immutable: "test-image": url is immutable`)
	testClient := clients.GetTestClients(clients.TestClientParams{
		InterceptorFuncs: interceptor.Funcs{
			Update: func(context.Context, runtimeclient.WithWatch, runtimeclient.Object, ...runtimeclient.UpdateOption) error {
				return apiError
			},
		},
	})
	builder := NewFirmwareCatalogBuilder(testClient, hardwaremanagementv1alpha1.FirmwareCatalogName, testFirmwareCatalogNamespace)

	_, err := builder.Update()
	require.Equal(t, apiError, err)
}

func TestFirmwareCatalogUpdatePreservesResourceVersion(t *testing.T) {
	t.Parallel()

	testClient := clients.GetTestClients(clients.TestClientParams{})
	builder := NewFirmwareCatalogBuilder(testClient, hardwaremanagementv1alpha1.FirmwareCatalogName, testFirmwareCatalogNamespace)
	_, err := builder.Create()
	require.NoError(t, err)

	staleBuilder, err := PullFirmwareCatalog(testClient, builder.Definition.Name, builder.Definition.Namespace)
	require.NoError(t, err)

	image := hardwaremanagementv1alpha1.FirmwareImage{Name: "test-image"}
	_, err = builder.WithImage(image).Update()
	require.NoError(t, err)

	_, err = staleBuilder.WithImage(hardwaremanagementv1alpha1.FirmwareImage{Name: "stale-image"}).Update()
	require.True(t, k8serrors.IsConflict(err), "expected resource version conflict, got %v", err)

	current, err := builder.Get()
	require.NoError(t, err)
	assert.Equal(t, []hardwaremanagementv1alpha1.FirmwareImage{image}, current.Spec.Images)
}
