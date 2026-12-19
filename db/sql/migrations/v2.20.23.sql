alter table task__output add column is_debug boolean not null default false;
create index task__output_debug_idx on task__output (task_id, is_debug);
