# VERSION is the development-only identity used by local builds and generation.
# The shared publisher supplies an explicit reserved VERSION for every release;
# this default is never a release counter and must not be bumped on main.
VERSION ?= 0.10.1-alpha.1

# CHANNELS define the bundle channels used in the bundle.
# Add a new line here if you would like to change its default config. (E.g CHANNELS = "candidate,fast,stable")
# To re-generate a bundle for another specific channels without changing the standard setup, you can:
# - use the CHANNELS as arg of the bundle target (e.g make bundle CHANNELS=candidate,fast,stable)
# - use environment variables to overwrite this value (e.g export CHANNELS="candidate,fast,stable")
ifneq ($(origin CHANNELS), undefined)
BUNDLE_CHANNELS := --channels=$(CHANNELS)
endif

# DEFAULT_CHANNEL defines the default channel used in the bundle.
# Add a new line here if you would like to change its default config. (E.g DEFAULT_CHANNEL = "stable")
# To re-generate a bundle for any other default channel without changing the default setup, you can:
# - use the DEFAULT_CHANNEL as arg of the bundle target (e.g make bundle DEFAULT_CHANNEL=stable)
# - use environment variables to overwrite this value (e.g export DEFAULT_CHANNEL="stable")
ifneq ($(origin DEFAULT_CHANNEL), undefined)
BUNDLE_DEFAULT_CHANNEL := --default-channel=$(DEFAULT_CHANNEL)
endif
BUNDLE_METADATA_OPTS ?= $(BUNDLE_CHANNELS) $(BUNDLE_DEFAULT_CHANNEL)

# IMAGE_TAG_BASE defines the docker.io namespace and part of the image name for remote images.
# This variable is used to construct full image tags for bundle and catalog images.
IMAGE_TAG_BASE ?= quay.io/3scale-sre/prometheus-exporter-operator

# BUNDLE_IMG defines the image:tag used for the bundle.
# You can use it as an arg. (E.g make bundle-build BUNDLE_IMG=<some-registry>/<project-name-bundle>:<tag>)
BUNDLE_IMG ?= $(IMAGE_TAG_BASE)-bundle:v$(VERSION)

# The image contailer file for the bundle
BUNDLE_CONTAINER_FILE = "bundle.Dockerfile"

# BUNDLE_GEN_FLAGS are the flags passed to the operator-sdk generate bundle command
BUNDLE_GEN_FLAGS ?= -q --overwrite --version $(VERSION) $(BUNDLE_METADATA_OPTS)

# USE_IMAGE_DIGESTS defines if images are resolved via tags or digests
# You can enable this value if you would like to use SHA Based Digests
# To enable set flag to true
USE_IMAGE_DIGESTS ?= false
ifeq ($(USE_IMAGE_DIGESTS), true)
	BUNDLE_GEN_FLAGS += --use-image-digests
endif

# Image URL to use all building/pushing image targets
IMG ?= $(IMAGE_TAG_BASE):v$(VERSION)

# Container runtime
CONTAINER_RUNTIME ?= docker
CONTAINER_CTX = .
CONTAINER_FILE = "Dockerfile"

# Platforms built by the multi-platform container targets
PLATFORMS ?= linux/arm64,linux/amd64

OS := $(shell uname -s | tr '[:upper:]' '[:lower:]')
ARCH := $(shell uname -m | sed 's/x86_64/amd64/' | sed 's/aarch64/arm64/')

# Setting SHELL to bash allows bash commands to be executed by recipes.
SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

.PHONY: all
all: build

##@ General

# The help target prints out all targets with their descriptions organized
# beneath their categories. The categories are represented by '##@' and the
# target descriptions by '##'. The awk commands is responsible for reading the
# entire set of makefiles included in this invocation, looking for lines of the
# file as xyz: ## something, and pretty-format the target description.
.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

.PHONY: fmt
fmt: ## Run go fmt against code.
	go fmt ./...

.PHONY: vet
vet: ## Run go vet against code.
	go vet ./...

.PHONY: lint
lint: golangci-lint ## Run golangci-lint linter.
	$(GOLANGCI_LINT) run

.PHONY: test
test: manifests generate fmt vet ## Run the unit and parity tests.
	go test ./... -race -coverprofile coverprofile.out

.PHONY: manifests
manifests: controller-gen ## Generate WebhookConfiguration, ClusterRole and CustomResourceDefinition objects.
	$(CONTROLLER_GEN) rbac:roleName=manager-role paths="./internal/controller/..." output:rbac:artifacts:config=config/rbac
	$(CONTROLLER_GEN) crd paths="./api/..." output:crd:artifacts:config=config/crd/bases

.PHONY: generate
generate: controller-gen ## Generate code containing DeepCopy, DeepCopyInto, and DeepCopyObject method implementations.
	$(CONTROLLER_GEN) object:headerFile="hack/boilerplate.go.txt" paths="./..."

.PHONY: update-generated
update-generated: ## Regenerate all tracked, source-derived outputs.
	$(MAKE) generate manifests
	$(MAKE) fmt

.PHONY: verify-generated
verify-generated: update-generated ## Fail if tracked files differ from HEAD or non-ignored new files remain.
	@if ! git diff --exit-code HEAD -- || ! git diff --cached --exit-code HEAD -- || [ -n "$$(git ls-files --others --exclude-standard)" ]; then \
		echo "Generated source is out of date. Run make update-generated and commit the results."; \
		git status --short; \
		exit 1; \
	fi

##@ Build

.PHONY: build
build: generate fmt vet ## Build manager binary.
	go build -o bin/manager cmd/main.go

.PHONY: run
run: manifests generate fmt vet ## Run a controller from your host.
	go run ./cmd/main.go

# MULTI-PLATFORM BUILD/PUSH
#
# The release runner's Docker Engine uses the classic image store, which cannot hold a
# multi-platform image at all: `docker buildx build --platform a,b` fails there with
# "Multi-platform build is not supported for the docker driver". The operator release lane
# authenticates with podman (redhat-actions/podman-login) as well, so the multi-platform
# targets build and push podman manifests - the same mechanism the marin3r and
# saas-operator makefiles use. Single-platform targets keep CONTAINER_RUNTIME.
CONTAINER_TOOL ?= podman

# container-build-multiplatform builds one multi-platform manifest.
# $1 - image tag, $2 - container tool (docker/podman), $3 - dockerfile path,
# $4 - build context path, $5 - platforms
define container-build-multiplatform
@{\
set -e; \
echo "Building $1 for $5 using $2"; \
if [ "$2" = "docker" ]; then \
	docker buildx build --platform $5 -f $3 --tag $1 $4; \
elif [ "$2" = "podman" ]; then \
	podman build --platform $5 -f $3 --manifest $1 $4; \
else \
	echo "unknown container tool $2"; exit -1; \
fi \
}
endef

# container-push-multiplatform pushes the manifest built above.
# $1 - image tag, $2 - container tool
define container-push-multiplatform
@{\
set -e; \
echo "Pushing $1 using $2"; \
if [ "$2" = "docker" ]; then \
	docker push $1; \
elif [ "$2" = "podman" ]; then \
	podman manifest push --all $1; \
else \
	echo "unknown container tool $2"; exit -1; \
fi \
}
endef

.PHONY: container-build
container-build: ## Build the manager container image for the local platform.
	${CONTAINER_RUNTIME} buildx build --load \
		--tag $(IMG) --file $(CONTAINER_FILE) $(CONTAINER_CTX)

.PHONY: container-buildx
container-buildx: ## Build the manager image for every platform as one local manifest.
	$(call container-build-multiplatform,$(IMG),$(CONTAINER_TOOL),$(CONTAINER_FILE),$(CONTAINER_CTX),$(PLATFORMS))

.PHONY: container-push
container-push: ## Build and push the manager image for all platforms.
	$(MAKE) container-buildx
	$(MAKE) container-pushx

.PHONY: container-pushx
container-pushx: ## Push the manifest built by container-buildx.
	$(call container-push-multiplatform,$(IMG),$(CONTAINER_TOOL))

.PHONY: container-image
container-image: ## Outputs the container image name and tag.
	@echo $(IMG)

##@ Deployment

.PHONY: install
install: manifests kustomize ## Install CRDs into the K8s cluster specified in ~/.kube/config.
	$(KUSTOMIZE) build config/crd | kubectl apply -f -

.PHONY: uninstall
uninstall: kustomize ## Uninstall CRDs from the K8s cluster specified in ~/.kube/config.
	$(KUSTOMIZE) build config/crd | kubectl delete -f -

.PHONY: deploy
deploy: kustomize ## Deploy controller to the K8s cluster specified in ~/.kube/config.
	cd config/manager && $(KUSTOMIZE) edit set image controller=${IMG}
	$(KUSTOMIZE) build config/default | kubectl apply -f -

.PHONY: undeploy
undeploy: kustomize ## Undeploy controller from the K8s cluster specified in ~/.kube/config.
	$(KUSTOMIZE) build config/default | kubectl delete -f -

##@ Bundle

.PHONY: bundle
bundle: manifests generate kustomize operator-sdk ## Generate bundle manifests and metadata, then validate generated files.
	$(OPERATOR_SDK) generate kustomize manifests -q
	cd config/manager && $(KUSTOMIZE) edit set image controller=$(IMG)
	$(KUSTOMIZE) build config/manifests | $(OPERATOR_SDK) generate bundle $(BUNDLE_GEN_FLAGS)
	$(OPERATOR_SDK) bundle validate ./bundle

.PHONY: bundle-build
bundle-build: ## Build the bundle image (single platform; it only carries manifests).
	${CONTAINER_RUNTIME} build --tag $(BUNDLE_IMG) --file $(BUNDLE_CONTAINER_FILE) $(CONTAINER_CTX)

.PHONY: bundle-push
bundle-push: ## Push the bundle image.
	${CONTAINER_RUNTIME} push $(BUNDLE_IMG)

.PHONY: bundle-validate
bundle-validate: operator-sdk ## Validate the bundle (it must already exist in the registry).
	$(OPERATOR_SDK) bundle validate ./bundle

bundle-image: ## Outputs the bundle image name.
	@echo $(BUNDLE_IMG)

##@ Catalog

# A comma-separated list of bundle images (e.g. make catalog-build BUNDLE_IMGS=example.com/operator-bundle:v0.1.0).
# These images MUST exist in a registry and be pull-able.
BUNDLE_IMGS ?= $(BUNDLE_IMG)

# The image tag given to the resulting catalog image (e.g. make catalog-build CATALOG_IMG=example.com/operator-catalog:v0.2.0).
CATALOG_IMG ?= $(IMAGE_TAG_BASE)-catalog:v$(VERSION)

# The image container file for the catalog. It lives in the source tree, while
# the file based catalog it serves is restored from the "catalog" branch.
CATALOG_CONTAINER_FILE := "catalog.Dockerfile"

# The image docker context for the catalog
CATALOG_CONTAINER_CTX := "catalog/"

# Default catalog base image to append bundles to
CATALOG_BASE_IMG ?= $(IMAGE_TAG_BASE)-catalog:latest

# Default catalog channel file
CATALOG_CHANNEL_FILE ?= catalog/prometheus-exporter-operator/stable-channel.yaml

# Catalog CSVs path
CATALOG_OBJECTS_PATH := catalog/prometheus-exporter-operator/objects/prometheus-exporter-operator.v$(VERSION).clusterserviceversion.yaml

.PHONY: catalog
catalog: catalog-add-bundle catalog-validate ## Update and validate the catalog with the current bundle.

$(CATALOG_OBJECTS_PATH): opm # Render the current clusterserviceversion yaml from the bundle container into the catalog.
	$(OPM) render $(BUNDLE_IMGS) -oyaml > $(CATALOG_OBJECTS_PATH)

.PHONY: catalog-add-entry
catalog-add-entry: yq # Adds a catalog entry if missing
	@if ! grep -Eq 'name: prometheus-exporter-operator\.v$(VERSION)$$' $(CATALOG_CHANNEL_FILE); then \
		prev=$$($(YQ) '.entries[-1].name' $(CATALOG_CHANNEL_FILE)); \
		prev_version=$${prev#prometheus-exporter-operator.v}; \
		NAME="prometheus-exporter-operator.v$(VERSION)" PREV="$$prev" \
			$(YQ) -i '.entries += [{"name": strenv(NAME), "replaces": strenv(PREV)}]' $(CATALOG_CHANNEL_FILE); \
		if ! echo '$(VERSION)' | grep -q alpha; then \
			RANGE=">=$$prev_version <$(VERSION)" \
				$(YQ) -i '.entries[-1].skipRange = strenv(RANGE)' $(CATALOG_CHANNEL_FILE); \
		fi; \
	fi

.PHONY: catalog-add-bundle-to-alpha
catalog-add-bundle-to-alpha: override CATALOG_CHANNEL_FILE=catalog/prometheus-exporter-operator/alpha-channel.yaml
catalog-add-bundle-to-alpha: $(CATALOG_OBJECTS_PATH) catalog-add-entry # Adds the alpha bundle to a file based catalog

.PHONY: catalog-add-bundle-to-stable
catalog-add-bundle-to-stable: $(CATALOG_OBJECTS_PATH) catalog-add-bundle-to-alpha # Adds a bundle to a file based catalog
	$(MAKE) catalog-add-entry

.PHONY: catalog-add-bundle
catalog-add-bundle: $(CATALOG_OBJECTS_PATH) # Adds a bundle to a file based catalog
	if echo $(VERSION) | grep -q 'alpha'; \
		then $(MAKE) catalog-add-bundle-to-alpha; \
		else $(MAKE) catalog-add-bundle-to-stable; \
	fi

.PHONY: catalog-validate
catalog-validate: opm ## Validate the file based catalog.
	$(OPM) validate catalog/prometheus-exporter-operator

.PHONY: catalog-build
catalog-build: opm catalog-validate ## Build the catalog image for all platforms.
	$(MAKE) container-buildx \
		IMG=$(CATALOG_IMG) CONTAINER_FILE=$(CATALOG_CONTAINER_FILE) CONTAINER_CTX=$(CATALOG_CONTAINER_CTX)

.PHONY: catalog-push
catalog-push: opm catalog-validate ## Push the catalog image built by catalog-build.
	$(MAKE) container-pushx IMG=$(CATALOG_IMG)

catalog-image: ## Outputs the catalog image name.
	@$(MAKE) -s container-image IMG=$(CATALOG_IMG)

##@ Release

# The shared publisher in 3scale-sre/release-workflows is the only writer of
# versions, immutable artifacts and the catalog: it reserves a version, then
# drives the release-* targets below in order. Do not bump VERSION by hand.

CHANNEL ?= alpha

bump-release: ## Write the release name to the version package and to the Makefile
	sed -i 's/^VERSION ?= .*/VERSION ?= $(VERSION)/' Makefile
	sed -i 's/version string = "v\(.*\)"/version string = "v$(VERSION)"/g' internal/pkg/version/version.go

.PHONY: prepare-alpha-release
prepare-alpha-release: bump-release generate fmt vet manifests bundle ## Generates bundle manifests for alpha channel release
	$(MAKE) bundle CHANNELS=alpha DEFAULT_CHANNEL=alpha

.PHONY: prepare-stable-release
prepare-stable-release: bump-release generate fmt vet manifests bundle ## Generates bundle manifests for stable channel release
	$(MAKE) bundle CHANNELS=alpha,stable DEFAULT_CHANNEL=stable

.PHONY: release-prepare
release-prepare: ## Prepare and verify the explicitly reserved release version.
	$(MAKE) verify-generated
	$(MAKE) prepare-$(CHANNEL)-release
	@grep -Fxq 'VERSION ?= $(VERSION)' Makefile
	@grep -Fq 'version string = "v$(VERSION)"' internal/pkg/version/version.go

.PHONY: release-check
release-check: ## Run the checks before any release artifact is exposed.
	$(MAKE) test
	$(MAKE) test-e2e

.PHONY: release-operator-build release-operator-push
release-operator-build: container-buildx
release-operator-push: container-pushx

.PHONY: release-bundle
release-bundle: ## Regenerate the bundle with the supplied immutable operator IMG.
	@if [ "$(CHANNEL)" = stable ]; then \
		$(MAKE) bundle CHANNELS=alpha,stable DEFAULT_CHANNEL=stable; \
	else \
		$(MAKE) bundle CHANNELS=alpha DEFAULT_CHANNEL=alpha; \
	fi

.PHONY: release-bundle-build release-bundle-push release-bundle-validate
release-bundle-build: bundle-build
release-bundle-push: bundle-push
release-bundle-validate: bundle-validate

.PHONY: release-catalog
release-catalog: ## Append the supplied immutable BUNDLE_IMGS to the restored catalog.
	$(MAKE) catalog-add-bundle-to-$(CHANNEL)
	$(MAKE) catalog-validate

.PHONY: release-catalog-build release-catalog-push
release-catalog-build: catalog-build
release-catalog-push: catalog-push

##@ Testing

.PHONY: test-e2e
test-e2e: export KUBECONFIG = ${PWD}/kubeconfig
test-e2e: kind-create kustomize kind-deploy kuttl ## Run kuttl e2e tests in the k8s kind cluster.
	$(KUTTL) test

kind-create: export KUBECONFIG = ${PWD}/kubeconfig
kind-create: kind ## Creates a k8s kind cluster (idempotent).
	@$(KIND) get clusters 2>/dev/null | grep -qx kind || $(KIND) create cluster --wait 5m

kind-delete: $(KIND) ## Deletes the k8s kind cluster.
	-$(KIND) delete cluster

kind-deploy: export KUBECONFIG = ${PWD}/kubeconfig
kind-deploy: kustomize kind ## Deploys the operator in the k8s kind cluster.
	${CONTAINER_RUNTIME} build --tag $(IMG) \
		--file $(CONTAINER_FILE) $(CONTAINER_CTX)
	$(KIND) load docker-image $(IMG)
	cd config/manager && $(KUSTOMIZE) edit set image controller=${IMG}
	$(KUSTOMIZE) build config/testing | kubectl apply -f -

##@ Dependencies

LOCALBIN ?= $(shell pwd)/bin
$(LOCALBIN):
	mkdir -p $(LOCALBIN)

CONTROLLER_GEN ?= $(LOCALBIN)/controller-gen
KUSTOMIZE ?= $(LOCALBIN)/kustomize
GOLANGCI_LINT ?= $(LOCALBIN)/golangci-lint
KUTTL ?= $(LOCALBIN)/kubectl-kuttl
KIND ?= $(LOCALBIN)/kind
OPM ?= $(LOCALBIN)/opm
YQ ?= $(LOCALBIN)/yq

CONTROLLER_TOOLS_VERSION ?= v0.18.0
KUSTOMIZE_VERSION ?= v5.6.0
GOLANGCI_LINT_VERSION ?= v2.5.0
KUTTL_VERSION ?= v0.29.0
KIND_VERSION ?= v0.27.0
OPM_VERSION ?= v1.23.0
YQ_VERSION ?= v4.45.2

.PHONY: controller-gen
controller-gen: ## Download controller-gen locally if necessary.
	@test -f $(CONTROLLER_GEN) || $(call go-install-tool,$(CONTROLLER_GEN),sigs.k8s.io/controller-tools/cmd/controller-gen,$(CONTROLLER_TOOLS_VERSION))

.PHONY: kustomize
kustomize: ## Download kustomize locally if necessary.
	@test -f $(KUSTOMIZE) || $(call go-install-tool,$(KUSTOMIZE),sigs.k8s.io/kustomize/kustomize/v5,$(KUSTOMIZE_VERSION))

.PHONY: golangci-lint
golangci-lint: ## Download golangci-lint locally if necessary.
	@test -f $(GOLANGCI_LINT) || $(call go-install-tool,$(GOLANGCI_LINT),github.com/golangci/golangci-lint/v2/cmd/golangci-lint,$(GOLANGCI_LINT_VERSION))

.PHONY: kuttl
kuttl: ## Download kubectl-kuttl locally if necessary.
	@test -f $(KUTTL) || $(call go-install-tool,$(KUTTL),github.com/kudobuilder/kuttl/cmd/kubectl-kuttl,$(KUTTL_VERSION))

.PHONY: kind
kind: ## Download kind locally if necessary.
	@test -f $(KIND) || $(call go-install-tool,$(KIND),sigs.k8s.io/kind,$(KIND_VERSION))

.PHONY: yq
yq: ## Download yq locally if necessary.
	@test -f $(YQ) || $(call go-install-tool,$(YQ),github.com/mikefarah/yq/v4,$(YQ_VERSION))

.PHONY: opm
opm: ## Download opm locally if necessary.
	@test -f $(OPM) || {\
		mkdir -p $(LOCALBIN);\
		curl -sSLo $(OPM) https://github.com/operator-framework/operator-registry/releases/download/$(OPM_VERSION)/$(OS)-$(ARCH)-opm;\
		chmod +x $(OPM);\
	}

.PHONY: operator-sdk
OPERATOR_SDK_RELEASE = v1.39.0
OPERATOR_SDK = $(LOCALBIN)/operator-sdk-$(OPERATOR_SDK_RELEASE)
operator-sdk: ## Download operator-sdk locally if necessary.
	@test -f $(OPERATOR_SDK) || {\
		mkdir -p $(LOCALBIN);\
		curl -sSLo $(OPERATOR_SDK) https://github.com/operator-framework/operator-sdk/releases/download/$(OPERATOR_SDK_RELEASE)/operator-sdk_$(OS)_$(ARCH);\
		chmod +x $(OPERATOR_SDK);\
		ln -sf $(OPERATOR_SDK) $(LOCALBIN)/operator-sdk;\
	}

# go-install-tool will 'go install' any package with custom target and name of binary
# $1 - target path with name of binary
# $2 - package url which can be installed
# $3 - specific version of package
define go-install-tool
set -e; \
mkdir -p $(LOCALBIN); \
package=$(2)@$(3); \
echo "Downloading $${package}"; \
rm -f $(1); \
GOBIN=$(LOCALBIN) go install $${package};
endef
