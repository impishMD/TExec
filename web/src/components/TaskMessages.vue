<template>
  <v-menu v-if="total" v-model="open" offset-y bottom :close-on-content-click="false"
    :max-width="640" content-class="task-message-popover">
    <template v-slot:activator="{ on, attrs }">
      <v-chip small outlined link color="primary" v-bind="attrs" v-on="on" @click.stop
        :aria-label="label" :title="label" data-testid="task-messages">
        <v-icon small left>mdi-message-text-outline</v-icon>
        {{ output ? label : total }}
      </v-chip>
    </template>
    <v-card role="dialog" :aria-label="label" data-testid="task-message-popup">
      <v-card-title class="text-subtitle-1">
        {{ label }}
        <v-spacer />
        <CopyClipboardButton v-if="messages.length" :text="text" />
        <v-btn icon :aria-label="$t('close')" @click="open = false">
          <v-icon>mdi-close</v-icon>
        </v-btn>
      </v-card-title>
      <v-progress-linear v-if="loading" indeterminate />
      <v-card-text class="texec-scrollbar">
        <div v-if="error" class="error--text">{{ error }}</div>
        <pre v-for="(record, i) in messages" :key="i">{{ record.output }}</pre>
      </v-card-text>
    </v-card>
  </v-menu>
</template>

<script>
import axios from 'axios';
import { getErrorMessage } from '@/lib/error';
import CopyClipboardButton from '@/components/CopyClipboardButton.vue';

export default {
  components: { CopyClipboardButton },
  props: {
    count: { type: Number, default: 0 },
    projectId: Number,
    taskId: Number,
    output: { type: Array, default: null },
  },
  data() {
    return {
      open: false, loading: false, error: '', records: [], requestId: 0,
    };
  },
  computed: {
    messages() { return (this.output || this.records).filter((record) => record.debug); },
    total() { return this.output ? this.messages.length : this.count; },
    label() { return `${this.$t('taskMessages')} (${this.total})`; },
    text() { return this.messages.map((record) => record.output).join('\n'); },
  },
  watch: {
    open(value) { if (value) this.load(); },
    count() { if (this.open) this.load(); },
    taskId() { this.reset(); },
    projectId() { this.reset(); },
  },
  beforeDestroy() { this.requestId += 1; },
  methods: {
    reset() {
      this.requestId += 1;
      this.open = false;
      this.records = [];
      this.loading = false;
      this.error = '';
    },
    async load() {
      if (this.output) return;
      this.requestId += 1;
      const requestId = this.requestId;
      this.error = '';
      this.loading = true;
      try {
        const response = await axios.get(
          `/api/project/${this.projectId}/tasks/${this.taskId}/output?debug=true`,
        );
        if (requestId === this.requestId) this.records = response.data || [];
      } catch (err) {
        if (requestId === this.requestId) this.error = getErrorMessage(err);
      } finally {
        if (requestId === this.requestId) this.loading = false;
      }
    },
  },
};
</script>

<style lang="scss">
.task-message-popover {
  width: min(640px, calc(100vw - 24px));
  max-width: calc(100vw - 24px) !important;
  .v-card { background: var(--texec-surface) !important; }
  .v-card__text { max-height: 50dvh; overflow: auto; }
  pre {
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    color: var(--texec-text);
    padding: 10px 0;
  }
  pre + pre { border-top: 1px solid var(--texec-border); }
}
</style>
