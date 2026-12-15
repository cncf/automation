# Landscape vs datasources diff

**Scope:** active CNCF projects (excluding TAGs) in `datasources/landscape_audit_pcc_projects.yaml`, compared with Landscape and CLOMonitor.

## Anomalies

### Graduated

| Project | Findings |
|---|---|
| cert-manager | **GitHub organization:** PCC `jetstack`, Landscape `cert-manager`, CLOMonitor `cert-manager` |
| CubeFS | **GitHub organization:** PCC `cubefs`, Landscape `cubefs`, CLOMonitor `chubaofs` |
| Knative | **GitHub organization:** PCC `knative`, Landscape `knative`, CLOMonitor `knative, knative-extensions` |

### Incubating

| Project | Findings |
|---|---|
| KubeVela | **GitHub organization:** PCC `kubevela`, Landscape `kubevela`, CLOMonitor `oam-dev` |
| OpenCost | **GitHub organization:** PCC `kubecost`, Landscape `opencost`, CLOMonitor `opencost` |

### Sandbox

| Project | Findings |
|---|---|
| Agent Substrate | **extra.dev_stats_url:** Landscape missing; CLOMonitor has 'https://agentsubstrate… |
| AI Runway | **extra.clomonitor_name:** Landscape missing; CLOMonitor has 'airunway'.<br>**extra.dev_stats_url:** Landscape missing; CLOMonitor has 'https://airunway.devst… |
| Akri | **GitHub organization:** PCC `deislabs`, Landscape `project-akri`, CLOMonitor `project-akri` |
| bootc | **GitHub organization:** PCC `containers`, Landscape `bootc-dev`, CLOMonitor `bootc-dev` |
| Cartography | **GitHub organization:** PCC `cartography-cncf`, Landscape `cartography-cncf`, CLOMonitor `lyft` |
| composefs | **GitHub organization:** PCC `containers`, Landscape `containers`, CLOMonitor `composefs` |
| Cozystack | **GitHub organization:** PCC `aenix-io`, Landscape `cozystack`, CLOMonitor `cozystack` |
| DevSpace | **GitHub organization:** PCC `loft-sh`, Landscape `devspace-sh`, CLOMonitor `loft-sh` |
| easegress | **GitHub organization:** PCC `megaease`, Landscape `easegress-io`, CLOMonitor `megaease` |
| Eraser | **GitHub organization:** PCC `eraser-dev`, Landscape `eraser-dev`, CLOMonitor `azure` |
| Headlamp | **GitHub organization:** PCC `kubernetes-sigs`, Landscape `kubernetes-sigs`, CLOMonitor `headlamp-k8s` |
| Hive Commons | **extra.lfx_slug:** Landscape missing; PCC has 'hive-commons'.<br>**extra.clomonitor_name:** Landscape missing; CLOMonitor has 'hive'.<br>**extra.dev_stats_url:** Landscape missing; CLOMonitor has 'https://hivecommons.de…<br>**extra.accepted:** Landscape missing; CLOMonitor has '2026-09-29'.<br>**project (maturity):** Landscape missing; PCC has 'sandbox'. Landscape missing; …<br>**Match:** missing Landscape project |
| HolmesGPT | **GitHub organization:** PCC `holmesgpt`, Landscape `holmesgpt`, CLOMonitor `robusta-dev` |
| Inclavare Containers | **GitHub organization:** PCC `inclavare-containers`, Landscape `inclavare-containers`, CLOMonitor `alibaba` |
| K2s | **extra.clomonitor_name:** Landscape missing; CLOMonitor has 'k2s'.<br>**extra.dev_stats_url:** Landscape missing; CLOMonitor has 'https://k2s.devstats.c…<br>**GitHub organization:** PCC `k2s-project`, Landscape `k2s-project`, CLOMonitor `siemens-healthineers` |
| KAI Scheduler | **GitHub organization:** PCC `kai-scheduler`, Landscape `kai-scheduler`, CLOMonitor `nvidia` |
| kbind | **GitHub organization:** PCC `kbind-dev`, Landscape `kbind-dev`, CLOMonitor `kube-bind` |
| KitOps | **GitHub organization:** PCC `jozu-ai`, Landscape `kitops-ml`, CLOMonitor `jozu-ai` |
| kpt | **GitHub organization:** PCC `kptdev`, Landscape `kptdev`, CLOMonitor `googlecontainertools` |
| Kube-OVN | **GitHub organization:** PCC `alauda`, Landscape `kubeovn`, CLOMonitor `kubeovn` |
| KubeElasti | **GitHub organization:** PCC `kubeelasti`, Landscape `kubeelasti`, CLOMonitor `truefoundry` |
| Kubernetes AI Toolchain Operator (KAITO) | **GitHub organization:** PCC `azure`, Landscape `kaito-project`, CLOMonitor `azure` |
| Kured | **GitHub organization:** PCC `weaveworks`, Landscape `kubereboot`, CLOMonitor `kubereboot` |
| Meshery | **project (maturity):** PCC ('sandbox') and CLOMonitor ('incubating') disagree. L… |
| ModelPack | **GitHub organization:** PCC `cloudnativeai`, Landscape `modelpack`, CLOMonitor `modelpack` |
| Open Workflow Specification | **extra.dev_stats_url:** Landscape ('https://openworkflow.devstats.cncf.io/') ≠ CL… |
| OpenChoreo | **repo_url:** PCC ('https://github.com/openriti-platform') and CLOMonit…<br>**GitHub organization:** PCC `openriti-platform`, Landscape `openchoreo`, CLOMonitor `openchoreo` |
| OpenRL | **extra.clomonitor_name:** Landscape missing; CLOMonitor has 'openrl'.<br>**extra.dev_stats_url:** Landscape missing; CLOMonitor has 'https://openrl.devstat…<br>**GitHub organization:** PCC `openrl-dev`, Landscape `openrl-dev`, CLOMonitor `gke-labs` |
| OVN-Kubernetes | **GitHub organization:** PCC `ovn-org`, Landscape `ovn-kubernetes`, CLOMonitor `ovn-kubernetes` |
| Pixie | **GitHub organization:** PCC `pixie-labs`, Landscape `pixie-io`, CLOMonitor `pixie-io` |
| Podman Container Tools | **GitHub organization:** PCC `containers`, Landscape `podman-container-tools`, CLOMonitor `containers` |
| Ratify | **GitHub organization:** PCC `deislabs`, Landscape `ratify-project`, CLOMonitor `ratify-project` |
| Runme Notebooks | **GitHub organization:** PCC `stateful`, Landscape `runmedev`, CLOMonitor `runmedev` |
| Schema Driven Configuration | **extra.dev_stats_url:** Landscape missing; CLOMonitor has 'https://sdc.devstats.c… |
| Service Mesh Performance | **project (maturity):** Landscape ('archived') ≠ PCC ('sandbox').<br>**Match:** missing CLOMonitor project |
| SlimFaaS | **GitHub organization:** PCC `axafrance`, Landscape `slimplanet`, CLOMonitor `axafrance` |
| SOPS | **GitHub organization:** PCC `mozilla`, Landscape `getsops`, CLOMonitor `mozilla` |
| Trickster | **GitHub organization:** PCC `tricksterproxy`, Landscape `trickstercache`, CLOMonitor `trickstercache` |
| Velero | **GitHub organization:** PCC `velero-io`, Landscape `velero-io`, CLOMonitor `vmware-tanzu` |
| vm-api | **extra.lfx_slug:** Landscape missing; PCC has 'vm-api'.<br>**extra.clomonitor_name:** Landscape missing; CLOMonitor has 'vm-api'.<br>**extra.dev_stats_url:** Landscape missing; CLOMonitor has 'https://vmapi.devstats…<br>**extra.accepted:** Landscape missing; CLOMonitor has '2026-09-28'.<br>**project (maturity):** Landscape missing; PCC has 'sandbox'. Landscape missing; …<br>**GitHub organization:** PCC `vm-api`, Landscape `—`, CLOMonitor `vm-api, vmware-tanzu`<br>**Match:** missing Landscape project |
| VS Code Kubernetes Tools | **GitHub organization:** PCC `azure`, Landscape `vscode-kubernetes-tools`, CLOMonitor `vscode-kubernetes-tools` |
| Youki | **GitHub organization:** PCC `containers`, Landscape `youki-dev`, CLOMonitor `containers` |

### Other

| Project | Findings |
|---|---|
| CNCF Binary Project | **extra.lfx_slug:** Landscape missing; PCC has 'cncf-binary'.<br>**Match:** missing Landscape project<br>**Match:** missing CLOMonitor project |

## Summary

- **PCC project / Landscape rows in scope:** 236
- **With findings or organization mismatches:** 48
- **With GitHub organization mismatches:** 40
- **Findings where Landscape and CLOMonitor disagree:** 17
- **Missing Landscape or CLOMonitor match:** 4

## GitHub organization comparison

CLOMonitor includes all GitHub repository owners. Missing or non-GitHub URLs make an otherwise matching comparison incomplete; redirects are not resolved in this comparison.

| Project | Maturity | PCC organization | Landscape organization | PCC vs Landscape | CLOMonitor organizations | PCC vs CLOMonitor |
|---|---|---|---|---|---|---|
| Aeraki Mesh | sandbox | aeraki-mesh | aeraki-mesh | Match | aeraki-mesh | Match |
| Agent Substrate | sandbox | agent-substrate | agent-substrate | Match | agent-substrate | Match |
| Agones | sandbox | agones-dev | agones-dev | Match | agones-dev | Match |
| AI Runway | sandbox | ai-runway | ai-runway | Match | ai-runway | Match |
| Akri | sandbox | deislabs | project-akri | Mismatch | project-akri | Mismatch |
| Antrea | sandbox | antrea-io | antrea-io | Match | antrea-io | Match |
| Apicurio Registry | sandbox | apicurio | apicurio | Match | apicurio | Match |
| Argo | graduated | argoproj | argoproj | Match | argoproj | Match |
| Armada | sandbox | armadaproject | armadaproject | Match | armadaproject | Match |
| Artifact Hub | incubating | artifacthub | artifacthub | Match | artifacthub | Match |
| Athenz | sandbox | athenz | athenz | Match | athenz | Match |
| Atlantis | sandbox | runatlantis | runatlantis | Match | runatlantis | Match |
| Backstage | incubating | backstage | backstage | Match | backstage | Match |
| Bank-Vaults | sandbox | bank-vaults | bank-vaults | Match | bank-vaults | Match |
| BFE | sandbox | bfenetworks | bfenetworks | Match | bfenetworks | Match |
| bootc | sandbox | containers | bootc-dev | Mismatch | bootc-dev | Mismatch |
| bpfman | sandbox | bpfman | bpfman | Match | bpfman | Match |
| Buildpacks | graduated | buildpacks | buildpacks | Match | buildpacks | Match |
| Cadence | sandbox | cadence-workflow | cadence-workflow | Match | cadence-workflow | Match |
| CAIPE | sandbox | caipe-io | caipe-io | Match | caipe-io | Match |
| Capsule | sandbox | projectcapsule | projectcapsule | Match | projectcapsule | Match |
| Carina | sandbox | carina-io | carina-io | Match | carina-io | Match |
| Cartography | sandbox | cartography-cncf | cartography-cncf | Match | lyft | Mismatch |
| Carvel | sandbox | Not GitHub | carvel-dev | PCC not comparable | carvel-dev, vmware-tanzu | PCC not comparable |
| cdk8s | sandbox | cdk8s-team | cdk8s-team | Match | cdk8s-team | Match |
| Cedar | sandbox | cedar-policy | cedar-policy | Match | cedar-policy | Match |
| cert-manager | graduated | jetstack | cert-manager | Mismatch | cert-manager | Mismatch |
| Chaos Mesh | incubating | chaos-mesh | chaos-mesh | Match | chaos-mesh | Match |
| ChaosBlade | sandbox | chaosblade-io | chaosblade-io | Match | chaosblade-io | Match |
| Cilium | graduated | cilium | cilium | Match | cilium | Match |
| Cloud Custodian | incubating | cloud-custodian | cloud-custodian | Match | cloud-custodian | Match |
| CloudEvents | graduated | cloudevents | cloudevents | Match | cloudevents | Match |
| CloudNativePG | incubating | cloudnative-pg | cloudnative-pg | Match | cloudnative-pg | Match |
| Clusternet | sandbox | clusternet | clusternet | Match | clusternet | Match |
| Clusterpedia | sandbox | clusterpedia-io | clusterpedia-io | Match | clusterpedia-io | Match |
| CNCF Binary Project | Uncategorized | Missing | — | Missing | — | Missing |
| CNI | incubating | containernetworking | containernetworking | Match | containernetworking | Match |
| CoHDI | sandbox | cohdi | cohdi | Match | cohdi | Match |
| composefs | sandbox | containers | containers | Match | composefs | Mismatch |
| Confidential Containers | incubating | confidential-containers | confidential-containers | Match | confidential-containers | Match |
| Connect RPC | sandbox | connectrpc | connectrpc | Match | connectrpc | Match |
| container2wasm | sandbox | container2wasm | container2wasm | Match | container2wasm | Match |
| Containerd | graduated | containerd | containerd | Match | containerd | Match |
| ContainerSSH | sandbox | containerssh | containerssh | Match | containerssh | Match |
| Contour | incubating | projectcontour | projectcontour | Match | projectcontour | Match |
| Copa | sandbox | project-copacetic | project-copacetic | Match | project-copacetic | Match |
| CoreDNS | graduated | coredns | coredns | Match | coredns | Match |
| Cortex | incubating | cortexproject | cortexproject | Match | cortexproject | Match |
| Cozystack | sandbox | aenix-io | cozystack | Mismatch | cozystack | Mismatch |
| CRI-O | graduated | cri-o | cri-o | Match | cri-o | Match |
| Crossplane | graduated | crossplane | crossplane | Match | crossplane | Match |
| CubeFS | graduated | cubefs | cubefs | Match | chubaofs | Mismatch |
| Curvine | sandbox | curvineio | curvineio | Match | curvineio | Match |
| Dalec | sandbox | project-dalec | project-dalec | Match | project-dalec | Match |
| Dapr | graduated | dapr | dapr | Match | dapr | Match |
| Devfile | sandbox | devfile | devfile | Match | devfile | Match |
| DevSpace | sandbox | loft-sh | devspace-sh | Mismatch | loft-sh | Match |
| Dex | sandbox | dexidp | dexidp | Match | dexidp | Match |
| Distribution | sandbox | distribution | distribution | Match | distribution | Match |
| Dragonfly | graduated | dragonflyoss | dragonflyoss | Match | dragonflyoss | Match |
| Drasi | sandbox | drasi-project | drasi-project | Match | drasi-project | Match |
| easegress | sandbox | megaease | easegress-io | Mismatch | megaease | Match |
| emissary-ingress | incubating | emissary-ingress | emissary-ingress | Match | emissary-ingress | Match |
| Envoy | graduated | envoyproxy | envoyproxy | Match | envoyproxy | Match |
| Eraser | sandbox | eraser-dev | eraser-dev | Match | azure | Mismatch |
| Etcd | graduated | etcd-io | etcd-io | Match | etcd-io | Match |
| External Secrets Operator | sandbox | external-secrets | external-secrets | Match | external-secrets | Match |
| Falco | graduated | falcosecurity | falcosecurity | Match | falcosecurity | Match |
| Flatcar | incubating | flatcar | flatcar | Match | flatcar | Match |
| Fluentd | graduated | fluent | fluent | Match | fluent | Match |
| Fluid Project | incubating | fluid-cloudnative | fluid-cloudnative | Match | fluid-cloudnative | Match |
| Flux | graduated | fluxcd | fluxcd | Match | fluxcd | Match |
| gRPC | incubating | grpc | grpc | Match | grpc | Match |
| HAMi | incubating | project-hami | project-hami | Match | project-hami | Match |
| Harbor | graduated | goharbor | goharbor | Match | goharbor | Match |
| Headlamp | sandbox | kubernetes-sigs | kubernetes-sigs | Match | headlamp-k8s | Mismatch |
| Helm | graduated | helm | helm | Match | helm | Match |
| Higress | sandbox | higress-group | higress-group | Match | higress-group | Match |
| Hive Commons | sandbox | hivecommons | — | Missing | hivecommons | Match |
| HolmesGPT | sandbox | holmesgpt | holmesgpt | Match | robusta-dev | Mismatch |
| HwameiStor | sandbox | hwameistor | hwameistor | Match | hwameistor | Match |
| Hyperlight | sandbox | hyperlight-dev | hyperlight-dev | Match | hyperlight-dev | Match |
| in-toto | graduated | in-toto | in-toto | Match | in-toto | Match |
| Inclavare Containers | sandbox | inclavare-containers | inclavare-containers | Match | alibaba | Mismatch |
| Inspektor Gadget | sandbox | inspektor-gadget | inspektor-gadget | Match | inspektor-gadget | Match |
| interLink | sandbox | interlink-hq | interlink-hq | Match | interlink-hq | Match |
| Istio | graduated | istio | istio | Match | istio | Match |
| Jaeger | graduated | jaegertracing | jaegertracing | Match | jaegertracing | Match |
| k0s | sandbox | k0sproject | k0sproject | Match | k0sproject | Match |
| K2s | sandbox | k2s-project | k2s-project | Match | siemens-healthineers | Mismatch |
| k3s | sandbox | k3s-io | k3s-io | Match | k3s-io | Match |
| k8gb | incubating | k8gb-io | k8gb-io | Match | k8gb-io | Match |
| K8sGPT | sandbox | k8sgpt-ai | k8sgpt-ai | Match | k8sgpt-ai | Match |
| K8up | sandbox | k8up-io | k8up-io | Match | k8up-io | Match |
| kagent | sandbox | kagent-dev | kagent-dev | Match | kagent-dev | Match |
| KAI Scheduler | sandbox | kai-scheduler | kai-scheduler | Match | nvidia | Mismatch |
| Kairos | sandbox | kairos-io | kairos-io | Match | kairos-io | Match |
| Kanister | sandbox | kanisterio | kanisterio | Match | kanisterio | Match |
| karmada | graduated | karmada-io | karmada-io | Match | karmada-io | Match |
| kbind | sandbox | kbind-dev | kbind-dev | Match | kube-bind | Mismatch |
| KCL | sandbox | kcl-lang | kcl-lang | Match | kcl-lang | Match |
| kcp | sandbox | kcp-dev | kcp-dev | Match | kcp-dev | Match |
| KEDA | graduated | kedacore | kedacore | Match | kedacore | Match |
| Kepler | sandbox | sustainable-computing-io | sustainable-computing-io | Match | sustainable-computing-io | Match |
| Keycloak | incubating | keycloak | keycloak | Match | keycloak | Match |
| Keylime | sandbox | keylime | keylime | Match | keylime | Match |
| kgateway | sandbox | kgateway-dev | kgateway-dev | Match | kgateway-dev | Match |
| KitOps | sandbox | jozu-ai | kitops-ml | Mismatch | jozu-ai | Match |
| Knative | graduated | knative | knative | Match | knative, knative-extensions | Mismatch |
| ko | sandbox | ko-build | ko-build | Match | ko-build | Match |
| Konveyor | sandbox | konveyor | konveyor | Match | konveyor | Match |
| Koordinator | sandbox | koordinator-sh | koordinator-sh | Match | koordinator-sh | Match |
| kpt | sandbox | kptdev | kptdev | Match | googlecontainertools | Mismatch |
| krkn | sandbox | krkn-chaos | krkn-chaos | Match | krkn-chaos | Match |
| Kserve | incubating | kserve | kserve | Match | kserve | Match |
| Kuadrant | sandbox | kuadrant | kuadrant | Match | kuadrant | Match |
| Kuasar | sandbox | kuasar-io | kuasar-io | Match | kuasar-io | Match |
| kube-burner | sandbox | kube-burner | kube-burner | Match | kube-burner | Match |
| Kube-OVN | sandbox | alauda | kubeovn | Mismatch | kubeovn | Mismatch |
| kube-rs | sandbox | kube-rs | kube-rs | Match | kube-rs | Match |
| kube-vip | sandbox | kube-vip | kube-vip | Match | kube-vip | Match |
| Kubean | sandbox | kubean-io | kubean-io | Match | kubean-io | Match |
| KubeArmor | sandbox | kubearmor | kubearmor | Match | kubearmor | Match |
| Kubeclipper | sandbox | kubeclipper | kubeclipper | Match | kubeclipper | Match |
| KubeEdge | graduated | kubeedge | kubeedge | Match | kubeedge | Match |
| KubeElasti | sandbox | kubeelasti | kubeelasti | Match | truefoundry | Mismatch |
| KubeFleet | sandbox | kubefleet-dev | kubefleet-dev | Match | kubefleet-dev | Match |
| Kubeflow | graduated | kubeflow | kubeflow | Match | kubeflow | Match |
| Kuberhealthy | sandbox | kuberhealthy | kuberhealthy | Match | kuberhealthy | Match |
| Kubernetes | graduated | kubernetes | kubernetes | Match | kubernetes | Match |
| Kubernetes AI Toolchain Operator (KAITO) | sandbox | azure | kaito-project | Mismatch | azure | Match |
| Kubescape | incubating | kubescape | kubescape | Match | kubescape | Match |
| KubeSlice | sandbox | kubeslice | kubeslice | Match | kubeslice | Match |
| KubeStellar | sandbox | kubestellar | kubestellar | Match | kubestellar | Match |
| KubeVela | incubating | kubevela | kubevela | Match | oam-dev | Mismatch |
| KubeVirt | graduated | kubevirt | kubevirt | Match | kubevirt | Match |
| Kubewarden | sandbox | kubewarden | kubewarden | Match | kubewarden | Match |
| KUDO | sandbox | kudobuilder | kudobuilder | Match | kudobuilder | Match |
| Kuma | sandbox | kumahq | kumahq | Match | kumahq | Match |
| Kured | sandbox | weaveworks | kubereboot | Mismatch | kubereboot | Mismatch |
| KusionStack | sandbox | kusionstack | kusionstack | Match | kusionstack | Match |
| Kyverno | graduated | kyverno | kyverno | Match | kyverno | Match |
| Lima | incubating | lima-vm | lima-vm | Match | lima-vm | Match |
| Linkerd | graduated | linkerd | linkerd | Match | linkerd | Match |
| LitmusChaos | incubating | litmuschaos | litmuschaos | Match | litmuschaos | Match |
| llm-d | sandbox | llm-d | llm-d | Match | llm-d | Match |
| Logging Operator | sandbox | kube-logging | kube-logging | Match | kube-logging | Match |
| Longhorn | incubating | longhorn | longhorn | Match | longhorn | Match |
| LoxiLB | sandbox | loxilb-io | loxilb-io | Match | loxilb-io | Match |
| MatrixHub | sandbox | matrixhub-ai | matrixhub-ai | Match | matrixhub-ai | Match |
| Meshery | sandbox | meshery | meshery | Match | meshery | Match |
| MetalLB | sandbox | metallb | metallb | Match | metallb | Match |
| Metal³ | incubating | metal3-io | metal3-io | Match | metal3-io | Match |
| Microcks | incubating | microcks | microcks | Match | microcks | Match |
| ModelPack | sandbox | cloudnativeai | modelpack | Mismatch | modelpack | Mismatch |
| NATS | graduated | nats-io | nats-io | Match | nats-io | Match |
| Network Service Mesh | sandbox | networkservicemesh | networkservicemesh | Match | networkservicemesh | Match |
| NMstate | sandbox | nmstate | nmstate | Match | nmstate | Match |
| Notary | incubating | notaryproject | notaryproject | Match | notaryproject | Match |
| OAuth2 Proxy | sandbox | oauth2-proxy | oauth2-proxy | Match | oauth2-proxy | Match |
| Open Cluster Management | incubating | open-cluster-management-io | open-cluster-management-io | Match | open-cluster-management-io | Match |
| Open Policy Agent | graduated | open-policy-agent | open-policy-agent | Match | open-policy-agent | Match |
| Open Policy Registry (OPCR) | sandbox | opcr-io | opcr-io | Match | opcr-io | Match |
| Open Workflow Specification | sandbox | open-workflow-specification | open-workflow-specification | Match | open-workflow-specification | Match |
| OpenChoreo | sandbox | openriti-platform | openchoreo | Mismatch | openchoreo | Mismatch |
| OpenCost | incubating | kubecost | opencost | Mismatch | opencost | Mismatch |
| OpenEBS | sandbox | openebs | openebs | Match | openebs | Match |
| OpenEverest | sandbox | openeverest | openeverest | Match | openeverest | Match |
| OpenFeature | incubating | open-feature | open-feature | Match | open-feature | Match |
| OpenFGA | incubating | openfga | openfga | Match | openfga | Match |
| OpenFunction | sandbox | openfunction | openfunction | Match | openfunction | Match |
| openGemini | sandbox | opengemini | opengemini | Match | opengemini | Match |
| OpenGitOps | sandbox | open-gitops | open-gitops | Match | open-gitops | Match |
| OpenKruise | incubating | openkruise | openkruise | Match | openkruise | Match |
| OpenRL | sandbox | openrl-dev | openrl-dev | Match | gke-labs | Mismatch |
| OpenTelemetry | graduated | open-telemetry | open-telemetry | Match | open-telemetry | Match |
| OpenTofu | sandbox | opentofu | opentofu | Match | opentofu | Match |
| OpenYurt | incubating | openyurtio | openyurtio | Match | openyurtio | Match |
| Operator Framework | incubating | operator-framework | operator-framework | Match | operator-framework | Match |
| ORAS (OCI Registry as Storage) | sandbox | oras-project | oras-project | Match | oras-project | Match |
| OSCAL Compass | sandbox | oscal-compass | oscal-compass | Match | oscal-compass | Match |
| OVN-Kubernetes | sandbox | ovn-org | ovn-kubernetes | Mismatch | ovn-kubernetes | Mismatch |
| Oxia | sandbox | oxia-db | oxia-db | Match | oxia-db | Match |
| Paralus | sandbox | paralus | paralus | Match | paralus | Match |
| PARSEC | sandbox | parallaxsecond | parallaxsecond | Match | parallaxsecond | Match |
| Perses | sandbox | perses | perses | Match | perses | Match |
| PipeCD | sandbox | pipe-cd | pipe-cd | Match | pipe-cd | Match |
| Piraeus-Datastore | sandbox | piraeusdatastore | piraeusdatastore | Match | piraeusdatastore | Match |
| Pixie | sandbox | pixie-labs | pixie-io | Mismatch | pixie-io | Mismatch |
| Podman Container Tools | sandbox | containers | podman-container-tools | Mismatch | containers | Match |
| Podman Desktop | sandbox | podman-desktop | podman-desktop | Match | podman-desktop | Match |
| Porter | sandbox | getporter | getporter | Match | getporter | Match |
| Praxis | sandbox | praxis-proxy | praxis-proxy | Match | praxis-proxy | Match |
| Prometheus | graduated | prometheus | prometheus | Match | prometheus | Match |
| Radius | sandbox | radius-project | radius-project | Match | radius-project | Match |
| Ratify | sandbox | deislabs | ratify-project | Mismatch | ratify-project | Mismatch |
| Rook | graduated | rook | rook | Match | rook | Match |
| Runme Notebooks | sandbox | stateful | runmedev | Mismatch | runmedev | Mismatch |
| Schema Driven Configuration | sandbox | sdcio | sdcio | Match | sdcio | Match |
| SchemaHero | sandbox | schemahero | schemahero | Match | schemahero | Match |
| Score | sandbox | Not GitHub | score-spec | PCC not comparable | score-spec | PCC not comparable |
| Serverless Devs | sandbox | serverless-devs | serverless-devs | Match | serverless-devs | Match |
| Service Mesh Performance | sandbox | service-mesh-performance | service-mesh-performance | Match | — | Missing |
| Shipwright | sandbox | shipwright-io | shipwright-io | Match | shipwright-io | Match |
| SlimFaaS | sandbox | axafrance | slimplanet | Mismatch | axafrance | Match |
| SlimToolkit | sandbox | slimtoolkit | slimtoolkit | Match | slimtoolkit | Match |
| SOPS | sandbox | mozilla | getsops | Mismatch | mozilla | Match |
| Spiderpool | sandbox | spidernet-io | spidernet-io | Match | spidernet-io | Match |
| SPIFFE | graduated | spiffe | spiffe | Match | spiffe | Match |
| Spin | sandbox | spinframework | spinframework | Match | spinframework | Match |
| SPIRE | graduated | spiffe | spiffe | Match | spiffe | Match |
| stacker | sandbox | project-stacker | project-stacker | Match | project-stacker | Match |
| Strimzi | incubating | strimzi | strimzi | Match | strimzi | Match |
| Submariner | sandbox | submariner-io | submariner-io | Match | submariner-io | Match |
| Tekton | incubating | tektoncd | tektoncd | Match | tektoncd | Match |
| Telepresence | sandbox | telepresenceio | telepresenceio | Match | telepresenceio | Match |
| Thanos | incubating | thanos-io | thanos-io | Match | thanos-io | Match |
| The Update Framework (TUF) | graduated | theupdateframework | theupdateframework | Match | theupdateframework | Match |
| TiKV | graduated | tikv | tikv | Match | tikv | Match |
| Tinkerbell | sandbox | tinkerbell | tinkerbell | Match | tinkerbell | Match |
| Tokenetes | sandbox | tokenetes | tokenetes | Match | tokenetes | Match |
| Tremor | sandbox | tremor-rs | tremor-rs | Match | tremor-rs | Match |
| Trickster | sandbox | tricksterproxy | trickstercache | Mismatch | trickstercache | Mismatch |
| urunc | sandbox | urunc-dev | urunc-dev | Match | urunc-dev | Match |
| Velero | sandbox | velero-io | velero-io | Match | vmware-tanzu | Mismatch |
| Virtual Kubelet | sandbox | virtual-kubelet | virtual-kubelet | Match | virtual-kubelet | Match |
| Vitess | graduated | vitessio | vitessio | Match | vitessio | Match |
| vm-api | sandbox | vm-api | — | Missing | vm-api, vmware-tanzu | Mismatch |
| Volcano | incubating | volcano-sh | volcano-sh | Match | volcano-sh | Match |
| VS Code Kubernetes Tools | sandbox | azure | vscode-kubernetes-tools | Mismatch | vscode-kubernetes-tools | Mismatch |
| wasmCloud | incubating | wasmcloud | wasmcloud | Match | wasmcloud | Match |
| WasmEdge Runtime | sandbox | wasmedge | wasmedge | Match | wasmedge | Match |
| werf | sandbox | werf | werf | Match | werf | Match |
| xRegistry | sandbox | xregistry | xregistry | Match | xregistry | Match |
| Youki | sandbox | containers | youki-dev | Mismatch | containers | Match |
| zot | sandbox | project-zot | project-zot | Match | project-zot | Match |

## Missing Landscape or CLOMonitor match

Active PCC projects without a matching Landscape entry or CLOMonitor project.

| Project | Maturity | Landscape | CLOMonitor |
|---------|----------|-----------|------------|
| CNCF Binary Project | Uncategorized | Missing | Missing |
| Hive Commons | sandbox | Missing | Matched |
| Service Mesh Performance | sandbox | Matched | Missing |
| vm-api | sandbox | Missing | Matched |