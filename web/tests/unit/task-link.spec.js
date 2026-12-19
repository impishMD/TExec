import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import TaskLink from '@/components/TaskLink.vue';
import EventBus from '@/event-bus';

describe('TaskLink', () => {
  it('keeps the run message separate from the shared template description', async () => {
    const w = mount(TaskLink, {
      propsData: {
        taskId: 7, label: '#7', description: 'Shared notes', tooltip: 'Run message',
      },
      stubs: { 'v-tooltip': { template: '<div><slot /></div>' } },
    });
    await w.vm.$nextTick();
    expect(w.find('.TaskDescriptionTooltip__text').text()).to.equal('Shared notes');
    expect(w.find('.TaskDescriptionTooltip__message').text()).to.equal('Run message');
    await w.setProps({ description: '' });
    expect(w.find('.TaskDescriptionTooltip__text').exists()).to.equal(false);
    expect(w.find('.TaskDescriptionTooltip__message').text()).to.equal('Run message');
    await w.setProps({ tooltip: '' });
    expect(w.find('[role="tooltip"]').exists()).to.equal(false);
    let task;
    EventBus.$once('i-show-task', (event) => { task = event; });
    await w.find('a').trigger('keydown.enter');
    expect(task).to.deep.equal({ taskId: 7 });
    w.destroy();
  });
});
