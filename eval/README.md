# Evaluate KOLs on real operators
| Project | Release | Packages scanned |
| --- | --- | --- |
| Capsule | v0.14.6 | `./internal/controllers/...` |
| CloudNativePG | v1.28.4 | `./internal/controller/...` |
| Cluster API | v1.12.0 | `./controllers/...` and `./internal/controllers/...` |
| External Secrets Operator | v1.0.0 | `./pkg/controllers/...` |
| Flux Kustomize Controller | v1.8.0 | `./internal/controller/...` |
| Rook/Ceph | v1.21.3 | `./pkg/operator/ceph/...` |

Pulling the submodules and executing the benches: 
```sh
git submodule update --init --depth 1 -- eval/projects
mise run eval
mise run eval-bench -- cluster-api
```
Each run saves logs and the upstream commit under `.cache/eval.*/`.

