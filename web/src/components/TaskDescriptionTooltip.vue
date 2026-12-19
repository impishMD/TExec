<template>
  <v-tooltip
    v-if="activator && (text || message)"
    :activator="activator"
    bottom
    :open-delay="250"
    max-width="min(420px, calc(100vw - 32px))"
  >
    <div class="TaskDescriptionTooltip" role="tooltip">
      <strong v-if="title">{{ title }}</strong>
      <div v-if="text" class="TaskDescriptionTooltip__text">{{ text }}</div>
      <div v-if="message" class="TaskDescriptionTooltip__message">{{ message }}</div>
    </div>
  </v-tooltip>
</template>

<script>
export default {
  props: {
    description: String,
    title: String,
    message: String,
  },
  data() {
    return { activator: null };
  },
  computed: {
    text() {
      return this.description?.trim();
    },
  },
  mounted() {
    // Keep the link, list item or draggable card as the focus and hover target.
    this.activator = this.$el.parentElement;
  },
};
</script>

<style scoped>
.TaskDescriptionTooltip {
  overflow-wrap: anywhere;
}

.TaskDescriptionTooltip__text {
  white-space: pre-wrap;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 10;
  overflow: hidden;
}

.TaskDescriptionTooltip__text + .TaskDescriptionTooltip__message {
  border-top: 1px solid currentColor;
  margin-top: 6px;
  padding-top: 6px;
}
</style>
