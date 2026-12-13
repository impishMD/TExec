import { expect } from 'chai';
import { shallowMount } from '@vue/test-utils';
import TaskStats from '@/components/TaskStats.vue';
import taskStats from '@/lib/taskStats';
import mockAxios from './helpers/axiosMock';

describe('Task statistics requests', () => {
  it('discards late data after switching projects and refreshes the template', async () => {
    const http = mockAxios();
    const today = new Date().toISOString().slice(0, 10);
    const row = (success) => [{ date: today, count_by_status: { success } }];
    const flush = () => new Promise((resolve) => { setTimeout(resolve, 0); });
    let finish;
    const delayed = new Promise((resolve) => { finish = resolve; });
    http.respond(({ url }) => {
      if (url.endsWith('/users')) {
        return [{ id: 1, name: url }];
      }
      if (url.includes('/project/1/')) {
        return delayed;
      }
      return row(url.includes('/templates/3/') ? 3 : 2);
    });
    const wrapper = shallowMount(TaskStats, {
      propsData: { projectId: 1 },
      mocks: { $t: (key) => key },
    });
    try {
      await flush();
      await wrapper.setProps({ projectId: 2 });
      await flush();
      expect(wrapper.vm.users[1].text).to.equal('/api/project/2/users');
      expect(wrapper.vm.stats.at(-1).count_by_status.success).to.equal(2);
      await wrapper.setProps({ templateId: 3 });
      await flush();
      finish(row(1));
      await flush();
      expect(wrapper.vm.stats.at(-1).count_by_status.success).to.equal(3);
    } finally {
      wrapper.destroy();
      http.restore();
    }
  });
});

describe('Task statistics daily series', () => {
  it('keeps descending API results once per day without erasing today’s counts', () => {
    const rows = [
      { date: '2026-10-11', count_by_status: { success: 3, error: 2, stopped: 1 } },
      { date: '2026-10-10', count_by_status: { success: 1 } },
    ];
    const original = JSON.stringify(rows);
    const result = taskStats(rows, '2026-10-04', '2026-10-11');
    expect(result).to.have.length(8);
    expect(new Set(result.map((row) => row.date)).size).to.equal(8);
    expect(result[7]).to.deep.equal(rows[0]);
    expect(result[6].count_by_status).to.deep.equal({ success: 1, error: 0, stopped: 0 });
    expect(JSON.stringify(rows)).to.equal(original);
  });

  it('fills empty days and all status counts for an empty response', () => {
    expect(taskStats([], '2026-10-10', '2026-10-11')).to.deep.equal([
      { date: '2026-10-10', count_by_status: { success: 0, error: 0, stopped: 0 } },
      { date: '2026-10-11', count_by_status: { success: 0, error: 0, stopped: 0 } },
    ]);
  });

  it('keeps counts from PostgreSQL/MySQL DATE values serialized as timestamps', () => {
    const rows = [
      { date: '2026-10-11T00:00:00Z', count_by_status: { success: 3, error: 2, stopped: 1 } },
      { date: '2026-10-10T00:00:00Z', count_by_status: { success: 1 } },
    ];
    const result = taskStats(rows, '2026-10-09', '2026-10-11');
    expect(result.map((row) => row.count_by_status)).to.deep.equal([
      { success: 0, error: 0, stopped: 0 },
      { success: 1, error: 0, stopped: 0 },
      { success: 3, error: 2, stopped: 1 },
    ]);
    expect(rows[0].date).to.equal('2026-10-11T00:00:00Z');
  });

  it('preserves the database calendar day instead of shifting midnight by timezone', () => {
    const result = taskStats([
      { date: '2026-10-10T00:00:00+03:00', count_by_status: { success: 2 } },
      { date: '2026-10-11T00:00:00-07:00', count_by_status: { error: 1 } },
    ], '2026-10-10', '2026-10-11');
    expect(result).to.deep.equal([
      { date: '2026-10-10', count_by_status: { success: 2, error: 0, stopped: 0 } },
      { date: '2026-10-11', count_by_status: { success: 0, error: 1, stopped: 0 } },
    ]);
  });

  it('fills gaps independently of response order and ignores dates outside the range', () => {
    const result = taskStats([
      { date: '2026-10-09', count_by_status: { error: 99 } },
      { date: '2026-10-10', count_by_status: { error: 2 } },
      { date: '2026-10-12', count_by_status: { stopped: 1 } },
    ], '2026-10-10', '2026-10-12');
    expect(result.map((row) => row.count_by_status)).to.deep.equal([
      { success: 0, error: 2, stopped: 0 },
      { success: 0, error: 0, stopped: 0 },
      { success: 0, error: 0, stopped: 1 },
    ]);
  });

  it('keeps calendar days consecutive across daylight saving and leap days', () => {
    expect(taskStats([], '2026-03-28', '2026-03-30').map((row) => row.date))
      .to.deep.equal(['2026-03-28', '2026-03-29', '2026-03-30']);
    expect(taskStats([], '2024-02-28', '2024-03-01').map((row) => row.date))
      .to.deep.equal(['2024-02-28', '2024-02-29', '2024-03-01']);
  });
});
