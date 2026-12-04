[![CI](https://github.com/projectsveltos/sveltosctl/actions/workflows/main.yaml/badge.svg)](https://github.com/projectsveltos/sveltosctl/actions)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/projectsveltos/sveltosctl/badge)](https://scorecard.dev/viewer/?uri=github.com/projectsveltos/sveltosctl)
[![CodeQL](https://github.com/projectsveltos/sveltosctl/actions/workflows/codeql.yaml/badge.svg)](https://github.com/projectsveltos/sveltosctl/actions/workflows/codeql.yaml)
[![Release](https://img.shields.io/github/v/release/projectsveltos/sveltosctl)](https://github.com/projectsveltos/sveltosctl/releases)
[![License](https://img.shields.io/badge/license-Apache-blue.svg)](LICENSE)
[![Slack](https://img.shields.io/badge/join%20slack-%23projectsveltos-brighteen)](https://join.slack.com/t/projectsveltos/shared_invite/zt-1hraownbr-W8NTs6LTimxLPB8Erj8Q6Q)
[![LinkedIn](https://custom-icon-badges.demolab.com/badge/LinkedIn-0A66C2?logo=linkedin-white&logoColor=fff)](https://www.linkedin.com/company/projectsveltos/)
[![X URL](https://img.shields.io/twitter/url/https/twitter.com/projectsveltos.svg?style=social&label=Follow%20%40projectsveltos)](https://x.com/projectsveltos)

👋 Welcome to **Projectsveltos**!

<div align="center">

| 🌐 Website | 📚 Documentation | 📅 Book a Demo | 💼 Enterprise Support | 🏢 Adopters |
|:---:|:---:|:---:|:---:|:---:|
| [Visit](https://website.projectsveltos.io) | [Get Started](https://projectsveltos.github.io/sveltos/) | [Schedule 30 min](https://cal.com/gianluca-mardente-nuclsu/30min) | [Contact Us](mailto:gianluca@projectsveltos.io) | [View List](https://website.projectsveltos.io/companies) |

</div>

<p align="center">
  <img src="https://raw.githubusercontent.com/projectsveltos/sveltos/main/docs/assets/logo.png" width="200">
  <img src="https://raw.githubusercontent.com/projectsveltos/sveltos/main/docs/assets/mascott/admiral-sveltopus-fleet-whitebg.png" width="220" alt="Admiral Sveltopus, the Sveltos mascot">
</p>

## What this repository is
**sveltosctl** is the command line client for Sveltos. **sveltosctl** nicely displays resources and helm charts info in custer deployed using [ClusterProfile/Profile](https://github.com/projectsveltos/addon-controller).

It assumes:
1. [ClusterProfile/Profile](https://github.com/projectsveltos/addon-controller) is used to programmatically define which resources/helm charts need to be deployed in which CAPI Clusters;
2. management cluster can be accessed

> Note: sveltosctl can run as binary though it is advised to run it as pod in a management cluster to get access to all of its features.

## Quick start

### Run sveltosctl as a binary
If you decide to run it as a binary:
1. make sure management cluster can be accessed;
2. run`make build`
3. Use `./bin/sveltosctl --help` to see help message

- [sveltosctl](#sveltosctl)
  - [Quick start](#quick-start)
    - [Run sveltosctl as a binary](#run-sveltosctl-as-a-binary)
    - [Run sveltosctl as a pod](#run-sveltosctl-as-a-pod)
  - [Display deployed Kubernetes add-ons](#display-deployed-addons)
  - [Display resources in managed clusters](#display-information-about-resources-in-managed-cluster)
  - [Display usage](#display-usage)
  - [Multi-tenancy: display admin permissions](#multi-tenancy-display-admin-permissions)
  - [Log severity settings](#log-severity-settings)
  - [Display outcome of ClusterProfile/Profile in DryRun mode](#display-outcome-of-clusterprofile-in-dryrun-mode)
  - [Admin RBACs](#admin-rbacs)
  - [Contributing](#contributing)
  - [License](#license)

## Output conventions

The **show** commands displaying resources, helm charts or profiles format them the same way:
1. a resource is identified by the columns KIND, NAMESPACE and NAME. The kind is in kubectl notation: `Pod`,
`Deployment.apps`, `ClusterPolicy.kyverno.io`. A helm chart (release) has kind `HelmChart`.
2. a profile is displayed as `ClusterProfile/name` or `Profile/name`. A Profile is in the namespace of the cluster
it is deployed in.
3. a column which does not apply, or whose value is empty, displays `-`. For instance the namespace of a
cluster scoped resource.
4. times are RFC3339, in UTC.
5. when the table has a PROFILE column, it comes right after CLUSTER.

## Display deployed add-ons

**show addons** can be used to display list of Kubernetes addons (resources/helm) releases deployed in CAPI clusters.
Displayed information contains:
1. the CAPI Cluster in the form <namespace>/<name>
2. resource/helm chart information
3. list of ClusterProfiles/Profiles currently (at the time the command is run) having resource/helm release deployed in the CAPI cluster.

```
./bin/sveltosctl show addons
┌─────────────────────────────────────┬────────────────────────────────┬───────────┬───────────┬────────────────┬─────────┬──────────────────────┬─────────────────┐
│               CLUSTER               │            PROFILES            │    KIND   │ NAMESPACE │      NAME      │ VERSION │         TIME         │ DEPLOYMENT TYPE │
├─────────────────────────────────────┼────────────────────────────────┼───────────┼───────────┼────────────────┼─────────┼──────────────────────┼─────────────────┤
│ default/sveltos-management-workload │ ClusterProfile/clusterfeature1 │ HelmChart │ kyverno   │ kyverno-latest │ v2.5.0  │ 2022-09-30T18:48:45Z │ Managed cluster │
│ default/sveltos-management-workload │ ClusterProfile/clusterfeature2 │ Pod       │ default   │ nginx          │ -       │ 2022-09-30T20:41:05Z │ Managed cluster │
└─────────────────────────────────────┴────────────────────────────────┴───────────┴───────────┴────────────────┴─────────┴──────────────────────┴─────────────────┘
```

**show addons** command has some argurments which allow filtering by:
1. clusters' namespace
2. clusters' name
3. ClusterProfile/Profile

```
./bin/sveltosctl show addons --help
Usage:
  sveltosctl show addons [options] [--namespace=<name>] [--cluster=<name>] [--profile=<name>] [--verbose]

     --namespace=<name>     Show addons deployed in clusters in this namespace. If not specified all namespaces are considered.
     --cluster=<name>       Show addons deployed in cluster with name. If not specified all cluster names are considered.
     --profile=<kind/name>  Show addons deployed because of this clusterprofile/profile. If not specified all clusterprofiles/profiles are considered.
```

## Display outdated Helm chart versions

**show helm-updates** displays, for each Helm chart currently deployed in a cluster, the newer version
and/or newer same-minor patch version available upstream. Charts already on the latest version are omitted.

```
./bin/sveltosctl show helm-updates
┌─────────────────────────────────────┬───────────┬─────────┬─────────────────┬───────────────┬─────────────────────┐
│               CLUSTER               │ NAMESPACE │   NAME  │ CURRENT VERSION │ NEWER VERSION │ NEWER PATCH VERSION │
├─────────────────────────────────────┼───────────┼─────────┼─────────────────┼───────────────┼─────────────────────┤
│ default/sveltos-management-workload │ kyverno   │ kyverno │ v3.1.0          │ v3.3.0        │ v3.1.4              │
└─────────────────────────────────────┴───────────┴─────────┴─────────────────┴───────────────┴─────────────────────┘
```

**show helm-updates** command has some arguments which allow filtering by:
1. clusters' namespace
2. clusters' name
3. cluster type

```
./bin/sveltosctl show helm-updates --help
Usage:
  sveltosctl show helm-updates [options] [--namespace=<name>] [--cluster=<name>] [--cluster-type=<type>] [--verbose]

     --namespace=<name>      Show outdated helm charts deployed in clusters in this namespace.
                             If not specified all namespaces are considered.
     --cluster=<name>        Show outdated helm charts deployed in cluster with name.
                             If not specified all cluster names are considered.
     --cluster-type=<type>   Show outdated helm charts deployed in cluster with this type
                             (Capi or Sveltos). If not specified all cluster types are considered.
```

## Display drifted resources

**show drift-history** displays the resources that drifted from the configuration Sveltos deployed, and when
each drift was detected. Drift is only detected for profiles with syncMode ContinuousWithDriftDetection.
For each feature (Helm, Resources, Kustomize) the most recently drifted resources are displayed first. A resource
that drifts again is displayed once, with the time of its latest drift. Times are RFC3339, in UTC.

```
./bin/sveltosctl show drift-history --namespace=civo --cluster=civo-cluster1
┌────────────────────┬───────────────────────────────────┬───────────┬─────────────────┬───────────────┬──────────────────────────────────┬──────────────────────┬───────────────────────┐
│      CLUSTER       │              PROFILE              │  FEATURE  │      KIND       │   NAMESPACE   │               NAME               │       DETECTED       │     HELM RELEASE      │
├────────────────────┼───────────────────────────────────┼───────────┼─────────────────┼───────────────┼──────────────────────────────────┼──────────────────────┼───────────────────────┤
│ civo/civo-cluster1 │ ClusterProfile/civo-baseline-app  │ Resources │ ConfigMap       │ demo-app      │ app-config                       │ 2026-10-10T10:58:56Z │ -                     │
│ civo/civo-cluster1 │ ClusterProfile/civo-nginx-ingress │ Helm      │ ServiceAccount  │ ingress-nginx │ ingress-nginx-ingress            │ 2026-10-10T10:58:56Z │ ingress-nginx/ingress │
│ civo/civo-cluster1 │ ClusterProfile/civo-nginx-ingress │ Helm      │ Deployment.apps │ ingress-nginx │ ingress-nginx-ingress-controller │ 2026-10-10T10:28:36Z │ ingress-nginx/ingress │
└────────────────────┴───────────────────────────────────┴───────────┴─────────────────┴───────────────┴──────────────────────────────────┴──────────────────────┴───────────────────────┘
```

**show drift-history** command has some arguments which allow filtering by:
1. clusters' namespace
2. clusters' name
3. cluster type
4. profile name
5. feature

```
./bin/sveltosctl show drift-history --help
Usage:
  sveltosctl show drift-history [options] [--namespace=<name>] [--cluster=<name>] [--cluster-type=<type>] [--profile=<name>] [--feature=<name>] [--verbose]

     --namespace=<name>      Show drift history of clusters in this namespace.
                             If not specified all namespaces are considered.
     --cluster=<name>        Show drift history of cluster with name.
                             If not specified all cluster names are considered.
     --cluster-type=<type>   Show drift history of clusters with this type
                             (Capi or Sveltos). If not specified all cluster types are considered.
     --profile=<name>        Show drift history of resources deployed by the (Cluster)Profile with this name.
                             If not specified all profiles are considered.
     --feature=<name>        Show drift history of resources deployed by this feature
                             (Helm, Resources or Kustomize). If not specified all features are considered.
```

## Display unhealthy resources

**show unhealthy-resources** displays the resources found not Healthy by health monitoring: the resources
deployed by profiles with `healthMonitoring` enabled, and any other resource a HealthCheck reports.
For each resource the profile owning the HealthCheck that reported it is displayed. When no profile owns the
HealthCheck, the HealthCheck is displayed instead. The worst status is displayed first.

```
./bin/sveltosctl show unhealthy-resources --namespace=civo
┌────────────────────┬───────────────────────────────────┬─────────────────┬───────────────┬──────────────────────────────────┬─────────────┬────────────────────────────────┐
│      CLUSTER       │              PROFILE              │      KIND       │   NAMESPACE   │               NAME               │   STATUS    │            MESSAGE             │
├────────────────────┼───────────────────────────────────┼─────────────────┼───────────────┼──────────────────────────────────┼─────────────┼────────────────────────────────┤
│ civo/civo-cluster1 │ ClusterProfile/civo-nginx-ingress │ Deployment.apps │ ingress-nginx │ ingress-nginx-ingress-controller │ Degraded    │ Deployment has 0/1 replicas    │
│ civo/civo-cluster1 │ ClusterProfile/civo-baseline-app  │ Service         │ demo-app      │ app-lb                           │ Progressing │ LoadBalancer has no ingress IP │
└────────────────────┴───────────────────────────────────┴─────────────────┴───────────────┴──────────────────────────────────┴─────────────┴────────────────────────────────┘
Note: civo/civo-cluster2: no unhealthy resources.
```

When nothing is displayed for a cluster, a note under the table explains why: health monitoring is not enabled,
no health report has been received yet, or no resource is unhealthy.

**show unhealthy-resources** command has some arguments which allow filtering by:
1. clusters' namespace
2. clusters' name
3. cluster type
4. profile name. Only the resources reported through that profile are displayed. Resources no profile owns are not.

```
./bin/sveltosctl show unhealthy-resources --help
Usage:
  sveltosctl show unhealthy-resources [options] [--namespace=<name>] [--cluster=<name>] [--cluster-type=<type>] [--profile=<name>] [--verbose]

     --namespace=<name>      Show unhealthy resources of clusters in this namespace.
                             If not specified all namespaces are considered.
     --cluster=<name>        Show unhealthy resources of cluster with name.
                             If not specified all cluster names are considered.
     --cluster-type=<type>   Show unhealthy resources of clusters with this type
                             (Capi or Sveltos). If not specified all cluster types are considered.
     --profile=<name>        Show only the unhealthy resources reported through the (Cluster)Profile with this name.
                             Resources no profile owns are not displayed. If not specified all profiles are considered.
```

## Display pending features

**show pending-features** displays the features (Helm, Resources, Kustomize) with changes not deployed yet because
reconciliation is suspended, for instance because the cluster is paused. It shows what will be deployed once
reconciliation resumes. For each feature the reason is displayed, and the items that changed (Helm charts,
referenced ConfigMaps and Secrets, sources) when they can be established.

```
./bin/sveltosctl show pending-features
┌─────────────────────────────┬─────────────────────────────────────────┬───────────┬──────────────────────┬───────────┬──────────────┬─────────────────────┬───────────────────────────────────────────────────┐
│           CLUSTER           │                 PROFILE                 │  FEATURE  │        REASON        │    KIND   │  NAMESPACE   │         NAME        │                       CHANGE                      │
├─────────────────────────────┼─────────────────────────────────────────┼───────────┼──────────────────────┼───────────┼──────────────┼─────────────────────┼───────────────────────────────────────────────────┤
│ default/clusterapi-workload │ ClusterProfile/deploy-cert-manager      │ Helm      │ ConfigurationChanged │ HelmChart │ cert-manager │ cert-manager        │ Changed (version: v1.19.4 -> v1.19.5)             │
│ default/clusterapi-workload │ ClusterProfile/deploy-kyverno           │ Helm      │ ConfigurationChanged │ HelmChart │ kyverno      │ kyverno-latest      │ Changed (version: 3.7.1 -> 3.7.2; values changed) │
│ default/clusterapi-workload │ ClusterProfile/deploy-kyverno-resources │ Resources │ ConfigurationChanged │ ConfigMap │ default      │ disallow-latest-tag │ Changed                                           │
│ default/clusterapi-workload │ ClusterProfile/deploy-resources         │ Resources │ ConfigurationChanged │ Secret    │ default      │ imported-secret     │ Changed (referenced in templateResourceRefs)      │
└─────────────────────────────┴─────────────────────────────────────────┴───────────┴──────────────────────┴───────────┴──────────────┴─────────────────────┴───────────────────────────────────────────────────┘
```

When the change cannot be attributed to an item (profile settings, content fetched from a remote URL) the feature is
displayed on a single row, with the explanation in the CHANGE column. When more items changed than can be reported, a
note under the table says the list is incomplete. When nothing is pending, a note says so.

**show pending-features** command has some arguments which allow filtering by:
1. clusters' namespace
2. clusters' name
3. cluster type
4. profile name

```
./bin/sveltosctl show pending-features --help
Usage:
  sveltosctl show pending-features [options] [--namespace=<name>] [--cluster=<name>] [--cluster-type=<type>] [--profile=<name>] [--verbose]

     --namespace=<name>      Show pending features of clusters in this namespace.
                             If not specified all namespaces are considered.
     --cluster=<name>        Show pending features of cluster with name.
                             If not specified all cluster names are considered.
     --cluster-type=<type>   Show pending features of clusters with this type
                             (Capi or Sveltos). If not specified all cluster types are considered.
     --profile=<name>        Show only the pending features of the (Cluster)Profile with this name.
                             If not specified all profiles are considered.
```

## Register a cluster

If there is kubeconfig with multiple contexts, the option __fleet-cluster-context__
allows to specify the context for the cluster to be managed.

So with default context pointing to the management cluster, following command will:
1. create a ServiceAccount in the managed cluster (using cluster-1 context)
2. grant this ServiceAccount cluster-admin permission
3. create a TokenRequest for such account and a Kubeconfig with bearer token from the TokenRequest
4. create a SveltosCluster in the management cluster (so using default context) and a Secret
with kubeconfig generated in the step above

```
sveltosctl register cluster --namespace=gcp --cluster=cluster-1 --fleet-cluster-context=cluster-1 --labels=k1=v1,k2=v2
```

## Display information about resources in managed cluster

**show resources** looks at all the HealthCheckReport instances and display information about those.
Defining ClusterHealthCheck/HealthCheck you can define which information to collect from which managed clusters.
Please see [documentation](https://projectsveltos.github.io/sveltos/)

For instance:

```
┌─────────────────────────────────────┬─────────────────┬────────────────┬─────────────────────────┬────────────────────────────┐
│               CLUSTER               │       KIND      │   NAMESPACE    │           NAME          │          MESSAGE           │
├─────────────────────────────────────┼─────────────────┼────────────────┼─────────────────────────┼────────────────────────────┤
│ default/sveltos-management-workload │ Deployment.apps │ kube-system    │ calico-kube-controllers │ All replicas 1 are healthy │
│ default/sveltos-management-workload │ Deployment.apps │ kube-system    │ coredns                 │ All replicas 2 are healthy │
│ default/sveltos-management-workload │ Deployment.apps │ projectsveltos │ sveltos-agent-manager   │ All replicas 1 are healthy │
└─────────────────────────────────────┴─────────────────┴────────────────┴─────────────────────────┴────────────────────────────┘
```

## Display usage

**show usage** displays following information:
1. which CAPI clusters are currently a match for a ClusterProfile
2. for ConfigMap/Secret referenced by at least by ClusterProfile, in which CAPI clusters their content is currently deployed.

Such information is useful to see what CAPI clusters would be affected by a change before making such a change.

```
./bin/sveltosctl show usage
┌────────────────┬───────────┬────────────────────────────┬─────────────────────────────────────┐
│      KIND      │ NAMESPACE │            NAME            │               CLUSTERS              │
├────────────────┼───────────┼────────────────────────────┼─────────────────────────────────────┤
│ ClusterProfile │ -         │ mgianluc                   │ default/sveltos-management-workload │
│ ConfigMap      │ default   │ kyverno-disallow-gateway-2 │ default/sveltos-management-workload │
└────────────────┴───────────┴────────────────────────────┴─────────────────────────────────────┘
```

## Multi-tenancy: display admin permissions

**show admin-rbac** can be used to display permissions granted to tenant admins in each managed clusters.
If we have two clusters, a ClusterAPI powered one and a SveltosCluster, both matching label selector
```env=internal``` and we post [RoleRequests](https://raw.githubusercontent.com/projectsveltos/access-manager/main/examples/shared_access.yaml), we get:

```
./bin/sveltosctl show admin-rbac
+---------------------------------------------+-------+----------------+------------+-----------+----------------+-------+
|                   CLUSTER                   | ADMIN |   NAMESPACE    | API GROUPS | RESOURCES | RESOURCE NAMES | VERBS |
+---------------------------------------------+-------+----------------+------------+-----------+----------------+-------+
| Cluster:default/sveltos-management-workload | eng   | build          | *          | *         | *              | *     |
| Cluster:default/sveltos-management-workload | eng   | ci-cd          | *          | *         | *              | *     |
| Cluster:default/sveltos-management-workload | hr    | human-resource | *          | *         | *              | *     |
| SveltosCluster:gke/prod-cluster             | eng   | build          | *          | *         | *              | *     |
| SveltosCluster:gke/prod-cluster             | eng   | ci-cd          | *          | *         | *              | *     |
| SveltosCluster:gke/prod-cluster             | hr    | human-resource | *          | *         | *              | *     |
+---------------------------------------------+-------+----------------+------------+-----------+----------------+-------+
```

## Log severity settings
**log-level** used to display and change log severity in Sveltos PODs without restarting them.

Following for instance change log severity for the Classifier POD to debug

```
./bin/sveltosctl log-level set --component=Classifier --debug
```

Show can be used to display current log severity settings

```
./bin/sveltosctl log-level show
+------------+---------------+
| COMPONENT  |   VERBOSITY   |
+------------+---------------+
| Classifier | LogLevelDebug |
```

## Display outcome of ClusterProfile in DryRun mode

See [video](https://youtu.be/gfWN_QJAL6k).
A ClusterProfile can be set in DryRun mode. While in DryRun mode, nothing gets deployed/withdrawn to/from matching CAPI clusters. A report is instead generated listing what would happen if ClusterProfile sync mode would be changed from DryRun to Continuous.

Here is an example of outcome

```
./bin/sveltosctl show dryrun
┌─────────────────────────────────────┬───────────────────────┬──────────────────────────┬───────────┬────────────────┬───────────┬────────────────────────────────┐
│               CLUSTER               │        PROFILE        │           KIND           │ NAMESPACE │      NAME      │   ACTION  │            MESSAGE             │
├─────────────────────────────────────┼───────────────────────┼──────────────────────────┼───────────┼────────────────┼───────────┼────────────────────────────────┤
│ default/sveltos-management-workload │ ClusterProfile/dryrun │ HelmChart                │ kyverno   │ kyverno-latest │ Install   │ -                              │
│ default/sveltos-management-workload │ ClusterProfile/dryrun │ HelmChart                │ nginx     │ nginx-latest   │ Install   │ -                              │
│ default/sveltos-management-workload │ ClusterProfile/dryrun │ Pod                      │ default   │ nginx          │ No Action │ Object already deployed.       │
│                                     │                       │                          │           │                │           │ And policy referenced by       │
│                                     │                       │                          │           │                │           │ ClusterProfile has not changed │
│                                     │                       │                          │           │                │           │ since last deployment.         │
│ default/sveltos-management-workload │ ClusterProfile/dryrun │ ClusterPolicy.kyverno.io │ -         │ no-gateway     │ Create    │ -                              │
└─────────────────────────────────────┴───────────────────────┴──────────────────────────┴───────────┴────────────────┴───────────┴────────────────────────────────┘
```


**show dryrun** command has some argurments which allow filtering by:
1. clusters' namespace
2. clusters' name
3. ClusterProfile

```
./bin/sveltosctl show dryrun --help
Usage:
  sveltosctl show dryrun [options] [--namespace=<name>] [--cluster=<name>] [--profile=<name>] [--verbose]

     --namespace=<name> Show which Kubernetes addons would change in clusters in this namespace. If not specified all namespaces are considered.
     --cluster=<name>   Show which Kubernetes addons would change in cluster with name. If not specified all cluster names are considered.
     --profile=<name>   Show which Kubernetes addons would change because of this clusterprofile/profile. If not specified all clusterprofiles/profiles are considered.
```

## Admin RBACs

**sveltosctl show admin-rbac** can be used to display admin's RBACs per cluster:

```
./bin/sveltosctl show admin-rbac
+---------------------------------------------+-------------+-----------+------------+-----------+----------------+----------------+
|                   CLUSTER                   |  ADMIN      | NAMESPACE | API GROUPS | RESOURCES | RESOURCE NAMES |     VERBS      |
+---------------------------------------------+-------------+-----------+------------+-----------+----------------+----------------+
| Cluster:default/sveltos-management-workload | eng/devops  | default   |            | pods      | pods           | get,watch,list |
+---------------------------------------------+-------------+-----------+------------+-----------+----------------+----------------+
```

## Contributing

❤️ Your contributions are always welcome! If you want to contribute, have questions, noticed any bug or want to get the latest project news, you can connect with us in the following ways:

1. Open a bug/feature enhancement on github [![contributions welcome](https://img.shields.io/badge/contributions-welcome-brightgreen.svg?style=flat)](https://github.com/projectsveltos/addon-controller/issues)
2. Chat with us on the Slack in the #projectsveltos channel [![Slack](https://img.shields.io/badge/join%20slack-%23projectsveltos-brighteen)](https://join.slack.com/t/projectsveltos/shared_invite/zt-1hraownbr-W8NTs6LTimxLPB8Erj8Q6Q)
3. [Contact Us](mailto:support@projectsveltos.io)

## License

Copyright 2022.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
