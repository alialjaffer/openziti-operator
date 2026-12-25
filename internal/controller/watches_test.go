// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/go-logr/logr/funcr"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/log"

	zitiv1 "github.com/aliAljaffer/openziti-operator/api/v1alpha1"
)

func TestListRequests(t *testing.T) {
	s := runtime.NewScheme()
	_ = zitiv1.AddToScheme(s)
	app := func(ns, name, ref string) *zitiv1.ZitiApp {
		return &zitiv1.ZitiApp{Namespace: ns, Name: name, Spec: zitiv1.ZitiAppSpec{ConnectionRef: ref}}
	}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(app("a", "x", ""), app("a", "y", "other"), app("b", "z", "")).Build()
	newList := func() client.ObjectList { return &zitiv1.ZitiAppList{} }

	byConn := listRequests(context.Background(), c, newList, func(o *zitiv1.ZitiApp) bool {
		return refersTo(o.Spec.ConnectionRef, "default")
	})
	if len(byConn) != 2 {
		t.Fatalf("connection match: got %v", byConn)
	}
	byNS := listRequests(context.Background(), c, newList, func(*zitiv1.ZitiApp) bool { return true }, client.InNamespace("a"))
	if len(byNS) != 2 {
		t.Fatalf("namespace match: got %v", byNS)
	}
}

func TestListRequestsLogsListFailure(t *testing.T) {
	s := runtime.NewScheme()
	_ = zitiv1.AddToScheme(s)
	c := fake.NewClientBuilder().WithScheme(s).WithInterceptorFuncs(interceptor.Funcs{
		List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error {
			return errors.New("list denied")
		},
	}).Build()
	ctx, logged := captureLog()

	got := listRequests(ctx, c, func() client.ObjectList { return &zitiv1.ZitiAppList{} }, func(*zitiv1.ZitiApp) bool { return true })
	if len(got) != 0 {
		t.Fatalf("requests on list failure: got %v", got)
	}
	if !strings.Contains(logged.String(), "list denied") {
		t.Fatalf("list failure not logged: %q", logged.String())
	}
}

func captureLog() (context.Context, *strings.Builder) {
	var logged strings.Builder
	l := funcr.New(func(_, args string) { logged.WriteString(args) }, funcr.Options{})
	return log.IntoContext(context.Background(), l), &logged
}
