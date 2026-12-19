<template>
  <div class="task-log-records__record">
    <div class="task-log-records__time">
      {{ source.time | formatTime }}
    </div>
    <div v-if="source.debug" class="task-log-records__output task-log-records__debug"
      :aria-label="$t('taskMessages')"><v-icon small color="inherit"
        class="mr-2">mdi-message-text-outline</v-icon>{{ source.output }}</div>
    <div v-else class="task-log-records__output" v-html="$options.filters.formatLog(source.output)">
    </div>
  </div>
</template>
<script>
export default {
  props: {
    index: { // index of current item
      type: Number,
    },
    source: { // here is: {uid: 'unique_1', text: 'abc'}
      type: Object,
      default() {
        return {};
      },
    },
  },
};
</script>
<style scoped>
.task-log-records__debug {
  margin: 3px 0;
  padding: 5px 10px;
  border-inline-start: 3px solid #85dcff;
  background: #102b39;
  color: #d7f4ff;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
</style>
