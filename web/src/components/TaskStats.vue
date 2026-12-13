<template>
  <v-card flat class="texec-stats-card">
    <v-card-title>{{ $t('uiTaskStatus') }}<v-spacer />
      <v-select
        hide-details
        dense
        :items="dateRanges"
        class="mr-6"
        style="max-width: 200px"
        v-model="dateRange"
      />

      <v-select
        hide-details
        dense
        :items="users"
        style="max-width: 200px"
        v-model="user"
      />
    </v-card-title>
    <v-card-text>
      <LineChart :source-data="stats"/>
    </v-card-text>
  </v-card>
</template>
<script>
import axios from 'axios';
import LineChart from '@/components/LineChart.vue';
import taskStats from '@/lib/taskStats';

export default {
  components: { LineChart },

  props: {
    templateId: Number,
    projectId: Number,
  },

  data() {
    return {
      dateRanges: [{
        text: this.$t('uiPastWeek'),
        value: 'last_week',
      }, {
        text: this.$t('uiPastMonth'),
        value: 'last_month',
      }, {
        text: this.$t('uiPastYear'),
        value: 'last_year',
      }],
      users: [{
        text: this.$t('uiAllUsers'),
        value: null,
      }],
      user: null,
      stats: null,
      statsRequest: 0,
      dateRange: 'last_week',
    };
  },

  computed: {
    startDate() {
      const date = new Date();

      switch (this.dateRange) {
        case 'last_year':
          date.setFullYear(date.getFullYear() - 1);
          break;
        case 'last_month':
          date.setDate(date.getDate() - 30);
          break;
        case 'last_week':
        default:
          date.setDate(date.getDate() - 7);
          break;
      }

      return date.toISOString().split('T')[0];
    },
  },

  watch: {
    startDate: 'refreshData',
    user: 'refreshData',
    templateId: 'refreshData',
    projectId() {
      this.user = null;
      this.refreshUsers();
      this.refreshData();
    },
  },

  created() {
    this.refreshUsers();
    this.refreshData();
  },

  methods: {
    async refreshUsers() {
      const { projectId } = this;
      this.users = [{ text: this.$t('uiAllUsers'), value: null }];
      const { data } = await axios.get(`/api/project/${projectId}/users`);
      if (this.projectId === projectId) {
        this.users.push(...data.map((x) => ({ value: x.id, text: x.name })));
      }
    },
    async refreshData() {
      this.statsRequest += 1;
      const request = this.statsRequest;
      this.stats = null;
      let url;

      if (this.templateId) {
        url = `/api/project/${this.projectId}/templates/${this.templateId}/stats?start=${this.startDate}`;
      } else {
        url = `/api/project/${this.projectId}/stats?start=${this.startDate}`;
      }

      if (this.user) {
        url += `&user_id=${this.user}`;
      }

      const rows = (await axios({
        method: 'get',
        url,
        responseType: 'json',
      })).data;
      if (request === this.statsRequest) {
        this.stats = taskStats(rows, this.startDate, new Date().toISOString().slice(0, 10));
      }
    },
  },
};
</script>
