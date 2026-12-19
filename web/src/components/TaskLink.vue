<template>
  <span>
    <v-icon
        v-if="status != null"
        small
        class="mr-1"
        :color="statusColor"
    >
      mdi-{{ statusIcon }}
    </v-icon>

    <span v-if="disabled">{{ label }}</span>

    <a
      v-else
      role="button"
      tabindex="0"
      :aria-label="[label, description, tooltip].filter(Boolean).join(', ')"
      :class="{ 'task-link-with-tooltip': tooltip || description }"
      @click="showTaskLog()"
      @keydown.enter.prevent="showTaskLog()"
      @keydown.space.prevent="showTaskLog()"
    >
      {{ label }}
      <TaskDescriptionTooltip
        v-if="description || tooltip"
        :description="description"
        :message="tooltip"
      />
    </a>
  </span>
</template>
<style lang="scss">

@import '~vuetify/src/styles/settings/_colors.scss';

.task-link-with-tooltip {
  text-decoration: underline !important;
  text-decoration-style: dashed !important;
  text-decoration-color: gray !important;
}

a.task-link-with-tooltip {
  &:hover {
    text-decoration-style: solid !important;
    text-decoration-color: map-deep-get($blue, 'darken-2') !important;
  }
}

</style>
<script>
import EventBus from '@/event-bus';
import TaskDescriptionTooltip from '@/components/TaskDescriptionTooltip.vue';

export default {
  components: { TaskDescriptionTooltip },
  props: {
    label: String,
    description: String,
    tooltip: String,
    taskId: Number,
    disabled: Boolean,
    status: String,
  },
  computed: {
    statusColor() {
      switch (this.status) {
        case 'success':
          return 'success';
        case 'error':
          return 'red';
        default:
          return 'gray';
      }
    },
    statusIcon() {
      switch (this.status) {
        case 'success':
          return 'check';
        case 'error':
          return 'close';
        default:
          return 'clock-time-three-outline';
      }
    },
  },
  methods: {
    showTaskLog() {
      EventBus.$emit('i-show-task', {
        taskId: this.taskId,
      });
    },
  },
};
</script>
