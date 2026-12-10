package markers

// Adapted from Flux's kustomization_controller.go. Split the main resource's
// verbs across three markers. Its status and finalizers have their own grants.
// +kubebuilder:rbac:groups=kustomize.toolkit.fluxcd.io,resources=kustomizations,verbs=get;list;watch
// +kubebuilder:rbac:groups=kustomize.toolkit.fluxcd.io,resources=kustomizations/status,verbs=get;update;patch
/* want "combine the verbs for kustomizations with the RBAC marker on line 5$" */ // +kubebuilder:rbac:groups=kustomize.toolkit.fluxcd.io,resources=kustomizations,verbs=watch;create;update
// +kubebuilder:rbac:groups=kustomize.toolkit.fluxcd.io,resources=kustomizations/finalizers,verbs=get;create;update;patch;delete
/* want "combine the verbs for kustomizations with the RBAC marker on line 5$" */ // +kubebuilder:rbac:groups=kustomize.toolkit.fluxcd.io,resources=kustomizations,verbs=patch;delete
/* want "combine the verbs for kustomizations/status with the RBAC marker on line 6$" */ // +kubebuilder:rbac:groups=kustomize.toolkit.fluxcd.io,resources=kustomizations/status,verbs=watch

// Flux watches three source kinds together. A subgroup or a set of status
// subresources covers different targets. Only the reordered full set matches.
// +kubebuilder:rbac:groups=source.toolkit.fluxcd.io,resources=buckets;ocirepositories;gitrepositories,verbs=get;list;watch
// +kubebuilder:rbac:groups=source.toolkit.fluxcd.io,resources=buckets/status;ocirepositories/status;gitrepositories/status,verbs=get
// +kubebuilder:rbac:groups=source.toolkit.fluxcd.io,resources=buckets;gitrepositories,verbs=patch
/* want "combine the verbs for buckets;gitrepositories;ocirepositories with the RBAC marker on line 14$" */ // +kubebuilder:rbac:groups=source.toolkit.fluxcd.io,resources=gitrepositories;buckets;ocirepositories,verbs=update
