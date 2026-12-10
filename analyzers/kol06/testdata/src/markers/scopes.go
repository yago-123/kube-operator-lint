package markers

// +kubebuilder:rbac:groups="",resources=pods,verbs=get
/* want "kol06-splitrbac: combine the verbs for pods with the RBAC marker on line 3" */ // +kubebuilder:rbac:verbs=list,groups="",resources=pods
// +kubebuilder:rbac:groups="",resources=pods/status,verbs=patch
// +kubebuilder:rbac:groups=example.com,resources=pods,verbs=watch
// +kubebuilder:rbac:groups="",resources=pods;secrets,verbs=get
// +kubebuilder:rbac:groups="",resources=pods,namespace=team-a,verbs=list
// +kubebuilder:rbac:groups="",resources=pods,namespace=team-b,verbs=watch
// +kubebuilder:rbac:groups="",resources=pods,resourceNames=one,verbs=get
// +kubebuilder:rbac:groups="",resources=pods,resourceNames=two,verbs=get
// +kubebuilder:rbac:groups="",resources=pods,urls=/healthz,verbs=get
// +kubebuilder:rbac:groups="",resources=pods,futureField=one,verbs=get
// +kubebuilder:rbac:groups="",resources=pods,verbs=get,verbs=list

// +kubebuilder:rbac:groups=apps;batch,resources=jobs;deployments,resourceNames=one;two,namespace=team-a,verbs=get
/* want "combine the verbs for deployments;jobs" */ // +kubebuilder:rbac:groups=batch;apps,resources=deployments;jobs,resourceNames=two;one,namespace=team-a,verbs=watch

func helper() {
	// +kubebuilder:rbac:groups="",resources=pods,verbs=watch
}

// Rook's object store account grants, with the status grant deliberately split.
// Only the two status markers should be combined.
// +kubebuilder:rbac:groups=ceph.rook.io,resources=cephobjectstoreaccounts,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=ceph.rook.io,resources=cephobjectstoreaccounts/status,verbs=get
// +kubebuilder:rbac:groups=ceph.rook.io,resources=cephobjectstoreaccounts/finalizers,verbs=update
/* want "kol06-splitrbac: combine the verbs for cephobjectstoreaccounts/status with the RBAC marker on line 26$" */ // +kubebuilder:rbac:groups=ceph.rook.io,resources=cephobjectstoreaccounts/status,verbs=update;patch
