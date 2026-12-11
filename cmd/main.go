/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	_ "k8s.io/client-go/plugin/pkg/client/auth"

	"github.com/3scale-sre/basereconciler/reconciler"
	controllers "github.com/3scale-sre/prometheus-exporter-operator/internal/controller"
	operatorscheme "github.com/3scale-sre/prometheus-exporter-operator/internal/pkg/scheme"
	"github.com/3scale-sre/prometheus-exporter-operator/internal/pkg/version"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
)

const (
	// watchNamespaceEnvVar specifies the Namespace to watch. An empty value means
	// the operator is running with cluster scope.
	watchNamespaceEnvVar = "WATCH_NAMESPACE"

	// leaderElectionID is the lease name. It is the value the Ansible operator
	// used, so an upgrade takes over the existing lease instead of racing it.
	leaderElectionID = "prometheus-exporter-operator"
)

var setupLog = ctrl.Log.WithName("setup")

func main() {
	var metricsAddr, probeAddr string

	var enableLeaderElection bool

	flag.StringVar(&metricsAddr, "metrics-bind-address", ":8080", "The address the metric endpoint binds to.")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":6789", "The address the probe endpoint binds to.")
	flag.BoolVar(&enableLeaderElection, "leader-elect", true,
		"Enable leader election for controller manager. "+
			"Enabling this will ensure there is only one active controller manager.")
	opts := zap.Options{Development: false}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	printVersion()

	watchNamespace := getWatchNamespace()

	options := ctrl.Options{
		Scheme:                 operatorscheme.BuildAndRegister(),
		Metrics:                metricsserver.Options{BindAddress: metricsAddr},
		HealthProbeBindAddress: probeAddr,
		LeaderElection:         enableLeaderElection,
		LeaderElectionID:       leaderElectionID,
		// The Ansible operator (controller-runtime v0.12, via operator-sdk 1.24)
		// holds the "configmapsleases" multilock: it owns the Lease *and* a
		// ConfigMap of the same name in this namespace, and renews both. That
		// multilock has been deployed in every cluster for a long time, which is
		// the documented precondition for a client that only uses the Lease, so
		// this build takes over the same Lease and mutual exclusion is unchanged.
		// Stated explicitly so a future controller-runtime bump cannot silently
		// change the lock type under a running cluster.
		LeaderElectionResourceLock: "leases",
	}

	switch {
	case strings.Contains(watchNamespace, ","):
		setupLog.Info(fmt.Sprintf("manager in MultiNamespaced mode will be watching namespaces %q", watchNamespace))
		options.Cache = cache.Options{DefaultNamespaces: map[string]cache.Config{}}
		for _, ns := range strings.Split(watchNamespace, ",") {
			options.Cache.DefaultNamespaces[ns] = cache.Config{}
		}
	case watchNamespace != "":
		setupLog.Info(fmt.Sprintf("manager in Namespaced mode will be watching namespace %q", watchNamespace))
		options.Cache = cache.Options{DefaultNamespaces: map[string]cache.Config{watchNamespace: {}}}
	default:
		setupLog.Info("manager in Cluster scope mode will be watching all namespaces")
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), options)
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		os.Exit(1)
	}

	if err = (&controllers.PrometheusExporterReconciler{
		Reconciler: reconciler.NewFromManager(mgr).
			WithLogger(ctrl.Log.WithName("controllers").WithName("PrometheusExporter")),
		RESTMapper: mgr.GetRESTMapper(),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "PrometheusExporter")
		os.Exit(1)
	}

	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up health check")
		os.Exit(1)
	}

	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up ready check")
		os.Exit(1)
	}

	setupLog.Info("starting manager")

	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}
}

// getWatchNamespace returns the Namespace the operator should be watching for changes
func getWatchNamespace() string {
	ns, found := os.LookupEnv(watchNamespaceEnvVar)
	if !found {
		setupLog.Info(watchNamespaceEnvVar + " is not set, watching all namespaces")
		return ""
	}
	return ns
}

func printVersion() {
	setupLog.Info("Prometheus Exporter Operator " + version.String())
}
