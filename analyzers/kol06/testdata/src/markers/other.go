package markers

// +kubebuilder:rbac:groups="",resources=pods,verbs=watch

// Rook's combined status grant clears the finding. The main resource and
// finalizers still have their own markers.
// +kubebuilder:rbac:groups=ceph.rook.io,resources=cephobjectstoreaccounts,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=ceph.rook.io,resources=cephobjectstoreaccounts/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=ceph.rook.io,resources=cephobjectstoreaccounts/finalizers,verbs=update

// CloudNativePG repeats watch within one ConfigMap marker. KOL06 checks
// splits across markers, so the repeated verb alone produces no finding.
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;create;update;watch;delete;patch
// +kubebuilder:rbac:groups="",resources=configmaps/status,verbs=get;update;patch
