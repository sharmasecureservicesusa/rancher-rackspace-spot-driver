---
hide:
  - navigation
---

<div class="rs-hero">
  <div class="rs-hero__header">
    <img src="rackspace-spot-icon.svg" alt="Rackspace Spot Logo" class="rs-hero__logo" />
    <div class="rs-hero__badge-container">
      <span class="rs-hero__badge">Rancher UI Extension</span>
      <span class="rs-hero__badge rs-hero__badge--neutral">Rancher v2.10+</span>
      <span class="rs-hero__badge rs-hero__badge--neutral">Helm v3</span>
    </div>
  </div>
  <h1 class="rs-hero__title">Rackspace Spot for Rancher</h1>
  <p class="rs-hero__lead">
    A native Rancher Dashboard extension and cluster driver to provision, import, and manage Rackspace Spot Kubernetes clusters (&ldquo;Cloudspaces&rdquo;) with configurable spot bidding, node pool autoscaling, and on-demand capacity.
  </p>

  <div class="rs-repo-card">
    <div class="rs-repo-card__label">
      <span>Extension Repository URL</span>
      <span class="rs-repo-card__tag">Rancher Helm Catalog</span>
    </div>
    <div class="rs-repo-card__url-box">
      https://sharmasecureservicesusa.github.io/rancher-rackspace-spot-driver
    </div>
    <p class="rs-repo-card__instructions">
      Paste this repository URL into Rancher under <strong>☰ &rarr; Extensions &rarr; &vellip; &rarr; Manage Extension Repositories &rarr; Create</strong>.
    </p>
  </div>
</div>

## Key Capabilities

<div class="rs-grid">
  <div class="rs-card">
    <div class="rs-card__icon">&#128640;</div>
    <h3 class="rs-card__title">1-Click Cluster Creation</h3>
    <p class="rs-card__text">Deploy fully managed Spot Cloudspaces across all supported regions directly from the Rancher Cluster Creation wizard.</p>
  </div>
  <div class="rs-card">
    <div class="rs-card__icon">&#128260;</div>
    <h3 class="rs-card__title">Zero-Downtime Cluster Import</h3>
    <p class="rs-card__text">Adopt existing Cloudspaces into Rancher management without reprovisioning, workload disruption, or state loss.</p>
  </div>
  <div class="rs-card">
    <div class="rs-card__icon">&#127991;&#65039;</div>
    <h3 class="rs-card__title">Configurable Spot Bidding</h3>
    <p class="rs-card__text">Specify maximum hourly bid prices per node. Spot automatically provisions capacity when market prices are at or below your bid.</p>
  </div>
  <div class="rs-card">
    <div class="rs-card__icon">&#128200;</div>
    <h3 class="rs-card__title">Node Pool Autoscaling</h3>
    <p class="rs-card__text">Configure minimum and maximum bounds for automatic cluster scaling as application workloads fluctuate.</p>
  </div>
  <div class="rs-card">
    <div class="rs-card__icon">&#128737;&#65039;</div>
    <h3 class="rs-card__title">Hybrid On-Demand Pools</h3>
    <p class="rs-card__text">Mix stable, non-preemptible on-demand nodes for critical system workloads with low-cost spot nodes for compute.</p>
  </div>
  <div class="rs-card">
    <div class="rs-card__icon">&#9889;</div>
    <h3 class="rs-card__title">GPU-Accelerated Instances</h3>
    <p class="rs-card__text">Enable hardware acceleration with a single toggle for AI, machine learning, and compute-intensive cloudspaces.</p>
  </div>
</div>

---

## Prerequisites

Before installing the extension, ensure your environment meets the following requirements:

| Component | Minimum Version / Requirement | Notes |
|---|---|---|
| **Rancher** | v2.10 or later | Requires Rancher Dashboard v2.10+ with extension support enabled |
| **Rackspace Spot Account** | Active account | At least one Organization must be created in the Spot Console |
| **Spot Refresh Token** | Valid API Refresh Token | Stored securely as a Kubernetes secret inside Rancher |

??? tip "How to generate a Rackspace Spot Refresh Token"
    **Via the Spot Web Console (Recommended):**

    1. Sign in to the [Rackspace Spot Console](https://spot.rackspace.com).
    2. In the left navigation, go to **Account &rarr; API Access**.
    3. Click **Get new token**, assign it a descriptive name (e.g. `rancher-driver`), and copy the secret token.

    **Via the `spotctl` CLI:**

    ```bash
    # Run interactive setup to configure your token and default organization
    spotctl configure
    ```

    Keep your refresh token ready &mdash; you will paste it into the Rancher cluster creation form.

---

## Installation Guide

Follow these steps to install the UI extension and cluster driver into your Rancher management cluster.

<div class="rs-step">
  <div class="rs-step__header">
    <span class="rs-step__number">1</span>
    <h3 class="rs-step__title">Add the Extension Repository</h3>
  </div>
  <p>In the Rancher Dashboard, navigate to <strong>☰ &rarr; Extensions</strong>.</p>
  <ol>
    <li>Click the top-right menu <strong>&vellip; &rarr; Manage Extension Repositories</strong>.</li>
    <li>Click <strong>Create</strong> and enter the repository details:</li>
  </ol>

  <table>
    <thead>
      <tr>
        <th>Field</th>
        <th>Value</th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <td><strong>Name</strong></td>
        <td><code>rackspace-spot</code></td>
      </tr>
      <tr>
        <td><strong>URL</strong></td>
        <td><code>https://sharmasecureservicesusa.github.io/rancher-rackspace-spot-driver</code></td>
      </tr>
    </tbody>
  </table>

  <p>Click <strong>Create</strong> to save the repository.</p>
</div>

<div class="rs-step">
  <div class="rs-step__header">
    <span class="rs-step__number">2</span>
    <h3 class="rs-step__title">Install the Rackspace Spot Extension</h3>
  </div>
  <p>Once the repository is synced, go to <strong>☰ &rarr; Extensions &rarr; Available</strong>.</p>
  <ol>
    <li>Locate the <strong>Rackspace Spot</strong> card in the list of available extensions.</li>
    <li>Click <strong>Install</strong> and accept the extension installation prompt.</li>
  </ol>

  <img src="ui.png" alt="Rackspace Spot extension installed in Rancher" class="rs-screenshot" />
  <p class="rs-screenshot-caption">Rackspace Spot extension appearing in Rancher Extensions management</p>

  <p>Rancher installs the underlying Helm chart, which registers both the <code>UIPlugin</code> (loading the Vue dashboard component) and the <code>KontainerDriver</code> binary. The driver transitions to <strong>Active</strong> within ~30 seconds.</p>
</div>

<div class="rs-step">
  <div class="rs-step__header">
    <span class="rs-step__number">3</span>
    <h3 class="rs-step__title">Verify Driver Status</h3>
  </div>
  <p>To confirm the driver is active, navigate to <strong>☰ &rarr; Cluster Management &rarr; Drivers &rarr; Cluster Drivers</strong>.</p>
  <p>Verify that <strong>rackspacespot</strong> is listed with status <span class="rs-pill rs-pill--required" style="background:#f0fdf4; color:#15803d; border-color:#bbf7d0;">Active</span>.</p>
</div>

---

## Cluster Management Workflows

=== "Create a New Cluster"

    1. In Rancher, navigate to **☰ &rarr; Cluster Management &rarr; Clusters &rarr; Create**.
    2. Under **Hosted**, select **Rackspace Spot** from the provider list.
    3. Enter your **Organization** and paste your **Refresh Token**.
    4. Choose your target **Region**, Kubernetes version, CNI plugin, and configure your Spot and optional On-Demand node pools.
    5. Click **Create**.

    <img src="create.png" alt="Cluster creation form in Rancher" class="rs-screenshot" />
    <p class="rs-screenshot-caption">Rackspace Spot cluster configuration form inside Rancher Dashboard</p>

    Rancher coordinates with the Spot API to provision the Cloudspace control plane and node pools. The cluster progresses through `Provisioning &rarr; Waiting &rarr; Active` as nodes join (typically 5&ndash;10 minutes).

=== "Import an Existing Cluster"

    If you already have a Cloudspace provisioned in Rackspace Spot and want to manage it in Rancher:

    1. Navigate to **☰ &rarr; Cluster Management &rarr; Clusters &rarr; Create &rarr; Rackspace Spot**.
    2. Enter your **Organization** and **Refresh Token**.
    3. Set **Cluster Name** to the **exact name** of your existing Cloudspace.
    4. Check the box labeled **Import existing cluster**.
    5. Click **Create**.

    The driver interrogates the Spot API, reads the live Cloudspace configuration, and registers it in Rancher without modifying or rebooting existing infrastructure.

    !!! info "Non-Destructive Import"
        Importing is a one-time create action. If you later remove an imported cluster from Rancher, the underlying Cloudspace and nodes in Rackspace Spot are **preserved intact**.

=== "Upgrade the Extension"

    When a new release of the extension is published:

    **Via Rancher Dashboard:**

    Navigate to **☰ &rarr; Extensions &rarr; Installed &rarr; Rackspace Spot &rarr; &vellip; &rarr; Upgrade**.

    **Via Helm CLI:**

    ```bash
    helm repo update rackspace-spot
    helm upgrade rackspacespot rackspace-spot/rackspacespot \
      --namespace cattle-ui-plugin-system
    ```

---

## Configuration Reference

The following options are configured via the Rancher cluster creation and edit forms.

### Authentication

| Form Field | Driver Parameter | Type | Required | Description |
|---|---|---|---|---|
| **Refresh Token** | `rackspace-spot-refresh-token` | String | <span class="rs-pill rs-pill--required">Required</span> | Your Rackspace Spot API refresh token (stored as a secret) |
| **Organization** | `rackspace-spot-organization` | String | <span class="rs-pill rs-pill--required">Required</span> | The Rackspace Spot organization slug |

### Cluster Settings

| Form Field | Driver Parameter | Default | Description |
|---|---|---|---|
| **Region** | `rackspace-spot-region` | &mdash; | Spot region (e.g. `us-east-iad-1`, `us-central-dfw-1`, `ap-south-bom-1`) |
| **Kubernetes Version** | `kubernetes-version` | `1.33.0` | Kubernetes version for the Cloudspace control plane |
| **CNI Plugin** | `cni` | `calico` | Container network interface: `calico`, `cilium`, or `byocni` |
| **GPU Acceleration** | `gpu-enabled` | `false` | Enable GPU instance scheduling on the Cloudspace |
| **Preemption Webhook** | `preemption-webhook-url` | &mdash; | Optional webhook URL triggered before spot instances are reclaimed |

### Spot Node Pool

A spot pool is always created. Spot nodes are preemptible and billed at spot market rates up to your bid ceiling.

| Form Field | Driver Parameter | Default | Description |
|---|---|---|---|
| **Pool Name** | `spot-node-pool-name` | *(Auto UUID)* | Name identifier for the spot pool |
| **Server Class** | `spot-server-class` | `gp.vs1.medium-iad` | Hardware instance class (CPU / RAM specification) |
| **Node Count** | `spot-node-count` | `3` | Desired initial number of spot worker nodes |
| **Bid Price** | `spot-bid-price` | `0.01` | Maximum price per node-hour (USD) |
| **Enable Autoscaling** | `spot-autoscaling-enabled` | `false` | Toggle automated cluster node autoscaling |
| **Minimum Nodes** | `spot-autoscaling-min-nodes` | `1` | Autoscaling floor |
| **Maximum Nodes** | `spot-autoscaling-max-nodes` | `10` | Autoscaling ceiling |

### On-Demand Node Pool (Optional)

On-demand nodes provide non-preemptible capacity ideal for stateful workloads and cluster-critical daemonsets.

| Form Field | Driver Parameter | Default | Description |
|---|---|---|---|
| **Enable On-Demand** | `on-demand-enabled` | `false` | Provision a dedicated on-demand pool |
| **Pool Name** | `on-demand-node-pool-name` | *(Auto UUID)* | Name identifier for the on-demand pool |
| **Server Class** | `on-demand-server-class` | &mdash; | Hardware instance class for on-demand nodes |
| **Node Count** | `on-demand-node-count` | `1` | Desired number of on-demand nodes |
| **Max Hourly Price** | `on-demand-price-per-hour` | &mdash; | Maximum allowable on-demand price per node-hour |

---

## Operational Notes

!!! warning "Upstream Spot API Specifications"
    - **High Availability (HA) Control Plane**: Rackspace Spot Cloudspaces currently provide a single managed control plane node.
    - **Kubernetes Version Upgrades**: Control plane upgrades must be triggered via the native [Rackspace Spot Console](https://spot.rackspace.com).

---

## Helpful Resources

- [Rackspace Spot Console](https://spot.rackspace.com) &mdash; Manage accounts, organizations, and view live market prices
- [spotctl CLI](https://github.com/rackspace-spot/spotctl) &mdash; Official CLI for Rackspace Spot
- [Rancher UI Extensions Documentation](https://extensions.rancher.io) &mdash; Overview of Rancher extension architecture
- [GitHub Repository](https://github.com/sharmasecureservicesusa/rancher-rackspace-spot-driver) &mdash; Source code, releases, and issue tracking
