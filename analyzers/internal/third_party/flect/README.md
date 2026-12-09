# flect

KOL04 and KOL05 use controller-gen’s pluralization rules when a CRD omits
`+kubebuilder:resource:path`. This lets the linter derive names like
`backuppolicies` from `BackupPolicy` using just the Go source.

We keep the built-in rules here because importing upstream would make the
linter look for `inflections.json` and `acronyms.json` at startup.

Without pluralization, resolving an unmarked name would require the generated CRD
manifest or discovery against a cluster where the CRD is installed.

[gobuffalo/flect](https://github.com/gobuffalo/flect) · [v1.0.3](https://github.com/gobuffalo/flect/tree/v1.0.3) · [MIT license](LICENSE)

Thanks to Mark Bates for creating flect and to the maintainers who keep it going.
