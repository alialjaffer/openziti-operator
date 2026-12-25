// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
	"errors"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	zitiv1 "github.com/aliAljaffer/openziti-operator/api/v1alpha1"
)

func TestStatusCollectorLogsListFailure(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := zitiv1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	reader := fake.NewClientBuilder().WithScheme(scheme).WithInterceptorFuncs(interceptor.Funcs{
		List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error {
			return errors.New("list denied")
		},
	}).Build()
	ctx, logged := captureLog()
	count := map[[3]string]float64{}
	var apps zitiv1.ZitiAppList
	collectConditions(ctx, reader, count, "ZitiApp", &apps,
		func(o *zitiv1.ZitiApp) []metav1.Condition { return o.Status.Conditions }, nil)

	if len(count) != 0 {
		t.Fatalf("series from a failed list: %v", count)
	}
	if !strings.Contains(logged.String(), "list denied") || !strings.Contains(logged.String(), "ZitiApp") {
		t.Fatalf("list failure not logged: %q", logged.String())
	}
}
