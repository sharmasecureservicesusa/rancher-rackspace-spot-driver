<template>
  <CruResource
    :mode="mode"
    :resource="value"
    :errors="errors"
    :validation-passed="validationPassed"
    @finish="save"
    @cancel="cancel"
  >
    <Banner
      v-if="errors.length"
      color="error"
      :label="errors.join(' | ')"
    />

    <!-- ── Cluster name ───────────────────────────────────── -->
    <div class="row mb-20">
      <div class="col span-6">
        <LabeledInput
          v-model:value="clusterName"
          label="Cluster Name"
          :required="true"
          :mode="mode"
        />
      </div>
    </div>

    <!-- ── Authentication ─────────────────────────────────── -->
    <div class="section-header">
      <h3 class="section-title">Authentication</h3>
      <p class="section-desc">Rackspace Spot organization credentials and API access credentials.</p>
    </div>
    <div class="row">
      <div class="col span-6">
        <LabeledInput
          v-model:value="config.rackspaceSpotOrganization"
          label="Organization"
          placeholder="your-org-name"
          :required="true"
          :mode="mode"
        />
      </div>
      <div class="col span-6">
        <LabeledInput
          v-model:value="config.rackspaceSpotRefreshToken"
          label="Refresh Token"
          type="password"
          :placeholder="mode === 'edit' ? 'Leave blank to keep the stored token' : 'Rackspace Spot refresh token'"
          :required="mode === 'create'"
          :mode="mode"
        />
      </div>
    </div>

    <!-- ── Import mode ───────────────────────────────────────── -->
    <div class="row mt-20">
      <div class="col span-12">
        <!-- mode forced to 'view' in edit mode: import is a one-time create-time action -->
        <Checkbox
          v-model:value="config.importExistingCluster"
          label="Import existing cluster"
          :mode="mode === 'edit' ? 'view' : mode"
        />
      </div>
    </div>
    <div v-if="config.importExistingCluster" class="row mt-10">
      <div class="col span-6">
        <LabeledInput
          v-model:value="config.importCloudspaceName"
          label="Cloudspace Name"
          placeholder="exact-cloudspace-name"
          :required="true"
          :mode="mode === 'edit' ? 'view' : mode"
        />
        <div class="info-callout mt-10">
          <strong>Import Note:</strong> Enter the exact name of the existing Rackspace Spot cloudspace to import. Node pool configuration will be discovered directly from the live cloudspace.
        </div>
      </div>
    </div>

    <!-- ── Cluster (hidden during import create — shown in edit so users can adjust after import) ── -->
    <template v-if="!config.importExistingCluster || mode === 'edit'">
      <div class="section-header mt-25">
        <h3 class="section-title">Cluster Settings</h3>
        <p class="section-desc">Target region, Kubernetes version, and container network interface.</p>
      </div>
      <div class="row">
        <div class="col span-4">
          <LabeledSelect
            v-model:value="config.rackspaceSpotRegion"
            label="Region"
            :options="regionOptions"
            :required="true"
            :mode="mode === 'edit' ? 'view' : mode"
          />
        </div>
        <div class="col span-4">
          <LabeledSelect
            v-model:value="config.kubernetesVersion"
            label="Kubernetes Version"
            :options="k8sVersionOptions"
            :mode="mode === 'edit' ? 'view' : mode"
          />
        </div>
        <div class="col span-4">
          <LabeledSelect
            v-model:value="config.cni"
            label="CNI"
            :options="cniOptions"
            :mode="mode === 'edit' ? 'view' : mode"
          />
        </div>
      </div>
      <div class="row mt-15">
        <div class="col span-4">
          <LabeledInput
            v-model:value="config.preemptionWebhookUrl"
            label="Preemption Webhook URL"
            placeholder="https://..."
            :mode="mode"
          />
        </div>
        <div class="col span-4 flex-center">
          <Checkbox
            v-model:value="config.gpuEnabled"
            label="Enable GPU support"
            :mode="mode === 'edit' ? 'view' : mode"
          />
        </div>
      </div>
    </template>
    <!-- ── Node pools (hidden during import create — shown in edit so users can manage pools) ── -->
    <template v-if="!config.importExistingCluster || mode === 'edit'">
      <!-- ── Spot Node Pools ───────────────────────────────── -->
      <div class="section-header mt-25">
        <h3 class="section-title">Spot Node Pools</h3>
        <p class="section-desc">Preemptible worker nodes billed at current spot market rates up to your hourly bid ceiling.</p>
      </div>

      <div class="mb-10">
        <Checkbox
          v-model:value="config.disablePrimarySpotPool"
          label="Disable primary manual spot pool (use Autopilot capacity instead)"
          :mode="mode"
        />
      </div>

      <!-- ── Primary spot pool ─────────────────────────────── -->
      <div v-if="!config.disablePrimarySpotPool" class="pool-card mt-15">
        <div class="pool-card-header">
          <div class="pool-badge-wrapper">
            <span class="pool-badge pool-badge--spot">Spot Pool 1 (Primary)</span>
          </div>
        </div>
        <div class="row mt-10">
          <div class="col span-4">
            <LabeledSelect
              v-model:value="config.spotServerClass"
              label="Server Class"
              :options="serverClassOptions"
              :taggable="true"
              :mode="mode"
            />
          </div>
          <div class="col span-4">
            <LabeledInput
              v-model:value="config.spotNodeCount"
              label="Node Count"
              type="number"
              :min="0"
              :mode="mode"
            />
          </div>
          <div class="col span-4">
            <LabeledInput
              v-model:value="config.spotBidPrice"
              label="Bid Price (USD/hr)"
              placeholder="0.01"
              type="number"
              :min="0.01"
              step="any"
              :required="true"
              :mode="mode"
            />
          </div>
        </div>
        <div class="row mt-15">
          <div class="col span-4 flex-center">
            <Checkbox
              v-model:value="config.spotAutoscalingEnabled"
              :label="primaryAutoscalingDisabled ? 'Enable Autoscaling (another pool has autoscaling)' : 'Enable Autoscaling'"
              :disabled="primaryAutoscalingDisabled"
              :mode="mode"
            />
          </div>
          <template v-if="config.spotAutoscalingEnabled">
            <div class="col span-4">
              <LabeledInput
                v-model:value="config.spotAutoscalingMinNodes"
                label="Min Nodes"
                type="number"
                :min="0"
                :mode="mode"
              />
            </div>
            <div class="col span-4">
              <LabeledInput
                v-model:value="config.spotAutoscalingMaxNodes"
                label="Max Nodes"
                type="number"
                :min="1"
                :mode="mode"
              />
            </div>
          </template>
        </div>
      </div>

      <!-- ── Additional spot pools ─────────────────────────── -->
      <div
        v-for="(pool, idx) in additionalSpotPools"
        :key="idx"
        class="pool-card mt-15"
      >
        <div class="pool-card-header">
          <div class="pool-badge-wrapper">
            <span class="pool-badge pool-badge--spot">Spot Pool {{ idx + 2 }}</span>
          </div>
          <button
            class="btn btn-sm btn-danger btn-remove-pool"
            type="button"
            @click="removeSpotPool(idx)"
          >
            Remove
          </button>
        </div>
        <div class="row mt-10">
          <div class="col span-4">
            <LabeledSelect
              v-model:value="pool.serverClass"
              label="Server Class"
              :options="serverClassOptions"
              :taggable="true"
              :mode="mode"
            />
          </div>
          <div class="col span-4">
            <LabeledInput
              v-model:value="pool.nodeCount"
              label="Node Count"
              type="number"
              :min="0"
              :mode="mode"
            />
          </div>
          <div class="col span-4">
            <LabeledInput
              v-model:value="pool.bidPrice"
              label="Bid Price (USD/hr)"
              placeholder="0.01"
              type="number"
              :min="0.01"
              step="any"
              :required="true"
              :mode="mode"
            />
          </div>
        </div>
        <div class="row mt-15">
          <div class="col span-4 flex-center">
            <Checkbox
              v-model:value="pool.autoscaling"
              :label="autoscalingPoolCount >= 1 && !pool.autoscaling ? 'Enable Autoscaling (another pool has autoscaling)' : 'Enable Autoscaling'"
              :disabled="autoscalingPoolCount >= 1 && !pool.autoscaling"
              :mode="mode"
            />
          </div>
          <template v-if="pool.autoscaling">
            <div class="col span-4">
              <LabeledInput
                v-model:value="pool.minNodes"
                label="Min Nodes"
                type="number"
                :min="0"
                :mode="mode"
              />
            </div>
            <div class="col span-4">
              <LabeledInput
                v-model:value="pool.maxNodes"
                label="Max Nodes"
                type="number"
                :min="1"
                :mode="mode"
              />
            </div>
          </template>
        </div>
      </div>

      <div class="mt-15">
        <button
          class="btn btn-sm btn-primary btn-add-pool"
          type="button"
          @click="addSpotPool"
        >
          + Add Spot Pool
        </button>
      </div>

      <!-- ── Autopilot Pools ───────────────────────────────── -->
      <div class="section-header mt-25">
        <h3 class="section-title">Autopilot Pools</h3>
        <p class="section-desc">Request total vCPU capacity within an hourly budget. Rackspace selects optimal server classes and manages bids automatically.</p>
      </div>

      <div v-for="(pool, idx) in autopilotPools" :key="pool.name || idx" class="pool-card mt-15">
        <div class="pool-card-header">
          <div class="pool-badge-wrapper">
            <span class="pool-badge pool-badge--autopilot">Autopilot Pool {{ idx + 1 }}</span>
          </div>
          <button v-if="mode !== 'view'" class="btn btn-sm btn-danger btn-remove-pool" type="button" @click="autopilotPools.splice(idx, 1)">Remove</button>
        </div>
        <div class="row mt-10">
          <div class="col span-4">
            <LabeledInput v-model:value="pool.vcpus" label="Total vCPUs" type="number" :min="1" :mode="mode" />
          </div>
          <div class="col span-4">
            <LabeledSelect v-model:value="pool.memoryPerVCPU" label="Memory per vCPU (GB)" :options="['any', '2', '4', '8']" :mode="mode" />
          </div>
          <div class="col span-4">
            <LabeledInput v-model:value="pool.budgetPerHour" label="Pool Budget (USD/hr)" type="number" :min="0.01" step="any" :required="true" :mode="mode" />
          </div>
        </div>
        <div class="row mt-15">
          <div class="col span-6">
            <LabeledInput v-model:value="pool.minVCPUsPerNode" label="Min vCPUs per Node (0 = unset)" type="number" :min="0" :mode="mode" />
          </div>
          <div class="col span-6">
            <LabeledInput v-model:value="pool.maxVCPUsPerNode" label="Max vCPUs per Node (0 = unset)" type="number" :min="0" :mode="mode" />
          </div>
        </div>
      </div>
      <button v-if="mode !== 'view'" class="btn btn-sm btn-primary btn-add-pool mt-15" type="button" @click="addAutopilotPool">+ Add Autopilot Pool</button>

      <!-- ── On-Demand Node Pool ─────────────────────────────── -->
      <div class="section-header mt-25">
        <h3 class="section-title">On-Demand Pool</h3>
        <p class="section-desc">Add non-preemptible capacity for critical stateful services. One on-demand pool is supported per Cloudspace.</p>
      </div>

      <div v-if="config.onDemandEnabled" class="pool-card mt-15">
        <div class="pool-card-header">
          <div class="pool-badge-wrapper">
            <span class="pool-badge pool-badge--ondemand">On-Demand Pool</span>
          </div>
          <button
            v-if="mode !== 'view'"
            class="btn btn-sm btn-danger btn-remove-pool"
            type="button"
            @click="config.onDemandEnabled = false"
          >
            Remove
          </button>
        </div>
        <div class="row mt-10">
          <div class="col span-4">
            <LabeledSelect
              v-model:value="config.onDemandServerClass"
              label="Server Class"
              :options="serverClassOptions"
              :taggable="true"
              :mode="mode"
            />
          </div>
          <div class="col span-4">
            <LabeledInput
              v-model:value="config.onDemandNodeCount"
              label="Node Count"
              type="number"
              :min="0"
              :mode="mode"
            />
          </div>
          <div class="col span-4">
            <LabeledInput
              v-model:value="config.onDemandPricePerHour"
              label="Price Per Hour (USD)"
              placeholder="0.00"
              :mode="mode"
            />
          </div>
        </div>
      </div>
      <button
        v-if="!config.onDemandEnabled && mode !== 'view'"
        class="btn btn-sm btn-primary btn-add-pool mt-15"
        type="button"
        @click="config.onDemandEnabled = true"
      >
        + Add On-Demand Pool
      </button>
    </template>
  </CruResource>
</template>

<script>
import { defineComponent } from 'vue';
import CruResource       from '@shell/components/CruResource';
import Banner            from '@components/Banner/Banner';
import LabeledInput      from '@components/Form/LabeledInput/LabeledInput';
import LabeledSelect     from '@shell/components/form/LabeledSelect';
import Checkbox          from '@components/Form/Checkbox/Checkbox';

import { normalizeManualSpotConfig, validateSpotBids } from '../bids.mjs';
import { normalizeAutopilotPools, validateAutopilotPools } from '../autopilot.mjs';

import catalog from '../../../../driver/catalog.json';
import { regionOptions, versionOptions, cniOptions, serverClassOptions, defaultServerClass } from '../catalog.mjs';

const DRIVER = 'rackspacespot';

const DEFAULTS = {
  driverName:              DRIVER,
  rackspaceSpotRegion:     catalog.defaults.region,
  kubernetesVersion:       catalog.defaults.kubernetesVersion,
  cni:                     catalog.defaults.cni,
  disablePrimarySpotPool: false,
  gpuEnabled:              false,
  importExistingCluster:   false,
  importCloudspaceName:    '',
  spotServerClass:         catalog.defaults.serverClass,
  spotNodeCount:           3,
  spotBidPrice:            '0.01',
  spotAutoscalingEnabled:  false,
  spotAutoscalingMinNodes: 1,
  spotAutoscalingMaxNodes: 10,
  onDemandEnabled:         false,
  onDemandServerClass:     catalog.defaults.serverClass,
  onDemandNodeCount:       1,
};

function emptyPool() {
  return {
    serverClass:  '',
    nodeCount:    1,
    bidPrice:     '0.01',
    autoscaling:  false,
    minNodes:     1,
    maxNodes:     10,
  };
}

export default defineComponent({
  name: 'CruRackspaceSpot',

  components: {
    CruResource,
    Banner,
    LabeledInput,
    LabeledSelect,
    Checkbox,
  },

  props: {
    value: {
      type:    Object,
      default: () => ({}),
    },
    mode: {
      type:    String,
      default: 'create',
    },
  },

  emits: ['update:value'],

  data() {
    // In edit mode value is a Steve provisioning.cattle.io.cluster; config lives on mgmt.
    // In create mode it may be a plain object or newly constructed Steve resource.
    const raw = this.value?.rackspacespotEngineConfig
      || this.value?.mgmt?.spec?.genericEngineConfig
      || {};
    let additionalSpotPools = [];
    if (raw.additionalSpotPools) {
      try {
        additionalSpotPools = JSON.parse(raw.additionalSpotPools);
      } catch (e) {}
    }
    const config = { ...DEFAULTS, ...raw };
    if (this.mode === 'create') {
      if (!raw.spotServerClass) config.spotServerClass = defaultServerClass(catalog, config.rackspaceSpotRegion);
      if (!raw.onDemandServerClass) config.onDemandServerClass = defaultServerClass(catalog, config.rackspaceSpotRegion);
    }
    return {
      clusterName: this.value?.displayName
        || this.value?.spec?.displayName
        || this.value?.name
        || this.value?.metadata?.name
        || '',
      config,
      autopilotPools: raw.autopilotPools ? JSON.parse(raw.autopilotPools) : [],
      additionalSpotPools,
      errors:               [],
    };
  },

  computed: {
    validationPassed() {
      return !!(this.clusterName && (this.mode === 'edit' || this.config.rackspaceSpotRefreshToken) && this.config.rackspaceSpotOrganization);
    },
    autoscalingPoolCount() {
      return (!this.config.disablePrimarySpotPool && this.config.spotAutoscalingEnabled ? 1 : 0)
        + this.additionalSpotPools.filter(p => p.autoscaling).length;
    },
    primaryAutoscalingDisabled() {
      return this.autoscalingPoolCount >= 1 && !this.config.spotAutoscalingEnabled;
    },
    regionOptions() {
      return regionOptions(catalog, this.config.rackspaceSpotRegion);
    },
    k8sVersionOptions() {
      return versionOptions(catalog, this.config.kubernetesVersion);
    },
    cniOptions() {
      return cniOptions(catalog, this.config.cni);
    },
    serverClassOptions() {
      const current = this.mode === 'create' ? [] : [this.config.spotServerClass, this.config.onDemandServerClass, ...this.additionalSpotPools.map(pool => pool.serverClass)];
      return serverClassOptions(catalog, this.config.rackspaceSpotRegion, current);
    },
  },

  async created() {
    if (this.mode !== 'create') return;
    try {
      const secret = await this.$store.dispatch('management/find', {
        type: 'secret',
        id:   'cattle-system/rackspace-spot-credentials',
      });
      if (!this.config.rackspaceSpotOrganization && secret?.data?.org) {
        this.config.rackspaceSpotOrganization = atob(secret.data.org);
      }
      if (!this.config.rackspaceSpotRefreshToken && secret?.data?.refreshToken) {
        this.config.rackspaceSpotRefreshToken = atob(secret.data.refreshToken);
      }
    } catch (_) {
      // Secret absent or no permission — silent fallback, fields stay blank
    }
  },

  watch: {
    'config.rackspaceSpotRegion'(newRegion, oldRegion) {
      if (this.mode !== 'create' || newRegion === oldRegion) return;
      this.config.spotServerClass = defaultServerClass(catalog, newRegion);
      this.config.onDemandServerClass = defaultServerClass(catalog, newRegion);
      this.additionalSpotPools.forEach(p => { p.serverClass = ''; });
    },
  },

  methods: {
    addAutopilotPool() {
      this.autopilotPools.push({ name: crypto.randomUUID(), vcpus: 8, memoryPerVCPU: 'any', budgetPerHour: '0.10', minVCPUsPerNode: 0, maxVCPUsPerNode: 0 });
    },

    addSpotPool() {
      this.additionalSpotPools.push(emptyPool());
    },

    removeSpotPool(idx) {
      this.additionalSpotPools.splice(idx, 1);
    },

    async save(btnCb) {
      this.errors = [];

      if (!this.clusterName) {
        this.errors = ['Cluster Name is required'];
        if (btnCb) btnCb(false);
        return;
      }
      if (this.mode !== 'edit' && !this.config.rackspaceSpotRefreshToken) {
        this.errors = ['Refresh Token is required'];
        if (btnCb) btnCb(false);
        return;
      }
      if (!this.config.rackspaceSpotOrganization) {
        this.errors = ['Organization is required'];
        if (btnCb) btnCb(false);
        return;
      }
      if (this.config.importExistingCluster && !this.config.importCloudspaceName) {
        this.errors = ['Cloudspace Name is required when importing an existing cluster'];
        if (btnCb) btnCb(false);
        return;
      }
      if (!this.config.importExistingCluster) {
        if (this.config.onDemandEnabled && !this.config.onDemandServerClass) {
          this.errors = ['On-Demand Server Class is required when the on-demand pool is enabled'];
          if (btnCb) btnCb(false);
          return;
        }
        if (this.autoscalingPoolCount > 1) {
          this.errors = ['Only one spot node pool may have autoscaling enabled per cloudspace (API limit).'];
          if (btnCb) btnCb(false);
          return;
        }
      }

      const autopilotPools = normalizeAutopilotPools(this.autopilotPools);
      if (!this.config.importExistingCluster || this.mode === 'edit') {
        const error = validateSpotBids(this.config, this.additionalSpotPools) || validateAutopilotPools(autopilotPools);
        if (error) {
          this.errors = [error];
          if (btnCb) btnCb(false);
          return;
        }
      }

      try {
        const normalized = normalizeManualSpotConfig(this.config, this.additionalSpotPools);
        const cfg = {
          ...normalized.config,
          autopilotPools: JSON.stringify(autopilotPools),
          additionalSpotPools: JSON.stringify(normalized.additionalSpotPools),
        };

        // An omitted token retains the credential already stored by Rancher.
        if (this.mode === 'edit' && !cfg.rackspaceSpotRefreshToken) {
          delete cfg.rackspaceSpotRefreshToken;
        }

        if (this.value?.id) {
          // mgmtClusterId is the Norman v3 cluster ID (e.g. c-w467n).
          // this.value.id is the Steve provisioning cluster name which is NOT a valid Norman ID.
          const mgmtId = this.value?.mgmtClusterId
            || this.value?.mgmt?.id
            || this.value?.id;
          const existing = await this.$store.dispatch('rancher/find', {
            type: 'cluster',
            id:   mgmtId,
            opt:  { force: true },
          });
          existing.annotations = { ...(existing.annotations || {}), 'ui.rancher/provider': 'rackspacespot' };
          existing.rackspacespotEngineConfig = cfg;
          await existing.save();
        } else {
          const cluster = await this.$store.dispatch('rancher/create', {
            type:                      'cluster',
            name:                      this.clusterName,
            annotations:               { 'ui.rancher/provider': 'rackspacespot' },
            rackspacespotEngineConfig: cfg,
          });
          await cluster.save();
        }

        if (btnCb) btnCb(true);
        this.$router.push({ name: 'c-cluster-manager' });
      } catch (e) {
        this.errors = [e?.message || 'Failed to save cluster'];
        if (btnCb) btnCb(false);
      }
    },

    cancel() {
      this.$router.back();
    },
  },
});
</script>

<style scoped>
/* Section Titles & Descriptions */
.section-header {
  margin-top: 24px;
  margin-bottom: 12px;
}
.section-title {
  font-size: 1.15rem;
  font-weight: 700;
  letter-spacing: -0.01em;
  color: var(--body-text, var(--default-text, #111827));
  margin: 0;
  padding-bottom: 6px;
  border-bottom: 1px solid var(--border, #e5e7eb);
}
.section-desc {
  font-size: 0.85rem;
  color: var(--body-text, var(--default-text, #4b5563));
  opacity: 0.88;
  margin: 6px 0 0 0;
  line-height: 1.5;
}

/* Informational Callouts */
.info-callout {
  background-color: var(--box-bg, #f8fafc);
  border: 1px solid var(--border, #e2e8f0);
  border-left: 4px solid var(--primary, #0075a8);
  border-radius: 6px;
  padding: 10px 14px;
  font-size: 0.85rem;
  color: var(--body-text, var(--default-text, #1e293b));
  line-height: 1.5;
}

/* Pool Cards */
.pool-card {
  background-color: var(--card-bg, var(--box-bg, #fcfcfd));
  border: 1px solid var(--border, #e2e8f0);
  border-radius: 8px;
  padding: 16px 20px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.03);
  transition: border-color 0.18s ease, box-shadow 0.18s ease;
}
.pool-card:hover {
  border-color: var(--primary, #0075a8);
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.05);
}
.pool-card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--border, #f1f5f9);
  margin-bottom: 12px;
}

/* Badges for Pool Types */
.pool-badge-wrapper {
  display: flex;
  align-items: center;
  gap: 8px;
}
.pool-badge {
  display: inline-flex;
  align-items: center;
  padding: 4px 12px;
  font-size: 0.78rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  border-radius: 9999px;
  line-height: 1.2;
}
.pool-badge--spot {
  background-color: rgba(0, 117, 168, 0.12);
  color: var(--primary, #0075a8);
  border: 1px solid rgba(0, 117, 168, 0.35);
}
.pool-badge--autopilot {
  background-color: rgba(124, 58, 237, 0.12);
  color: #7c3aed;
  border: 1px solid rgba(124, 58, 237, 0.35);
}
.pool-badge--ondemand {
  background-color: rgba(16, 185, 129, 0.12);
  color: #059669;
  border: 1px solid rgba(16, 185, 129, 0.35);
}

/* Buttons */
.btn-add-pool {
  font-weight: 600;
  border-radius: 6px;
  padding: 6px 14px;
}
.btn-remove-pool {
  font-size: 0.75rem;
  font-weight: 600;
  padding: 3px 10px;
  border-radius: 4px;
  text-transform: uppercase;
  letter-spacing: 0.03em;
}

/* Utilities */
.flex-center {
  display: flex;
  align-items: center;
}
.mt-5  { margin-top: 5px; }
.mt-10 { margin-top: 10px; }
.mt-15 { margin-top: 15px; }
.mt-20 { margin-top: 20px; }
.mt-25 { margin-top: 25px; }
.mb-10 { margin-bottom: 10px; }
.mb-20 { margin-bottom: 20px; }
</style>
