/*
Copyright 2023.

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

package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// RolloutManagerSpec defines the desired state of Argo Rollouts
type RolloutManagerSpec struct {
	// NetworkPolicy controls whether the operator should create NetworkPolicy resources.
	// if empty, the default is to create network policies
	NetworkPolicy *RolloutManagerNetworkPolicySpec `json:"networkPolicy,omitempty"`
	// Env lets you specify environment for Rollouts pods
	Env []corev1.EnvVar `json:"env,omitempty"`

	// Extra Command arguments that would append to the Rollouts
	// ExtraCommandArgs will not be added, if one of these commands is already part of the Rollouts command
	// with same or different value.
	ExtraCommandArgs []string `json:"extraCommandArgs,omitempty"`

	// Image defines Argo Rollouts controller image (optional)
	Image string `json:"image,omitempty"`

	// NodePlacement defines NodeSelectors and Taints for Rollouts workloads
	NodePlacement *RolloutsNodePlacementSpec `json:"nodePlacement,omitempty"`

	// Version defines Argo Rollouts controller tag (optional)
	Version string `json:"version,omitempty"`

	// NamespaceScoped lets you specify if RolloutManager has to watch a namespace or the whole cluster
	NamespaceScoped bool `json:"namespaceScoped,omitempty"`

	// Metadata to apply to the generated resources
	AdditionalMetadata *ResourceMetadata `json:"additionalMetadata,omitempty"`

	// Resources requests/limits for Argo Rollout controller
	ControllerResources *corev1.ResourceRequirements `json:"controllerResources,omitempty"`

	// SkipNotificationSecretDeployment lets you specify if the argo notification secret should be deployed
	SkipNotificationSecretDeployment bool `json:"skipNotificationSecretDeployment,omitempty"`

	// Plugins specify the traffic and metric plugins in Argo Rollout
	Plugins Plugins `json:"plugins,omitempty"`

	// HA options for High Availability support for Rollouts.
	HA *RolloutManagerHASpec `json:"ha,omitempty"`

	// ImagePullPolicy specifies the image pull policy for the Rollouts controller.
	// Valid values are: Always, IfNotPresent, Never
	// +kubebuilder:validation:Enum=Always;IfNotPresent;Never
	// +optional
	ImagePullPolicy corev1.PullPolicy `json:"imagePullPolicy,omitempty"`

	// SystemCATrust configures additional CA certificates for the Rollouts controller.
	// On RHEL-based images (OpenShift GitOps), the bundle is mounted at
	// /etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem so HTTPS calls through a
	// TLS-intercepting proxy (webmetric providers, plugins) can verify certificates.
	// +optional
	SystemCATrust *SystemCATrustSpec `json:"systemCATrust,omitempty"`
}

// SystemCATrustSpec defines additional CA certificates trusted by the Rollouts controller.
type SystemCATrustSpec struct {
	// ConfigMapName is the name of a ConfigMap in the RolloutManager namespace that contains a CA bundle.
	// For OpenShift, create a ConfigMap labeled with config.openshift.io/inject-trusted-cabundle: "true"
	// and reference it here (the injected key is typically ca-bundle.crt).
	// +kubebuilder:validation:MinLength=1
	ConfigMapName string `json:"configMapName"`

	// ConfigMapKey is the key in the ConfigMap that holds the PEM-encoded CA bundle.
	// Defaults to "ca-bundle.crt" (OpenShift trusted CA bundle injection).
	// +optional
	ConfigMapKey string `json:"configMapKey,omitempty"`
}

// RolloutManagerNetworkPolicySpec defines whether the operator should create NetworkPolicies.
type RolloutManagerNetworkPolicySpec struct {
	// Enabled defines whether NetworkPolicy resources should be created for this instance.
	// When enabled, the operator will reconcile NetworkPolicies for components.
	// When disabled, the operator will remove any previously-created NetworkPolicies.
	// +kubebuilder:default=true
	Enabled *bool `json:"enabled,omitempty"`
}

func (a *RolloutManagerNetworkPolicySpec) IsEnabled() bool {
	return a == nil || a.Enabled == nil || *a.Enabled
}

// Plugin is used to integrate traffic management and metric plugins into the Argo Rollouts controller. For more information on these plugins, see the upstream Argo Rollouts documentation.
type Plugin struct {
	// Name of the plugin, it must match the name required by the plugin so it can find its configuration
	Name string `json:"name"`
	// Location supports http(s):// urls and file://, though file:// requires the plugin be available on the filesystem
	Location string `json:"location"`
	// SHA256 is an optional sha256 checksum of the plugin executable
	SHA256 string `json:"sha256,omitempty"`
}

type Plugins struct {
	// TrafficManagement holds a list of traffic management plugins used to control traffic routing during rollouts.
	TrafficManagement []Plugin `json:"trafficManagement,omitempty"`
	// Metric holds a list of metric plugins used to gather and report metrics during rollouts.
	Metric []Plugin `json:"metric,omitempty"`
}

// RolloutManagerHASpec specifies HA options for High Availability support for Rollouts.
type RolloutManagerHASpec struct {
	// Enabled will toggle HA support globally for RolloutManager.
	Enabled bool `json:"enabled"`
}

// ArgoRolloutsNodePlacementSpec is used to specify NodeSelector and Tolerations for Rollouts workloads
type RolloutsNodePlacementSpec struct {
	// NodeSelector is a field of PodSpec, it is a map of key value pairs used for node selection
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`
	// Tolerations allow the pods to schedule onto nodes with matching taints
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`
}

// RolloutManagerStatus defines the observed state of RolloutManager
type RolloutManagerStatus struct {
	// RolloutController is a simple, high-level summary of where the RolloutController component is in its lifecycle.
	// There are three possible RolloutController values:
	// Pending: The RolloutController component has been accepted by the Kubernetes system, but one or more of the required resources have not been created.
	// Running: All of the required Pods for the RolloutController component are in a Ready state.
	// Unknown: The state of the RolloutController component could not be obtained.
	RolloutController RolloutControllerPhase `json:"rolloutController,omitempty"`
	// Phase is a simple, high-level summary of where the RolloutManager is in its lifecycle.
	// There are three possible phase values:
	// Pending: The RolloutManager has been accepted by the Kubernetes system, but one or more of the required resources have not been created.
	// Available: All of the resources for the RolloutManager are ready.
	// Unknown: The state of the RolloutManager phase could not be obtained.
	Phase RolloutControllerPhase `json:"phase,omitempty"`

	// Conditions is an array of the RolloutManager's status conditions
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

type RolloutControllerPhase string

const (
	PhaseAvailable RolloutControllerPhase = "Available"
	PhasePending   RolloutControllerPhase = "Pending"
	PhaseUnknown   RolloutControllerPhase = "Unknown"
	PhaseFailure   RolloutControllerPhase = "Failure"
)

const (
	RolloutManagerConditionType = "Reconciled"
)

const (
	RolloutManagerReasonSuccess                             = "Success"
	RolloutManagerReasonErrorOccurred                       = "ErrorOccurred"
	RolloutManagerReasonMultipleClusterScopedRolloutManager = "MultipleClusterScopedRolloutManager"
	RolloutManagerReasonInvalidScoped                       = "InvalidRolloutManagerScope"
	RolloutManagerReasonInvalidNamespace                    = "InvalidRolloutManagerNamespace"
)

type ResourceMetadata struct {
	// Annotations to add to the resources during its creation.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
	// Labels to add to the resources during its creation.
	// +optional
	Labels map[string]string `json:"labels,omitempty"`
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// RolloutManager is the Schema for the RolloutManagers API
type RolloutManager struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   RolloutManagerSpec   `json:"spec,omitempty"`
	Status RolloutManagerStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// RolloutManagerList contains a list of RolloutManagers
type RolloutManagerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []RolloutManager `json:"items"`
}
