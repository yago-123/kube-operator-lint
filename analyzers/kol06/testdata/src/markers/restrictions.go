package markers

// Cluster API grants update and patch on specific kubeadm CRDs. Split the
// verbs here, then vary the resource names to check the scope comparison.
// +kubebuilder:rbac:groups=apiextensions.k8s.io,resources=customresourcedefinitions;customresourcedefinitions/status,resourceNames=kubeadmconfigs.bootstrap.cluster.x-k8s.io;kubeadmconfigtemplates.bootstrap.cluster.x-k8s.io,verbs=update
/* want "combine the verbs for customresourcedefinitions;customresourcedefinitions/status with the RBAC marker on line 5$" */ // +kubebuilder:rbac:groups=apiextensions.k8s.io,resources=customresourcedefinitions/status;customresourcedefinitions,resourceNames=kubeadmconfigtemplates.bootstrap.cluster.x-k8s.io;kubeadmconfigs.bootstrap.cluster.x-k8s.io,verbs=patch
// +kubebuilder:rbac:groups=apiextensions.k8s.io,resources=customresourcedefinitions;customresourcedefinitions/status,resourceNames=kubeadmconfigs.bootstrap.cluster.x-k8s.io,verbs=patch
// +kubebuilder:rbac:groups=apiextensions.k8s.io,resources=customresourcedefinitions;customresourcedefinitions/status,verbs=get

// Quotes, repeated names and field order do not change a named grant.
// +kubebuilder:rbac:groups="",resources=pods,namespace="team-a",resourceNames=one;two;one,verbs=get
/* want "combine the verbs for pods with the RBAC marker on line 11$" */ // +kubebuilder:rbac:groups="",resources=pods,resourceNames="two";"one",namespace=team-a,verbs=list
// +kubebuilder:rbac:groups="",resources=pods,resourceNames=two;three,namespace=team-a,verbs=list

// A wildcard grant can only merge with another grant on the same target set.
// +kubebuilder:rbac:groups=*,resources=*,verbs=get
// +kubebuilder:rbac:groups=apps,resources=*,verbs=list
// +kubebuilder:rbac:groups=*,resources=deployments,verbs=patch
/* want "combine the verbs for [*] with the RBAC marker on line 16$" */ // +kubebuilder:rbac:groups=*,resources=*,verbs=watch

// Malformed and unsupported markers between two valid grants do not hide the match.
// +kubebuilder:rbac:groups="",resources=pods,verbs=get
// +kubebuilder:rbac:groups="",resources=pods,verbs=
// +kubebuilder:rbac:groups="",resources=pods,verbs=list,namespace=team-a;team-b
// +kubebuilder:rbac:groups="",resources=pods,verbs="watch
// +kubebuilder:rbac:resources=pods,verbs=get
// +kubebuilder:rbac:groups=apps,verbs=get
// +kubebuilder:rbac:urls=/readyz,verbs=get
/* want "combine the verbs for pods with the RBAC marker on line 22$" */ // +kubebuilder:rbac:groups="",resources=pods,verbs=watch
